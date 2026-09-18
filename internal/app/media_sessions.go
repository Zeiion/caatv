package app

import (
	"caatv/internal/control"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

func (a *App) mediaSessionsSnapshot(parent context.Context) ([]control.MediaSessionInfo, string) {
	executor, ok := a.executor.(control.MediaSessionExecutor)
	if !ok {
		return nil, ""
	}

	a.mediaSessionMu.Lock()
	mediaSessionTTL := 8 * time.Second
	if a.mediaSessionError != "" {
		mediaSessionTTL = 2 * time.Second
	}
	if !a.mediaSessionsUpdated.IsZero() && time.Since(a.mediaSessionsUpdated) < mediaSessionTTL {
		sessions := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		errText := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return sessions, errText
	}
	if a.mediaSessionsFetching {
		sessions := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		errText := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return sessions, errText
	}
	a.mediaSessionsFetching = true
	generation := a.mediaSessionGeneration
	a.mediaSessionMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 2500*time.Millisecond)
	defer cancel()
	sessions, err := executor.MediaSessions(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.mediaSessionMu.Lock()
	if generation != a.mediaSessionGeneration {
		a.mediaSessionsUpdated = time.Time{}
		a.mediaSessionsFetching = false
		cached := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		cachedError := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return cached, cachedError
	}
	if err == nil {
		a.mediaSessions = append([]control.MediaSessionInfo(nil), sessions...)
		a.mediaSessionsUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.mediaSessionsUpdated = time.Time{}
	} else {
		a.mediaSessionsUpdated = time.Now()
	}
	a.mediaSessionError = errText
	a.mediaSessionsFetching = false
	cached := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
	a.mediaSessionMu.Unlock()
	return cached, errText
}

func (a *App) invalidateMediaSessions() {
	a.mediaSessionMu.Lock()
	a.mediaSessionGeneration++
	a.mediaSessionsUpdated = time.Time{}
	a.mediaSessionMu.Unlock()
}

func (a *App) mediaGroupSnapshot(sessions []control.MediaSessionInfo) MediaGroupState {
	available := make(map[string]struct{}, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			available[id] = struct{}{}
		}
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupPaused {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupPaused, id)
		}
	}
	for id := range a.mediaGroupDucked {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupDucked, id)
		}
	}
	if _, ok := available[a.mediaGroupAudioTarget]; !ok || len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	state := MediaGroupState{
		RestoreCount:       len(a.mediaGroupPaused),
		AudioRestoreCount:  len(a.mediaGroupDucked),
		AudioFocusTargetID: a.mediaGroupAudioTarget,
	}
	a.mediaGroupMu.Unlock()
	return state
}

func (a *App) mediaGroupState() MediaGroupState {
	a.mediaGroupMu.Lock()
	state := MediaGroupState{
		RestoreCount:       len(a.mediaGroupPaused),
		AudioRestoreCount:  len(a.mediaGroupDucked),
		AudioFocusTargetID: a.mediaGroupAudioTarget,
	}
	a.mediaGroupMu.Unlock()
	return state
}

func (a *App) setMediaGroupPaused(sessionID string, paused bool) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return
	}
	a.mediaGroupMu.Lock()
	if paused {
		a.mediaGroupPaused[sessionID] = struct{}{}
	} else {
		delete(a.mediaGroupPaused, sessionID)
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) mediaGroupPausedSnapshot(sessions []control.MediaSessionInfo) map[string]struct{} {
	byID := make(map[string]control.MediaSessionInfo, len(sessions))
	for _, session := range sessions {
		byID[strings.TrimSpace(session.ID)] = session
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupPaused {
		session, ok := byID[id]
		if !ok || strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
			delete(a.mediaGroupPaused, id)
		}
	}
	paused := make(map[string]struct{}, len(a.mediaGroupPaused))
	for id := range a.mediaGroupPaused {
		paused[id] = struct{}{}
	}
	a.mediaGroupMu.Unlock()
	return paused
}

func mediaSessionAudioKey(session control.MediaSessionInfo) string {
	for _, value := range []string{session.AudioProcess, session.AppID, session.ID} {
		value = strings.ToLower(strings.TrimSpace(value))
		value = strings.TrimSuffix(value, ".exe")
		if value != "" {
			return value
		}
	}
	return ""
}

func (a *App) setMediaGroupDucked(session control.MediaSessionInfo, originalVolume float64) {
	id := strings.TrimSpace(session.ID)
	key := mediaSessionAudioKey(session)
	if id == "" || key == "" {
		return
	}
	a.mediaGroupMu.Lock()
	a.mediaGroupDucked[id] = mediaGroupAudioRestore{
		SessionID:      id,
		AudioKey:       key,
		OriginalVolume: max(0, min(1, originalVolume)),
		DuckedVolume:   mediaGroupDuckedVolume,
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) clearMediaGroupDucked(sessionID string) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return
	}
	a.mediaGroupMu.Lock()
	delete(a.mediaGroupDucked, sessionID)
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) setMediaGroupAudioTarget(sessionID string) {
	a.mediaGroupMu.Lock()
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	} else {
		a.mediaGroupAudioTarget = strings.TrimSpace(sessionID)
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) mediaGroupDuckedSnapshot(sessions []control.MediaSessionInfo) map[string]mediaGroupAudioRestore {
	available := make(map[string]struct{}, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			available[id] = struct{}{}
		}
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupDucked {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupDucked, id)
		}
	}
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	ducked := make(map[string]mediaGroupAudioRestore, len(a.mediaGroupDucked))
	for id, restore := range a.mediaGroupDucked {
		ducked[id] = restore
	}
	a.mediaGroupMu.Unlock()
	return ducked
}

func mediaGroupSessionLabel(session control.MediaSessionInfo) string {
	for _, value := range []string{session.AppID, session.Title, session.ID} {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return "媒体来源"
}

func isMediaSessionVolumeAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "set_volume", "toggle_mute", "mute", "unmute":
		return true
	default:
		return false
	}
}

func isMediaSessionPositionAction(action string) bool {
	return strings.EqualFold(strings.TrimSpace(action), "set_position")
}

func mediaSessionActionOverridesGroup(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play_pause", "play", "resume", "pause", "stop":
		return true
	default:
		return false
	}
}

func (a *App) performMediaGroupAction(ctx context.Context, req actionRequest) error {
	err := a.performMediaGroupActionInternal(ctx, req)
	if err == nil {
		a.noteManualMediaGroupAction(req.Action, req.TargetID)
	}
	return err
}

func (a *App) performMediaGroupActionInternal(ctx context.Context, req actionRequest) error {
	executor, ok := a.executor.(control.MediaSessionExecutor)
	if !ok {
		return errors.New("系统媒体会话不可用")
	}
	a.mediaGroupActionMu.Lock()
	defer a.mediaGroupActionMu.Unlock()

	sessions, err := executor.MediaSessions(ctx)
	if err != nil {
		return fmt.Errorf("读取播放来源：%w", err)
	}
	byID := make(map[string]control.MediaSessionInfo, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			byID[id] = session
		}
	}
	tracked := a.mediaGroupPausedSnapshot(sessions)
	ducked := a.mediaGroupDuckedSnapshot(sessions)
	action := strings.ToLower(strings.TrimSpace(req.Action))
	targetID := strings.TrimSpace(req.TargetID)
	volumeExecutor, volumeSupported := a.executor.(control.MediaSessionVolumeExecutor)

	controlSession := func(session control.MediaSessionInfo, command string) error {
		if err := executor.ControlMediaSession(ctx, session.ID, command); err != nil {
			return fmt.Errorf("%s：%w", mediaGroupSessionLabel(session), err)
		}
		return nil
	}
	pauseSessions := func(items []control.MediaSessionInfo) error {
		var failures []error
		for _, session := range items {
			if err := controlSession(session, "pause"); err != nil {
				failures = append(failures, err)
				continue
			}
			a.setMediaGroupPaused(session.ID, true)
		}
		return errors.Join(failures...)
	}
	controlVolume := func(session control.MediaSessionInfo, value float64) error {
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		if err := volumeExecutor.ControlMediaSessionVolume(ctx, session.ID, "set_volume", value); err != nil {
			return fmt.Errorf("%s：%w", mediaGroupSessionLabel(session), err)
		}
		return nil
	}

	switch action {
	case "pause_all":
		playing := make([]control.MediaSessionInfo, 0, len(sessions))
		for _, session := range sessions {
			if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				continue
			}
			if !session.CanPause {
				return fmt.Errorf("%s 不支持暂停，未执行", mediaGroupSessionLabel(session))
			}
			playing = append(playing, session)
		}
		if len(playing) == 0 {
			return errors.New("当前没有正在播放的来源")
		}
		err = pauseSessions(playing)
	case "resume_paused":
		if len(tracked) == 0 {
			return errors.New("没有由 CAATV 暂停的来源")
		}
		toResume := make([]control.MediaSessionInfo, 0, len(tracked))
		for id := range tracked {
			session, found := byID[id]
			if !found {
				continue
			}
			if !session.CanPlay {
				return fmt.Errorf("%s 当前不能恢复，未执行", mediaGroupSessionLabel(session))
			}
			toResume = append(toResume, session)
		}
		slices.SortFunc(toResume, func(left, right control.MediaSessionInfo) int {
			return strings.Compare(left.ID, right.ID)
		})
		var failures []error
		for _, session := range toResume {
			if controlErr := controlSession(session, "play"); controlErr != nil {
				failures = append(failures, controlErr)
				continue
			}
			a.setMediaGroupPaused(session.ID, false)
		}
		err = errors.Join(failures...)
	case "focus_session":
		target, found := byID[targetID]
		if !found {
			return errors.New("要播放的来源不存在")
		}
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") && !target.CanPlay {
			return fmt.Errorf("%s 当前不能播放", mediaGroupSessionLabel(target))
		}
		others := make([]control.MediaSessionInfo, 0, len(sessions))
		for _, session := range sessions {
			if session.ID == targetID || !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				continue
			}
			if !session.CanPause {
				return fmt.Errorf("%s 不支持暂停，未执行", mediaGroupSessionLabel(session))
			}
			others = append(others, session)
		}
		if pauseErr := pauseSessions(others); pauseErr != nil {
			err = pauseErr
			break
		}
		a.setMediaGroupPaused(targetID, false)
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") {
			err = controlSession(target, "play")
		}
	case "duck_others":
		target, found := byID[targetID]
		if !found {
			return errors.New("要突出声音的来源不存在")
		}
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") {
			return fmt.Errorf("%s 尚未播放，不能突出声音", mediaGroupSessionLabel(target))
		}
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		targetAudioKey := mediaSessionAudioKey(target)
		if targetAudioKey == "" {
			return fmt.Errorf("%s 缺少音频应用标识", mediaGroupSessionLabel(target))
		}

		changed := false
		for id, restore := range ducked {
			if restore.AudioKey != targetAudioKey {
				continue
			}
			session, exists := byID[id]
			if exists && !session.VolumeAvailable {
				return fmt.Errorf("%s 当前不能恢复独立音量", mediaGroupSessionLabel(session))
			}
			if exists && math.Abs(session.Volume-restore.DuckedVolume) <= 0.08 {
				if volumeErr := controlVolume(session, restore.OriginalVolume); volumeErr != nil {
					return volumeErr
				}
			}
			a.clearMediaGroupDucked(id)
			delete(ducked, id)
			changed = true
		}

		trackedAudioKeys := map[string]struct{}{}
		for _, restore := range ducked {
			trackedAudioKeys[restore.AudioKey] = struct{}{}
		}
		seenAudioKeys := map[string]struct{}{targetAudioKey: {}}
		var failures []error
		for _, session := range sessions {
			if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") || !session.VolumeAvailable || session.Muted {
				continue
			}
			audioKey := mediaSessionAudioKey(session)
			if audioKey == "" {
				continue
			}
			if _, seen := seenAudioKeys[audioKey]; seen {
				continue
			}
			seenAudioKeys[audioKey] = struct{}{}
			if _, alreadyDucked := trackedAudioKeys[audioKey]; alreadyDucked {
				continue
			}
			if session.Volume <= mediaGroupDuckedVolume+0.03 {
				continue
			}
			if volumeErr := controlVolume(session, mediaGroupDuckedVolume); volumeErr != nil {
				failures = append(failures, volumeErr)
				continue
			}
			a.setMediaGroupDucked(session, session.Volume)
			trackedAudioKeys[audioKey] = struct{}{}
			changed = true
		}
		err = errors.Join(failures...)
		state := a.mediaGroupState()
		if state.AudioRestoreCount == 0 {
			a.setMediaGroupAudioTarget("")
			if !changed && err == nil {
				return errNoOtherMediaToDuck
			}
		} else {
			a.setMediaGroupAudioTarget(targetID)
		}
	case "restore_ducked":
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		if len(ducked) == 0 {
			return errors.New("没有由 CAATV 压低的应用音量")
		}
		ids := make([]string, 0, len(ducked))
		for id := range ducked {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		var failures []error
		for _, id := range ids {
			restore := ducked[id]
			session, found := byID[id]
			if !found {
				a.clearMediaGroupDucked(id)
				continue
			}
			if !session.VolumeAvailable {
				failures = append(failures, fmt.Errorf("%s 当前不能恢复独立音量", mediaGroupSessionLabel(session)))
				continue
			}
			if math.Abs(session.Volume-restore.DuckedVolume) > 0.08 {
				// The user or another application changed the volume after CAATV
				// lowered it. Preserve that newer choice instead of overwriting it.
				a.clearMediaGroupDucked(id)
				continue
			}
			if volumeErr := controlVolume(session, restore.OriginalVolume); volumeErr != nil {
				failures = append(failures, volumeErr)
				continue
			}
			a.clearMediaGroupDucked(id)
		}
		err = errors.Join(failures...)
	default:
		return errors.New("不支持的多来源播放动作")
	}
	a.invalidateMediaSessions()
	return err
}
