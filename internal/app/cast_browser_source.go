package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxBrowserSourceCandidates = 12
	browserSourceTTL           = 30 * time.Minute
)

type BrowserSource struct {
	URL        string                  `json:"url"`
	Title      string                  `json:"title,omitempty"`
	Source     string                  `json:"source,omitempty"`
	Player     *BrowserPlayerState     `json:"player,omitempty"`
	Candidates []BrowserMediaCandidate `json:"candidates,omitempty"`
	UpdatedAt  time.Time               `json:"updatedAt"`
}

type BrowserPlayerState struct {
	Present         bool    `json:"present"`
	Status          string  `json:"status,omitempty"`
	PositionSeconds float64 `json:"positionSeconds,omitempty"`
	DurationSeconds float64 `json:"durationSeconds,omitempty"`
	Muted           bool    `json:"muted,omitempty"`
	Volume          float64 `json:"volume,omitempty"`
	PlaybackRate    float64 `json:"playbackRate,omitempty"`
	Poster          string  `json:"poster,omitempty"`
	Element         string  `json:"element,omitempty"`
}

type BrowserMediaCandidate struct {
	URL         string `json:"url"`
	Title       string `json:"title,omitempty"`
	Type        string `json:"type,omitempty"`
	ContentType string `json:"contentType,omitempty"`
	Mode        string `json:"mode,omitempty"`
}

func (a *App) handleCastBrowserSource(w http.ResponseWriter, r *http.Request) {
	writeBrowserSourceCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	switch r.Method {
	case http.MethodGet:
		if !a.allowCastRead(r) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"browserSource": a.currentBrowserSource()})
	case http.MethodPost:
		if !isLocalNetworkRequest(r) && !a.allowCastRead(r) {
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
		a.browserMu.Lock()
		a.browserSource = source
		a.browserMu.Unlock()
		// Browser helpers describe the source tab and extract candidate media.
		// They are not the dedicated page-cast window, so a same-URL report must
		// never claim, control, advance, or stop the active cast session.
		cast := a.currentCastStatus()
		a.logEvent("浏览器来源上报：%s", firstNonEmpty(source.Title, source.URL))
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "browserSource": source, "cast": cast})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeBrowserSourceCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-CAATV-Token")
	w.Header().Set("Access-Control-Max-Age", "600")
}

func (a *App) currentBrowserSource() *BrowserSource {
	a.browserMu.RLock()
	defer a.browserMu.RUnlock()
	if a.browserSource.URL == "" || time.Since(a.browserSource.UpdatedAt) > browserSourceTTL {
		return nil
	}
	source := a.browserSource
	if len(source.Candidates) > 0 {
		source.Candidates = append([]BrowserMediaCandidate(nil), source.Candidates...)
	}
	if source.Player != nil {
		player := *source.Player
		source.Player = &player
	}
	return &source
}

func sanitizeBrowserSource(input BrowserSource) (BrowserSource, error) {
	normalizedURL, parsed, err := normalizeCastURL(input.URL)
	if err != nil {
		return BrowserSource{}, errors.New("浏览器页面链接无效")
	}
	source := BrowserSource{
		URL:       normalizedURL,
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
	return source, nil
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
	poster := resolveBrowserSourceURL(base, input.Poster)
	element := strings.ToLower(trimBrowserSourceText(input.Element, 16))
	if element != "video" && element != "audio" {
		element = ""
	}
	return &BrowserPlayerState{
		Present:         true,
		Status:          status,
		PositionSeconds: position,
		DurationSeconds: duration,
		Muted:           input.Muted,
		Volume:          volume,
		PlaybackRate:    clampBrowserPlaybackRate(input.PlaybackRate),
		Poster:          poster,
		Element:         element,
	}
}

func clampBrowserPlaybackRate(value float64) float64 {
	if value < 0.25 || value > 4 {
		return 0
	}
	return value
}

func clampBrowserSourceSeconds(value float64) float64 {
	if value < 0 || value > 24*60*60 {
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

func trimBrowserSourceText(value string, limit int) string {
	value = strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
	if limit > 0 && len([]rune(value)) > limit {
		return string([]rune(value)[:limit])
	}
	return value
}
