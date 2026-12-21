package updater

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLinuxInstall(t *testing.T) {
	for _, mode := range []string{"restart", "rollback", "crash", "permissions"} {
		t.Run(mode, func(t *testing.T) {
			script := "#!/bin/sh\nprintf updated > \"$0.started\"\n"
			if mode == "rollback" {
				script = "invalid executable"
			} else if mode == "crash" {
				script = "#!/bin/sh\nexit 1\n"
			}
			archive := makeArchive(t, zipEntry{"Kosmika", 0755, script})
			data, err := os.ReadFile(archive)
			if err != nil {
				t.Fatal(err)
			}
			u, target := fixture(t, data)
			if mode == "permissions" {
				if os.Geteuid() == 0 {
					t.Skip("root bypasses directory permissions")
				}
				dir := filepath.Dir(target)
				if err := os.Chmod(dir, 0500); err != nil {
					t.Fatal(err)
				}
				defer os.Chmod(dir, 0700)
			}
			quit := make(chan struct{})
			u.quit = func() { close(quit) }
			u.Install()
			u.workers.Wait()
			s := u.Status()
			b, err := os.ReadFile(target)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "restart" {
				want := "previous version restored"
				if mode == "permissions" {
					want = "permission denied"
				}
				if s.State != "error" || !strings.Contains(s.Error, want) || string(b) != "old" {
					t.Fatalf("%+v, file: %q", s, b)
				}
				return
			}
			if s.State != "restart" || string(b) != script {
				t.Fatalf("%+v", s)
			}
			info, err := os.Stat(target)
			if err != nil || info.Mode().Perm() != 0750 {
				t.Fatalf("mode not preserved: %v %v", info, err)
			}
			select {
			case <-quit:
			case <-time.After(time.Second):
				t.Fatal("missing quit")
			}
			for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); {
				if b, err := os.ReadFile(target + ".started"); err == nil && string(b) == "updated" {
					return
				}
				time.Sleep(10 * time.Millisecond)
			}
			t.Fatal("new executable did not run")
		})
	}
}
