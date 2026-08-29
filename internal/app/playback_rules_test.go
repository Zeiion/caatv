package app

import (
	"context"
	"net/http"
	"testing"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
)

func TestPlaybackRuleAPIAndBrowserHelperResponse(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()

	saved := doJSONTestRequest(t, handler, http.MethodPost, "/api/playback/rules", "", map[string]any{
		"url":             "https://www.bilibili.com/video/BV1rule",
		"label":           "Bilibili",
		"playbackRate":    1.25,
		"captions":        "on",
		"targetDisplayId": "display-2",
		"autoFullscreen":  false,
	})
	if saved.Code != http.StatusOK {
		t.Fatalf("save rule status=%d body=%s", saved.Code, saved.Body.String())
	}

	report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":    "https://m.bilibili.com/video/BV1rule",
		"pageId": "page-rule",
		"title":  "Rule Video - Bilibili",
		"player": map[string]any{"present": true, "status": "paused", "playbackRate": 1.0, "captionsAvailable": true},
	})
	if report.Code != http.StatusOK {
		t.Fatalf("browser report status=%d body=%s", report.Code, report.Body.String())
	}
	var response struct {
		PlaybackRule *store.PlaybackRule `json:"playbackRule"`
	}
	decodeCastTestJSON(t, report.Body, &response)
	if response.PlaybackRule == nil || response.PlaybackRule.Site != "bilibili.com" || response.PlaybackRule.PlaybackRate != 1.25 || response.PlaybackRule.Captions != "on" {
		t.Fatalf("unexpected helper rule: %+v", response.PlaybackRule)
	}

	device, err := application.store.PairDevice("Rule Phone")
	if err != nil {
		t.Fatal(err)
	}
	bootstrap := doJSONTestRequest(t, handler, http.MethodGet, "/api/bootstrap", device.Token, nil)
	var info bootstrapResponse
	decodeCastTestJSON(t, bootstrap.Body, &info)
	if len(info.PlaybackRules) != 1 || info.PlaybackRules[0].Site != "bilibili.com" {
		t.Fatalf("playback rules missing from bootstrap: %+v", info.PlaybackRules)
	}
}

func TestPlaybackRuleAutomationMovesAndFullscreensMatchingWindow(t *testing.T) {
	window := control.ForegroundWindowInfo{Title: "Rule Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42, DisplayID: "display-1"}
	executor := &recordingExecutor{foreground: &window}
	application := newMacroTestApp(t, executor)
	application.rememberPlaybackWindow(window, inferSceneSuggestion(window))
	source := BrowserSource{URL: "https://www.bilibili.com/video/BV1rule", PageID: "page-rule", Title: "Rule Video - Bilibili", Player: &BrowserPlayerState{Present: true, Status: "playing"}, UpdatedAt: time.Now()}
	rule := store.PlaybackRule{Site: "bilibili.com", Label: "Bilibili", TargetDisplayID: "display-2", AutoFullscreen: true, UpdatedAt: time.Now()}

	if err := application.applyBrowserRuleAutomation(context.Background(), source, rule); err != nil {
		t.Fatal(err)
	}
	executor.assertCalls(t, []string{"move-window:42:display-2", "focus:42", "key:f"})
}
