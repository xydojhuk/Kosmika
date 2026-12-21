package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

const installer = `
$ErrorActionPreference = 'Stop'
$work = $env:KOSMIKA_WORK
$target = $env:KOSMIKA_TARGET
$staged = $env:KOSMIKA_STAGED
$backup = [IO.Path]::Combine($work, 'previous.exe')
$parent = [Diagnostics.Process]::GetProcessById([int]$env:KOSMIKA_PARENT)
$null = $parent.Handle
[IO.File]::WriteAllText([IO.Path]::Combine($work, 'ready'), 'ok')
if (!$parent.WaitForExit(120000)) { exit 1 }
$launch = [Diagnostics.ProcessStartInfo]::new($target)
$launch.UseShellExecute = $false
$message = $null
try {
    [IO.File]::Replace($staged, $target, $backup)
    $child = [Diagnostics.Process]::Start($launch)
    if ($child.WaitForExit(2000) -and $child.ExitCode -ne 0) { throw 'Kosmika failed to start' }
} catch {
    $message = $_.Exception.Message
    try {
        if ([IO.File]::Exists($backup)) {
            if ([IO.File]::Exists($target)) { [IO.File]::Replace($backup, $target, [IO.Path]::Combine($work, 'failed.exe')) }
            else { [IO.File]::Move($backup, $target) }
        }
        $null = [Diagnostics.Process]::Start($launch)
    } catch { $message += " -- " + $_.Exception.Message + " Backup: " + $backup }
    Add-Type -AssemblyName System.Windows.Forms
    [void][Windows.Forms.MessageBox]::Show($message, 'Kosmika update failed')
}
if (!$message -or ![IO.File]::Exists($backup)) {
    [IO.Directory]::Delete($work, $true)
}
`

func replace(target, staged, work string) (bool, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return false, err
	}

	shell := filepath.Join(system, "WindowsPowerShell", "v1.0", "powershell.exe")

	cmd := exec.Command(shell, "-NoLogo", "-NonInteractive", "-NoProfile", "-Command", installer)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Env = append(os.Environ(), "KOSMIKA_WORK="+work, "KOSMIKA_TARGET="+target, "KOSMIKA_STAGED="+staged, "KOSMIKA_PARENT="+strconv.Itoa(os.Getpid()))
	if err = cmd.Start(); err != nil {
		return false, err
	}

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	timeout := time.NewTimer(15 * time.Second)
	defer timeout.Stop()

	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()

	for {
		select {
		case err := <-done:
			return false, fmt.Errorf("Windows installer exited before handoff: %v", err)
		case <-timeout.C:
			_ = cmd.Process.Kill()
			<-done
			return false, fmt.Errorf("Windows installer did not start")
		case <-tick.C:
			if _, err := os.Stat(filepath.Join(work, "ready")); err == nil {
				return true, nil
			}
		}
	}
}
