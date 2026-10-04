package app

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMPVNextCastDoesNotReusePreviousReceiver(t *testing.T) {
	now := time.Now()
	for _, active := range []bool{true, false} {
		if !shouldLaunchCastReceiver(CastStatus{Backend: "mpv", Active: active, ReceiverUpdatedAt: now}, now) {
			t.Fatal("new mpv session must launch despite a fresh previous heartbeat")
		}
	}
	if shouldLaunchCastReceiver(CastStatus{Backend: "html5", Active: true, ReceiverUpdatedAt: now}, now) {
		t.Fatal("HTML5 should reuse its live polling receiver")
	}
}

func TestMPVArgumentsCarryFCastPlaybackOptions(t *testing.T) {
	volume := 0.42
	speed := 1.25
	args := mpvArguments(`\\.\pipe\caatv-test`, mpvPlayOptions{
		URL:           "https://example.com/video.m3u8",
		StartTime:     12.5,
		Volume:        &volume,
		Speed:         &speed,
		AudioDeviceID: `{0.0.0.00000000}.{01234567-89AB-CDEF-0123-456789ABCDEF}`,
		Headers: map[string]string{
			"Referer":    "https://example.com/",
			"User-Agent": "CAATV Test",
		},
	})
	joined := strings.Join(args, "\n")
	for _, expected := range []string{
		"--input-ipc-server=\\\\.\\pipe\\caatv-test",
		"--fullscreen=yes",
		"--keep-open=yes",
		"--start=12.500",
		"--volume=42.00",
		"--speed=1.250",
		"--audio-device=wasapi/{01234567-89ab-cdef-0123-456789abcdef}",
		"Referer: https://example.com/",
		"User-Agent: CAATV Test",
		"https://example.com/video.m3u8",
	} {
		if !strings.Contains(joined, expected) {
			t.Fatalf("missing %q in args: %v", expected, args)
		}
	}
}

func TestMPVAudioDeviceRejectsUntrustedEndpoint(t *testing.T) {
	for _, value := range []string{"", "speaker", "{not-a-guid}", "{01234567-89ab-cdef-0123-456789abcdef}\n--script=bad"} {
		if got := mpvAudioDeviceName(value); got != "" {
			t.Fatalf("mpvAudioDeviceName(%q) = %q", value, got)
		}
	}
}

func TestMPVExitDistinguishesFailureFromUserClose(t *testing.T) {
	ended := mpvProcessReceiverUpdate("session-1", nil)
	if ended.Status != "stopped" || ended.Error != "" {
		t.Fatalf("window close must not masquerade as EOF: %+v", ended)
	}
	failed := mpvProcessReceiverUpdate("session-2", errors.New("exit status 2"))
	if failed.Status != "error" || !strings.Contains(failed.Error, "异常退出") || !strings.Contains(failed.Error, "exit status 2") {
		t.Fatalf("non-zero exit should be a playback failure: %+v", failed)
	}
}
