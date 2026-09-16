//go:build windows

package control

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestAudioRoutingLiveEnumeration(t *testing.T) {
	if os.Getenv("CAATV_AUDIO_ROUTING_INTEGRATION") != "1" {
		t.Skip("set CAATV_AUDIO_ROUTING_INTEGRATION=1 to enumerate local Windows audio endpoints")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	executor := &WindowsExecutor{}
	snapshot, err := executor.AudioRouting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !snapshot.Available || len(snapshot.Devices) == 0 {
		t.Fatalf("expected at least one active render endpoint, got %#v", snapshot)
	}
	t.Logf("policy=%s devices=%d applications=%d status=%q", snapshot.Policy, len(snapshot.Devices), len(snapshot.Applications), snapshot.Status)
	for _, device := range snapshot.Devices {
		if device.ID == "" || device.Name == "" {
			t.Fatalf("device identity is incomplete: %#v", device)
		}
		t.Logf("device name=%q default=%t communications=%t", device.Name, device.Default, device.Communications)
	}
	for _, application := range snapshot.Applications {
		t.Logf("application process=%q pid=%d device=%q route=%q volume=%.0f%% muted=%t", application.ProcessName, application.ProcessID, application.DeviceName, application.RouteDeviceID, application.Volume*100, application.Muted)
	}
	if os.Getenv("CAATV_AUDIO_ROUTING_ROUTE_INTEGRATION") == "1" {
		wavPath := filepath.Join(os.Getenv("WINDIR"), "Media", "Windows Notify System Generic.wav")
		player := hiddenPowerShellCommandContext(ctx,
			`$player = New-Object System.Media.SoundPlayer($env:CAATV_AUDIO_ROUTE_TEST_WAV); $player.PlayLooping(); Start-Sleep -Seconds 12`)
		player.Env = append(os.Environ(), "CAATV_AUDIO_ROUTE_TEST_WAV="+wavPath)
		if err := player.Start(); err != nil {
			t.Fatalf("start isolated audio test process: %v", err)
		}
		defer func() { _ = player.Process.Kill(); _, _ = player.Process.Wait() }()
		time.Sleep(1200 * time.Millisecond)
		processID := uint32(player.Process.Pid)
		if err := executor.RouteAudioApplication(ctx, processID, snapshot.Devices[0].ID); err != nil {
			t.Fatalf("route test process to current endpoint: %v", err)
		}
		routed, err := executor.AudioRouting(ctx)
		if err != nil {
			t.Fatalf("read routed test process: %v", err)
		}
		if !slices.ContainsFunc(routed.Applications, func(application AudioApplicationInfo) bool {
			return application.ProcessID == processID && application.RouteDeviceID == snapshot.Devices[0].ID
		}) {
			t.Fatalf("test process did not expose persisted route to %q", snapshot.Devices[0].Name)
		}
		if err := executor.RouteAudioApplication(ctx, processID, ""); err != nil {
			t.Fatalf("restore test process to system default: %v", err)
		}
		restored, err := executor.AudioRouting(ctx)
		if err != nil {
			t.Fatalf("read restored test process: %v", err)
		}
		if slices.ContainsFunc(restored.Applications, func(application AudioApplicationInfo) bool {
			return application.ProcessID == processID && application.RouteDeviceID != ""
		}) {
			t.Fatal("test process still exposes a pinned endpoint after restoring system default")
		}
	}
}

func TestSetDefaultAudioDeviceLiveAndRestore(t *testing.T) {
	if os.Getenv("CAATV_AUDIO_DEFAULT_ROUTE_INTEGRATION") != "1" {
		t.Skip("set CAATV_AUDIO_DEFAULT_ROUTE_INTEGRATION=1 to switch and restore the local default endpoint")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()

	executor := &WindowsExecutor{}
	before, err := executor.AudioRouting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(before.Devices) < 2 {
		t.Skip("at least two active render endpoints are required")
	}
	original := before.Devices[0]
	if !original.Default {
		t.Fatalf("first endpoint is not the multimedia default: %#v", original)
	}
	if !original.Console || !original.Communications {
		t.Skip("this Go test only restores hosts where all three roles share the same original endpoint; use exp/test_system_default_audio.ps1 for split defaults")
	}
	target := before.Devices[1]
	defer func() {
		restoreCtx, restoreCancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer restoreCancel()
		if restoreErr := executor.SetDefaultAudioDevice(restoreCtx, original.ID); restoreErr != nil {
			t.Errorf("restore original default endpoint %q: %v", original.Name, restoreErr)
		}
	}()

	if err := executor.SetDefaultAudioDevice(ctx, target.ID); err != nil {
		t.Fatalf("set default endpoint %q: %v", target.Name, err)
	}
	after, err := executor.AudioRouting(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(after.Devices, func(device AudioDeviceInfo) bool {
		return device.ID == target.ID && device.Console && device.Default && device.Communications
	}) {
		t.Fatalf("target endpoint was not selected for all three default roles: %#v", after.Devices)
	}
	t.Logf("switched system default from %q to %q and scheduled restore", original.Name, target.Name)
}
