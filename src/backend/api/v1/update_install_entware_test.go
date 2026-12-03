//go:build entware && linux

package v1

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallCommandUsesEntwareShell(t *testing.T) {
	cmd := installCommand("9", "/tmp/update.json")
	if cmd.Path != "/opt/bin/sh" || len(cmd.Args) != 6 ||
		cmd.Args[1] != "-c" || cmd.Args[3] != "magitrickle-update" ||
		cmd.Args[4] != "9" || cmd.Args[5] != "/tmp/update.json" {
		t.Fatalf("unexpected installer command: %v", cmd.Args)
	}
}

func TestInstallWorker(t *testing.T) {
	for _, tc := range []struct {
		name, candidate, installed, wantState, wantPhase string
	}{
		{"success", "8", "8", "succeeded", "restart"},
		{"wrong candidate", "9", "8", "failed", "verify"},
		{"wrong installed", "8", "7", "failed", "restart"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			opkg := filepath.Join(dir, "opkg")
			service := filepath.Join(dir, "service")
			state := filepath.Join(dir, "update.json")
			calls := filepath.Join(dir, "calls")
			script := "#!/bin/sh\n" +
				"echo \"$*\" >> \"$CALLS\"\n" +
				"case \"$1\" in\n" +
				"update|upgrade) exit 0;;\n" +
				"list-upgradable) echo \"magitrickle - 7 - $CANDIDATE\";;\n" +
				"status) echo \"Version: $INSTALLED\";;\n" +
				"*) exit 1;;\nesac\n"
			if err := os.WriteFile(opkg, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(service, []byte("#!/bin/sh\n[ \"$1\" = status ]\n"), 0700); err != nil {
				t.Fatal(err)
			}
			worker := strings.NewReplacer("/opt/bin/opkg", opkg, "/opt/etc/init.d/S99magitrickle", service).Replace(installWorker)
			cmd := exec.Command("/bin/sh", "-c", worker, "test-update", "8", state)
			cmd.Env = append(os.Environ(), "CALLS="+calls, "CANDIDATE="+tc.candidate, "INSTALLED="+tc.installed)
			output, err := cmd.CombinedOutput()
			if (err == nil) != (tc.wantState == "succeeded") {
				t.Fatalf("unexpected exit: %v: %s", err, output)
			}
			raw, err := os.ReadFile(state)
			if err != nil {
				t.Fatal(err)
			}
			var result installStatus
			if err := json.Unmarshal(raw, &result); err != nil {
				t.Fatal(err)
			}
			if result.State != tc.wantState || result.Phase != tc.wantPhase || result.Target != "8" {
				t.Fatalf("unexpected state: %+v", result)
			}
			log, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(log), "upgrade magitrickle") != (tc.candidate == "8") {
				t.Fatalf("unexpected upgrade execution: %s", log)
			}
		})
	}
}
