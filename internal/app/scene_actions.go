package app

import (
	"caatv/internal/control"
	"context"
	"errors"
	"fmt"
	"strings"
)

func (a *App) performSceneAction(ctx context.Context, req actionRequest) error {
	switch req.Action {
	case "present_display":
		targetID := strings.TrimSpace(req.TargetID)
		if targetID == "" {
			return errors.New("目标显示器不能为空")
		}

		foreground, err := a.playbackTarget(ctx, true)
		if err != nil {
			return err
		}
		moveAction := "window_move_display_" + targetID
		if targeter, ok := a.executor.(control.WindowTargetExecutor); ok {
			if err := targeter.MoveWindowToDisplay(ctx, foreground, targetID); err != nil {
				return err
			}
			if err := targeter.FocusWindow(ctx, foreground); err != nil {
				return err
			}
		} else {
			if err := a.executor.SystemCommand(ctx, moveAction); err != nil {
				return err
			}
		}
		a.recordSystemAction(moveAction)

		suggestion := inferSceneSuggestion(foreground)
		if suggestion == nil {
			return nil
		}
		switch suggestion.ID {
		case "video_web", "player":
			return a.runShortcut(ctx, "video_player_fullscreen")
		case "browser":
			return a.runShortcut(ctx, "browser_fullscreen")
		default:
			return nil
		}
	default:
		return fmt.Errorf("unsupported scene action: %s", req.Action)
	}
}

func (a *App) performVideoAction(ctx context.Context, action, targetID string, value float64) error {
	command := browserCommandForVideoAction(action)
	if command != "" && strings.TrimSpace(targetID) != "" {
		if a.queueBrowserSourcePageCommand(command, value, targetID) {
			if browserActionOverridesPlaybackRule(action) {
				a.markBrowserPlaybackRuleOverride(targetID)
			}
			return nil
		}
		return errors.New("浏览器助手页面已离线或目标不匹配")
	}
	window, err := a.playbackTarget(ctx, false)
	if err != nil {
		return err
	}
	if command != "" {
		if pageID, queued := a.queueCurrentBrowserSourceCommand(command, value, window); queued {
			if browserActionOverridesPlaybackRule(action) {
				a.markBrowserPlaybackRuleOverride(pageID)
			}
			return nil
		}
		if browserCommandRequiredForVideoAction(action) {
			return errors.New("浏览器助手尚未连接当前播放页面")
		}
	}
	if targeter, ok := a.executor.(control.WindowTargetExecutor); ok {
		if err := targeter.FocusWindow(ctx, window); err != nil {
			return err
		}
	}
	return a.runShortcut(ctx, action)
}

func browserActionOverridesPlaybackRule(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "video_speed_down", "video_speed_reset", "video_speed_up", "video_captions_toggle":
		return true
	default:
		return false
	}
}

func browserCommandForVideoAction(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "video_seek_back":
		return "seek_back"
	case "video_seek_back_30":
		return "seek_back_30"
	case "video_seek":
		return "seek"
	case "space":
		return "play_pause"
	case "video_pause":
		return "pause"
	case "video_stop":
		return "stop"
	case "video_seek_forward":
		return "seek_forward"
	case "video_seek_forward_30":
		return "seek_forward_30"
	case "video_prev_episode":
		return "prev_episode"
	case "video_next_episode":
		return "next_episode"
	case "video_speed_down":
		return "speed_down"
	case "video_speed_reset":
		return "speed_reset"
	case "video_speed_up":
		return "speed_up"
	case "video_captions_toggle":
		return "captions_toggle"
	case "video_quality_menu":
		return "quality_menu"
	case "video_page_mute":
		return "mute"
	case "video_set_gain":
		return "set_gain"
	case "video_set_volume":
		return "set_volume"
	case "video_helper_fullscreen":
		return "fullscreen"
	default:
		return ""
	}
}

func browserCommandRequiredForVideoAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "video_seek", "video_pause", "video_stop", "video_speed_down", "video_speed_reset", "video_speed_up", "video_captions_toggle", "video_quality_menu", "video_page_mute", "video_set_volume", "video_set_gain", "video_helper_fullscreen":
		return true
	default:
		return false
	}
}

func (a *App) playbackTarget(ctx context.Context, allowBrowser bool) (control.ForegroundWindowInfo, error) {
	window, foregroundErr := a.executor.ForegroundWindow(ctx)
	suggestion := inferSceneSuggestion(window)
	if suggestion != nil && !isCAATVControlWindow(window) {
		isPlayback := suggestion.ID == "video_web" || suggestion.ID == "player"
		if isPlayback || (allowBrowser && suggestion.ID == "browser") {
			a.rememberPlaybackWindow(window, suggestion)
			return window, nil
		}
	}
	if current := a.currentPlaybackSnapshot(); current != nil {
		return current.Window, nil
	}
	if foregroundErr != nil {
		return control.ForegroundWindowInfo{}, fmt.Errorf("读取当前窗口失败: %w", foregroundErr)
	}
	return control.ForegroundWindowInfo{}, errors.New("没有可控制的当前播放")
}

func isCAATVControlWindow(window control.ForegroundWindowInfo) bool {
	text := strings.ToLower(strings.TrimSpace(window.Process + " " + window.Title))
	return strings.Contains(text, "caatv-desktop-shell") || strings.Contains(text, "caatv receiver") || strings.Contains(text, "caatv host")
}
