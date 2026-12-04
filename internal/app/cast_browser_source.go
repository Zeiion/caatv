package app

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"caatv/internal/control"
)

const (
	maxBrowserSourceCandidates = 12
	maxBrowserSourceEpisodes   = 48
	maxBrowserSourceChapters   = 64
	browserSourceTTL           = 30 * time.Minute
	browserSourceControlTTL    = 20 * time.Second
	browserCommandTTL          = 2 * time.Minute
	browserCommandResultTTL    = 20 * time.Second
)

type BrowserSource struct {
	URL                    string                  `json:"url"`
	PageID                 string                  `json:"pageId,omitempty"`
	Title                  string                  `json:"title,omitempty"`
	Source                 string                  `json:"source,omitempty"`
	Player                 *BrowserPlayerState     `json:"player,omitempty"`
	Candidates             []BrowserMediaCandidate `json:"candidates,omitempty"`
	Episodes               []BrowserEpisode        `json:"episodes,omitempty"`
	Chapters               []BrowserChapter        `json:"chapters,omitempty"`
	RuleApplication        *BrowserRuleApplication `json:"ruleApplication,omitempty"`
	CommandResult          *BrowserCommandResult   `json:"commandResult,omitempty"`
	PlaybackRuleOverridden bool                    `json:"playbackRuleOverridden,omitempty"`
	UpdatedAt              time.Time               `json:"updatedAt"`
}

// BrowserCommandResult is the helper's acknowledgement that the targeted page
// received a command. Direct media changes are marked applied; keyboard-only
// compatibility paths are marked fallback so clients never imply precision.
type BrowserCommandResult struct {
	Seq             int       `json:"seq"`
	Action          string    `json:"action"`
	Status          string    `json:"status"`
	PositionSeconds float64   `json:"positionSeconds,omitempty"`
	Message         string    `json:"message,omitempty"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// BrowserRuleApplication is the browser helper's acknowledgement that it
// actually changed a page-level setting. The server validates it against the
// current rule before turning it into a user-visible AutomaticAction.
type BrowserRuleApplication struct {
	Site          string    `json:"site"`
	RuleUpdatedAt time.Time `json:"ruleUpdatedAt"`
	PlaybackRate  float64   `json:"playbackRate,omitempty"`
	Captions      string    `json:"captions,omitempty"`
}

type BrowserPlayerState struct {
	GainAvailable     bool    `json:"gainAvailable,omitempty"`
	AudioGain         float64 `json:"audioGain,omitempty"`
	Present           bool    `json:"present"`
	Status            string  `json:"status,omitempty"`
	PositionSeconds   float64 `json:"positionSeconds,omitempty"`
	DurationSeconds   float64 `json:"durationSeconds,omitempty"`
	Muted             bool    `json:"muted,omitempty"`
	Volume            float64 `json:"volume,omitempty"`
	PlaybackRate      float64 `json:"playbackRate,omitempty"`
	CaptionsAvailable bool    `json:"captionsAvailable,omitempty"`
	CaptionsEnabled   bool    `json:"captionsEnabled,omitempty"`
	QualityAvailable  bool    `json:"qualityAvailable,omitempty"`
	QualityLabel      string  `json:"qualityLabel,omitempty"`
	Poster            string  `json:"poster,omitempty"`
	Element           string  `json:"element,omitempty"`
}

type BrowserMediaCandidate struct {
	URL         string `json:"url"`
	Title       string `json:"title,omitempty"`
	Type        string `json:"type,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Mode        string `json:"mode,omitempty"`
}

// BrowserEpisode is a page-level item discovered by the helper from a real
// episode, multipart-video, or playlist control. It is intentionally separate
// from direct media candidates so clients never mistake a video segment URL for
// a user-selectable episode.
type BrowserEpisode struct {
	URL     string `json:"url"`
	Title   string `json:"title,omitempty"`
	Type    string `json:"type,omitempty"`
	Index   int    `json:"index,omitempty"`
	Current bool   `json:"current,omitempty"`
}

// BrowserChapter is a real timed cue exposed by the current media element's
// chapters TextTrack. Titles and positions are never inferred from page copy.
type BrowserChapter struct {
	Title        string  `json:"title"`
	StartSeconds float64 `json:"startSeconds"`
	EndSeconds   float64 `json:"endSeconds,omitempty"`
}

type BrowserCommand struct {
	Seq       int       `json:"seq"`
	Action    string    `json:"action"`
	Value     float64   `json:"value,omitempty"`
	CastID    string    `json:"castId,omitempty"`
	PageID    string    `json:"pageId,omitempty"`
	URL       string    `json:"url,omitempty"`
	TargetURL string    `json:"targetUrl,omitempty"`
	Label     string    `json:"label,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`
}

func (a *App) handleCastBrowserSource(w http.ResponseWriter, r *http.Request) {
	writeBrowserSourceCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if !a.validBrowserHelperToken(r) && !a.allowCastRead(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"browserSource":  a.currentBrowserSource(),
			"browserSources": a.currentBrowserSources(),
			"browserCommand": a.currentBrowserCommandSince(r.URL.Query().Get("since")),
		})
	case http.MethodPost:
		if !a.validBrowserHelperToken(r) && !isHostLocalRequest(r) && !a.allowCastRead(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
			return
		}
		var req BrowserSource
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10)).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		source, err := sanitizeBrowserSource(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		ruleApplication := source.RuleApplication
		source.RuleApplication = nil
		a.browserMu.Lock()
		source.CommandResult = a.mergeBrowserCommandResultLocked(source)
		a.browserSource = source
		if a.browserSources == nil {
			a.browserSources = map[string]BrowserSource{}
		}
		a.browserSources[browserSourceKey(source)] = source
		a.pruneBrowserSourcesLocked(time.Now())
		a.browserMu.Unlock()
		cast, notifyAVTransport := a.updateCastFromBrowserSource(source)
		a.observePlaybackTimerBrowserSource(source)
		rule := a.playbackRuleForSource(source)
		a.recordBrowserRuleApplication(source, rule, ruleApplication)
		overridden := rule != nil && a.browserPlaybackRuleOverrideActive(source)
		a.observeBrowserRuleAudioFocus(source, rule, overridden)
		effectiveRule := rule
		if overridden {
			effectiveRule = nil
		} else if rule != nil {
			a.scheduleBrowserRuleAutomation(source, *rule)
		}
		if notifyAVTransport {
			a.notifyDLNAEventSubscribers("AVTransport")
		}
		a.logEvent("浏览器来源上报：%s", firstNonEmpty(source.Title, source.URL))
		source.PlaybackRuleOverridden = overridden
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "browserSource": source, "playbackRule": effectiveRule, "playbackRuleOverridden": overridden, "cast": cast})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeBrowserSourceCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CAATV-Token, X-CAATV-Browser-Token")
	w.Header().Set("Access-Control-Max-Age", "600")
}

func (a *App) currentBrowserSource() *BrowserSource {
	a.browserMu.RLock()
	if a.browserSource.URL == "" || time.Since(a.browserSource.UpdatedAt) > browserSourceTTL {
		a.browserMu.RUnlock()
		return nil
	}
	source := cloneBrowserSource(a.browserSource)
	a.browserMu.RUnlock()
	source.PlaybackRuleOverridden = a.browserPlaybackRuleOverrideActive(source)
	return &source
}

func (a *App) currentBrowserSources() []BrowserSource {
	a.browserMu.RLock()
	now := time.Now()
	sources := make([]BrowserSource, 0, len(a.browserSources))
	for _, source := range a.browserSources {
		if source.URL == "" || now.Sub(source.UpdatedAt) > browserSourceControlTTL {
			continue
		}
		sources = append(sources, cloneBrowserSource(source))
	}
	a.browserMu.RUnlock()
	for index := range sources {
		sources[index].PlaybackRuleOverridden = a.browserPlaybackRuleOverrideActive(sources[index])
	}
	sort.Slice(sources, func(i, j int) bool { return sources[i].UpdatedAt.After(sources[j].UpdatedAt) })
	if len(sources) > maxBrowserSourceCandidates {
		sources = sources[:maxBrowserSourceCandidates]
	}
	return sources
}

func cloneBrowserSource(source BrowserSource) BrowserSource {
	if len(source.Candidates) > 0 {
		source.Candidates = append([]BrowserMediaCandidate(nil), source.Candidates...)
	}
	if len(source.Episodes) > 0 {
		source.Episodes = append([]BrowserEpisode(nil), source.Episodes...)
	}
	if len(source.Chapters) > 0 {
		source.Chapters = append([]BrowserChapter(nil), source.Chapters...)
	}
	if source.Player != nil {
		player := *source.Player
		source.Player = &player
	}
	if source.CommandResult != nil {
		result := *source.CommandResult
		source.CommandResult = &result
	}
	return source
}

func browserSourceKey(source BrowserSource) string {
	if source.PageID != "" {
		return source.PageID
	}
	return source.URL
}

func (a *App) pruneBrowserSourcesLocked(now time.Time) {
	for key, source := range a.browserSources {
		if source.URL == "" || now.Sub(source.UpdatedAt) > browserSourceTTL {
			delete(a.browserSources, key)
		}
	}
}

func (a *App) currentBrowserCommandSince(rawSince string) *BrowserCommand {
	since := 0
	if rawSince != "" {
		if parsed, err := strconv.Atoi(strings.TrimSpace(rawSince)); err == nil && parsed > 0 {
			since = parsed
		}
	}
	a.browserMu.RLock()
	defer a.browserMu.RUnlock()
	if a.browserCommand.Seq <= since || a.browserCommand.Seq == 0 || time.Since(a.browserCommand.UpdatedAt) > browserCommandTTL {
		return nil
	}
	command := a.browserCommand
	return &command
}

func (a *App) queueBrowserSourceCommand(action string, value float64, status CastStatus) bool {
	action = strings.ToLower(strings.TrimSpace(action))
	if !isBrowserSourceCommandAction(action) || !status.Active || strings.ToLower(status.Mode) != "page" {
		return false
	}
	a.browserMu.Lock()
	defer a.browserMu.Unlock()
	source, found := a.findBrowserSourceLocked(func(source BrowserSource) bool {
		return time.Since(source.UpdatedAt) <= browserSourceTTL && sameBrowserCastURL(source.URL, status.URL)
	})
	if !found {
		return false
	}
	seq := a.browserCommand.Seq + 1
	if seq <= 0 {
		seq = 1
	}
	a.browserCommand = BrowserCommand{
		Seq:       seq,
		Action:    action,
		Value:     normalizeBrowserCommandValue(action, value),
		CastID:    status.ID,
		PageID:    source.PageID,
		URL:       status.URL,
		UpdatedAt: time.Now(),
	}
	a.clearBrowserCommandResultLocked(source)
	return true
}

func (a *App) queueCurrentBrowserSourceCommand(action string, value float64, window control.ForegroundWindowInfo) (string, bool) {
	action = strings.ToLower(strings.TrimSpace(action))
	if !isBrowserSourceCommandAction(action) {
		return "", false
	}
	a.browserMu.Lock()
	defer a.browserMu.Unlock()
	source, found := a.findBrowserSourceLocked(func(source BrowserSource) bool {
		return source.Player != nil && time.Since(source.UpdatedAt) <= browserSourceControlTTL && browserSourceMatchesWindow(source, window)
	})
	if !found {
		return "", false
	}
	seq := a.browserCommand.Seq + 1
	if seq <= 0 {
		seq = 1
	}
	a.browserCommand = BrowserCommand{
		Seq:       seq,
		Action:    action,
		Value:     normalizeBrowserCommandValue(action, value),
		PageID:    source.PageID,
		URL:       source.URL,
		UpdatedAt: time.Now(),
	}
	a.clearBrowserCommandResultLocked(source)
	return source.PageID, true
}

func (a *App) queueBrowserSourcePageCommand(action string, value float64, pageID string) bool {
	action = strings.ToLower(strings.TrimSpace(action))
	pageID = sanitizeBrowserPageID(pageID)
	if !isBrowserSourceCommandAction(action) || pageID == "" {
		return false
	}
	a.browserMu.Lock()
	defer a.browserMu.Unlock()
	source, found := a.browserSources[pageID]
	if !found || source.PageID != pageID || source.Player == nil || time.Since(source.UpdatedAt) > browserSourceControlTTL {
		return false
	}
	seq := a.browserCommand.Seq + 1
	if seq <= 0 {
		seq = 1
	}
	a.browserCommand = BrowserCommand{
		Seq:       seq,
		Action:    action,
		Value:     normalizeBrowserCommandValue(action, value),
		PageID:    source.PageID,
		URL:       source.URL,
		UpdatedAt: time.Now(),
	}
	a.clearBrowserCommandResultLocked(source)
	return true
}

func (a *App) queueBrowserEpisodeSelection(pageID, rawTargetURL string) error {
	pageID = sanitizeBrowserPageID(pageID)
	if pageID == "" {
		return errors.New("浏览器选集目标无效")
	}
	a.browserMu.Lock()
	defer a.browserMu.Unlock()
	source, found := a.browserSources[pageID]
	if !found || source.PageID != pageID || source.Player == nil || time.Since(source.UpdatedAt) > browserSourceControlTTL {
		return errors.New("浏览器助手页面已离线或目标不匹配")
	}
	targetURL := resolveBrowserSourceURL(source.URL, rawTargetURL)
	var selected BrowserEpisode
	for _, episode := range source.Episodes {
		if sameBrowserCastURL(episode.URL, targetURL) {
			selected = episode
			break
		}
	}
	if selected.URL == "" {
		return errors.New("选集已变化，请刷新后重试")
	}
	if selected.Current {
		return errors.New("已经是当前选集")
	}
	seq := a.browserCommand.Seq + 1
	if seq <= 0 {
		seq = 1
	}
	a.browserCommand = BrowserCommand{
		Seq:       seq,
		Action:    "select_episode",
		PageID:    source.PageID,
		URL:       source.URL,
		TargetURL: selected.URL,
		UpdatedAt: time.Now(),
	}
	a.clearBrowserCommandResultLocked(source)
	return nil
}

func (a *App) queueBrowserChapterSelection(pageID string, requestedStart float64) error {
	pageID = sanitizeBrowserPageID(pageID)
	if pageID == "" || math.IsNaN(requestedStart) || math.IsInf(requestedStart, 0) || requestedStart < 0 {
		return errors.New("浏览器章节目标无效")
	}
	a.browserMu.Lock()
	defer a.browserMu.Unlock()
	source, found := a.browserSources[pageID]
	if !found || source.PageID != pageID || source.Player == nil || time.Since(source.UpdatedAt) > browserSourceControlTTL {
		return errors.New("浏览器助手页面已离线或目标不匹配")
	}
	var selected BrowserChapter
	for _, chapter := range source.Chapters {
		if math.Abs(chapter.StartSeconds-requestedStart) <= 0.05 {
			selected = chapter
			break
		}
	}
	if selected.Title == "" {
		return errors.New("章节已变化，请刷新后重试")
	}
	seq := a.browserCommand.Seq + 1
	if seq <= 0 {
		seq = 1
	}
	a.browserCommand = BrowserCommand{
		Seq:       seq,
		Action:    "select_chapter",
		Value:     selected.StartSeconds,
		PageID:    source.PageID,
		URL:       source.URL,
		Label:     selected.Title,
		UpdatedAt: time.Now(),
	}
	a.clearBrowserCommandResultLocked(source)
	return nil
}

func (a *App) mergeBrowserCommandResultLocked(source BrowserSource) *BrowserCommandResult {
	if result := source.CommandResult; result != nil {
		command := a.browserCommand
		pageMatches := command.PageID == "" || command.PageID == source.PageID
		urlMatches := command.URL == "" || sameBrowserCastURL(command.URL, source.URL)
		if result.Seq == command.Seq && result.Action == command.Action && pageMatches && urlMatches && time.Since(command.UpdatedAt) <= browserCommandTTL {
			accepted := *result
			accepted.UpdatedAt = time.Now()
			return &accepted
		}
	}
	existing, found := a.browserSources[browserSourceKey(source)]
	if !found && browserSourceKey(a.browserSource) == browserSourceKey(source) {
		existing = a.browserSource
		found = true
	}
	if found && existing.CommandResult != nil && time.Since(existing.CommandResult.UpdatedAt) <= browserCommandResultTTL {
		result := *existing.CommandResult
		return &result
	}
	return nil
}

func (a *App) clearBrowserCommandResultLocked(source BrowserSource) {
	key := browserSourceKey(source)
	if existing, found := a.browserSources[key]; found {
		existing.CommandResult = nil
		a.browserSources[key] = existing
	}
	if browserSourceKey(a.browserSource) == key {
		a.browserSource.CommandResult = nil
	}
}

func (a *App) findBrowserSourceLocked(matches func(BrowserSource) bool) (BrowserSource, bool) {
	var selected BrowserSource
	found := false
	for _, source := range a.browserSources {
		if !matches(source) || (found && !source.UpdatedAt.After(selected.UpdatedAt)) {
			continue
		}
		selected = source
		found = true
	}
	if !found && a.browserSource.URL != "" && matches(a.browserSource) {
		return a.browserSource, true
	}
	return selected, found
}

func browserSourceMatchesWindow(source BrowserSource, window control.ForegroundWindowInfo) bool {
	process := strings.ToLower(strings.TrimSpace(window.Process))
	if !strings.Contains(process, "chrome") && !strings.Contains(process, "edge") && !strings.Contains(process, "firefox") && !strings.Contains(process, "browser") {
		return false
	}
	sourceTitle := strings.ToLower(strings.TrimSpace(source.Title))
	windowTitle := strings.ToLower(strings.TrimSpace(window.Title))
	return sourceTitle != "" && windowTitle != "" && (strings.Contains(windowTitle, sourceTitle) || strings.Contains(sourceTitle, windowTitle))
}

func (a *App) updateCastFromBrowserSource(source BrowserSource) (CastStatus, bool) {
	if source.Player == nil {
		return a.currentCastStatus(), false
	}
	playerStatus := sanitizeCastStatus(source.Player.Status)
	if playerStatus == "" {
		return a.currentCastStatus(), false
	}

	a.castMu.Lock()
	if !a.castSession.Active || !strings.EqualFold(a.castSession.Mode, "page") || !sameBrowserCastURL(source.URL, a.castSession.URL) {
		response := a.castStatusResponseLocked()
		a.castMu.Unlock()
		return response, false
	}

	before := a.castSession
	a.castSession.Status = playerStatus
	a.castSession.PositionSeconds = clampSeconds(source.Player.PositionSeconds)
	if source.Player.DurationSeconds > 0 {
		a.castSession.DurationSeconds = clampSeconds(source.Player.DurationSeconds)
	}
	if source.Player.PlaybackRate > 0 {
		a.castSession.PlaybackRate = clampCastPlaybackRate(source.Player.PlaybackRate)
	}
	if a.castSession.DurationSeconds > 0 && a.castSession.PositionSeconds > a.castSession.DurationSeconds {
		a.castSession.PositionSeconds = a.castSession.DurationSeconds
	}
	a.castSession.UpdatedAt = time.Now()
	progressStatus := a.castSession
	progressCompleted := playerStatus == "ended"
	forceProgress := progressCompleted || playerStatus == "paused" || playerStatus == "stopped"
	var transition *castAutomaticTransition
	restartInPage := false
	holdAtEnd := playerStatus == "ended" && a.completeEndOfContentPlaybackTimer("cast", a.castSession.ID, "")
	if holdAtEnd {
		a.castSession.Active = false
		a.castSession.CommandSeq++
		a.castSession.Command = "stop"
	} else if playerStatus == "ended" {
		playbackMode := normalizeCastQueuePlaybackMode(a.castQueuePlaybackMode)
		restartInPage = playbackMode == castQueuePlaybackRepeatOne || (playbackMode == castQueuePlaybackRepeatAll && len(a.castQueue) == 0)
		if restartInPage {
			if before.Command == "restart" && before.Status == "loading" {
				a.castSession.Status = "loading"
				restartInPage = false
			} else {
				a.castSession.CommandSeq++
				a.castSession.Command = "restart"
				a.castSession.CommandValue = 0
				a.castSession.PositionSeconds = 0
				a.castSession.Status = "loading"
				a.castSession.UpdatedAt = time.Now()
			}
		} else {
			transition = a.advanceCastAtEndLocked(time.Now())
			if transition == nil {
				a.castSession.Active = false
				a.castSession.CommandSeq++
				a.castSession.Command = "stop"
			}
		}
	}
	response := a.castStatusResponseLocked()
	notify := castReceiverUpdateShouldNotifyAVTransport(before, a.castSession)
	a.castMu.Unlock()
	a.rememberCastProgress(progressStatus, progressCompleted, forceProgress)
	if restartInPage {
		a.queueBrowserSourceCommand("restart", 0, response)
		a.signalFCastState()
	} else if transition != nil {
		response = a.completeAutomaticCastTransition(*transition)
	}
	return response, notify
}

func sanitizeBrowserSource(input BrowserSource) (BrowserSource, error) {
	normalizedURL, parsed, err := normalizeCastURL(input.URL)
	if err != nil {
		return BrowserSource{}, errors.New("浏览器页面链接无效")
	}
	source := BrowserSource{
		URL:       normalizedURL,
		PageID:    sanitizeBrowserPageID(input.PageID),
		Title:     trimBrowserSourceText(input.Title, 120),
		Source:    trimBrowserSourceText(input.Source, 32),
		UpdatedAt: time.Now(),
	}
	if source.Title == "" {
		source.Title = castTitleFromURL(parsed)
	}
	if source.Source == "" {
		source.Source = "桌面浏览器"
	}
	source.Player = sanitizeBrowserPlayerState(input.Player, source.URL)
	source.RuleApplication = sanitizeBrowserRuleApplication(input.RuleApplication)
	source.CommandResult = sanitizeBrowserCommandResult(input.CommandResult)

	seen := map[string]bool{source.URL: true}
	for _, candidate := range input.Candidates {
		clean, ok := sanitizeBrowserMediaCandidate(candidate, source.URL)
		if !ok || seen[clean.URL] {
			continue
		}
		seen[clean.URL] = true
		source.Candidates = append(source.Candidates, clean)
		if len(source.Candidates) >= maxBrowserSourceCandidates {
			break
		}
	}
	currentSet := false
	seenEpisodes := make(map[string]bool, len(input.Episodes))
	for _, episode := range input.Episodes {
		clean, ok := sanitizeBrowserEpisode(episode, source.URL)
		if !ok || seenEpisodes[clean.URL] {
			continue
		}
		seenEpisodes[clean.URL] = true
		clean.Current = clean.Current && !currentSet
		currentSet = currentSet || clean.Current
		source.Episodes = append(source.Episodes, clean)
		if len(source.Episodes) >= maxBrowserSourceEpisodes {
			break
		}
	}
	seenChapters := make(map[int64]bool, len(input.Chapters))
	for _, chapter := range input.Chapters {
		clean, ok := sanitizeBrowserChapter(chapter, source.Player)
		if !ok {
			continue
		}
		key := int64(math.Round(clean.StartSeconds * 1000))
		if seenChapters[key] {
			continue
		}
		seenChapters[key] = true
		source.Chapters = append(source.Chapters, clean)
		if len(source.Chapters) >= maxBrowserSourceChapters {
			break
		}
	}
	sort.SliceStable(source.Chapters, func(i, j int) bool {
		return source.Chapters[i].StartSeconds < source.Chapters[j].StartSeconds
	})
	return source, nil
}

func sanitizeBrowserCommandResult(input *BrowserCommandResult) *BrowserCommandResult {
	if input == nil || input.Seq <= 0 {
		return nil
	}
	action := strings.ToLower(trimBrowserSourceText(input.Action, 32))
	if action != "select_chapter" && !isBrowserSourceCommandAction(action) {
		return nil
	}
	status := strings.ToLower(trimBrowserSourceText(input.Status, 16))
	switch status {
	case "applied", "fallback", "failed":
	default:
		return nil
	}
	return &BrowserCommandResult{
		Seq:             input.Seq,
		Action:          action,
		Status:          status,
		PositionSeconds: clampBrowserSourceSeconds(input.PositionSeconds),
		Message:         trimBrowserSourceText(input.Message, 120),
	}
}

func sanitizeBrowserRuleApplication(input *BrowserRuleApplication) *BrowserRuleApplication {
	if input == nil || input.RuleUpdatedAt.IsZero() {
		return nil
	}
	application := &BrowserRuleApplication{
		Site:          normalizePlaybackSite(trimBrowserSourceText(input.Site, 120)),
		RuleUpdatedAt: input.RuleUpdatedAt,
		PlaybackRate:  clampBrowserPlaybackRate(input.PlaybackRate),
		Captions:      strings.ToLower(trimBrowserSourceText(input.Captions, 8)),
	}
	if application.Captions != "on" && application.Captions != "off" {
		application.Captions = ""
	}
	if application.Site == "" || (application.PlaybackRate == 0 && application.Captions == "") {
		return nil
	}
	return application
}

func sanitizeBrowserMediaCandidate(input BrowserMediaCandidate, base string) (BrowserMediaCandidate, bool) {
	candidateURL := resolveBrowserSourceURL(base, input.URL)
	if candidateURL == "" {
		return BrowserMediaCandidate{}, false
	}
	normalizedURL, parsed, err := normalizeCastURL(candidateURL)
	if err != nil {
		return BrowserMediaCandidate{}, false
	}
	mode := strings.ToLower(trimBrowserSourceText(input.Mode, 24))
	if mode != "media" && mode != "page" {
		mode = inferCastMode(parsed)
	}
	return BrowserMediaCandidate{
		URL:         normalizedURL,
		Title:       trimBrowserSourceText(input.Title, 120),
		Type:        trimBrowserSourceText(input.Type, 24),
		ContentType: normalizeContentType(input.ContentType),
		Mode:        mode,
	}, true
}

func sanitizeBrowserEpisode(input BrowserEpisode, base string) (BrowserEpisode, bool) {
	episodeURL := resolveBrowserSourceURL(base, input.URL)
	if episodeURL == "" {
		return BrowserEpisode{}, false
	}
	normalizedURL, _, err := normalizeCastURL(episodeURL)
	if err != nil {
		return BrowserEpisode{}, false
	}
	index := input.Index
	if index < 1 || index > 10000 {
		index = 0
	}
	return BrowserEpisode{
		URL:     normalizedURL,
		Title:   trimBrowserSourceText(input.Title, 120),
		Type:    trimBrowserSourceText(input.Type, 32),
		Index:   index,
		Current: input.Current,
	}, true
}

func sanitizeBrowserChapter(input BrowserChapter, player *BrowserPlayerState) (BrowserChapter, bool) {
	start := input.StartSeconds
	if math.IsNaN(start) || math.IsInf(start, 0) || start < 0 || start > 24*60*60 {
		return BrowserChapter{}, false
	}
	title := trimBrowserSourceText(input.Title, 120)
	if title == "" || player == nil || !player.Present {
		return BrowserChapter{}, false
	}
	end := input.EndSeconds
	if math.IsNaN(end) || math.IsInf(end, 0) || end <= start || end > 24*60*60 {
		end = 0
	}
	if duration := player.DurationSeconds; duration > 0 {
		if start > duration {
			return BrowserChapter{}, false
		}
		if end > duration {
			end = duration
		}
	}
	return BrowserChapter{Title: title, StartSeconds: start, EndSeconds: end}, true
}

func sanitizeBrowserPlayerState(input *BrowserPlayerState, base string) *BrowserPlayerState {
	if input == nil || !input.Present {
		return nil
	}
	status := strings.ToLower(trimBrowserSourceText(input.Status, 24))
	switch status {
	case "playing", "paused", "ended", "loading", "seeking", "waiting":
	default:
		status = ""
	}
	position := clampBrowserSourceSeconds(input.PositionSeconds)
	duration := clampBrowserSourceSeconds(input.DurationSeconds)
	if duration > 0 && position > duration {
		position = duration
	}
	volume := input.Volume
	if volume < 0 {
		volume = 0
	}
	if volume > 1 {
		volume = 1
	}
	var gain float64
	if input.GainAvailable {
		gain = min(2, max(1, input.AudioGain))
	}
	poster := resolveBrowserSourceURL(base, input.Poster)
	element := strings.ToLower(trimBrowserSourceText(input.Element, 16))
	if element != "video" && element != "audio" {
		element = ""
	}
	return &BrowserPlayerState{
		Present:           true,
		Status:            status,
		PositionSeconds:   position,
		DurationSeconds:   duration,
		Muted:             input.Muted,
		Volume:            volume,
		GainAvailable:     input.GainAvailable,
		AudioGain:         gain,
		PlaybackRate:      clampBrowserPlaybackRate(input.PlaybackRate),
		CaptionsAvailable: input.CaptionsAvailable,
		CaptionsEnabled:   input.CaptionsAvailable && input.CaptionsEnabled,
		QualityAvailable:  input.QualityAvailable,
		QualityLabel:      trimBrowserSourceText(input.QualityLabel, 32),
		Poster:            poster,
		Element:           element,
	}
}

func sanitizeBrowserPageID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 64 {
		return ""
	}
	for _, char := range value {
		if (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z') || (char >= '0' && char <= '9') || char == '-' || char == '_' {
			continue
		}
		return ""
	}
	return value
}

func clampBrowserPlaybackRate(value float64) float64 {
	if value < 0.25 || value > 4 {
		return 0
	}
	return value
}

func clampBrowserSourceSeconds(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > 24*60*60 {
		return 0
	}
	return value
}

func resolveBrowserSourceURL(base string, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.HasPrefix(strings.ToLower(raw), "blob:") || strings.HasPrefix(strings.ToLower(raw), "data:") {
		return ""
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	if parsed.Scheme == "http" || parsed.Scheme == "https" {
		return parsed.String()
	}
	baseURL, err := url.Parse(base)
	if err != nil {
		return ""
	}
	return baseURL.ResolveReference(parsed).String()
}

func isBrowserSourceCommandAction(action string) bool {
	switch action {
	case "play_pause", "pause", "resume", "restart", "seek", "seek_back", "seek_back_30", "seek_forward", "seek_forward_30", "prev_episode", "next_episode", "select_episode", "quality_menu", "captions_toggle", "speed_down", "speed_reset", "speed_up", "fullscreen", "mute", "set_volume", "set_gain", "volume_up", "volume_down":
		return true
	default:
		return false
	}
}

func normalizeBrowserCommandValue(action string, value float64) float64 {
	switch action {
	case "seek", "select_chapter":
		return clampSeconds(value)
	case "set_gain":
		return min(2, max(1, value))
	case "set_volume":
		return clampUnit(value)
	default:
		return value
	}
}

func sameBrowserCastURL(aURL string, bURL string) bool {
	aURL = strings.TrimSpace(aURL)
	bURL = strings.TrimSpace(bURL)
	if aURL == "" || bURL == "" {
		return false
	}
	if aURL == bURL {
		return true
	}
	parsedA, errA := url.Parse(aURL)
	parsedB, errB := url.Parse(bURL)
	if errA != nil || errB != nil {
		return false
	}
	if parsedA.Scheme != parsedB.Scheme || !strings.EqualFold(parsedA.Host, parsedB.Host) || parsedA.Path != parsedB.Path || parsedA.RawQuery != parsedB.RawQuery {
		return false
	}
	return true
}

func trimBrowserSourceText(value string, limit int) string {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if limit > 0 && len([]rune(value)) > limit {
		return string([]rune(value)[:limit])
	}
	return value
}
