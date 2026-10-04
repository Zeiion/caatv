//go:build windows

package app

import (
	"os/exec"
	"syscall"
)

func configureMPVProcess(cmd *exec.Cmd) {
	// Suppress the console, without SW_HIDE which can also hide mpv's video window.
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
