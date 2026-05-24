package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

type CastStatus struct {
	Active       bool      `json:"active"`
	ID           string    `json:"id,omitempty"`
	URL          string    `json:"url,omitempty"`
	Title        string    `json:"title,omitempty"`
	Source       string    `json:"source,omitempty"`
	Mode         string    `json:"mode,omitempty"`
	Status       string    `json:"status,omitempty"`
	Error        string    `json:"error,omitempty"`
	StartedAt    time.Time `json:"startedAt,omitempty"`
	UpdatedAt    time.Time `json:"updatedAt,omitempty"`
	ReceiverURL  string    `json:"receiverURL,omitempty"`
	Command      string    `json:"command,omitempty"`
	CommandValue int       `json:"commandValue,omitempty"`
	CommandSeq   int       `json:"commandSeq,omitempty"`
}

type castStartRequest struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Source string `json:"source"`
	Mode   string `json:"mode"`
}

type castControlRequest struct {
	Action string `json:"action"`
	Value  int    `json:"value,omitempty"`
}

type castActor struct {
	Label string
	Token string
	Local bool
}

func (a *App) handleCastStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.allowCastRead(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
		return
	}
	writeJSON(w, http.StatusOK, a.currentCastStatus())
}

func (a *App) handleCastStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}

	var req castStartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	status, err := a.startCast(req, actor.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}

	var req castControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	status, err := a.controlCast(ctx, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) handleCastStop(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actor, ok := a.authorizeCastWrite(w, r)
	if !ok {
		return
	}
	status := a.stopCast(actor.Label)
	if actor.Token != "" {
		_ = a.store.TouchDevice(actor.Token)
	}
	writeJSON(w, http.StatusOK, status)
}

func (a *App) authorizeCastWrite(w http.ResponseWriter, r *http.Request) (castActor, bool) {
	if isHostLocalRequest(r) {
		return castActor{Label: "桌面端", Local: true}, true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return castActor{}, false
	}
	if !a.assertControllable(w, device.Token) {
		return castActor{}, false
	}
	return castActor{Label: device.Label, Token: device.Token}, true
}

func (a *App) allowCastRead(r *http.Request) bool {
	if isLocalNetworkRequest(r) {
		return true
	}
	token := tokenFromRequest(r)
	if token == "" {
		return false
	}
	_, ok := a.store.ValidateToken(token)
	return ok
}

func (a *App) startCast(req castStartRequest, origin string) (CastStatus, error) {
	normalizedURL, parsed, err := normalizeCastURL(req.URL)
	if err != nil {
		return CastStatus{}, err
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = castTitleFromURL(parsed)
	}
	source := strings.TrimSpace(req.Source)
	if source == "" {
		source = "CAATV Cast"
	}
	mode := strings.TrimSpace(req.Mode)
	if mode == "" {
		mode = inferCastMode(parsed)
	}
	now := time.Now()

	a.castMu.Lock()
	defer a.castMu.Unlock()
	nextSeq := a.castSession.CommandSeq + 1
	a.castSession = CastStatus{
		Active:      true,
		ID:          fmt.Sprintf("%d", now.UnixNano()),
		URL:         normalizedURL,
		Title:       title,
		Source:      source,
		Mode:        mode,
		Status:      "loading",
		StartedAt:   now,
		UpdatedAt:   now,
		ReceiverURL: a.primaryURL + "/cast",
		Command:     "load",
		CommandSeq:  nextSeq,
	}
	a.logEvent("投屏开始：%s -> %s（%s）", origin, title, source)
	return a.castSession, nil
}

func (a *App) controlCast(ctx context.Context, req castControlRequest) (CastStatus, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return CastStatus{}, errors.New("投屏动作不能为空")
	}
	if action == "stop" {
		return a.stopCast("投屏控制"), nil
	}

	a.castMu.Lock()
	if !a.castSession.Active {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("当前没有投屏内容")
	}
	a.castSession.CommandSeq++
	a.castSession.Command = action
	a.castSession.CommandValue = req.Value
	a.castSession.Status = castStatusForAction(action, a.castSession.Status)
	a.castSession.UpdatedAt = time.Now()
	status := a.castSession
	a.castMu.Unlock()

	if err := a.performCastFallbackControl(ctx, action); err != nil {
		a.logEvent("投屏控制降级动作失败：%s (%v)", action, err)
	}
	a.logEvent("投屏控制：%s", action)
	return status, nil
}

func (a *App) stopCast(origin string) CastStatus {
	a.castMu.Lock()
	defer a.castMu.Unlock()
	if a.castSession.Active {
		a.logEvent("投屏停止：%s -> %s", origin, a.castSession.Title)
	}
	a.castSession.CommandSeq++
	a.castSession.Command = "stop"
	a.castSession.Active = false
	a.castSession.Status = "stopped"
	a.castSession.UpdatedAt = time.Now()
	a.castSession.ReceiverURL = a.primaryURL + "/cast"
	return a.castSession
}

func (a *App) currentCastStatus() CastStatus {
	a.castMu.RLock()
	defer a.castMu.RUnlock()
	status := a.castSession
	status.ReceiverURL = a.primaryURL + "/cast"
	return status
}

func (a *App) performCastFallbackControl(ctx context.Context, action string) error {
	switch action {
	case "play_pause", "pause", "resume":
		return a.executor.MediaCommand(ctx, "play_pause")
	case "seek_back":
		return a.runShortcut(ctx, "video_seek_back")
	case "seek_forward":
		return a.runShortcut(ctx, "video_seek_forward")
	case "volume_up":
		return a.executor.MediaCommand(ctx, "volume_up")
	case "volume_down":
		return a.executor.MediaCommand(ctx, "volume_down")
	case "mute":
		return a.executor.MediaCommand(ctx, "mute")
	case "fullscreen":
		return a.runShortcut(ctx, "browser_fullscreen")
	default:
		return nil
	}
}

func normalizeCastURL(raw string) (string, *url.URL, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", nil, errors.New("投屏链接不能为空")
	}
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return "", nil, errors.New("请输入完整的 http 或 https 链接")
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return "", nil, errors.New("当前仅支持 http / https 内容投屏")
	}
	return parsed.String(), parsed, nil
}

func castTitleFromURL(parsed *url.URL) string {
	leaf := path.Base(parsed.Path)
	if leaf != "." && leaf != "/" && leaf != "" {
		return leaf
	}
	return parsed.Host
}

func inferCastMode(parsed *url.URL) string {
	ext := strings.ToLower(path.Ext(parsed.Path))
	switch ext {
	case ".mp4", ".webm", ".ogg", ".mov", ".m4v", ".mp3", ".m4a", ".wav", ".flac":
		return "media"
	default:
		return "page"
	}
}

func castStatusForAction(action, fallback string) string {
	switch action {
	case "pause":
		return "paused"
	case "resume", "play_pause":
		return "playing"
	case "stop":
		return "stopped"
	default:
		if fallback == "" {
			return "playing"
		}
		return fallback
	}
}
