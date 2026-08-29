package app

import (
	"context"
	"testing"
	"time"

	"caatv/internal/control"
)

func TestPlaybackTimerIsSharedAndCancelable(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{{
		ID: "session-bilibili", AppID: "chrome.exe", Title: "Bilibili 当前视频", Status: "playing", CanPause: true,
	}}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)

	if err := application.performAction(context.Background(), actionRequest{Type: "playback_timer", Action: "schedule", Value: 15}); err != nil {
		t.Fatalf("schedule playback timer: %v", err)
	}
	state := application.currentPlaybackTimer()
	if !state.Active || state.DurationMinutes != 15 || state.TargetType != "media_session" || state.TargetID != "session-bilibili" {
		t.Fatalf("unexpected timer state: %+v", state)
	}
	if state.RemainingSeconds < 899 || state.RemainingSeconds > 900 {
		t.Fatalf("unexpected remaining seconds: %d", state.RemainingSeconds)
	}

	if err := application.performAction(context.Background(), actionRequest{Type: "playback_timer", Action: "cancel"}); err != nil {
		t.Fatalf("cancel playback timer: %v", err)
	}
	state = application.currentPlaybackTimer()
	if state.Active || state.Status != "cancelled" {
		t.Fatalf("timer not cancelled: %+v", state)
	}
}

func TestPlaybackTimerPrefersExactBrowserHelper(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{{
		ID: "chrome-system-session", Title: "同一网页的系统媒体会话", Status: "playing", CanPause: true,
	}}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)
	now := time.Now()
	application.browserMu.Lock()
	application.browserSources["page-bilibili"] = BrowserSource{
		URL: "https://www.bilibili.com/video/BV1", PageID: "page-bilibili", Title: "浏览器助手精确页面", UpdatedAt: now,
		Player: &BrowserPlayerState{Present: true, Status: "playing"},
	}
	application.browserMu.Unlock()

	target, err := application.selectPlaybackTimerTarget(context.Background(), "", "")
	if err != nil {
		t.Fatalf("select timer target: %v", err)
	}
	if target.Type != "browser" || target.ID != "page-bilibili" {
		t.Fatalf("timer target=%+v, want exact browser helper", target)
	}
}

func TestPlaybackTimerCanBindSelectedPausedSession(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "selected", Title: "用户当前看到的播放", Status: "paused", CanPlay: true},
		{ID: "other", Title: "其他正在播放的内容", Status: "playing", CanPause: true},
	}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)

	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule", Value: 30, Text: "media_session", TargetID: "selected",
	}); err != nil {
		t.Fatalf("bind selected paused session: %v", err)
	}
	state := application.currentPlaybackTimer()
	if state.TargetID != "selected" || state.TargetTitle != "用户当前看到的播放" {
		t.Fatalf("timer ignored explicit selection: %+v", state)
	}
	if !playbackTimerMayBePlaying("paused") {
		t.Fatal("a paused cast should remain eligible for a timer before it is resumed")
	}
}

func TestPlaybackTimerDoesNotPauseReplacementSource(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{{
		ID: "original", Title: "原视频", Status: "playing", CanPause: true,
	}}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)
	target := playbackTimerTarget{Type: "media_session", ID: "original", Title: "原视频", Fingerprint: mediaSessionPlaybackFingerprint(executor.mediaSessions[0])}
	application.schedulePlaybackTimer(target, 15, time.Now())

	application.playbackTimerMu.Lock()
	application.playbackTimer.Stop()
	sequence := application.playbackTimerSeq
	application.playbackTimerMu.Unlock()
	executor.mediaSessions = []control.MediaSessionInfo{{ID: "original", Title: "新视频", Status: "playing", CanPause: true}}
	application.completePlaybackTimer(sequence, target)

	state := application.currentPlaybackTimer()
	if state.Active || state.Status != "error" || state.Error == "" {
		t.Fatalf("replacement source should leave an explained error: %+v", state)
	}
	executor.assertCalls(t, nil)
	application.playbackTimerMu.Lock()
	application.playbackTimerState.UpdatedAt = timeReference(time.Now().Add(-playbackTimerResultTTL - time.Second))
	application.playbackTimerMu.Unlock()
	if expired := application.currentPlaybackTimer(); expired.Status != "" || expired.Error != "" {
		t.Fatalf("stale timer result should expire: %+v", expired)
	}
}

func TestPlaybackTimerPausesOnlyBoundSession(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "bound", Title: "要暂停的视频", Status: "playing", CanPause: true},
		{ID: "other", Title: "其他内容", Status: "playing", CanPause: true},
	}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)
	target := playbackTimerTarget{Type: "media_session", ID: "bound", Title: "要暂停的视频", Fingerprint: mediaSessionPlaybackFingerprint(executor.mediaSessions[0])}
	application.schedulePlaybackTimer(target, 15, time.Now())

	application.playbackTimerMu.Lock()
	application.playbackTimer.Stop()
	sequence := application.playbackTimerSeq
	application.playbackTimerMu.Unlock()
	application.completePlaybackTimer(sequence, target)

	state := application.currentPlaybackTimer()
	if state.Active || state.Status != "completed" || state.Error != "" {
		t.Fatalf("timer did not complete: %+v", state)
	}
	executor.assertCalls(t, []string{"media-session:bound:pause"})
}
