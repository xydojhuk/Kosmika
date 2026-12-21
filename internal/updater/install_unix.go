//go:build linux || darwin

package updater

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func replace(target, staged, _ string) (bool, error) {
	if err := prepare(target, staged); err != nil {
		return false, err
	}
	// Swap on the same filesystem: even an interruption leaves a complete target.
	if err := exchange(target, staged); err != nil {
		return false, fmt.Errorf("install update: %w", err)
	}
	exe := target
	if runtime.GOOS == "darwin" {
		exe = filepath.Join(target, "Contents", "MacOS", "Kosmika")
	}
	if err := launch(exe); err != nil {
		if rollback := exchange(target, staged); rollback != nil {
			return true, fmt.Errorf("restart: %w; rollback failed: %v; backup: %s", err, rollback, staged)
		}
		return false, fmt.Errorf("restart failed, previous version restored: %w", err)
	}
	return false, nil
}

// A successful exec can still be followed by a dynamic loader or startup failure.
func launch(exe string) error {
	cmd := exec.Command(exe)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(2 * time.Second):
		return nil
	}
}
