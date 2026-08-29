//go:build windows

package control

import (
	"context"
	"testing"
)

func TestHiddenPowerShellCommandContext(t *testing.T) {
	cmd := hiddenPowerShellCommandContext(context.Background(), "Write-Output ok")
	if cmd.SysProcAttr == nil || !cmd.SysProcAttr.HideWindow {
		t.Fatal("PowerShell command must hide its console window")
	}
	if cmd.SysProcAttr.CreationFlags&createNoWindow == 0 {
		t.Fatal("PowerShell command must not create a console window")
	}
	if len(cmd.Args) < 5 || cmd.Args[0] != "powershell.exe" || cmd.Args[1] != "-NoProfile" || cmd.Args[2] != "-NonInteractive" {
		t.Fatalf("unexpected PowerShell command: %#v", cmd.Args)
	}
}
