package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"caatv/internal/control"
)

func TestInferSceneSuggestion(t *testing.T) {
	tests := []struct {
		name    string
		window  control.ForegroundWindowInfo
		wantID  string
		wantTab string
	}{
		{
			name:    "video website in browser",
			window:  control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe"},
			wantID:  "video_web",
			wantTab: "media",
		},
		{
			name:    "generic browser",
			window:  control.ForegroundWindowInfo{Title: "Docs - Google Chrome", Process: "chrome.exe"},
			wantID:  "browser",
			wantTab: "browser",
		},
		{
			name:    "native player",
			window:  control.ForegroundWindowInfo{Title: "Movie.mkv", Process: "vlc.exe"},
			wantID:  "player",
			wantTab: "media",
		},
		{
			name:    "desktop",
			window:  control.ForegroundWindowInfo{ClassName: "Progman", Process: "explorer.exe"},
			wantID:  "desktop",
			wantTab: "keyboard",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := inferSceneSuggestion(tt.window)
			if got == nil {
				t.Fatal("expected suggestion")
			}
			if got.ID != tt.wantID || got.Tab != tt.wantTab {
				t.Fatalf("suggestion = %+v, want id=%s tab=%s", got, tt.wantID, tt.wantTab)
			}
		})
	}
}

func TestPresentDisplaySceneUsesContextualFullscreen(t *testing.T) {
	tests := []struct {
		name       string
		foreground control.ForegroundWindowInfo
		wantKey    string
	}{
		{
			name:       "bilibili uses player fullscreen",
			foreground: control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42},
			wantKey:    "key:f",
		},
		{
			name:       "generic browser uses window fullscreen",
			foreground: control.ForegroundWindowInfo{Title: "Docs - Google Chrome", Process: "chrome.exe", PID: 42},
			wantKey:    "key:f11",
		},
		{
			name:       "native player uses player fullscreen",
			foreground: control.ForegroundWindowInfo{Title: "Movie.mkv", Process: "vlc.exe", PID: 42},
			wantKey:    "key:f",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := &recordingExecutor{foreground: &tt.foreground}
			application := newMacroTestApp(t, executor)
			err := application.performAction(context.Background(), actionRequest{
				Type:     "scene",
				Action:   "present_display",
				TargetID: "display-2",
			})
			if err != nil {
				t.Fatalf("present display: %v", err)
			}
			executor.assertCalls(t, []string{"move-window:42:display-2", "focus:42", tt.wantKey})
		})
	}
}

func TestVideoActionTargetsRememberedPlaybackAfterDesktopTakesFocus(t *testing.T) {
	desktop := control.ForegroundWindowInfo{Title: "CAATV Receiver", Process: "caatv-desktop-shell.exe", PID: 7}
	executor := &recordingExecutor{foreground: &desktop}
	application := newMacroTestApp(t, executor)
	video := control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42}
	application.rememberPlaybackWindow(video, inferSceneSuggestion(video))

	err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_seek_forward"})
	if err != nil {
		t.Fatalf("video action: %v", err)
	}
	executor.assertCalls(t, []string{"focus:42", "key:right"})
}

func TestVideoPlaybackSettingsTargetFreshBrowserHelperPage(t *testing.T) {
	desktop := control.ForegroundWindowInfo{Title: "CAATV Receiver", Process: "caatv-desktop-shell.exe", PID: 7}
	executor := &recordingExecutor{foreground: &desktop}
	application := newMacroTestApp(t, executor)
	video := control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42}
	application.rememberPlaybackWindow(video, inferSceneSuggestion(video))

	report := doCastTestRequest(t, application.Routes(), http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":    "https://www.bilibili.com/video/BV1xx411c7mD",
		"pageId": "page-video-settings",
		"title":  "Some Video - Bilibili",
		"player": map[string]any{"present": true, "status": "playing", "playbackRate": 1.25, "element": "video"},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("browser source report status=%d body=%s", report.Code, report.Body.String())
	}

	err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_speed_up", TargetID: "page-video-settings"})
	if err != nil {
		t.Fatalf("video speed action: %v", err)
	}
	command := application.currentBrowserCommandSince("0")
	if command == nil || command.Action != "speed_up" || command.PageID != "page-video-settings" {
		t.Fatalf("unexpected targeted browser command: %+v", command)
	}
	executor.assertCalls(t, nil)

	err = application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_set_volume", TargetID: "page-video-settings", Value: 0.37})
	if err != nil {
		t.Fatalf("video volume action: %v", err)
	}
	command = application.currentBrowserCommandSince(strconv.Itoa(command.Seq))
	if command == nil || command.Action != "set_volume" || command.PageID != "page-video-settings" || command.Value != 0.37 {
		t.Fatalf("unexpected targeted browser volume command: %+v", command)
	}
}

func TestHostExposesRememberedCurrentPlayback(t *testing.T) {
	desktop := control.ForegroundWindowInfo{Title: "CAATV Receiver", Process: "caatv-desktop-shell.exe", PID: 7}
	executor := &recordingExecutor{foreground: &desktop}
	application := newMacroTestApp(t, executor)
	video := control.ForegroundWindowInfo{Title: "Some Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42, DisplayID: "display-1"}
	application.rememberPlaybackWindow(video, inferSceneSuggestion(video))

	rec := doJSONTestRequest(t, application.Routes(), http.MethodGet, "/api/host", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", rec.Code, rec.Body.String())
	}
	var info hostResponse
	decodeCastTestJSON(t, rec.Body, &info)
	if info.CurrentPlayback == nil || info.CurrentPlayback.Window.PID != 42 || info.CurrentPlayback.Kind != "video_web" {
		t.Fatalf("current playback not exposed: %+v", info.CurrentPlayback)
	}
}

func TestHostExposesAndControlsMediaSessions(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", Title: "Video", Artist: "Creator", Status: "playing", CanPause: true, Active: true},
		{ID: "Spotify", AppID: "Spotify", Title: "Song", Artist: "Artist", Status: "paused", CanPlay: true},
	}}
	application := newMacroTestApp(t, executor)

	rec := doJSONTestRequest(t, application.Routes(), http.MethodGet, "/api/host", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", rec.Code, rec.Body.String())
	}
	var info hostResponse
	decodeCastTestJSON(t, rec.Body, &info)
	if len(info.MediaSessions) != 2 || info.MediaSessions[0].ID != "Chrome" || !info.MediaSessions[0].Active {
		t.Fatalf("media sessions not exposed: %+v", info.MediaSessions)
	}

	err := application.performAction(context.Background(), actionRequest{Type: "media_session", TargetID: "Spotify", Action: "play_pause"})
	if err != nil {
		t.Fatalf("control media session: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Spotify:play_pause"})

	err = application.performAction(context.Background(), actionRequest{Type: "media_session", TargetID: "Spotify", Action: "set_volume", Value: 0.42})
	if err != nil {
		t.Fatalf("control media session volume: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Spotify:play_pause", "media-session-volume:Spotify:set_volume:0.42"})

	err = application.performAction(context.Background(), actionRequest{Type: "media_session", TargetID: "Chrome", Action: "set_position", Value: 125.5})
	if err != nil {
		t.Fatalf("control media session position: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Spotify:play_pause", "media-session-volume:Spotify:set_volume:0.42", "media-session-position:Chrome:125.50"})
}

func TestMediaGroupPauseResumeFocusAndManualOverride(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", Status: "playing", CanPlay: true, CanPause: true},
		{ID: "PlayBridge", AppID: "PlayBridge", Status: "playing", CanPlay: true, CanPause: true},
		{ID: "Spotify", AppID: "Spotify", Status: "paused", CanPlay: true, CanPause: true},
	}}
	application := newMacroTestApp(t, executor)

	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "pause_all"}); err != nil {
		t.Fatalf("pause all media sessions: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Chrome:pause", "media-session:PlayBridge:pause"})
	if state := application.mediaGroupSnapshot(executor.mediaSessions); state.RestoreCount != 2 {
		t.Fatalf("pause restore count = %d, want 2", state.RestoreCount)
	}

	executor.mediaSessions[0].Status = "paused"
	executor.mediaSessions[1].Status = "paused"
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "resume_paused"}); err != nil {
		t.Fatalf("resume grouped media sessions: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Chrome:pause", "media-session:PlayBridge:pause", "media-session:Chrome:play", "media-session:PlayBridge:play"})
	if state := application.mediaGroupSnapshot(executor.mediaSessions); state.RestoreCount != 0 {
		t.Fatalf("resume restore count = %d, want 0", state.RestoreCount)
	}

	executor.mediaSessions[0].Status = "playing"
	executor.mediaSessions[1].Status = "paused"
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "focus_session", TargetID: "PlayBridge"}); err != nil {
		t.Fatalf("focus media session: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Chrome:pause", "media-session:PlayBridge:pause", "media-session:Chrome:play", "media-session:PlayBridge:play", "media-session:Chrome:pause", "media-session:PlayBridge:play"})
	if state := application.mediaGroupSnapshot(executor.mediaSessions); state.RestoreCount != 1 {
		t.Fatalf("focus restore count = %d, want 1", state.RestoreCount)
	}

	if err := application.performAction(context.Background(), actionRequest{Type: "media_session", Action: "play", TargetID: "Chrome"}); err != nil {
		t.Fatalf("manual media override: %v", err)
	}
	if state := application.mediaGroupSnapshot(executor.mediaSessions); state.RestoreCount != 0 {
		t.Fatalf("manual override restore count = %d, want 0", state.RestoreCount)
	}
}

func TestMediaGroupDoesNotResumeOriginallyPausedSession(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", Status: "playing", CanPlay: true, CanPause: true},
		{ID: "PlayBridge", AppID: "PlayBridge", Status: "paused", CanPlay: true, CanPause: true},
	}}
	application := newMacroTestApp(t, executor)
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "pause_all"}); err != nil {
		t.Fatalf("pause all: %v", err)
	}
	executor.mediaSessions[0].Status = "paused"
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "resume_paused"}); err != nil {
		t.Fatalf("resume paused: %v", err)
	}
	executor.assertCalls(t, []string{"media-session:Chrome:pause", "media-session:Chrome:play"})
}

func TestMediaGroupDucksAndRestoresOtherApplications(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", AudioProcess: "chrome.exe", Status: "playing", VolumeAvailable: true, Volume: 1},
		{ID: "PlayBridge", AppID: "PlayBridge", AudioProcess: "playbridge_desktop.exe", Status: "playing", VolumeAvailable: true, Volume: .8},
		{ID: "Chrome-secondary", AppID: "Chrome", AudioProcess: "chrome.exe", Status: "playing", VolumeAvailable: true, Volume: .6},
		{ID: "Spotify", AppID: "Spotify", AudioProcess: "spotify.exe", Status: "paused", VolumeAvailable: true, Volume: .9},
	}}
	application := newMacroTestApp(t, executor)

	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "duck_others", TargetID: "Chrome"}); err != nil {
		t.Fatalf("duck other applications: %v", err)
	}
	executor.assertCalls(t, []string{"media-session-volume:PlayBridge:set_volume:0.15"})
	state := application.mediaGroupSnapshot(executor.mediaSessions)
	if state.AudioRestoreCount != 1 || state.AudioFocusTargetID != "Chrome" {
		t.Fatalf("audio focus state = %+v, want one restore for Chrome focus", state)
	}

	executor.mediaSessions[1].Volume = mediaGroupDuckedVolume
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "restore_ducked"}); err != nil {
		t.Fatalf("restore ducked applications: %v", err)
	}
	executor.assertCalls(t, []string{
		"media-session-volume:PlayBridge:set_volume:0.15",
		"media-session-volume:PlayBridge:set_volume:0.80",
	})
	state = application.mediaGroupSnapshot(executor.mediaSessions)
	if state.AudioRestoreCount != 0 || state.AudioFocusTargetID != "" {
		t.Fatalf("audio focus state after restore = %+v, want empty", state)
	}
}

func TestMediaGroupSwitchesAudioFocusAndManualVolumeWins(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", AudioProcess: "chrome.exe", Status: "playing", VolumeAvailable: true, Volume: 1},
		{ID: "PlayBridge", AppID: "PlayBridge", AudioProcess: "playbridge_desktop.exe", Status: "playing", VolumeAvailable: true, Volume: .8},
	}}
	application := newMacroTestApp(t, executor)

	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "duck_others", TargetID: "Chrome"}); err != nil {
		t.Fatalf("focus Chrome audio: %v", err)
	}
	executor.mediaSessions[1].Volume = mediaGroupDuckedVolume
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "duck_others", TargetID: "PlayBridge"}); err != nil {
		t.Fatalf("switch audio focus to PlayBridge: %v", err)
	}
	executor.assertCalls(t, []string{
		"media-session-volume:PlayBridge:set_volume:0.15",
		"media-session-volume:PlayBridge:set_volume:0.80",
		"media-session-volume:Chrome:set_volume:0.15",
	})
	state := application.mediaGroupSnapshot(executor.mediaSessions)
	if state.AudioRestoreCount != 1 || state.AudioFocusTargetID != "PlayBridge" {
		t.Fatalf("switched audio focus state = %+v", state)
	}

	if err := application.performAction(context.Background(), actionRequest{Type: "media_session", Action: "set_volume", TargetID: "Chrome", Value: .55}); err != nil {
		t.Fatalf("manual volume override: %v", err)
	}
	state = application.mediaGroupSnapshot(executor.mediaSessions)
	if state.AudioRestoreCount != 0 || state.AudioFocusTargetID != "" {
		t.Fatalf("manual volume should clear automatic restore, got %+v", state)
	}
}

func TestMediaGroupRestorePreservesExternalVolumeChange(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "Chrome", AppID: "Chrome", AudioProcess: "chrome.exe", Status: "playing", VolumeAvailable: true, Volume: 1},
		{ID: "PlayBridge", AppID: "PlayBridge", AudioProcess: "playbridge_desktop.exe", Status: "playing", VolumeAvailable: true, Volume: .8},
	}}
	application := newMacroTestApp(t, executor)
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "duck_others", TargetID: "Chrome"}); err != nil {
		t.Fatalf("duck PlayBridge: %v", err)
	}

	executor.mediaSessions[1].Volume = .45
	if err := application.performAction(context.Background(), actionRequest{Type: "media_group", Action: "restore_ducked"}); err != nil {
		t.Fatalf("clear externally overridden duck state: %v", err)
	}
	executor.assertCalls(t, []string{"media-session-volume:PlayBridge:set_volume:0.15"})
	if state := application.mediaGroupSnapshot(executor.mediaSessions); state.AudioRestoreCount != 0 {
		t.Fatalf("external volume override restore count = %d, want 0", state.AudioRestoreCount)
	}
}

func TestMediaGroupStateSurvivesTransientSessionEnumerationFailure(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	application.setMediaGroupPaused("Chrome", true)
	application.setMediaGroupDucked(control.MediaSessionInfo{ID: "PlayBridge", AppID: "PlayBridge"}, .8)
	application.setMediaGroupAudioTarget("Chrome")

	if state := application.mediaGroupState(); state.RestoreCount != 1 || state.AudioRestoreCount != 1 || state.AudioFocusTargetID != "Chrome" {
		t.Fatalf("group state after transient enumeration failure = %+v", state)
	}
	if state := application.mediaGroupSnapshot(nil); state.RestoreCount != 0 || state.AudioRestoreCount != 0 || state.AudioFocusTargetID != "" {
		t.Fatalf("authoritative empty session snapshot state = %+v, want empty", state)
	}
}

type staleMediaFetchExecutor struct {
	*recordingExecutor
	mu      sync.Mutex
	calls   int
	started chan struct{}
	release chan struct{}
}

func (e *staleMediaFetchExecutor) MediaSessions(ctx context.Context) ([]control.MediaSessionInfo, error) {
	e.mu.Lock()
	e.calls++
	call := e.calls
	e.mu.Unlock()
	if call == 1 {
		close(e.started)
		select {
		case <-e.release:
			return []control.MediaSessionInfo{{ID: "Chrome", AppID: "Chrome", Status: "playing", CanPause: true}}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return []control.MediaSessionInfo{{ID: "Chrome", AppID: "Chrome", Status: "paused", CanPlay: true}}, nil
}

func TestInvalidatedMediaFetchCannotOverwriteNewerState(t *testing.T) {
	executor := &staleMediaFetchExecutor{
		recordingExecutor: &recordingExecutor{},
		started:           make(chan struct{}),
		release:           make(chan struct{}),
	}
	application := newMacroTestApp(t, executor)
	done := make(chan struct{})
	go func() {
		_, _ = application.mediaSessionsSnapshot(context.Background())
		close(done)
	}()
	<-executor.started
	application.invalidateMediaSessions()
	close(executor.release)
	<-done

	application.mediaSessionMu.Lock()
	staleApplied := !application.mediaSessionsUpdated.IsZero()
	application.mediaSessionMu.Unlock()
	if staleApplied {
		t.Fatal("invalidated in-flight media session fetch overwrote the cache")
	}
	sessions, errText := application.mediaSessionsSnapshot(context.Background())
	if errText != "" || len(sessions) != 1 || sessions[0].Status != "paused" {
		t.Fatalf("fresh media session snapshot = %+v error=%q", sessions, errText)
	}
}

func TestPresentDisplaySceneRequiresTarget(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	err := application.performAction(context.Background(), actionRequest{Type: "scene", Action: "present_display"})
	if err == nil {
		t.Fatal("expected missing target error")
	}
}

func TestBootstrapExposesSceneSuggestionToPairedDevice(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	device, err := application.store.PairDevice("Sofa Phone")
	if err != nil {
		t.Fatalf("pair device: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("bootstrap status=%d body=%s", rec.Code, rec.Body.String())
	}
	var info bootstrapResponse
	decodeCastTestJSON(t, rec.Body, &info)
	if info.ForegroundWindow.Process != "chrome.exe" {
		t.Fatalf("foreground window not exposed: %+v", info.ForegroundWindow)
	}
	if info.SceneSuggestion == nil || info.SceneSuggestion.Tab != "browser" {
		t.Fatalf("scene suggestion not exposed: %+v", info.SceneSuggestion)
	}
}

func TestEventsEndpointReturnsRecentEvents(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	application.logEvent("OSD 测试事件")

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/events", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("events status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload struct {
		Events []Event `json:"events"`
	}
	decodeCastTestJSON(t, rec.Body, &payload)
	if len(payload.Events) == 0 || payload.Events[0].Message != "OSD 测试事件" {
		t.Fatalf("unexpected events payload: %+v", payload.Events)
	}
}

func TestLogsEndpointReturnsRecentLocalLogLines(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	logDir := filepath.Join(application.store.DataDir(), "logs")
	if err := os.MkdirAll(logDir, 0o755); err != nil {
		t.Fatalf("mkdir logs: %v", err)
	}
	logPath := filepath.Join(logDir, "caatv.log")
	content := "[caatv] first\n[caatv] second\n[caatv] third\n"
	if err := os.WriteFile(logPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write log: %v", err)
	}

	rec := doJSONTestRequest(t, handler, http.MethodGet, "/api/logs?limit=2", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("logs status=%d body=%s", rec.Code, rec.Body.String())
	}
	var payload LogSnapshot
	decodeCastTestJSON(t, rec.Body, &payload)
	if payload.Path != logPath {
		t.Fatalf("unexpected log path: %s", payload.Path)
	}
	if len(payload.Lines) != 2 || payload.Lines[0] != "[caatv] second" || payload.Lines[1] != "[caatv] third" {
		t.Fatalf("unexpected log lines: %+v", payload.Lines)
	}
}

func TestLogsEndpointRejectsNonLocalRequests(t *testing.T) {
	t.Parallel()

	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	req, err := http.NewRequest(http.MethodGet, "/api/logs", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.RemoteAddr = "203.0.113.10:12345"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("logs status=%d body=%s", rec.Code, rec.Body.String())
	}
}
