package app

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
)

func TestBrowserAudioFocusDucksRestoresAndSuppressesAfterUndo(t *testing.T) {
	executor := browserAudioFocusExecutor()
	application := newMacroTestApp(t, executor)
	source, rule := browserAudioFocusFixture()

	application.observeBrowserRuleAudioFocus(source, &rule, false)
	waitForBrowserAudioFocus(t, application, func(state MediaGroupState) bool {
		return state.AudioRestoreCount == 1 && state.AudioFocusTargetID == "Chrome"
	})
	executor.mu.Lock()
	calls := append([]string(nil), executor.calls...)
	executor.mu.Unlock()
	if !slices.Contains(calls, "media-session-volume:Spotify:set_volume:0.15") || slices.Contains(calls, "media-session-volume:Chrome:set_volume:0.15") {
		t.Fatalf("automatic audio focus calls=%v", calls)
	}
	actions := application.listAutomaticActions()
	if len(actions) != 1 || !actions[0].CanUndo || actions[0].Undone || !slices.Contains(actions[0].Effects, "压低其他应用到 15%") {
		t.Fatalf("automatic action=%+v", actions)
	}

	executor.mediaSessions[1].Volume = mediaGroupDuckedVolume
	undo := doJSONTestRequest(t, application.Routes(), http.MethodPost, "/api/playback/rules/automatic-action", "", map[string]any{"id": actions[0].ID, "action": "undo"})
	if undo.Code != http.StatusOK {
		t.Fatalf("undo automatic audio focus status=%d body=%s", undo.Code, undo.Body.String())
	}
	if state := application.mediaGroupState(); state.AudioRestoreCount != 0 || state.AudioFocusTargetID != "" {
		t.Fatalf("audio focus after undo=%+v", state)
	}
	actions = application.listAutomaticActions()
	if len(actions) != 1 || actions[0].CanUndo || !actions[0].Undone || !slices.Contains(actions[0].Effects, "已撤销并恢复其他音量") {
		t.Fatalf("automatic action after undo=%+v", actions)
	}
	executor.mu.Lock()
	callCount := len(executor.calls)
	executor.mu.Unlock()
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	time.Sleep(80 * time.Millisecond)
	executor.mu.Lock()
	defer executor.mu.Unlock()
	if len(executor.calls) != callCount {
		t.Fatalf("suppressed content reacquired audio focus: %v", executor.calls)
	}
}

func TestBrowserAudioFocusRestoresWhenPlaybackPauses(t *testing.T) {
	executor := browserAudioFocusExecutor()
	application := newMacroTestApp(t, executor)
	source, rule := browserAudioFocusFixture()
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	waitForBrowserAudioFocus(t, application, func(state MediaGroupState) bool { return state.AudioRestoreCount == 1 })
	executor.mediaSessions[1].Volume = mediaGroupDuckedVolume
	source.Player.Status = "paused"
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	waitForBrowserAudioFocus(t, application, func(state MediaGroupState) bool { return state.AudioRestoreCount == 0 })
	actions := application.listAutomaticActions()
	if len(actions) != 1 || actions[0].CanUndo || actions[0].Undone || !slices.Contains(actions[0].Effects, "播放停止后恢复其他音量") {
		t.Fatalf("automatic action after pause=%+v", actions)
	}
}

func TestBrowserAudioFocusNeverStealsManualFocus(t *testing.T) {
	executor := browserAudioFocusExecutor()
	application := newMacroTestApp(t, executor)
	source, rule := browserAudioFocusFixture()
	application.browserMu.Lock()
	application.browserSources[source.PageID] = source
	application.browserMu.Unlock()
	savedRule, err := application.store.UpsertPlaybackRule(rule)
	if err != nil {
		t.Fatalf("store playback rule: %v", err)
	}
	rule = savedRule
	if err := application.performMediaGroupAction(context.Background(), actionRequest{Action: "duck_others", TargetID: "Spotify"}); err != nil {
		t.Fatalf("manual audio focus: %v", err)
	}
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	time.Sleep(80 * time.Millisecond)
	application.browserAudioFocusMu.Lock()
	runtime := application.browserAudioFocus
	application.browserAudioFocusMu.Unlock()
	if runtime.Fingerprint != "" {
		t.Fatalf("automatic runtime stole manual focus: %+v", runtime)
	}
	executor.assertCalls(t, []string{"media-session-volume:Chrome:set_volume:0.15"})
	executor.mediaSessions[0].Volume = mediaGroupDuckedVolume
	if err := application.performMediaGroupAction(context.Background(), actionRequest{Action: "restore_ducked"}); err != nil {
		t.Fatalf("manual audio restore: %v", err)
	}
	executor.mu.Lock()
	callCount := len(executor.calls)
	executor.mu.Unlock()
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	time.Sleep(80 * time.Millisecond)
	executor.mu.Lock()
	defer executor.mu.Unlock()
	if len(executor.calls) != callCount {
		t.Fatalf("automatic focus reacquired after manual restore: %v", executor.calls)
	}
}

func TestBrowserAudioFocusYieldsToManualVolumeChange(t *testing.T) {
	executor := browserAudioFocusExecutor()
	application := newMacroTestApp(t, executor)
	source, rule := browserAudioFocusFixture()
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	waitForBrowserAudioFocus(t, application, func(state MediaGroupState) bool { return state.AudioRestoreCount == 1 })
	if err := application.performAction(context.Background(), actionRequest{Type: "media_session", Action: "set_volume", TargetID: "Spotify", Value: .45}); err != nil {
		t.Fatalf("manual volume: %v", err)
	}
	application.browserAudioFocusMu.Lock()
	runtime := application.browserAudioFocus
	application.browserAudioFocusMu.Unlock()
	if runtime.Fingerprint != "" || application.mediaGroupState().AudioRestoreCount != 0 {
		t.Fatalf("automatic focus did not yield: runtime=%+v state=%+v", runtime, application.mediaGroupState())
	}
	actions := application.listAutomaticActions()
	if len(actions) != 1 || actions[0].CanUndo || !slices.Contains(actions[0].Effects, "手动音量操作已接管") {
		t.Fatalf("manual takeover action=%+v", actions)
	}
}

func TestBrowserAudioFocusRequiresUniqueTitleMatch(t *testing.T) {
	source, _ := browserAudioFocusFixture()
	sessions := []control.MediaSessionInfo{
		{ID: "Chrome-1", AppID: "Chrome", Title: "Focus Video", Status: "playing", VolumeAvailable: true, Active: true},
		{ID: "Chrome-2", AppID: "Chrome", Title: "Focus Video", Status: "playing", VolumeAvailable: true, Active: true},
	}
	if _, err := browserAudioFocusSession(source, sessions); err == nil {
		t.Fatal("ambiguous media titles must not be guessed")
	}
	sessions[1].Active = false
	matched, err := browserAudioFocusSession(source, sessions)
	if err != nil || matched.ID != "Chrome-1" {
		t.Fatalf("unique active title match=%+v err=%v", matched, err)
	}
}

func TestBrowserAudioFocusCloseCancelsInFlightAcquisition(t *testing.T) {
	base := browserAudioFocusExecutor()
	executor := &blockingMediaSessionExecutor{
		recordingExecutor: base,
		started:           make(chan struct{}),
		release:           make(chan struct{}),
	}
	application := newMacroTestApp(t, executor)
	source, rule := browserAudioFocusFixture()
	application.observeBrowserRuleAudioFocus(source, &rule, false)
	select {
	case <-executor.started:
	case <-time.After(time.Second):
		t.Fatal("audio focus acquisition did not start")
	}
	closed := make(chan struct{})
	go func() {
		application.Close()
		close(closed)
	}()
	close(executor.release)
	select {
	case <-closed:
	case <-time.After(time.Second):
		t.Fatal("close waited on canceled audio focus acquisition")
	}
	if state := application.mediaGroupState(); state.AudioRestoreCount != 0 {
		t.Fatalf("close left ducked volumes: %+v", state)
	}
}

type blockingMediaSessionExecutor struct {
	*recordingExecutor
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func (e *blockingMediaSessionExecutor) MediaSessions(ctx context.Context) ([]control.MediaSessionInfo, error) {
	e.once.Do(func() { close(e.started) })
	select {
	case <-e.release:
		return e.recordingExecutor.MediaSessions(ctx)
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func browserAudioFocusExecutor() *recordingExecutor {
	return &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", AudioProcess: "chrome.exe", Title: "Focus Video", Status: "playing", VolumeAvailable: true, Volume: .8, Active: true},
		{ID: "Spotify", AppID: "Spotify", AudioProcess: "spotify.exe", Title: "Music", Status: "playing", VolumeAvailable: true, Volume: .7},
	}}
}

func browserAudioFocusFixture() (BrowserSource, store.PlaybackRule) {
	now := time.Now()
	return BrowserSource{
			URL:       "https://www.bilibili.com/video/BV1focus",
			PageID:    "page-focus",
			Title:     "Focus Video - Bilibili",
			Player:    &BrowserPlayerState{Present: true, Status: "playing"},
			UpdatedAt: now,
		}, store.PlaybackRule{
			Site:           "bilibili.com",
			Label:          "Bilibili",
			AutoAudioFocus: true,
			UpdatedAt:      now,
		}
}

func waitForBrowserAudioFocus(t *testing.T, application *App, matches func(MediaGroupState) bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if matches(application.mediaGroupState()) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("audio focus state did not converge: %+v", application.mediaGroupState())
}
