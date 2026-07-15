package control

import (
	"strings"
	"testing"
)

func TestWindowsDisplayStableIDIgnoresEnumerationOrderAndBounds(t *testing.T) {
	forward := []DisplayInfo{
		{Index: 1, DeviceName: `\\.\DISPLAY1`, MonitorID: `MONITOR\ACME100\PRIMARY`, Primary: true, X: 0, Y: 0, Width: 1920, Height: 1080},
		{Index: 2, DeviceName: `\\.\DISPLAY2`, MonitorID: `MONITOR\ACME200\LEFT`, X: -2560, Y: -120, Width: 2560, Height: 1440},
	}
	reversed := []DisplayInfo{
		{Index: 1, DeviceName: forward[1].DeviceName, MonitorID: forward[1].MonitorID, X: forward[1].X, Y: forward[1].Y, Width: forward[1].Width, Height: forward[1].Height},
		{Index: 2, DeviceName: forward[0].DeviceName, MonitorID: forward[0].MonitorID, Primary: true, X: forward[0].X, Y: forward[0].Y, Width: forward[0].Width, Height: forward[0].Height},
	}
	for index := range forward {
		forward[index].ID = WindowsDisplayStableID(forward[index].DeviceName, forward[index].MonitorID)
		reversed[index].ID = WindowsDisplayStableID(reversed[index].DeviceName, reversed[index].MonitorID)
	}

	if forward[0].ID != reversed[1].ID || forward[1].ID != reversed[0].ID {
		t.Fatalf("stable IDs changed after enumeration reversal: forward=%+v reversed=%+v", forward, reversed)
	}
	for _, display := range forward {
		if !strings.HasPrefix(display.ID, windowsDisplayIDPrefix) {
			t.Fatalf("stable ID missing versioned prefix: %q", display.ID)
		}
		for _, char := range display.ID {
			if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
				continue
			}
			t.Fatalf("stable ID is not API-safe: %q", display.ID)
		}
	}

	left, err := ResolveWindowsDisplayTarget(reversed, forward[1].ID)
	if err != nil {
		t.Fatalf("resolve stable negative-coordinate display: %v", err)
	}
	if left.DeviceName != `\\.\DISPLAY2` || left.X != -2560 || left.Y != -120 || left.Width != 2560 || left.Height != 1440 {
		t.Fatalf("negative-coordinate display changed during stable resolution: %+v", left)
	}
}

func TestResolveWindowsDisplayTargetMigratesUniqueLegacyID(t *testing.T) {
	displays := windowsDisplayTargetFixtures()
	got, err := ResolveWindowsDisplayTarget(displays, "display-2")
	if err != nil {
		t.Fatalf("resolve unique legacy display: %v", err)
	}
	if got.ID != displays[1].ID || got.X != -2560 {
		t.Fatalf("legacy ID resolved to the wrong display: %+v", got)
	}
}

func TestResolveWindowsDisplayTargetRejectsAmbiguousLegacyIDAfterReorder(t *testing.T) {
	displays := windowsDisplayTargetFixtures()
	displays[0], displays[1] = displays[1], displays[0]
	displays[0].Index = 1
	displays[1].Index = 2

	_, err := ResolveWindowsDisplayTarget(displays, "display-1")
	if err == nil || !strings.Contains(err.Error(), "无法安全迁移") {
		t.Fatalf("expected explicit legacy ambiguity error, got %v", err)
	}
}

func TestResolveWindowsDisplayTargetRejectsStaleLegacyAndPresentationSelectors(t *testing.T) {
	displays := windowsDisplayTargetFixtures()
	if _, err := ResolveWindowsDisplayTarget(displays, "display-9"); err == nil || !strings.Contains(err.Error(), "已失效") {
		t.Fatalf("expected explicit stale legacy error, got %v", err)
	}
	for _, selector := range []string{"1", "E1"} {
		if _, err := ResolveWindowsDisplayTarget(displays, selector); err == nil || !strings.Contains(err.Error(), "仅用于展示") {
			t.Fatalf("expected presentation-only error for %q, got %v", selector, err)
		}
	}
}

func windowsDisplayTargetFixtures() []DisplayInfo {
	displays := []DisplayInfo{
		{Index: 1, DeviceName: `\\.\DISPLAY1`, MonitorID: `MONITOR\ACME100\PRIMARY`, Primary: true, X: 0, Y: 0, Width: 1920, Height: 1080},
		{Index: 2, DeviceName: `\\.\DISPLAY2`, MonitorID: `MONITOR\ACME200\LEFT`, X: -2560, Y: 0, Width: 2560, Height: 1440},
	}
	for index := range displays {
		displays[index].ID = WindowsDisplayStableID(displays[index].DeviceName, displays[index].MonitorID)
	}
	return displays
}
