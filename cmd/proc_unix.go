//go:build !windows

package cmd

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func setSysProcAttr(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

// killProcessByName kills all processes matching the given executable name on Unix.
func killProcessByName(exePath string) {
	exeName := exePath
	if idx := strings.LastIndex(exePath, "/"); idx >= 0 {
		exeName = exePath[idx+1:]
	}

	// Use pkill to kill all processes matching the executable path
	_ = exec.Command("pkill", "-f", exePath+" start").Run()
	time.Sleep(500 * time.Millisecond)
}

// isProcessRunning checks if a process with the given PID exists on Unix.
func isProcessRunning(pid int) bool {
	p, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	// Signal 0 checks if process exists without killing it
	return p.Signal(syscall.Signal(0)) == nil
}
