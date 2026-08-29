package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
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
		effects, err := a.applyBrowserRuleAutomation(ctx, source, rule)
		if err != nil {
			a.browserAutomationMu.Lock()
			if a.browserAutomationState[source.PageID] == fingerprint {
				delete(a.browserAutomationState, source.PageID)
			}
			a.browserAutomationMu.Unlock()
			a.recordAutomaticWindowResult(source, rule, effects, err)
			a.logEvent("自动应用 %s 播放规则失败：%v", rule.Label, err)
			return
		}
		a.recordAutomaticWindowResult(source, rule, effects, nil)
		a.logEvent("已自动应用 %s 播放规则", rule.Label)
	}()
}

func (a *App) applyBrowserRuleAutomation(ctx context.Context, source BrowserSource, rule store.PlaybackRule) ([]string, error) {
	effects := []string{}
	if rule.TargetDisplayID == "" && !rule.AutoFullscreen {
		return effects, nil
	}
	window := control.ForegroundWindowInfo{}
	if current := a.currentPlaybackSnapshot(); current != nil && browserSourceMatchesWindow(source, current.Window) {
		window = current.Window
	} else {
		foreground, err := a.executor.ForegroundWindow(ctx)
		if err != nil || !browserSourceMatchesWindow(source, foreground) {
			return effects, errors.New("播放网页当前不在可定位窗口中")
		}
		window = foreground
	}
	targeter, ok := a.executor.(control.WindowTargetExecutor)
	if !ok {
		return effects, errors.New("当前平台不支持精确窗口自动化")
	}
	if rule.TargetDisplayID != "" {
		if err := targeter.MoveWindowToDisplay(ctx, window, rule.TargetDisplayID); err != nil {
			return effects, err
		}
		effects = append(effects, playbackDisplayEffect(rule.TargetDisplayID))
	}
	if err := targeter.FocusWindow(ctx, window); err != nil {
		return effects, err
	}
	if rule.AutoFullscreen {
		if err := a.runShortcut(ctx, "video_player_fullscreen"); err != nil {
			return effects, err
		}
		effects = append(effects, "进入播放器全屏")
	}
	return effects, nil
}

func playbackDisplayEffect(target string) string {
	normalized := strings.ToLower(strings.TrimSpace(target))
	for _, prefix := range []string{"display-", "display", "e"} {
		if !strings.HasPrefix(normalized, prefix) {
			continue
		}
		if index, err := strconv.Atoi(strings.TrimPrefix(normalized, prefix)); err == nil && index > 0 {
			return fmt.Sprintf("移到 E%d", index)
		}
	}
	return "移到指定屏幕"
}

func playbackAutomaticActionID(source BrowserSource, rule store.PlaybackRule) string {
	pageID := firstNonEmpty(strings.TrimSpace(source.PageID), "page")
	return fmt.Sprintf("%s:%s:%d", rule.Site, pageID, rule.UpdatedAt.UnixNano())
}

func (a *App) mergeAutomaticAction(source BrowserSource, rule store.PlaybackRule, effects []string, errorMessage string, replaceError bool) {
	if len(effects) == 0 && !replaceError {
		return
	}
	action := AutomaticAction{
		ID:      playbackAutomaticActionID(source, rule),
		At:      time.Now(),
		Site:    rule.Site,
		Label:   firstNonEmpty(strings.TrimSpace(rule.Label), playbackSiteLabel(rule.Site)),
		PageID:  strings.TrimSpace(source.PageID),
		Title:   trimBrowserSourceText(source.Title, 120),
		Reason:  fmt.Sprintf("根据 %s 的本站默认", firstNonEmpty(strings.TrimSpace(rule.Label), playbackSiteLabel(rule.Site))),
		Effects: []string{},
	}
	a.automaticActionMu.Lock()
	defer a.automaticActionMu.Unlock()
	for index, existing := range a.automaticActions {
		if existing.ID != action.ID {
			continue
		}
		action = existing
		action.At = time.Now()
		if action.Title == "" {
			action.Title = trimBrowserSourceText(source.Title, 120)
		}
		a.automaticActions = append(a.automaticActions[:index], a.automaticActions[index+1:]...)
		break
	}
	seen := make(map[string]bool, len(action.Effects)+len(effects))
	for _, effect := range action.Effects {
		seen[effect] = true
	}
	for _, effect := range effects {
		effect = strings.TrimSpace(effect)
		if effect == "" || seen[effect] {
			continue
		}
		seen[effect] = true
		action.Effects = append(action.Effects, effect)
	}
	if replaceError {
		action.Error = trimBrowserSourceText(errorMessage, 180)
	}
	a.automaticActions = append([]AutomaticAction{action}, a.automaticActions...)
	if len(a.automaticActions) > 12 {
		a.automaticActions = a.automaticActions[:12]
	}
}

func (a *App) recordAutomaticWindowResult(source BrowserSource, rule store.PlaybackRule, effects []string, resultErr error) {
	if len(effects) == 0 && resultErr == nil {
		return
	}
	errorMessage := ""
	if resultErr != nil {
		errorMessage = resultErr.Error()
	}
	a.mergeAutomaticAction(source, rule, effects, errorMessage, true)
}

func (a *App) recordBrowserRuleApplication(source BrowserSource, rule *store.PlaybackRule, report *BrowserRuleApplication) {
	if rule == nil || report == nil || report.Site != rule.Site || !report.RuleUpdatedAt.Equal(rule.UpdatedAt) {
		return
	}
	effects := []string{}
	if rule.PlaybackRate > 0 && mathAbs(report.PlaybackRate-rule.PlaybackRate) <= 0.01 {
		effects = append(effects, fmt.Sprintf("倍速设为 %s×", strconv.FormatFloat(rule.PlaybackRate, 'f', -1, 64)))
	}
	if (report.Captions == "on" || report.Captions == "off") && report.Captions == rule.Captions {
		if report.Captions == "on" {
			effects = append(effects, "开启字幕")
		} else {
			effects = append(effects, "关闭字幕")
		}
	}
	a.mergeAutomaticAction(source, *rule, effects, "", false)
}

func mathAbs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}

func (a *App) listAutomaticActions() []AutomaticAction {
	a.automaticActionMu.RLock()
	defer a.automaticActionMu.RUnlock()
	out := make([]AutomaticAction, len(a.automaticActions))
	for index, action := range a.automaticActions {
		out[index] = action
		out[index].Effects = append([]string(nil), action.Effects...)
	}
	return out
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
