//go:build windows

package supervisor

import (
	"encoding/csv"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func isPIDAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), strconv.Itoa(pid))
}

func terminatePID(pid int) error {
	if pid <= 0 {
		return nil
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	return proc.Kill()
}

func killPID(pid int) error {
	return terminatePID(pid)
}

func processMatches(pid int, expectedPath, processName string) bool {
	out, err := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH").Output()
	if err != nil {
		return false
	}
	r := csv.NewReader(strings.NewReader(string(out)))
	rows, err := r.ReadAll()
	if err != nil || len(rows) == 0 || len(rows[0]) == 0 {
		return false
	}
	img := strings.ToLower(rows[0][0])
	if expectedPath != "" && strings.Contains(img, strings.ToLower(filepath.Base(expectedPath))) {
		return true
	}
	if processName != "" && strings.Contains(img, strings.ToLower(processName)) {
		return true
	}
	return expectedPath == "" && processName == ""
}

func findProcessByName(name string) (int, bool) {
	if name == "" {
		return 0, false
	}
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq "+name, "/FO", "CSV", "/NH").Output()
	if err != nil {
		return 0, false
	}
	r := csv.NewReader(strings.NewReader(string(out)))
	rows, err := r.ReadAll()
	if err != nil {
		return 0, false
	}
	for _, row := range rows {
		if len(row) >= 2 {
			if pid, err := strconv.Atoi(strings.TrimSpace(row[1])); err == nil && pid > 0 {
				return pid, true
			}
		}
	}
	return 0, false
}
