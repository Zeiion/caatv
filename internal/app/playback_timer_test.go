package app

import (
	"context"
	"net/http"
	"strings"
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
	application.schedulePlaybackTimer(target, 15, "pause", time.Now())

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
	application.schedulePlaybackTimer(target, 15, "pause", time.Now())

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

func TestPlaybackTimerStopsOnlyBoundSession(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "bound", Title: "要停止的视频", Status: "playing", CanPause: true},
		{ID: "other", Title: "其他内容", Status: "playing", CanPause: true},
	}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)

	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule", Effect: "stop", Value: 30, Text: "media_session", TargetID: "bound",
	}); err != nil {
		t.Fatalf("schedule stop timer: %v", err)
	}
	state := application.currentPlaybackTimer()
	if !state.Active || state.Effect != "stop" || state.DurationMinutes != 30 {
		t.Fatalf("unexpected stop timer state: %+v", state)
	}

	application.playbackTimerMu.Lock()
	application.playbackTimer.Stop()
	sequence := application.playbackTimerSeq
	target := application.playbackTimerTarget
	application.playbackTimerMu.Unlock()
	application.completePlaybackTimer(sequence, target)

	executor.assertCalls(t, []string{"media-session:bound:stop"})
}

func TestPlaybackTimerRejectsUnknownEffect(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{{
		ID: "bound", Title: "当前视频", Status: "playing", CanPause: true,
	}}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)

	err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule", Effect: "shutdown", Value: 15, Text: "media_session", TargetID: "bound",
	})
	if err == nil || !strings.Contains(err.Error(), "暂停或停止") {
		t.Fatalf("unknown effect error=%v", err)
	}
	if state := application.currentPlaybackTimer(); state.Active {
		t.Fatalf("invalid effect must not create a timer: %+v", state)
	}
}

func TestEndOfContentTimerRejectsSystemMediaSession(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{{
		ID: "generic-session", Title: "系统媒体", Status: "playing", CanPause: true,
	}}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)

	err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule_end", Text: "media_session", TargetID: "generic-session",
	})
	if err == nil || !strings.Contains(err.Error(), "浏览器助手") {
		t.Fatalf("system media end timer error=%v, want reliable-source guidance", err)
	}
	if state := application.currentPlaybackTimer(); state.Active {
		t.Fatalf("unsupported end timer must not be scheduled: %+v", state)
	}
}

func TestEndOfContentTimerStopsBeforeQueuedCast(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()

	start := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/episode-1.mp4", "title": "Episode 1", "mode": "media",
	})
	var current CastStatus
	decodeCastTestJSON(t, start.Body, &current)
	if start.Code != http.StatusOK || current.ID == "" {
		t.Fatalf("start status=%d body=%s", start.Code, start.Body.String())
	}
	duration := 180.0
	playing := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": current.ID, "status": "playing", "durationSeconds": duration,
	})
	if playing.Code != http.StatusOK {
		t.Fatalf("receiver update status=%d body=%s", playing.Code, playing.Body.String())
	}
	queued := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue", map[string]any{
		"url": "https://example.com/episode-2.mp4", "title": "Episode 2", "mode": "media",
	})
	if queued.Code != http.StatusOK {
		t.Fatalf("queue status=%d body=%s", queued.Code, queued.Body.String())
	}
	if mode := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/queue/playback-mode", map[string]any{"mode": "repeat_all"}); mode.Code != http.StatusOK {
		t.Fatalf("playback mode status=%d body=%s", mode.Code, mode.Body.String())
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule_end", Text: "cast", TargetID: current.ID,
	}); err != nil {
		t.Fatalf("schedule end timer: %v", err)
	}

	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": current.ID, "status": "ended", "positionSeconds": duration, "durationSeconds": duration,
	})
	var held CastStatus
	decodeCastTestJSON(t, ended.Body, &held)
	if ended.Code != http.StatusOK || held.Active || held.ID != current.ID || held.Status != "ended" {
		t.Fatalf("ended cast should stop before next item: status=%d cast=%+v", ended.Code, held)
	}
	if nvaPlaybackState(application.currentCastStatus()) != 7 {
		t.Fatal("end timer must stop NVA sender autoplay as well as the local queue")
	}
	if queue := application.currentCastQueue(); len(queue.Items) != 1 || queue.Items[0].Title != "Episode 2" {
		t.Fatalf("end timer should preserve the next item: %+v", queue)
	}
	state := application.currentPlaybackTimer()
	if state.Active || state.Mode != "end" || state.Status != "completed" || state.TargetID != current.ID {
		t.Fatalf("end timer did not complete: %+v", state)
	}
}

func TestEndOfContentTimerCompletesForExactBrowserPage(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	pageID := "page-bilibili-end"
	pageURL := "https://www.bilibili.com/video/BV1timer"

	report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": pageURL, "pageId": pageID, "title": "Bilibili Episode",
		"player": map[string]any{"present": true, "status": "playing", "positionSeconds": 12, "durationSeconds": 300},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("browser source report status=%d body=%s", report.Code, report.Body.String())
	}
	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule_end", Text: "browser", TargetID: pageID,
	}); err != nil {
		t.Fatalf("schedule browser end timer: %v", err)
	}

	ended := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": pageURL, "pageId": pageID, "title": "Bilibili Episode",
		"player": map[string]any{"present": true, "status": "ended", "positionSeconds": 300, "durationSeconds": 300},
	})
	if ended.Code != http.StatusOK {
		t.Fatalf("ended browser report status=%d body=%s", ended.Code, ended.Body.String())
	}
	state := application.currentPlaybackTimer()
	if state.Active || state.Mode != "end" || state.Status != "completed" || state.TargetID != pageID {
		t.Fatalf("browser end timer did not complete: %+v", state)
	}
}

func TestEndOfContentTimerDoesNotFollowBrowserNavigation(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	pageID := "page-navigation"
	originalURL := "https://www.bilibili.com/video/BV1original"

	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": originalURL, "pageId": pageID, "title": "Original",
		"player": map[string]any{"present": true, "status": "playing", "durationSeconds": 180},
	})
	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule_end", Text: "browser", TargetID: pageID,
	}); err != nil {
		t.Fatalf("schedule browser end timer: %v", err)
	}
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url": "https://www.bilibili.com/video/BV1replacement", "pageId": pageID, "title": "Replacement",
		"player": map[string]any{"present": true, "status": "playing", "durationSeconds": 240},
	})

	state := application.currentPlaybackTimer()
	if state.Active || state.Status != "error" || !strings.Contains(state.Error, "网页已切换内容") {
		t.Fatalf("navigation should invalidate the old end timer: %+v", state)
	}
}

func TestEndOfContentTimerDoesNotFollowReplacementCast(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()

	first := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/original.mp4", "title": "Original", "mode": "media",
	})
	var original CastStatus
	decodeCastTestJSON(t, first.Body, &original)
	doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": original.ID, "status": "playing", "durationSeconds": 120,
	})
	if err := application.performAction(context.Background(), actionRequest{
		Type: "playback_timer", Action: "schedule_end", Text: "cast", TargetID: original.ID,
	}); err != nil {
		t.Fatalf("schedule original cast end timer: %v", err)
	}

	replacement := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/start", map[string]any{
		"url": "https://example.com/replacement.mp4", "title": "Replacement", "mode": "media",
	})
	var current CastStatus
	decodeCastTestJSON(t, replacement.Body, &current)
	if replacement.Code != http.StatusOK || !current.Active || current.ID == original.ID || current.Title != "Replacement" {
		t.Fatalf("replacement cast did not start: status=%d cast=%+v", replacement.Code, current)
	}
	state := application.currentPlaybackTimer()
	if state.Active || state.Status != "error" || !strings.Contains(state.Error, "投屏已切换") {
		t.Fatalf("replacement should invalidate the old end timer: %+v", state)
	}
}
