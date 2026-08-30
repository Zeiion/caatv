package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"caatv/internal/control"
)

// MobileMediaState is the capability-driven system media contract used by the
// Android notification/lock-screen session and iOS Now Playing. It deliberately
// exposes only controls the selected source can execute precisely.
type MobileMediaState struct {
	Active          bool      `json:"active"`
	Kind            string    `json:"kind,omitempty"`
	TargetID        string    `json:"targetId,omitempty"`
	Title           string    `json:"title,omitempty"`
	Subtitle        string    `json:"subtitle,omitempty"`
	Status          string    `json:"status,omitempty"`
	Playing         bool      `json:"playing,omitempty"`
	PositionSeconds float64   `json:"positionSeconds,omitempty"`
	DurationSeconds float64   `json:"durationSeconds,omitempty"`
	PlaybackRate    float64   `json:"playbackRate,omitempty"`
	CanPlay         bool      `json:"canPlay,omitempty"`
	CanPause        bool      `json:"canPause,omitempty"`
	CanNext         bool      `json:"canNext,omitempty"`
	CanPrevious     bool      `json:"canPrevious,omitempty"`
	CanSeek         bool      `json:"canSeek,omitempty"`
	UpdatedAt       time.Time `json:"updatedAt,omitempty"`
}

type mobileMediaControlRequest struct {
	Action          string  `json:"action"`
	Kind            string  `json:"kind,omitempty"`
	TargetID        string  `json:"targetId,omitempty"`
	PositionSeconds float64 `json:"positionSeconds,omitempty"`
}

func (a *App) handleMobileMedia(w http.ResponseWriter, r *http.Request) {
	device, paired := a.requirePairedDevice(w, r)
	if !paired {
		return
	}

	switch r.Method {
	case http.MethodGet:
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		writeJSON(w, http.StatusOK, a.currentMobileMediaState(ctx))
	case http.MethodPost:
		if !a.assertControllable(w, device.Token) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "当前设备不能控制电脑"})
			return
		}
		var req mobileMediaControlRequest
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "系统媒体控制格式错误"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		if err := a.controlMobileMedia(ctx, req); err != nil {
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
			return
		}
		_ = a.store.TouchDevice(device.Token)
		a.logEvent("系统媒体控制：%s -> %s", device.Label, strings.ToLower(strings.TrimSpace(req.Action)))
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) currentMobileMediaState(ctx context.Context) MobileMediaState {
	if cast := a.currentCastStatus(); cast.Active {
		queue := a.currentCastQueue()
		busy := cast.Status == "error"
		if cast.Recovery != nil {
			switch cast.Recovery.State {
			case castRecoveryRefreshingSource, castRecoveryRetrying:
				busy = true
			}
		}
		playing := strings.EqualFold(cast.Status, "playing")
		canPlay := !busy && !playing && containsMobileMediaStatus(cast.Status, "paused", "loaded", "ended")
		canPause := !busy && playing
		pageHasNext := false
		if strings.EqualFold(cast.Mode, "page") {
			for _, source := range a.currentBrowserSources() {
				if sameBrowserCastURL(source.URL, cast.URL) && len(source.Episodes) > 1 {
					pageHasNext = true
					break
				}
			}
		}
		rate := cast.PlaybackRate
		if rate <= 0 {
			rate = 1
		}
		return MobileMediaState{
			Active:          true,
			Kind:            "cast",
			TargetID:        cast.ID,
			Title:           firstNonEmpty(strings.TrimSpace(cast.Title), "正在投屏"),
			Subtitle:        firstNonEmpty(strings.TrimSpace(cast.Source), mobileMediaURLLabel(cast.URL), "CAATV Cast"),
			Status:          strings.ToLower(strings.TrimSpace(cast.Status)),
			Playing:         playing,
			PositionSeconds: clampMobileMediaPosition(cast.PositionSeconds, cast.DurationSeconds),
			DurationSeconds: maxMobileMediaSeconds(cast.DurationSeconds),
			PlaybackRate:    rate,
			CanPlay:         canPlay,
			CanPause:        canPause,
			CanNext:         !busy && (len(queue.Items) > 0 || pageHasNext),
			CanPrevious:     !busy && (cast.CanPrevious || pageHasNext),
			CanSeek:         !busy && cast.DurationSeconds > 0,
			UpdatedAt:       firstNonZeroTime(cast.UpdatedAt, time.Now()),
		}
	}

	sources := a.currentBrowserSources()
	if source, ok := selectMobileBrowserSource(sources, "playing"); ok {
		return mobileMediaStateForBrowser(source)
	}
	mediaSessions, _ := a.mediaSessionsSnapshot(ctx)
	if session, ok := selectMobileMediaSession(mediaSessions, "playing"); ok {
		return mobileMediaStateForSession(session)
	}
	if source, ok := selectMobileBrowserSource(sources, ""); ok {
		return mobileMediaStateForBrowser(source)
	}
	if session, ok := selectMobileMediaSession(mediaSessions, ""); ok {
		return mobileMediaStateForSession(session)
	}
	return MobileMediaState{UpdatedAt: time.Now()}
}

func selectMobileBrowserSource(sources []BrowserSource, status string) (BrowserSource, bool) {
	for _, source := range sources {
		if source.PageID == "" || source.Player == nil || !source.Player.Present {
			continue
		}
		if status != "" && !strings.EqualFold(source.Player.Status, status) {
			continue
		}
		return source, true
	}
	return BrowserSource{}, false
}

func selectMobileMediaSession(sessions []control.MediaSessionInfo, status string) (control.MediaSessionInfo, bool) {
	for _, session := range sessions {
		if strings.TrimSpace(session.ID) == "" {
			continue
		}
		if status != "" && !strings.EqualFold(session.Status, status) {
			continue
		}
		if status == "" && !session.Active && !session.CanPlay && !session.CanPause {
			continue
		}
		return session, true
	}
	return control.MediaSessionInfo{}, false
}

func mobileMediaStateForBrowser(source BrowserSource) MobileMediaState {
	player := source.Player
	status := strings.ToLower(strings.TrimSpace(player.Status))
	playing := status == "playing"
	duration := maxMobileMediaSeconds(player.DurationSeconds)
	rate := player.PlaybackRate
	if rate <= 0 {
		rate = 1
	}
	return MobileMediaState{
		Active:          true,
		Kind:            "browser",
		TargetID:        source.PageID,
		Title:           firstNonEmpty(strings.TrimSpace(source.Title), "网页播放器"),
		Subtitle:        firstNonEmpty(mobileMediaURLLabel(source.URL), strings.TrimSpace(source.Source), "浏览器"),
		Status:          status,
		Playing:         playing,
		PositionSeconds: clampMobileMediaPosition(player.PositionSeconds, duration),
		DurationSeconds: duration,
		PlaybackRate:    rate,
		CanPlay:         !playing && containsMobileMediaStatus(status, "paused", "loaded", "ended"),
		CanPause:        playing,
		CanNext:         len(source.Episodes) > 1,
		CanPrevious:     len(source.Episodes) > 1,
		CanSeek:         duration > 0,
		UpdatedAt:       firstNonZeroTime(source.UpdatedAt, time.Now()),
	}
}

func mobileMediaStateForSession(session control.MediaSessionInfo) MobileMediaState {
	status := strings.ToLower(strings.TrimSpace(session.Status))
	playing := status == "playing"
	duration := maxMobileMediaSeconds(session.DurationSeconds)
	subtitle := strings.TrimSpace(session.Artist)
	if appID := strings.TrimSpace(session.AppID); appID != "" && !strings.EqualFold(appID, subtitle) {
		subtitle = strings.TrimSpace(strings.Join([]string{subtitle, appID}, " · "))
	}
	return MobileMediaState{
		Active:          true,
		Kind:            "media_session",
		TargetID:        strings.TrimSpace(session.ID),
		Title:           firstNonEmpty(strings.TrimSpace(session.Title), strings.TrimSpace(session.AppID), "系统媒体"),
		Subtitle:        firstNonEmpty(subtitle, "Windows 系统媒体"),
		Status:          status,
		Playing:         playing,
		PositionSeconds: clampMobileMediaPosition(session.PositionSeconds, duration),
		DurationSeconds: duration,
		PlaybackRate:    1,
		CanPlay:         session.CanPlay && !playing,
		CanPause:        session.CanPause && playing,
		CanNext:         session.CanNext,
		CanPrevious:     session.CanPrevious,
		CanSeek:         session.CanSeek && duration > 0,
		UpdatedAt:       time.Now(),
	}
}

func (a *App) controlMobileMedia(ctx context.Context, req mobileMediaControlRequest) error {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action != "play" && action != "pause" && action != "next" && action != "previous" && action != "seek" {
		return errors.New("不支持的系统媒体动作")
	}
	state := a.currentMobileMediaState(ctx)
	if !state.Active {
		return errors.New("当前没有可控制的播放内容")
	}
	if kind := strings.ToLower(strings.TrimSpace(req.Kind)); kind != "" && kind != state.Kind {
		return errors.New("当前播放来源已经变化")
	}
	if targetID := strings.TrimSpace(req.TargetID); targetID != "" && targetID != state.TargetID {
		return errors.New("当前播放内容已经变化")
	}
	switch action {
	case "play":
		if !state.CanPlay {
			return errors.New("当前内容不能播放")
		}
	case "pause":
		if !state.CanPause {
			return errors.New("当前内容不能暂停")
		}
	case "next":
		if !state.CanNext {
			return errors.New("当前内容没有下一项")
		}
	case "previous":
		if !state.CanPrevious {
			return errors.New("当前内容没有上一项")
		}
	case "seek":
		if !state.CanSeek {
			return errors.New("当前内容不能调整进度")
		}
		req.PositionSeconds = clampMobileMediaPosition(req.PositionSeconds, state.DurationSeconds)
	}

	switch state.Kind {
	case "cast":
		castAction := action
		if action == "play" {
			castAction = "resume"
		}
		if action == "next" {
			if len(a.currentCastQueue().Items) > 0 {
				castAction = "queue_next"
			} else {
				castAction = "next_episode"
			}
		}
		if action == "previous" && !a.currentCastStatus().CanPrevious {
			castAction = "prev_episode"
		}
		_, err := a.controlCast(ctx, castControlRequest{Action: castAction, Value: req.PositionSeconds})
		return err
	case "browser":
		browserAction := map[string]string{
			"play": "resume", "pause": "pause", "next": "next_episode", "previous": "prev_episode", "seek": "seek",
		}[action]
		if !a.queueBrowserSourcePageCommand(browserAction, req.PositionSeconds, state.TargetID) {
			return errors.New("浏览器助手页面已离线")
		}
		return nil
	case "media_session":
		mediaAction := action
		if action == "seek" {
			mediaAction = "set_position"
		}
		return a.performAction(ctx, actionRequest{Type: "media_session", Action: mediaAction, TargetID: state.TargetID, Value: req.PositionSeconds})
	default:
		return fmt.Errorf("不支持的系统媒体来源：%s", state.Kind)
	}
}

func containsMobileMediaStatus(value string, allowed ...string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	for _, candidate := range allowed {
		if value == candidate {
			return true
		}
	}
	return false
}

func mobileMediaURLLabel(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
}

func maxMobileMediaSeconds(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 || value > 365*24*60*60 {
		return 0
	}
	return value
}

func clampMobileMediaPosition(value, duration float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return 0
	}
	if duration > 0 && value > duration {
		return duration
	}
	return value
}

func firstNonZeroTime(values ...time.Time) time.Time {
	for _, value := range values {
		if !value.IsZero() {
			return value
		}
	}
	return time.Now()
}
