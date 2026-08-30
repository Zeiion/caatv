package app

import (
	"net/http"
	"testing"
	"time"

	"caatv/internal/control"
)

func TestMobileMediaEndpointRequiresPairingAndTargetsBrowserPrecisely(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	t.Cleanup(application.Close)
	handler := application.Routes()
	device, err := application.store.PairDevice("Lock screen phone")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}

	unauthorized := doJSONTestRequest(t, handler, http.MethodGet, "/api/mobile/media", "", nil)
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status=%d body=%s", unauthorized.Code, unauthorized.Body.String())
	}

	application.browserMu.Lock()
	application.browserSources["page-mobile"] = BrowserSource{
		URL:       "https://www.bilibili.com/video/BV1mobile?p=2",
		PageID:    "page-mobile",
		Title:     "Bilibili Mobile Session",
		UpdatedAt: time.Now(),
		Player: &BrowserPlayerState{
			Present: true, Status: "playing", PositionSeconds: 120, DurationSeconds: 600, PlaybackRate: 1.25,
		},
		Episodes: []BrowserEpisode{
			{URL: "https://www.bilibili.com/video/BV1mobile?p=1", Index: 1},
			{URL: "https://www.bilibili.com/video/BV1mobile?p=2", Index: 2, Current: true},
		},
	}
	application.browserMu.Unlock()

	get := doJSONTestRequest(t, handler, http.MethodGet, "/api/mobile/media", device.Token, nil)
	if get.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", get.Code, get.Body.String())
	}
	var state MobileMediaState
	decodeCastTestJSON(t, get.Body, &state)
	if !state.Active || state.Kind != "browser" || state.TargetID != "page-mobile" || !state.Playing || !state.CanPause || !state.CanSeek || !state.CanNext || !state.CanPrevious {
		t.Fatalf("unexpected browser state: %+v", state)
	}

	pause := doJSONTestRequest(t, handler, http.MethodPost, "/api/mobile/media", device.Token, map[string]any{
		"action": "pause", "kind": "browser", "targetId": "page-mobile",
	})
	if pause.Code != http.StatusOK {
		t.Fatalf("pause status=%d body=%s", pause.Code, pause.Body.String())
	}
	command := application.currentBrowserCommandSince("0")
	if command == nil || command.Action != "pause" || command.PageID != "page-mobile" {
		t.Fatalf("unexpected pause command: %+v", command)
	}

	stale := doJSONTestRequest(t, handler, http.MethodPost, "/api/mobile/media", device.Token, map[string]any{
		"action": "pause", "kind": "browser", "targetId": "another-page",
	})
	if stale.Code != http.StatusConflict {
		t.Fatalf("stale target status=%d body=%s", stale.Code, stale.Body.String())
	}
	if next := application.currentBrowserCommandSince("0"); next == nil || next.Seq != command.Seq {
		t.Fatalf("stale target changed command: before=%+v after=%+v", command, next)
	}
}

func TestMobileMediaPrefersPlayingSourceAndMapsSessionControls(t *testing.T) {
	executor := &recordingExecutor{mediaSessions: []control.MediaSessionInfo{
		{ID: "spotify", AppID: "Spotify", Title: "Paused song", Status: "paused", CanPlay: true, Active: true},
		{ID: "chrome", AppID: "Chrome", Title: "Playing video", Artist: "Creator", Status: "playing", PositionSeconds: 45, DurationSeconds: 300, CanPause: true, CanNext: true, CanPrevious: true, CanSeek: true, Active: true},
	}}
	application := newMacroTestApp(t, executor)
	t.Cleanup(application.Close)
	device, err := application.store.PairDevice("Headset buttons")
	if err != nil {
		t.Fatalf("pair: %v", err)
	}
	handler := application.Routes()

	get := doJSONTestRequest(t, handler, http.MethodGet, "/api/mobile/media", device.Token, nil)
	var state MobileMediaState
	decodeCastTestJSON(t, get.Body, &state)
	if state.Kind != "media_session" || state.TargetID != "chrome" || state.Title != "Playing video" || !state.CanSeek {
		t.Fatalf("unexpected selected session: %+v", state)
	}

	seek := doJSONTestRequest(t, handler, http.MethodPost, "/api/mobile/media", device.Token, map[string]any{
		"action": "seek", "kind": "media_session", "targetId": "chrome", "positionSeconds": 999,
	})
	if seek.Code != http.StatusOK {
		t.Fatalf("seek status=%d body=%s", seek.Code, seek.Body.String())
	}
	executor.assertCalls(t, []string{"media-session-position:chrome:300.00"})

	next := doJSONTestRequest(t, handler, http.MethodPost, "/api/mobile/media", device.Token, map[string]any{
		"action": "next", "kind": "media_session", "targetId": "chrome",
	})
	if next.Code != http.StatusOK {
		t.Fatalf("next status=%d body=%s", next.Code, next.Body.String())
	}
	executor.assertCalls(t, []string{"media-session-position:chrome:300.00", "media-session:chrome:next"})
}
