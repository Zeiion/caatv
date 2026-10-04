package app

import (
	"bufio"
	"net"
	"testing"
	"time"
)

func TestNVAPlaybackState(t *testing.T) {
	for _, tc := range []struct {
		status       string
		active, hold bool
		want         int
	}{
		{"loading", true, false, 3}, {"loaded", true, false, 3},
		{"playing", true, false, 4}, {"paused", true, false, 5},
		{"ended", false, false, 6}, {"ended", false, true, 7},
		{"stopped", false, false, 7}, {"error", true, false, 7},
		{"playing", false, false, 7},
	} {
		if got := nvaPlaybackState(CastStatus{Status: tc.status, Active: tc.active, suppressAutoNext: tc.hold}); got != tc.want {
			t.Fatalf("%+v: got %d", tc, got)
		}
	}
}

func TestNVAPlaybackFeedbackAndContinuousPlay(t *testing.T) {
	a := newCastTestApp(t)
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	s := &nvaSession{app: a, conn: server}
	reader := bufio.NewReader(client)
	// Decode actual wire packets while the operation writes to the connection.
	run := func(action func(), methods ...string) []nvaFrame {
		t.Helper()
		done := make(chan struct{})
		go func() { defer close(done); action() }()
		frames := make([]nvaFrame, 0, len(methods))
		for _, method := range methods {
			_ = client.SetReadDeadline(time.Now().Add(3 * time.Second))
			frame, err := readNVAFrame(reader)
			if err != nil || frame.method != method {
				t.Fatalf("want %s, got %+v: %v", method, frame, err)
			}
			frames = append(frames, frame)
		}
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("unexpected extra packet or blocked operation")
		}
		return frames
	}
	sync := func() {
		if err := s.syncPlayback(); err != nil {
			t.Error(err)
		}
	}
	play := func(url string) { s.handleCommand("PlayUrl", map[string]any{"url": url}) }
	run(func() { play("https://example.com/one.mp4") }, "OnPlayState", "OnPlayState", "PLAY_SUCCESS")
	first := a.currentCastStatus()
	position, duration := 10.0, 60.0
	a.updateCastFromReceiver(castReceiverUpdateRequest{ID: first.ID, Status: "playing", PositionSeconds: &position, DurationSeconds: &duration})
	frames := run(sync, "OnProgress")
	if nvaNumber(frames[0].params["position"]) != 10 || nvaNumber(frames[0].params["duration"]) != 60 {
		t.Fatal(frames)
	}
	a.updateCastFromReceiver(castReceiverUpdateRequest{ID: first.ID, Status: "paused"})
	frames = run(sync, "OnProgress", "OnPlayState")
	if nvaNumber(frames[1].params["playState"]) != 5 {
		t.Fatal(frames)
	}
	a.updateCastFromReceiver(castReceiverUpdateRequest{ID: first.ID, Status: "ended"})
	frames = run(sync, "OnProgress", "OnPlayState")
	if nvaNumber(frames[1].params["playState"]) != 6 || nvaNumber(frames[0].params["position"]) != 60 {
		t.Fatal(frames)
	}
	run(sync)                                                // EOF must only be delivered once.
	s.lastCastID, s.lastPlayState, s.lastEndedID = "", 0, "" // RESTORE must not replay old EOF.
	frames = run(sync, "OnPlayState")
	if nvaNumber(frames[0].params["playState"]) != 7 {
		t.Fatal(frames)
	}
	run(sync) // A later poll after RESTORE must not turn the old end into a new EOF.
	run(func() { play("https://example.com/two.mp4") }, "OnPlayState", "OnPlayState", "PLAY_SUCCESS")
	second := a.currentCastStatus()
	if !second.Active || second.ID == first.ID || second.URL != "https://example.com/two.mp4" {
		t.Fatal(second)
	}
	// Late reports from the first player cannot end the second video.
	a.updateCastFromReceiver(castReceiverUpdateRequest{ID: first.ID, Status: "ended"})
	if !a.currentCastStatus().Active {
		t.Fatal("stale EOF stopped next item")
	}
	run(func() { s.handleCommand("Stop", nil) })
	frames = run(sync, "OnPlayState")
	if nvaNumber(frames[0].params["playState"]) != 7 {
		t.Fatal(frames)
	}
	run(sync)
}
