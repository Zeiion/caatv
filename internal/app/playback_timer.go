package app

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"caatv/internal/control"
)

const (
	playbackTimerMinMinutes = 1
	playbackTimerMaxMinutes = 360
	playbackTimerResultTTL  = 10 * time.Minute
)

// PlaybackTimerInfo is host-owned state shared by every controller. The timer
// is deliberately bound to one source so a later cast, browser tab, or media
// session is never paused by an old controller's request.
type PlaybackTimerInfo struct {
	Active           bool       `json:"active"`
	Status           string     `json:"status,omitempty"`
	DurationMinutes  int        `json:"durationMinutes,omitempty"`
	RemainingSeconds int        `json:"remainingSeconds,omitempty"`
	TargetType       string     `json:"targetType,omitempty"`
	TargetID         string     `json:"targetId,omitempty"`
	TargetTitle      string     `json:"targetTitle,omitempty"`
	StartedAt        *time.Time `json:"startedAt,omitempty"`
	EndsAt           *time.Time `json:"endsAt,omitempty"`
	UpdatedAt        *time.Time `json:"updatedAt,omitempty"`
	Error            string     `json:"error,omitempty"`
}

type playbackTimerTarget struct {
	Type        string
	ID          string
	Title       string
	Fingerprint string
}

func (a *App) performPlaybackTimerAction(ctx context.Context, req actionRequest) error {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	switch action {
	case "schedule":
		minutes := int(math.Round(req.Value))
		if minutes < playbackTimerMinMinutes || minutes > playbackTimerMaxMinutes {
			return fmt.Errorf("播放定时需为 %d 到 %d 分钟", playbackTimerMinMinutes, playbackTimerMaxMinutes)
		}
		target, err := a.selectPlaybackTimerTarget(ctx, req.Text, req.TargetID)
		if err != nil {
			return err
		}
		a.schedulePlaybackTimer(target, minutes, time.Now())
		a.logEvent("播放定时已设置：%d 分钟后暂停 %s", minutes, target.Title)
		return nil
	case "cancel":
		if !a.cancelPlaybackTimer("cancelled") {
			return errors.New("当前没有播放定时")
		}
		a.logEvent("播放定时已取消")
		return nil
	default:
		return errors.New("不支持的播放定时动作")
	}
}

func (a *App) selectPlaybackTimerTarget(ctx context.Context, requestedType, requestedID string) (playbackTimerTarget, error) {
	requestedType = strings.ToLower(strings.TrimSpace(requestedType))
	requestedID = strings.TrimSpace(requestedID)
	if requestedType != "" || requestedID != "" {
		if requestedType == "" || requestedID == "" {
			return playbackTimerTarget{}, errors.New("播放定时目标不完整")
		}
		return a.requestedPlaybackTimerTarget(ctx, requestedType, requestedID)
	}

	cast := a.currentCastStatus()
	if cast.Active && playbackTimerMayBePlaying(cast.Status) {
		return playbackTimerTarget{Type: "cast", ID: cast.ID, Title: firstNonEmpty(cast.Title, "当前投屏")}, nil
	}

	browserSources := a.currentBrowserSources()
	for _, source := range browserSources {
		if source.PageID == "" || source.Player == nil || !strings.EqualFold(strings.TrimSpace(source.Player.Status), "playing") {
			continue
		}
		return playbackTimerTarget{Type: "browser", ID: source.PageID, Title: firstNonEmpty(source.Title, "网页播放器"), Fingerprint: source.URL}, nil
	}
	for _, source := range browserSources {
		if source.PageID != "" && source.Player != nil && source.Player.Present {
			return playbackTimerTarget{Type: "browser", ID: source.PageID, Title: firstNonEmpty(source.Title, "网页播放器"), Fingerprint: source.URL}, nil
		}
	}

	executor, ok := a.executor.(control.MediaSessionExecutor)
	if ok {
		sessions, err := executor.MediaSessions(ctx)
		if err != nil {
			return playbackTimerTarget{}, fmt.Errorf("读取当前播放：%w", err)
		}
		for _, session := range sessions {
			if session.ID == "" || !session.CanPause || !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				continue
			}
			fingerprint := mediaSessionPlaybackFingerprint(session)
			if fingerprint == "" {
				continue
			}
			return playbackTimerTarget{Type: "media_session", ID: session.ID, Title: firstNonEmpty(session.Title, session.Artist, mediaGroupSessionLabel(session)), Fingerprint: fingerprint}, nil
		}
		for _, session := range sessions {
			if session.ID == "" || (!session.CanPause && !session.CanPlay) || (!session.Active && !strings.EqualFold(strings.TrimSpace(session.Status), "paused")) {
				continue
			}
			fingerprint := mediaSessionPlaybackFingerprint(session)
			if fingerprint == "" {
				continue
			}
			return playbackTimerTarget{Type: "media_session", ID: session.ID, Title: firstNonEmpty(session.Title, session.Artist, mediaGroupSessionLabel(session)), Fingerprint: fingerprint}, nil
		}
	}
	return playbackTimerTarget{}, errors.New("当前没有可定时暂停的播放；网页视频请先连接浏览器助手")
}

func (a *App) requestedPlaybackTimerTarget(ctx context.Context, requestedType, requestedID string) (playbackTimerTarget, error) {
	switch requestedType {
	case "cast":
		cast := a.currentCastStatus()
		if !cast.Active || cast.ID != requestedID || !playbackTimerMayBePlaying(cast.Status) {
			return playbackTimerTarget{}, errors.New("所选投屏已经结束")
		}
		return playbackTimerTarget{Type: "cast", ID: cast.ID, Title: firstNonEmpty(cast.Title, "当前投屏")}, nil
	case "browser":
		for _, source := range a.currentBrowserSources() {
			if source.PageID == requestedID && source.Player != nil && source.Player.Present {
				return playbackTimerTarget{Type: "browser", ID: source.PageID, Title: firstNonEmpty(source.Title, "网页播放器"), Fingerprint: source.URL}, nil
			}
		}
		return playbackTimerTarget{}, errors.New("所选网页播放器已经离线")
	case "media_session":
		executor, ok := a.executor.(control.MediaSessionExecutor)
		if !ok {
			return playbackTimerTarget{}, errors.New("系统媒体会话不可用")
		}
		sessions, err := executor.MediaSessions(ctx)
		if err != nil {
			return playbackTimerTarget{}, fmt.Errorf("读取当前播放：%w", err)
		}
		for _, session := range sessions {
			if session.ID == requestedID && (session.CanPause || session.CanPlay) {
				fingerprint := mediaSessionPlaybackFingerprint(session)
				if fingerprint == "" {
					return playbackTimerTarget{}, errors.New("所选播放缺少内容信息，无法安全绑定定时")
				}
				return playbackTimerTarget{Type: "media_session", ID: session.ID, Title: firstNonEmpty(session.Title, session.Artist, mediaGroupSessionLabel(session)), Fingerprint: fingerprint}, nil
			}
		}
		return playbackTimerTarget{}, errors.New("所选播放来源已经结束")
	default:
		return playbackTimerTarget{}, errors.New("播放定时目标类型无效")
	}
}

func playbackTimerMayBePlaying(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "stopped", "ended", "error", "idle":
		return false
	default:
		return true
	}
}

func (a *App) schedulePlaybackTimer(target playbackTimerTarget, minutes int, now time.Time) {
	duration := time.Duration(minutes) * time.Minute
	endsAt := now.Add(duration)
	a.playbackTimerMu.Lock()
	if a.playbackTimer != nil {
		a.playbackTimer.Stop()
	}
	a.playbackTimerSeq++
	sequence := a.playbackTimerSeq
	a.playbackTimerState = PlaybackTimerInfo{
		Active:           true,
		Status:           "scheduled",
		DurationMinutes:  minutes,
		RemainingSeconds: int(math.Ceil(duration.Seconds())),
		TargetType:       target.Type,
		TargetID:         target.ID,
		TargetTitle:      target.Title,
		StartedAt:        timeReference(now),
		EndsAt:           timeReference(endsAt),
		UpdatedAt:        timeReference(now),
	}
	a.playbackTimer = time.AfterFunc(duration, func() {
		a.completePlaybackTimer(sequence, target)
	})
	a.playbackTimerMu.Unlock()
}

func (a *App) completePlaybackTimer(sequence uint64, target playbackTimerTarget) {
	a.playbackTimerMu.Lock()
	if sequence != a.playbackTimerSeq || !a.playbackTimerState.Active {
		a.playbackTimerMu.Unlock()
		return
	}
	a.playbackTimerState.Status = "firing"
	a.playbackTimerState.RemainingSeconds = 0
	a.playbackTimerState.UpdatedAt = timeReference(time.Now())
	a.playbackTimerMu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	err := a.pausePlaybackTimerTarget(ctx, target)
	cancel()

	now := time.Now()
	a.playbackTimerMu.Lock()
	if sequence != a.playbackTimerSeq {
		a.playbackTimerMu.Unlock()
		return
	}
	a.playbackTimer = nil
	a.playbackTimerState.Active = false
	a.playbackTimerState.UpdatedAt = timeReference(now)
	if err != nil {
		a.playbackTimerState.Status = "error"
		a.playbackTimerState.Error = err.Error()
	} else {
		a.playbackTimerState.Status = "completed"
		a.playbackTimerState.Error = ""
	}
	a.playbackTimerMu.Unlock()

	if err != nil {
		a.logEvent("播放定时未暂停 %s：%v", target.Title, err)
		return
	}
	a.logEvent("播放定时完成：已暂停 %s", target.Title)
}

func (a *App) pausePlaybackTimerTarget(ctx context.Context, target playbackTimerTarget) error {
	switch target.Type {
	case "cast":
		cast := a.currentCastStatus()
		if !cast.Active || cast.ID != target.ID {
			return errors.New("原投屏已结束或已切换，未影响新内容")
		}
		if strings.EqualFold(strings.TrimSpace(cast.Status), "paused") {
			return nil
		}
		_, err := a.controlCast(ctx, castControlRequest{Action: "pause"})
		return err
	case "browser":
		for _, source := range a.currentBrowserSources() {
			if source.PageID != target.ID {
				continue
			}
			if target.Fingerprint != "" && source.URL != target.Fingerprint {
				return errors.New("原网页已切换内容，未影响新视频")
			}
			if source.Player == nil || !strings.EqualFold(strings.TrimSpace(source.Player.Status), "playing") {
				return nil
			}
			return a.performVideoAction(ctx, "space", target.ID, 0)
		}
		return errors.New("原网页播放器已离线，未影响其他标签")
	case "media_session":
		executor, ok := a.executor.(control.MediaSessionExecutor)
		if !ok {
			return errors.New("系统媒体会话不可用")
		}
		sessions, err := executor.MediaSessions(ctx)
		if err != nil {
			return fmt.Errorf("读取原播放来源：%w", err)
		}
		for _, session := range sessions {
			if session.ID != target.ID {
				continue
			}
			if target.Fingerprint != "" && mediaSessionPlaybackFingerprint(session) != target.Fingerprint {
				return errors.New("原播放来源已切换内容，未影响新视频")
			}
			if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				return nil
			}
			if !session.CanPause {
				return errors.New("原播放来源不再支持暂停")
			}
			if err := executor.ControlMediaSession(ctx, session.ID, "pause"); err != nil {
				return err
			}
			a.invalidateMediaSessions()
			return nil
		}
		return errors.New("原播放来源已结束，未影响其他应用")
	default:
		return errors.New("播放定时目标无效")
	}
}

func mediaSessionPlaybackFingerprint(session control.MediaSessionInfo) string {
	parts := []string{
		strings.TrimSpace(session.Title),
		strings.TrimSpace(session.Artist),
		strings.TrimSpace(session.AlbumTitle),
	}
	if parts[0] == "" && parts[1] == "" && parts[2] == "" {
		return ""
	}
	return strings.Join(parts, "\x00")
}

func (a *App) currentPlaybackTimer() PlaybackTimerInfo {
	a.playbackTimerMu.Lock()
	state := a.playbackTimerState
	a.playbackTimerMu.Unlock()
	if state.Active && state.EndsAt != nil {
		state.RemainingSeconds = max(0, int(math.Ceil(time.Until(*state.EndsAt).Seconds())))
	}
	if !state.Active && state.UpdatedAt != nil && time.Since(*state.UpdatedAt) > playbackTimerResultTTL {
		return PlaybackTimerInfo{}
	}
	return state
}

func (a *App) cancelPlaybackTimer(status string) bool {
	a.playbackTimerMu.Lock()
	defer a.playbackTimerMu.Unlock()
	if !a.playbackTimerState.Active {
		return false
	}
	if a.playbackTimer != nil {
		a.playbackTimer.Stop()
		a.playbackTimer = nil
	}
	a.playbackTimerSeq++
	a.playbackTimerState.Active = false
	a.playbackTimerState.Status = status
	a.playbackTimerState.RemainingSeconds = 0
	a.playbackTimerState.UpdatedAt = timeReference(time.Now())
	return true
}

func (a *App) stopPlaybackTimer() {
	a.playbackTimerMu.Lock()
	if a.playbackTimer != nil {
		a.playbackTimer.Stop()
		a.playbackTimer = nil
	}
	a.playbackTimerSeq++
	a.playbackTimerState.Active = false
	a.playbackTimerMu.Unlock()
}

func timeReference(value time.Time) *time.Time {
	return &value
}
