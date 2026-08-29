//go:build windows

package control

import (
	"context"
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// hiddenPowerShellCommandContext prevents the console window owned by
// powershell.exe from flashing when CAATV is launched from the GUI desktop
// shell. PowerShell-created WinForms windows can still explicitly show their
// own UI; only the inherited console window is hidden.
func hiddenPowerShellCommandContext(ctx context.Context, script string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: createNoWindow,
	}
	return cmd
}
