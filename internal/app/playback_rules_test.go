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

	acknowledged := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
		"url":    "https://m.bilibili.com/video/BV1rule",
		"pageId": "page-rule",
		"title":  "Rule Video - Bilibili",
		"player": map[string]any{"present": true, "status": "paused", "playbackRate": 1.25, "captionsAvailable": true, "captionsEnabled": true},
		"ruleApplication": map[string]any{
			"site":          response.PlaybackRule.Site,
			"ruleUpdatedAt": response.PlaybackRule.UpdatedAt,
			"playbackRate":  response.PlaybackRule.PlaybackRate,
			"captions":      response.PlaybackRule.Captions,
		},
	})
	if acknowledged.Code != http.StatusOK {
		t.Fatalf("browser rule acknowledgement status=%d body=%s", acknowledged.Code, acknowledged.Body.String())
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
	if len(info.AutomaticActions) != 1 {
		t.Fatalf("automatic actions = %+v, want one", info.AutomaticActions)
	}
	action := info.AutomaticActions[0]
	if action.Site != "bilibili.com" || action.Reason != "根据 Bilibili 的本站默认" || len(action.Effects) != 2 || action.Effects[0] != "倍速设为 1.25×" || action.Effects[1] != "开启字幕" {
		t.Fatalf("unexpected automatic action: %+v", action)
	}
}

func TestPlaybackRuleAutomationMovesAndFullscreensMatchingWindow(t *testing.T) {
	window := control.ForegroundWindowInfo{Title: "Rule Video - Bilibili - Google Chrome", Process: "chrome.exe", PID: 42, DisplayID: "display-1"}
	executor := &recordingExecutor{foreground: &window}
	application := newMacroTestApp(t, executor)
	application.rememberPlaybackWindow(window, inferSceneSuggestion(window))
	source := BrowserSource{URL: "https://www.bilibili.com/video/BV1rule", PageID: "page-rule", Title: "Rule Video - Bilibili", Player: &BrowserPlayerState{Present: true, Status: "playing"}, UpdatedAt: time.Now()}
	rule := store.PlaybackRule{Site: "bilibili.com", Label: "Bilibili", TargetDisplayID: "display-2", AutoFullscreen: true, UpdatedAt: time.Now()}

	effects, err := application.applyBrowserRuleAutomation(context.Background(), source, rule)
	if err != nil {
		t.Fatal(err)
	}
	if len(effects) != 2 || effects[0] != "移到 E2" || effects[1] != "进入播放器全屏" {
		t.Fatalf("automation effects = %v", effects)
	}
	executor.assertCalls(t, []string{"move-window:42:display-2", "focus:42", "key:f"})
}

func TestAutomaticActionMergesPageAndWindowEffectsAndPreservesPartialFailure(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	now := time.Now()
	source := BrowserSource{URL: "https://www.bilibili.com/video/BV1merge", PageID: "page-merge", Title: "Merge Video"}
	rule := store.PlaybackRule{Site: "bilibili.com", Label: "Bilibili", PlaybackRate: 1.5, TargetDisplayID: "display-2", AutoFullscreen: true, UpdatedAt: now}

	application.recordAutomaticWindowResult(source, rule, nil, nil)
	if actions := application.listAutomaticActions(); len(actions) != 0 {
		t.Fatalf("empty successful automation must not create history: %+v", actions)
	}
	application.recordBrowserRuleApplication(source, &rule, &BrowserRuleApplication{Site: rule.Site, RuleUpdatedAt: now, PlaybackRate: 1.5})
	application.recordAutomaticWindowResult(source, rule, []string{"移到 E2"}, context.DeadlineExceeded)
	actions := application.listAutomaticActions()
	if len(actions) != 1 {
		t.Fatalf("actions = %+v, want one merged entry", actions)
	}
	if len(actions[0].Effects) != 2 || actions[0].Effects[0] != "倍速设为 1.5×" || actions[0].Effects[1] != "移到 E2" || actions[0].Error == "" {
		t.Fatalf("merged action = %+v", actions[0])
	}

	application.recordAutomaticWindowResult(source, rule, []string{"移到 E2", "进入播放器全屏"}, nil)
	actions = application.listAutomaticActions()
	if len(actions) != 1 || len(actions[0].Effects) != 3 || actions[0].Error != "" {
		t.Fatalf("recovered action = %+v", actions)
	}
}

func TestManualPlaybackSettingOverridesRuleForCurrentBrowserContent(t *testing.T) {
	application := newMacroTestApp(t, &recordingExecutor{})
	handler := application.Routes()
	saved := doJSONTestRequest(t, handler, http.MethodPost, "/api/playback/rules", "", map[string]any{
		"url":          "https://www.bilibili.com/video/BV1manual",
		"label":        "Bilibili",
		"playbackRate": 1.25,
		"captions":     "on",
	})
	if saved.Code != http.StatusOK {
		t.Fatalf("save rule status=%d body=%s", saved.Code, saved.Body.String())
	}

	reportSource := func(rawURL string) struct {
		BrowserSource          BrowserSource       `json:"browserSource"`
		PlaybackRule           *store.PlaybackRule `json:"playbackRule"`
		PlaybackRuleOverridden bool                `json:"playbackRuleOverridden"`
	} {
		t.Helper()
		report := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/browser-source", map[string]any{
			"url":    rawURL,
			"pageId": "page-manual",
			"title":  "Manual Video - Bilibili",
			"player": map[string]any{"present": true, "status": "playing", "playbackRate": 1.5, "captionsAvailable": true, "captionsEnabled": false},
		})
		if report.Code != http.StatusOK {
			t.Fatalf("browser report status=%d body=%s", report.Code, report.Body.String())
		}
		var response struct {
			BrowserSource          BrowserSource       `json:"browserSource"`
			PlaybackRule           *store.PlaybackRule `json:"playbackRule"`
			PlaybackRuleOverridden bool                `json:"playbackRuleOverridden"`
		}
		decodeCastTestJSON(t, report.Body, &response)
		return response
	}

	initial := reportSource("https://www.bilibili.com/video/BV1manual")
	if initial.PlaybackRule == nil || initial.PlaybackRuleOverridden || initial.BrowserSource.PlaybackRuleOverridden {
		t.Fatalf("initial rule response = %+v", initial)
	}
	if err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_speed_up", TargetID: "page-manual"}); err != nil {
		t.Fatalf("manual speed action: %v", err)
	}
	overridden := reportSource("https://www.bilibili.com/video/BV1manual")
	if overridden.PlaybackRule != nil || !overridden.PlaybackRuleOverridden || !overridden.BrowserSource.PlaybackRuleOverridden {
		t.Fatalf("manual override response = %+v", overridden)
	}
	sources := application.currentBrowserSources()
	if len(sources) != 1 || !sources[0].PlaybackRuleOverridden {
		t.Fatalf("shared browser source override = %+v", sources)
	}

	resumed := doJSONTestRequest(t, handler, http.MethodPost, "/api/playback/rules/session", "", map[string]any{
		"pageId":     "page-manual",
		"overridden": false,
	})
	if resumed.Code != http.StatusOK {
		t.Fatalf("resume rule status=%d body=%s", resumed.Code, resumed.Body.String())
	}
	afterResume := reportSource("https://www.bilibili.com/video/BV1manual")
	if afterResume.PlaybackRule == nil || afterResume.PlaybackRuleOverridden || afterResume.BrowserSource.PlaybackRuleOverridden {
		t.Fatalf("resumed rule response = %+v", afterResume)
	}

	if err := application.performAction(context.Background(), actionRequest{Type: "video", Action: "video_captions_toggle", TargetID: "page-manual"}); err != nil {
		t.Fatalf("manual captions action: %v", err)
	}
	nextContent := reportSource("https://www.bilibili.com/video/BV1next")
	if nextContent.PlaybackRule == nil || nextContent.PlaybackRuleOverridden || nextContent.BrowserSource.PlaybackRuleOverridden {
		t.Fatalf("override must not leak to next content: %+v", nextContent)
	}
}
