package app

import (
	"strings"
	"testing"
)

func TestMPVArgumentsCarryFCastPlaybackOptions(t *testing.T) {
	volume := 0.42
	speed := 1.25
	args := mpvArguments(`\\.\pipe\caatv-test`, mpvPlayOptions{
		URL:       "https://example.com/video.m3u8",
		StartTime: 12.5,
		Volume:    &volume,
		Speed:     &speed,
		Headers: map[string]string{
			"Referer":    "https://example.com/",
			"User-Agent": "CAATV Test",
		},
	})
	joined := strings.Join(args, "\n")
	for _, expected := range []string{
		"--input-ipc-server=\\\\.\\pipe\\caatv-test",
		"--fullscreen=yes",
		"--start=12.500",
		"--volume=42.00",
		"--speed=1.250",
		"Referer: https://example.com/",
		"User-Agent: CAATV Test",
		"https://example.com/video.m3u8",
	} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("missing %q in args: %v", expected, args)
		}
	}
}
