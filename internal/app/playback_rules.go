package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
)

type playbackRuleRequest struct {
	Site            string  `json:"site"`
	URL             string  `json:"url"`
	Label           string  `json:"label"`
	PlaybackRate    float64 `json:"playbackRate"`
	Captions        string  `json:"captions"`
	TargetDisplayID string  `json:"targetDisplayId"`
	AutoFullscreen  bool    `json:"autoFullscreen"`
}

func (a *App) handlePlaybackRules(w http.ResponseWriter, r *http.Request) {
	if !a.requireConfigManager(w, r) {
		return
	}
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]any{"playbackRules": a.store.PlaybackRules()})
	case http.MethodPost:
		var req playbackRuleRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		site := firstNonEmpty(playbackSiteKey(req.URL), normalizePlaybackSite(req.Site))
		label := firstNonEmpty(strings.TrimSpace(req.Label), playbackSiteLabel(site))
		rule, err := a.store.UpsertPlaybackRule(store.PlaybackRule{
			Site:            site,
			Label:           label,
			PlaybackRate:    req.PlaybackRate,
			Captions:        req.Captions,
			TargetDisplayID: strings.TrimSpace(req.TargetDisplayID),
			AutoFullscreen:  req.AutoFullscreen,
		})
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		a.clearBrowserAutomationForSite(rule.Site)
		a.applyRuleToActiveSources(rule)
		a.logEvent("已保存 %s 播放规则", rule.Label)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "playbackRule": rule, "playbackRules": a.store.PlaybackRules()})
	case http.MethodDelete:
		site := firstNonEmpty(playbackSiteKey(r.URL.Query().Get("url")), normalizePlaybackSite(r.URL.Query().Get("site")))
		if site == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "站点不能为空"})
			return
		}
		if err := a.store.DeletePlaybackRule(site); err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		a.clearBrowserAutomationForSite(site)
		a.logEvent("已清除 %s 播放规则", playbackSiteLabel(site))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "playbackRules": a.store.PlaybackRules()})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func playbackSiteKey(rawURL string) string {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return ""
	}
	host := normalizePlaybackSite(parsed.Hostname())
	switch {
	case host == "bilibili.com" || strings.HasSuffix(host, ".bilibili.com"):
		return "bilibili.com"
	case host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtu.be":
		return "youtube.com"
	case host == "douyin.com" || strings.HasSuffix(host, ".douyin.com"):
		return "douyin.com"
	case host == "netflix.com" || strings.HasSuffix(host, ".netflix.com"):
		return "netflix.com"
	default:
		return host
	}
}

func normalizePlaybackSite(site string) string {
	return strings.TrimPrefix(strings.ToLower(strings.TrimSpace(site)), "www.")
}

func playbackSiteLabel(site string) string {
	switch normalizePlaybackSite(site) {
	case "bilibili.com":
		return "Bilibili"
	case "youtube.com":
		return "YouTube"
	case "douyin.com":
		return "抖音"
	case "netflix.com":
		return "Netflix"
	default:
		return site
	}
}

func (a *App) playbackRuleForSource(source BrowserSource) *store.PlaybackRule {
	site := playbackSiteKey(source.URL)
	if site == "" {
		return nil
	}
	rule, ok := a.store.FindPlaybackRule(site)
	if !ok {
		return nil
	}
	return &rule
}

func (a *App) applyRuleToActiveSources(rule store.PlaybackRule) {
	for _, source := range a.currentBrowserSources() {
		if playbackSiteKey(source.URL) == rule.Site {
			a.scheduleBrowserRuleAutomation(source, rule)
		}
	}
}

func (a *App) scheduleBrowserRuleAutomation(source BrowserSource, rule store.PlaybackRule) {
	if source.PageID == "" || source.Player == nil || source.Player.Status != "playing" || (rule.TargetDisplayID == "" && !rule.AutoFullscreen) {
		return
	}
	fingerprint := fmt.Sprintf("%s:%d", rule.Site, rule.UpdatedAt.UnixNano())
	a.browserAutomationMu.Lock()
	if a.browserAutomationState[source.PageID] == fingerprint {
		a.browserAutomationMu.Unlock()
		return
	}
	a.browserAutomationState[source.PageID] = fingerprint
	a.browserAutomationMu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
		defer cancel()
		if err := a.applyBrowserRuleAutomation(ctx, source, rule); err != nil {
			a.browserAutomationMu.Lock()
			if a.browserAutomationState[source.PageID] == fingerprint {
				delete(a.browserAutomationState, source.PageID)
			}
			a.browserAutomationMu.Unlock()
			return
		}
		a.logEvent("已自动应用 %s 播放规则", rule.Label)
	}()
}

func (a *App) applyBrowserRuleAutomation(ctx context.Context, source BrowserSource, rule store.PlaybackRule) error {
	window := control.ForegroundWindowInfo{}
	if current := a.currentPlaybackSnapshot(); current != nil && browserSourceMatchesWindow(source, current.Window) {
		window = current.Window
	} else {
		foreground, err := a.executor.ForegroundWindow(ctx)
		if err != nil || !browserSourceMatchesWindow(source, foreground) {
			return errors.New("播放网页当前不在可定位窗口中")
		}
		window = foreground
	}
	targeter, ok := a.executor.(control.WindowTargetExecutor)
	if !ok {
		return errors.New("当前平台不支持精确窗口自动化")
	}
	if rule.TargetDisplayID != "" {
		if err := targeter.MoveWindowToDisplay(ctx, window, rule.TargetDisplayID); err != nil {
			return err
		}
	}
	if err := targeter.FocusWindow(ctx, window); err != nil {
		return err
	}
	if rule.AutoFullscreen {
		return a.runShortcut(ctx, "video_player_fullscreen")
	}
	return nil
}

func (a *App) clearBrowserAutomationForSite(site string) {
	a.browserMu.RLock()
	pageIDs := make([]string, 0, len(a.browserSources))
	for _, source := range a.browserSources {
		if playbackSiteKey(source.URL) == site {
			pageIDs = append(pageIDs, source.PageID)
		}
	}
	a.browserMu.RUnlock()
	a.browserAutomationMu.Lock()
	for _, pageID := range pageIDs {
		delete(a.browserAutomationState, pageID)
	}
	a.browserAutomationMu.Unlock()
}
