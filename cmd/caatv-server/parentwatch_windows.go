//go:build windows

package main

import "syscall"

// stillActive is Windows' STILL_ACTIVE exit code, returned for a running process.
const stillActive = 259

const processQueryLimitedInformation = 0x1000

// parentProcessAlive reports whether the given pid is still running by opening
// the process and checking its exit code; STILL_ACTIVE means it is alive.
func parentProcessAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	handle, err := syscall.OpenProcess(processQueryLimitedInformation, false, uint32(pid))
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(handle)
	var code uint32
	if err := syscall.GetExitCodeProcess(handle, &code); err != nil {
		return false
	}
	return code == stillActive
}
