//go:build !windows

package main

import (
	"errors"
	"os"
	"syscall"
)

// parentProcessAlive reports whether the given pid is still running. Signal 0
// performs no delivery but still reports existence/permission, so EPERM (alive
// but not ours to signal) also counts as alive.
func parentProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return false
	}
	err = proc.Signal(syscall.Signal(0))
	if err == nil {
		return true
	}
	return errors.Is(err, syscall.EPERM)
}
