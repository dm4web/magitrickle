//go:build !entware || !linux

package v1

import (
	"errors"
	"magitrickle/constant"
)

func installSupported() bool { return false }
func readInstallStatus() installStatus {
	return installStatus{State: "idle", Current: constant.Version}
}
func startInstall(string) error { return errors.New("unsupported platform") }
