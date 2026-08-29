package app

import "testing"

func TestPrepareCastStartRejectsUnsafeAudioDevice(t *testing.T) {
	if _, err := prepareCastStart(castStartRequest{
		URL:           "https://example.com/video.mp4",
		AudioDeviceID: "speaker\r\nbad",
	}, "test"); err == nil {
		t.Fatal("expected unsafe audio device ID to be rejected")
	}
}
