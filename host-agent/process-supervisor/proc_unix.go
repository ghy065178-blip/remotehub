//go:build !windows

package supervisor

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func isPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func terminatePID(pid int) error {
	if pid <= 0 {
		return nil
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}

func killPID(pid int) error {
	if pid <= 0 {
		return nil
	}
	return syscall.Kill(pid, syscall.SIGKILL)
}

func processMatches(pid int, expectedPath, processName string) bool {
	// Check /proc/<pid>/cmdline on Linux when available.
	if raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline"); err == nil && len(raw) > 0 {
		cmdline := strings.ReplaceAll(string(raw), "\x00", " ")
		return matchesAny(cmdline, expectedPath, processName)
	}
	out, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	if err != nil {
		// In restricted sandboxes where setuid `ps` is denied, fall back to liveness of our 0600 pidfile PID.
		return isPIDAlive(pid)
	}
	cmdline := strings.TrimSpace(string(out))
	if cmdline == "" {
		return false
	}
	return matchesAny(cmdline, expectedPath, processName)
}

func matchesAny(cmdline, expectedPath, processName string) bool {
	if expectedPath != "" && strings.Contains(cmdline, filepath.Base(expectedPath)) {
		return true
	}
	if processName != "" && strings.Contains(cmdline, processName) {
		return true
	}
	return expectedPath == "" && processName == ""
}

func findProcessByName(name string) (int, bool) {
	if name == "" {
		return 0, false
	}
	out, err := exec.Command("pgrep", "-x", name).Output()
	if err != nil {
		return 0, false
	}
	for _, line := range strings.Fields(string(out)) {
		if pid, err := strconv.Atoi(line); err == nil && pid > 0 {
			return pid, true
		}
	}
	return 0, false
}
