//go:build windows

package control

import (
	"strings"
	"testing"
)

func TestMediaSessionPowerShellUsesUTF8Output(t *testing.T) {
	for _, contract := range []string{"[Console]::OutputEncoding = $utf8", "$OutputEncoding = $utf8"} {
		if !strings.Contains(mediaSessionPowerShellPrelude, contract) {
			t.Fatalf("media session PowerShell prelude missing %q", contract)
		}
	}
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
