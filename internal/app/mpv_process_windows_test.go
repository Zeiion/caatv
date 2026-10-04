//go:build windows

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMPVDiscoveryPrefersPlayerOverConsoleWrapper(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"mpv.com", "mpv.exe"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("CAATV_MPV_PATH", filepath.Join(dir, "mpv.com"))
	if got := discoverMPVPath(); got != filepath.Join(dir, "mpv.exe") {
		t.Fatalf("selected console wrapper instead of player: %s", got)
	}
}

func TestMPVProcessSuppressesConsoleWithoutHidingVideo(t *testing.T) {
	cmd := exec.Command("mpv.exe")
	configureMPVProcess(cmd)
	if cmd.SysProcAttr == nil || cmd.SysProcAttr.CreationFlags&0x08000000 == 0 {
		t.Fatal("mpv must not create a console window")
	}
	if cmd.SysProcAttr.HideWindow {
		t.Fatal("mpv video window must remain visible")
	}
}
