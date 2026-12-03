//go:build entware && linux

package v1

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"

	"magitrickle/constant"
)

const opkgPath = "/opt/bin/opkg"
const installShell = "/opt/bin/sh"

const installWorker = `
set -eu
umask 077
export PATH=/opt/bin:/opt/sbin:/bin:/sbin:/usr/bin:/usr/sbin
target="$1"
state="$2"
phase=refresh
write_state() {
    printf '{"state":"%s","target":"%s","phase":"%s"}\n' "$1" "$target" "$phase" > "$state.tmp"
    mv -f "$state.tmp" "$state"
}
trap 'rc=$?; if [ "$rc" -ne 0 ]; then write_state failed; fi' EXIT
trap 'exit 1' HUP INT TERM
write_state running
/opt/bin/opkg update 3>&-
phase=verify
write_state running
upgradable=$(/opt/bin/opkg list-upgradable 3>&-)
candidate=$(printf '%s\n' "$upgradable" | awk '$1 == "magitrickle" && $2 == "-" && $4 == "-" {print $5}')
[ "$candidate" = "$target" ] || { echo "Expected magitrickle $target, found $candidate"; exit 1; }
phase=install
write_state running
/opt/bin/opkg upgrade magitrickle 3>&-
phase=restart
write_state running
installed=$(/opt/bin/opkg status magitrickle 3>&-)
version=$(printf '%s\n' "$installed" | awk '/^Version: / {print $2}')
[ "$version" = "$target" ] || { echo "Installed version $version does not match $target"; exit 1; }
/opt/etc/init.d/S99magitrickle status 3>&-
write_state succeeded
`

func installSupported() bool {
	if os.Geteuid() != 0 {
		return false
	}
	for _, path := range []string{opkgPath, installShell} {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
			return false
		}
	}
	return true
}

func openUpdateLock() (*os.File, error) {
	if err := os.MkdirAll(constant.AppStateDir, 0700); err != nil {
		return nil, err
	}
	return os.OpenFile(filepath.Join(constant.AppStateDir, "update.lock"), os.O_CREATE|os.O_RDWR, 0600)
}

func readInstallStatus() installStatus {
	status := installStatus{Supported: installSupported(), State: "idle", Current: constant.Version}
	if raw, err := os.ReadFile(filepath.Join(constant.AppStateDir, "update.json")); err == nil {
		_ = json.Unmarshal(raw, &status)
	}
	status.Supported = installSupported()
	status.Current = constant.Version
	if status.State == "running" {
		lock, err := openUpdateLock()
		if err == nil {
			defer lock.Close()
			if syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
				// The worker may have finished between the first read and the lock.
				if raw, err := os.ReadFile(filepath.Join(constant.AppStateDir, "update.json")); err == nil {
					_ = json.Unmarshal(raw, &status)
				}
				if status.State == "running" {
					status.State = "failed"
					status.Phase = "interrupted"
				}
			}
		}
	}
	status.Supported = installSupported()
	status.Current = constant.Version
	return status
}

func startInstall(version string) error {
	if _, err := strconv.ParseUint(version, 10, 64); err != nil {
		return err
	}
	lock, err := openUpdateLock()
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		if errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN) {
			return errUpdateRunning
		}
		return err
	}
	logFile, err := os.OpenFile(filepath.Join(constant.AppStateDir, "update.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	statePath := filepath.Join(constant.AppStateDir, "update.json")
	if err := writeInstallState(statePath, installStatus{State: "running", Target: version, Phase: "refresh"}); err != nil {
		return err
	}
	cmd := installCommand(version, statePath)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.ExtraFiles = []*os.File{lock}
	cmd.Stdout, cmd.Stderr = logFile, logFile
	cmd.Dir = "/"
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(logFile, "Could not start %s: %v\n", cmd.Path, err)
		if stateErr := writeInstallState(statePath, installStatus{State: "failed", Target: version, Phase: "start"}); stateErr != nil {
			fmt.Fprintf(logFile, "Could not save failure status: %v\n", stateErr)
		}
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

func installCommand(version, statePath string) *exec.Cmd {
	return exec.Command(installShell, "-c", installWorker, "magitrickle-update", version, statePath)
}

func writeInstallState(path string, status installStatus) error {
	raw, err := json.Marshal(status)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", raw, 0600); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}
