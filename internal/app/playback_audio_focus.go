package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"
)

const browserAudioFocusRetryDelay = 6 * time.Second

var errNoOtherMediaToDuck = errors.New("没有可压低的其他播放应用")

type browserAudioFocusRuntime struct {
	Fingerprint    string
	PageID         string
	URL            string
	Site           string
	RuleUpdatedAt  time.Time
	TargetSession  string
	ActionID       string
	Phase          string
	LastAttempt    time.Time
	CancelReason   string
	CancelSuppress bool
	CancelUndone   bool
}

func browserAudioFocusFingerprint(source BrowserSource, rule store.PlaybackRule) string {
	return playbackAutomaticActionID(source, rule)
}

func (a *App) observeBrowserRuleAudioFocus(source BrowserSource, rule *store.PlaybackRule, overridden bool) {
	pageID := sanitizeBrowserPageID(source.PageID)
	eligible := pageID != "" && source.Player != nil && source.Player.Status == "playing" && rule != nil && rule.AutoAudioFocus && !overridden
	fingerprint := ""
	if eligible {
		fingerprint = browserAudioFocusFingerprint(source, *rule)
	}

	a.browserAudioFocusMu.Lock()
	if suppressed := a.browserAudioSuppressions[pageID]; suppressed != "" && suppressed != fingerprint {
		delete(a.browserAudioSuppressions, pageID)
	}
	suppressed := fingerprint != "" && a.browserAudioSuppressions[pageID] == fingerprint
	runtime := a.browserAudioFocus
	if runtime.Fingerprint != "" {
		if runtime.PageID == pageID && (!eligible || runtime.Fingerprint != fingerprint) {
			reason := "播放停止后恢复其他音量"
			if source.URL != "" && runtime.URL != "" && !sameBrowserCastURL(source.URL, runtime.URL) {
				reason = "内容切换后恢复其他音量"
			} else if rule == nil || !rule.AutoAudioFocus || overridden {
				reason = "规则关闭后恢复其他音量"
			}
			a.browserAudioFocusMu.Unlock()
			a.requestBrowserAudioFocusRelease(runtime.Fingerprint, reason, false, false, true)
			return
		}
		if runtime.PageID == pageID && eligible && runtime.Fingerprint == fingerprint && (runtime.Phase == "waiting" || runtime.Phase == "failed") && time.Since(runtime.LastAttempt) >= browserAudioFocusRetryDelay {
			runtime.Phase = "acquiring"
			runtime.LastAttempt = time.Now()
			a.browserAudioFocus = runtime
			a.browserAudioFocusMu.Unlock()
			go a.acquireBrowserAudioFocus(source, *rule, runtime.Fingerprint)
			return
		}
		a.browserAudioFocusMu.Unlock()
		return
	}
	if !eligible || suppressed {
		a.browserAudioFocusMu.Unlock()
		return
	}
	if a.mediaGroupState().AudioRestoreCount > 0 {
		// A manual focus already owns the shared restore snapshot. Automatic
		// rules wait instead of switching that user's target.
		a.browserAudioFocusMu.Unlock()
		return
	}
	runtime = browserAudioFocusRuntime{
		Fingerprint:   fingerprint,
		PageID:        pageID,
		URL:           source.URL,
		Site:          rule.Site,
		RuleUpdatedAt: rule.UpdatedAt,
		ActionID:      playbackAutomaticActionID(source, *rule),
		Phase:         "acquiring",
		LastAttempt:   time.Now(),
	}
	a.browserAudioFocus = runtime
	a.browserAudioFocusMu.Unlock()
	go a.acquireBrowserAudioFocus(source, *rule, runtime.Fingerprint)
}

func (a *App) acquireBrowserAudioFocus(source BrowserSource, rule store.PlaybackRule, fingerprint string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	executor, ok := a.executor.(control.MediaSessionExecutor)
	if !ok {
		a.finishBrowserAudioFocusAttempt(source, rule, fingerprint, "", errors.New("系统媒体会话不可用"))
		return
	}
	sessions, err := executor.MediaSessions(ctx)
	if err != nil {
		a.finishBrowserAudioFocusAttempt(source, rule, fingerprint, "", fmt.Errorf("读取播放来源：%w", err))
		return
	}
	target, err := browserAudioFocusSession(source, sessions)
	if err != nil {
		a.finishBrowserAudioFocusAttempt(source, rule, fingerprint, "", err)
		return
	}

	a.browserAudioFocusMu.Lock()
	currentPhase := a.browserAudioFocus.Phase
	if a.browserAudioFocus.Fingerprint != fingerprint || currentPhase != "acquiring" {
		a.browserAudioFocusMu.Unlock()
		if currentPhase == "canceling" {
			a.finishBrowserAudioFocusAttempt(source, rule, fingerprint, "", errNoOtherMediaToDuck)
		}
		return
	}
	a.browserAudioFocus.TargetSession = target.ID
	a.browserAudioFocusMu.Unlock()

	err = a.performMediaGroupActionInternal(ctx, actionRequest{Type: "media_group", Action: "duck_others", TargetID: target.ID})
	a.finishBrowserAudioFocusAttempt(source, rule, fingerprint, target.ID, err)
}

func (a *App) finishBrowserAudioFocusAttempt(source BrowserSource, rule store.PlaybackRule, fingerprint, targetID string, attemptErr error) {
	group := a.mediaGroupState()
	active := targetID != "" && group.AudioRestoreCount > 0 && group.AudioFocusTargetID == targetID
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	if runtime.Fingerprint != fingerprint {
		a.browserAudioFocusMu.Unlock()
		return
	}
	canceling := runtime.Phase == "canceling"
	if active {
		runtime.Phase = "active"
		runtime.TargetSession = targetID
		a.browserAudioFocus = runtime
	} else {
		runtime.Phase = "waiting"
		if attemptErr != nil && !errors.Is(attemptErr, errNoOtherMediaToDuck) {
			runtime.Phase = "failed"
		}
		runtime.LastAttempt = time.Now()
		a.browserAudioFocus = runtime
	}
	a.browserAudioFocusMu.Unlock()

	if active {
		a.recordAutomaticWindowResult(source, rule, []string{"压低其他应用到 15%"}, attemptErr)
		a.updateAutomaticAction(runtime.ActionID, "", "", true, false)
		if canceling {
			a.requestBrowserAudioFocusRelease(fingerprint, runtime.CancelReason, runtime.CancelSuppress, runtime.CancelUndone, true)
		}
		return
	}
	if attemptErr != nil && !errors.Is(attemptErr, errNoOtherMediaToDuck) {
		a.recordAutomaticWindowResult(source, rule, nil, attemptErr)
	}
	if canceling {
		a.requestBrowserAudioFocusRelease(fingerprint, runtime.CancelReason, runtime.CancelSuppress, runtime.CancelUndone, true)
	}
}

func browserAudioFocusSession(source BrowserSource, sessions []control.MediaSessionInfo) (control.MediaSessionInfo, error) {
	sourceTitle := normalizeAudioFocusTitle(source.Title)
	if sourceTitle == "" {
		return control.MediaSessionInfo{}, errors.New("当前网页缺少可匹配的媒体标题")
	}
	bestScore := 0
	bestIndex := -1
	tied := false
	for index, session := range sessions {
		if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") || !session.VolumeAvailable || mediaSessionAudioKey(session) == "" {
			continue
		}
		title := normalizeAudioFocusTitle(session.Title)
		if title == "" {
			continue
		}
		score := 0
		switch {
		case title == sourceTitle:
			score = 100
		case min(len([]rune(title)), len([]rune(sourceTitle))) >= 6 && (strings.Contains(sourceTitle, title) || strings.Contains(title, sourceTitle)):
			score = 80
		default:
			continue
		}
		if session.Active {
			score++
		}
		if score > bestScore {
			bestScore, bestIndex, tied = score, index, false
		} else if score == bestScore {
			tied = true
		}
	}
	if bestIndex < 0 {
		return control.MediaSessionInfo{}, errors.New("找不到与当前网页标题匹配的系统媒体会话")
	}
	if tied {
		return control.MediaSessionInfo{}, errors.New("存在多个同名媒体会话，未自动调整音量")
	}
	return sessions[bestIndex], nil
}

func normalizeAudioFocusTitle(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer("—", "-", "–", "-", "_", " ", "|", " ", "·", " ").Replace(value)
	return strings.Join(strings.Fields(value), " ")
}

func (a *App) requestBrowserAudioFocusRelease(fingerprint, reason string, suppress, undone, asynchronous bool) error {
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	if runtime.Fingerprint == "" || runtime.Fingerprint != fingerprint {
		a.browserAudioFocusMu.Unlock()
		return errors.New("这次自动音量调整已经失效")
	}
	if suppress {
		a.browserAudioSuppressions[runtime.PageID] = runtime.Fingerprint
	}
	switch runtime.Phase {
	case "acquiring", "canceling":
		runtime.Phase = "canceling"
		runtime.CancelReason = reason
		runtime.CancelSuppress = runtime.CancelSuppress || suppress
		runtime.CancelUndone = runtime.CancelUndone || undone
		a.browserAudioFocus = runtime
		a.browserAudioFocusMu.Unlock()
		return nil
	case "waiting", "failed":
		a.browserAudioFocus = browserAudioFocusRuntime{}
		a.browserAudioFocusMu.Unlock()
		a.updateAutomaticAction(runtime.ActionID, reason, "", false, undone)
		return nil
	case "active":
		runtime.Phase = "releasing"
		a.browserAudioFocus = runtime
	default:
		a.browserAudioFocusMu.Unlock()
		return errors.New("自动音量调整正在更新，请稍后重试")
	}
	a.browserAudioFocusMu.Unlock()

	release := func() error { return a.finishBrowserAudioFocusRelease(runtime, reason, undone) }
	if asynchronous {
		go func() { _ = release() }()
		return nil
	}
	return release()
}

func (a *App) finishBrowserAudioFocusRelease(runtime browserAudioFocusRuntime, reason string, undone bool) error {
	group := a.mediaGroupState()
	if group.AudioRestoreCount == 0 || group.AudioFocusTargetID != runtime.TargetSession {
		a.browserAudioFocusMu.Lock()
		if a.browserAudioFocus.Fingerprint == runtime.Fingerprint {
			a.browserAudioFocus = browserAudioFocusRuntime{}
		}
		a.browserAudioFocusMu.Unlock()
		effect := reason
		if group.AudioRestoreCount > 0 && group.AudioFocusTargetID != runtime.TargetSession {
			effect = "手动音量操作已接管"
		}
		a.updateAutomaticAction(runtime.ActionID, effect, "", false, undone)
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := a.performMediaGroupActionInternal(ctx, actionRequest{Type: "media_group", Action: "restore_ducked"})
	if err != nil {
		a.browserAudioFocusMu.Lock()
		if a.browserAudioFocus.Fingerprint == runtime.Fingerprint {
			runtime.Phase = "active"
			a.browserAudioFocus = runtime
		}
		a.browserAudioFocusMu.Unlock()
		a.updateAutomaticAction(runtime.ActionID, "", err.Error(), true, false)
		return err
	}
	a.browserAudioFocusMu.Lock()
	if a.browserAudioFocus.Fingerprint == runtime.Fingerprint {
		a.browserAudioFocus = browserAudioFocusRuntime{}
	}
	a.browserAudioFocusMu.Unlock()
	a.updateAutomaticAction(runtime.ActionID, reason, "", false, undone)
	return nil
}

func (a *App) undoBrowserAutomaticAction(actionID string) error {
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	a.browserAudioFocusMu.Unlock()
	if strings.TrimSpace(actionID) == "" || runtime.ActionID != strings.TrimSpace(actionID) || runtime.Phase != "active" {
		return errors.New("这次自动音量调整已经结束，无法撤销")
	}
	return a.requestBrowserAudioFocusRelease(runtime.Fingerprint, "已撤销并恢复其他音量", true, true, false)
}

func (a *App) noteManualMediaGroupAction(action, targetID string) {
	action = strings.ToLower(strings.TrimSpace(action))
	if action != "duck_others" && action != "restore_ducked" {
		return
	}
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	if runtime.Fingerprint == "" {
		a.browserAudioFocusMu.Unlock()
		a.suppressActiveBrowserAudioFocusRules()
		return
	}
	a.browserAudioSuppressions[runtime.PageID] = runtime.Fingerprint
	a.browserAudioFocus = browserAudioFocusRuntime{}
	a.browserAudioFocusMu.Unlock()
	effect := "手动音量操作已接管"
	undone := false
	if action == "restore_ducked" {
		effect = "已手动恢复其他音量"
		undone = true
	}
	a.updateAutomaticAction(runtime.ActionID, effect, "", false, undone)
}

func (a *App) suppressActiveBrowserAudioFocusRules() {
	type suppression struct {
		pageID      string
		fingerprint string
	}
	suppressions := make([]suppression, 0)
	for _, source := range a.currentBrowserSources() {
		rule := a.playbackRuleForSource(source)
		pageID := sanitizeBrowserPageID(source.PageID)
		if pageID == "" || source.Player == nil || source.Player.Status != "playing" || rule == nil || !rule.AutoAudioFocus || a.browserPlaybackRuleOverrideActive(source) {
			continue
		}
		suppressions = append(suppressions, suppression{pageID: pageID, fingerprint: browserAudioFocusFingerprint(source, *rule)})
	}
	if len(suppressions) == 0 {
		return
	}
	a.browserAudioFocusMu.Lock()
	defer a.browserAudioFocusMu.Unlock()
	for _, item := range suppressions {
		a.browserAudioSuppressions[item.pageID] = item.fingerprint
	}
}

func (a *App) noteManualMediaSessionVolume(sessionID string) {
	sessionID = strings.TrimSpace(sessionID)
	a.mediaGroupMu.Lock()
	_, tracked := a.mediaGroupDucked[sessionID]
	a.mediaGroupMu.Unlock()
	if !tracked {
		return
	}
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	if runtime.Fingerprint == "" {
		a.browserAudioFocusMu.Unlock()
		return
	}
	a.browserAudioSuppressions[runtime.PageID] = runtime.Fingerprint
	a.browserAudioFocus = browserAudioFocusRuntime{}
	a.browserAudioFocusMu.Unlock()
	a.updateAutomaticAction(runtime.ActionID, "手动音量操作已接管", "", false, false)
}

func (a *App) startBrowserAudioFocusWatchdog() {
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-a.done:
				return
			case <-ticker.C:
				a.auditBrowserAudioFocus()
			}
		}
	}()
}

func (a *App) auditBrowserAudioFocus() {
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	a.browserAudioFocusMu.Unlock()
	if runtime.Fingerprint == "" {
		return
	}
	a.browserMu.RLock()
	source, ok := a.browserSources[runtime.PageID]
	if ok {
		source = cloneBrowserSource(source)
	}
	a.browserMu.RUnlock()
	if !ok || time.Since(source.UpdatedAt) > browserSourceControlTTL {
		_ = a.requestBrowserAudioFocusRelease(runtime.Fingerprint, "页面离线后恢复其他音量", false, false, true)
		return
	}
	rule := a.playbackRuleForSource(source)
	overridden := rule != nil && a.browserPlaybackRuleOverrideActive(source)
	a.observeBrowserRuleAudioFocus(source, rule, overridden)
}

func (a *App) restoreBrowserAudioFocusOnClose() {
	a.browserAudioFocusMu.Lock()
	runtime := a.browserAudioFocus
	a.browserAudioFocusMu.Unlock()
	if runtime.Fingerprint == "" {
		return
	}
	_ = a.requestBrowserAudioFocusRelease(runtime.Fingerprint, "服务退出前恢复其他音量", false, false, false)
	deadline := time.Now().Add(11 * time.Second)
	for time.Now().Before(deadline) {
		a.browserAudioFocusMu.Lock()
		current := a.browserAudioFocus
		a.browserAudioFocusMu.Unlock()
		if current.Fingerprint == "" {
			return
		}
		if current.Phase == "active" {
			_ = a.requestBrowserAudioFocusRelease(current.Fingerprint, "服务退出前恢复其他音量", false, false, false)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
