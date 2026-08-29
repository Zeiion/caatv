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
