//go:build windows

package cmd

import (
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func setSysProcAttr(_ *exec.Cmd) {
	// No Setsid on Windows — process is already detached via Start()
}

// killProcessByName kills all processes matching the given executable name on Windows.
func killProcessByName(exePath string) {
	// Get just the executable name without path
	var exeName string
	if strings.Contains(exePath, "\\") {
		parts := strings.Split(exePath, "\\")
		exeName = parts[len(parts)-1]
	} else {
		exeName = exePath
	}

	// Remove .exe extension if present
	exeName = strings.TrimSuffix(exeName, ".exe")

	// Use tasklist to find processes, then taskkill to kill them
	// First, find all processes matching the name
	listCmd := exec.Command("tasklist", "/FI", "IMAGENAME eq "+exeName+".exe", "/FO", "CSV", "/NH")
	output, err := listCmd.Output()
	if err != nil {
		// Try PowerShell alternative
		killProcessByNamePowerShell(exeName)
		return
	}

	// Parse PID from tasklist output
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// CSV format: "image name","pid","session name","session#","mem usage"
		parts := strings.Split(line, ",")
		if len(parts) >= 2 {
			pidStr := strings.Trim(parts[1], `"`)
			pid, err := strconv.Atoi(pidStr)
			if err == nil && pid > 0 {
				// Kill the process
				killCmd := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F")
				_ = killCmd.Run()
			}
		}
	}

	time.Sleep(500 * time.Millisecond)
}

// killProcessByNamePowerShell uses PowerShell to kill processes (fallback).
func killProcessByNamePowerShell(exeName string) {
	exeName = strings.TrimSuffix(exeName, ".exe")
	psScript := "Get-Process -Name '" + exeName + "' -ErrorAction SilentlyContinue | Stop-Process -Force"
	cmd := exec.Command("powershell", "-Command", psScript)
	_ = cmd.Run()
	time.Sleep(500 * time.Millisecond)
}

// isProcessRunning checks if a process with the given PID exists on Windows.
func isProcessRunning(pid int) bool {
	cmd := exec.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/FO", "CSV", "/NH")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	// If output contains the PID, process is running
	return strings.Contains(string(output), strconv.Itoa(pid))
}
