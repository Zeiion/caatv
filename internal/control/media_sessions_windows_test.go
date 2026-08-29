//go:build windows

package control

import (
	"context"
	"math"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMediaSessionPowerShellUsesUTF8Output(t *testing.T) {
	for _, contract := range []string{"[Console]::OutputEncoding = $utf8", "$OutputEncoding = $utf8"} {
		if !strings.Contains(mediaSessionPowerShellPrelude, contract) {
			t.Fatalf("media session PowerShell prelude missing %q", contract)
		}
	}
}

func TestMediaSessionPositionContract(t *testing.T) {
	for _, contract := range []string{
		"$controls.IsPlaybackPositionEnabled",
		"\"set_position\"",
		"CAATV_MEDIA_SESSION_POSITION",
		"TryChangePlaybackPositionAsync",
	} {
		if !strings.Contains(listMediaSessionsPowerShell+controlMediaSessionPowerShell, contract) {
			t.Fatalf("media session position contract missing %q", contract)
		}
	}
	executor := &WindowsExecutor{}
	if err := executor.ControlMediaSessionPosition(context.Background(), "", 1); err == nil {
		t.Fatal("expected empty session ID to fail")
	}
	if err := executor.ControlMediaSessionPosition(context.Background(), "Chrome", math.NaN()); err == nil {
		t.Fatal("expected non-finite position to fail")
	}
}

func TestMediaSessionPositionLiveNoOp(t *testing.T) {
	if os.Getenv("CAATV_MEDIA_SESSION_POSITION_INTEGRATION") != "1" {
		t.Skip("set CAATV_MEDIA_SESSION_POSITION_INTEGRATION=1 to exercise a live seekable session")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	executor := &WindowsExecutor{}
	sessions, err := executor.MediaSessions(ctx)
	if err != nil {
		t.Fatalf("list live media sessions: %v", err)
	}
	for _, session := range sessions {
		if !session.CanSeek || session.DurationSeconds <= 0 {
			continue
		}
		if err := executor.ControlMediaSessionPosition(ctx, session.ID, session.PositionSeconds); err != nil {
			t.Fatalf("set %s to its current position %.3f: %v", session.ID, session.PositionSeconds, err)
		}
		t.Logf("live position accepted: app=%s position=%.3f duration=%.3f", session.AppID, session.PositionSeconds, session.DurationSeconds)
		return
	}
	t.Skip("no live seekable media session")
}

func TestSupportedMediaSessionActions(t *testing.T) {
	for _, action := range []string{"play_pause", "play", "resume", "pause", "stop", "next", "previous", "seek_back", "seek_forward"} {
		if !supportedMediaSessionAction(action) {
			t.Fatalf("expected %q to be supported", action)
		}
	}
	if supportedMediaSessionAction("delete") {
		t.Fatal("unexpected unsupported action accepted")
	}
}

func TestCoreAudioPowerShellContract(t *testing.T) {
	for _, contract := range []string{
		"IAudioSessionManager2",
		"IAudioSessionControl2",
		"ISimpleAudioVolume",
		"public static bool Matches",
		"public static AudioSessionData[] List",
		"public static int Control",
	} {
		if !strings.Contains(coreAudioPowerShellPrelude, contract) {
			t.Fatalf("Core Audio PowerShell prelude missing %q", contract)
		}
	}
	for _, action := range []string{"set_volume", "toggle_mute", "mute", "unmute"} {
		if !supportedMediaSessionVolumeAction(action) {
			t.Fatalf("expected volume action %q to be supported", action)
		}
	}
	if supportedMediaSessionVolumeAction("delete") {
		t.Fatal("unexpected volume action accepted")
	}
}
