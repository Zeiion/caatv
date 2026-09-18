package app

import (
	"caatv/internal/control"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	if !a.assertControllable(w, device.Token) {
		return
	}

	var req actionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	err := a.performAction(ctx, req)
	if err != nil {
		a.logEvent("动作失败：%s %s (%v)", req.Type, req.Action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	_ = a.store.TouchDevice(device.Token)
	a.logEvent("动作执行：%s -> %s", device.Label, actionSummary(req))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleHostAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req actionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := a.performAction(ctx, req); err != nil {
		a.logEvent("桌面动作失败：%s %s (%v)", req.Type, req.Action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	a.logEvent("桌面动作执行：%s", actionSummary(req))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) performAction(ctx context.Context, req actionRequest) error {
	switch req.Type {
	case "text":
		if strings.TrimSpace(req.Text) == "" {
			return errors.New("文本不能为空")
		}
		return a.executor.SendText(ctx, req.Text)
	case "key":
		return a.executor.KeyTap(ctx, req.Key, req.Modifiers)
	case "shortcut":
		return a.runShortcut(ctx, req.Action)
	case "video":
		return a.performVideoAction(ctx, req.Action, req.TargetID, req.Value)
	case "browser_episode":
		if strings.ToLower(strings.TrimSpace(req.Action)) != "select" {
			return errors.New("不支持的浏览器选集动作")
		}
		return a.queueBrowserEpisodeSelection(req.TargetID, req.Text)
	case "browser_chapter":
		if strings.ToLower(strings.TrimSpace(req.Action)) != "seek" {
			return errors.New("不支持的浏览器章节动作")
		}
		return a.queueBrowserChapterSelection(req.TargetID, req.Value)
	case "media":
		return a.executor.MediaCommand(ctx, req.Action)
	case "playback_timer":
		return a.performPlaybackTimerAction(ctx, req)
	case "media_group":
		return a.performMediaGroupAction(ctx, req)
	case "media_session":
		a.mediaGroupActionMu.Lock()
		defer a.mediaGroupActionMu.Unlock()
		if isMediaSessionPositionAction(req.Action) {
			executor, ok := a.executor.(control.MediaSessionPositionExecutor)
			if !ok {
				return errors.New("系统媒体精确进度不可用")
			}
			if err := executor.ControlMediaSessionPosition(ctx, strings.TrimSpace(req.TargetID), req.Value); err != nil {
				return err
			}
			a.invalidateMediaSessions()
			return nil
		}
		if isMediaSessionVolumeAction(req.Action) {
			executor, ok := a.executor.(control.MediaSessionVolumeExecutor)
			if !ok {
				return errors.New("应用独立音量不可用")
			}
			if err := executor.ControlMediaSessionVolume(ctx, strings.TrimSpace(req.TargetID), req.Action, req.Value); err != nil {
				return err
			}
			a.noteManualMediaSessionVolume(req.TargetID)
			a.clearMediaGroupDucked(req.TargetID)
			a.invalidateMediaSessions()
			return nil
		}
		executor, ok := a.executor.(control.MediaSessionExecutor)
		if !ok {
			return errors.New("系统媒体会话不可用")
		}
		if err := executor.ControlMediaSession(ctx, strings.TrimSpace(req.TargetID), req.Action); err != nil {
			return err
		}
		if mediaSessionActionOverridesGroup(req.Action) {
			a.setMediaGroupPaused(req.TargetID, false)
		}
		a.invalidateMediaSessions()
		return nil
	case "audio_route":
		executor, ok := a.executor.(control.AudioRoutingExecutor)
		if !ok {
			return errors.New("应用音频路由不可用")
		}
		processID, err := strconv.ParseUint(strings.TrimSpace(req.TargetID), 10, 32)
		if err != nil || processID == 0 {
			return errors.New("音频应用进程无效")
		}
		if err := executor.RouteAudioApplication(ctx, uint32(processID), strings.TrimSpace(req.Text)); err != nil {
			return err
		}
		a.invalidateAudioRouting()
		a.invalidateMediaSessions()
		return nil
	case "audio_default":
		executor, ok := a.executor.(control.AudioRoutingExecutor)
		if !ok {
			return errors.New("系统默认扬声器切换不可用")
		}
		deviceID := strings.TrimSpace(req.Text)
		if deviceID == "" {
			return errors.New("音频输出设备无效")
		}
		if err := executor.SetDefaultAudioDevice(ctx, deviceID); err != nil {
			return err
		}
		a.invalidateAudioRouting()
		a.invalidateMediaSessions()
		_, _ = a.audioRoutingSnapshot(ctx)
		return nil
	case "application":
		executor, ok := a.executor.(control.ApplicationManagerExecutor)
		if !ok {
			return errors.New("应用管理不可用")
		}
		if !req.Confirm {
			return errors.New("关闭应用需要确认")
		}
		processID, err := strconv.ParseUint(strings.TrimSpace(req.TargetID), 10, 32)
		if err != nil || processID == 0 {
			return errors.New("应用进程无效")
		}
		action := strings.ToLower(strings.TrimSpace(req.Action))
		if action != "close" && action != "force_kill" {
			return errors.New("不支持的应用管理动作")
		}
		if err := executor.ControlApplication(ctx, uint32(processID), strings.TrimSpace(req.Text), action); err != nil {
			return err
		}
		a.invalidateRunningApplications()
		a.invalidateAudioRouting()
		a.invalidateMediaSessions()
		return nil
	case "cast":
		return a.performCastAction(ctx, req)
	case "pointer":
		return a.performPointerAction(ctx, req)
	case "system":
		if isDangerous(req.Action) && !req.Confirm {
			return errors.New("危险操作需要确认")
		}
		if err := a.executor.SystemCommand(ctx, req.Action); err != nil {
			return err
		}
		a.recordSystemAction(req.Action)
		return nil
	case "scene":
		return a.performSceneAction(ctx, req)
	case "launcher":
		launcher, found := a.store.FindLauncher(req.TargetID)
		if !found {
			return errors.New("启动器不存在")
		}
		if err := a.executor.Launch(ctx, launcher); err != nil {
			return err
		}
		return a.store.MarkLauncherUsed(launcher.ID)
	case "tv":
		profile, found := a.store.FindTVProfile(req.TargetID)
		if !found {
			return errors.New("TV Mode 不存在")
		}
		launcher, found := a.store.FindLauncher(profile.LauncherID)
		if !found {
			return errors.New("TV Mode 目标启动器不存在")
		}
		if err := a.executor.StartTVMode(ctx, launcher, profile.FullscreenKey); err != nil {
			return err
		}
		return a.store.MarkLauncherUsed(launcher.ID)
	case "macro":
		macro, found := a.store.FindMacro(req.TargetID)
		if !found {
			return errors.New("宏命令不存在")
		}
		if err := a.performMacro(ctx, macro, req.Confirm); err != nil {
			return err
		}
		return a.store.MarkMacroUsed(macro.ID)
	default:
		return errors.New("未知动作类型")
	}
}

func (a *App) performPointerAction(ctx context.Context, req actionRequest) error {
	switch req.Action {
	case "move":
		return a.executor.MovePointer(ctx, req.DX, req.DY)
	case "scroll":
		return a.executor.Scroll(ctx, req.Delta)
	case "click":
		return a.executor.Click(ctx, req.Button, false)
	case "double_click":
		return a.executor.Click(ctx, req.Button, true)
	case "down":
		return a.executor.ButtonDown(ctx, req.Button)
	case "up":
		return a.executor.ButtonUp(ctx, req.Button)
	case "locate":
		for index, dx := range []float64{72, -144, 144, -144, 144, -72} {
			if err := a.executor.MovePointer(ctx, dx, 0); err != nil {
				return err
			}
			if index == 5 {
				break
			}
			timer := time.NewTimer(45 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		return nil
	default:
		return errors.New("未知指针动作")
	}
}

func (a *App) runShortcut(ctx context.Context, action string) error {
	switch action {
	case "alt_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"alt"})
	case "desktop":
		return a.executor.KeyTap(ctx, "d", []string{"win"})
	case "browser_back":
		return a.executor.KeyTap(ctx, "left", []string{"alt"})
	case "browser_forward":
		return a.executor.KeyTap(ctx, "right", []string{"alt"})
	case "browser_refresh":
		return a.executor.KeyTap(ctx, "r", []string{"ctrl"})
	case "browser_new_tab":
		return a.executor.KeyTap(ctx, "t", []string{"ctrl"})
	case "browser_close_tab":
		return a.executor.KeyTap(ctx, "w", []string{"ctrl"})
	case "browser_reopen_tab":
		return a.executor.KeyTap(ctx, "t", []string{"ctrl", "shift"})
	case "browser_next_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"ctrl"})
	case "browser_prev_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"ctrl", "shift"})
	case "browser_address":
		return a.executor.KeyTap(ctx, "l", []string{"ctrl"})
	case "browser_fullscreen":
		return a.executor.KeyTap(ctx, "f11", nil)
	case "browser_zoom_in":
		return a.executor.KeyTap(ctx, "plus", []string{"ctrl"})
	case "browser_zoom_out":
		return a.executor.KeyTap(ctx, "minus", []string{"ctrl"})
	case "browser_page_up":
		return a.executor.KeyTap(ctx, "pageup", nil)
	case "browser_page_down":
		return a.executor.KeyTap(ctx, "pagedown", nil)
	case "video_seek_back":
		return a.executor.KeyTap(ctx, "left", nil)
	case "video_seek_back_30":
		for range 3 {
			if err := a.executor.KeyTap(ctx, "left", nil); err != nil {
				return err
			}
		}
		return nil
	case "video_seek_forward":
		return a.executor.KeyTap(ctx, "right", nil)
	case "video_seek_forward_30":
		for range 3 {
			if err := a.executor.KeyTap(ctx, "right", nil); err != nil {
				return err
			}
		}
		return nil
	case "video_danmaku_toggle":
		return a.executor.KeyTap(ctx, "d", nil)
	case "video_web_fullscreen":
		return a.executor.KeyTap(ctx, "w", nil)
	case "video_player_fullscreen":
		return a.executor.KeyTap(ctx, "f", nil)
	case "video_prev_episode":
		return a.executor.KeyTap(ctx, "bracketleft", nil)
	case "video_next_episode":
		return a.executor.KeyTap(ctx, "bracketright", nil)
	case "space":
		return a.executor.KeyTap(ctx, "space", nil)
	default:
		return fmt.Errorf("unsupported shortcut: %s", action)
	}
}

func actionSummary(req actionRequest) string {
	switch req.Type {
	case "text":
		return "文本输入"
	case "key":
		return fmt.Sprintf("按键 %s", req.Key)
	case "shortcut":
		return req.Action
	case "video":
		return "当前播放 " + req.Action
	case "media":
		return "媒体控制 " + req.Action
	case "media_session":
		return "媒体会话 " + req.TargetID + " " + req.Action
	case "media_group":
		return "多来源媒体 " + req.Action + " " + req.TargetID
	case "audio_default":
		return "切换系统默认扬声器"
	case "audio_route":
		return "应用声音去向 " + req.TargetID
	case "cast":
		return "投屏控制 " + req.Action
	case "pointer":
		return "指针 " + req.Action
	case "system":
		return "系统控制 " + req.Action
	case "scene":
		return "场景 " + req.Action + " " + req.TargetID
	case "launcher":
		return "启动器 " + req.TargetID
	case "tv":
		return "TV Mode " + req.TargetID
	case "macro":
		return "宏命令 " + req.TargetID
	default:
		return req.Type
	}
}
