package app

import (
	"caatv/internal/store"
	"errors"
	"fmt"
	"net/url"
	"strings"
)

func sanitizeLauncher(input store.Launcher) (store.Launcher, error) {
	launcher := store.Launcher{
		ID:          sanitizeID(input.ID),
		Name:        trimRunes(input.Name, 40),
		Kind:        strings.ToLower(strings.TrimSpace(input.Kind)),
		Target:      strings.TrimSpace(input.Target),
		Category:    trimRunes(input.Category, 24),
		Description: trimRunes(input.Description, 96),
		Fullscreen:  input.Fullscreen,
	}
	if launcher.Name == "" {
		return store.Launcher{}, errors.New("启动器名称不能为空")
	}
	if launcher.Kind == "" {
		launcher.Kind = "url"
	}
	if launcher.Kind != "url" && launcher.Kind != "command" {
		return store.Launcher{}, errors.New("启动器类型只能是 url 或 command")
	}
	if launcher.Target == "" {
		return store.Launcher{}, errors.New("启动目标不能为空")
	}
	if launcher.Kind == "url" {
		parsed, err := url.ParseRequestURI(launcher.Target)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return store.Launcher{}, errors.New("网页入口必须是完整 http 或 https 地址")
		}
		scheme := strings.ToLower(parsed.Scheme)
		if scheme != "http" && scheme != "https" {
			return store.Launcher{}, errors.New("网页入口只支持 http 或 https")
		}
	}
	if launcher.Category == "" {
		if launcher.Kind == "url" {
			launcher.Category = "video"
		} else {
			launcher.Category = "utility"
		}
	}
	return launcher, nil
}

func (a *App) sanitizeMacro(input store.Macro) (store.Macro, error) {
	macro := store.Macro{
		ID:          sanitizeID(input.ID),
		Name:        trimRunes(input.Name, 36),
		Description: trimRunes(input.Description, 96),
		Category:    trimRunes(input.Category, 24),
		Icon:        trimRunes(input.Icon, 4),
		Confirm:     input.Confirm,
	}
	if macro.Name == "" {
		return store.Macro{}, errors.New("宏命令名称不能为空")
	}
	if macro.Category == "" {
		macro.Category = "custom"
	}
	if macro.Icon == "" {
		macro.Icon = "◇"
	}
	if len(input.Steps) == 0 {
		return store.Macro{}, errors.New("宏命令至少需要一个步骤")
	}
	if len(input.Steps) > 12 {
		return store.Macro{}, errors.New("宏命令最多 12 个步骤")
	}
	for idx, step := range input.Steps {
		cleanStep, err := a.sanitizeMacroStep(step)
		if err != nil {
			return store.Macro{}, fmt.Errorf("第 %d 步：%w", idx+1, err)
		}
		macro.Steps = append(macro.Steps, cleanStep)
	}
	macro.Confirm = macro.Confirm || a.macroNeedsConfirm(macro)
	return macro, nil
}

func (a *App) sanitizeMacroStep(step store.MacroStep) (store.MacroStep, error) {
	clean := store.MacroStep{
		Type:            strings.TrimSpace(step.Type),
		Action:          strings.TrimSpace(step.Action),
		Key:             strings.TrimSpace(step.Key),
		Modifiers:       sanitizeModifiers(step.Modifiers),
		Text:            trimRunes(step.Text, 500),
		TargetID:        strings.TrimSpace(step.TargetID),
		Value:           step.Value,
		DelayMS:         clampInt(step.DelayMS, 0, 3000),
		ContinueOnError: step.ContinueOnError,
	}
	switch clean.Type {
	case "text":
		if strings.TrimSpace(clean.Text) == "" {
			return store.MacroStep{}, errors.New("文本不能为空")
		}
	case "key":
		if clean.Key == "" {
			return store.MacroStep{}, errors.New("按键不能为空")
		}
	case "shortcut":
		if clean.Action == "" {
			return store.MacroStep{}, errors.New("快捷键动作不能为空")
		}
	case "media":
		if clean.Action == "" {
			return store.MacroStep{}, errors.New("媒体动作不能为空")
		}
	case "cast":
		clean.Action = strings.ToLower(clean.Action)
		if !isMacroCastAction(clean.Action) {
			return store.MacroStep{}, errors.New("投屏动作不支持")
		}
		switch clean.Action {
		case "handoff_display":
			clean.TargetID = sanitizeCastTargetID(clean.TargetID)
			if clean.TargetID == "" {
				return store.MacroStep{}, errors.New("投屏显示器不能为空")
			}
		case "favorite_start", "favorite_queue":
			item, found := a.store.FindCastFavorite(clean.TargetID)
			if !found {
				return store.MacroStep{}, errors.New("投屏收藏不存在")
			}
			clean.TargetID = item.ID
		case "history_start", "history_queue":
			item, found := a.store.FindCastHistory(clean.TargetID)
			if !found {
				return store.MacroStep{}, errors.New("最近投屏不存在")
			}
			clean.TargetID = item.ID
		}
		if clean.Action == "seek" {
			clean.Value = clampSeconds(clean.Value)
		} else {
			clean.Value = 0
		}
	case "system":
		if clean.Action == "" {
			return store.MacroStep{}, errors.New("系统动作不能为空")
		}
	case "launcher":
		if _, found := a.store.FindLauncher(clean.TargetID); !found {
			return store.MacroStep{}, errors.New("启动器不存在")
		}
	case "tv":
		if _, found := a.store.FindTVProfile(clean.TargetID); !found {
			return store.MacroStep{}, errors.New("TV Mode 不存在")
		}
	default:
		return store.MacroStep{}, errors.New("不支持的步骤类型")
	}
	if clean.ContinueOnError && clean.Type == "system" && isDangerous(clean.Action) {
		return store.MacroStep{}, errors.New("高风险步骤失败后不能继续")
	}
	return clean, nil
}

func isMacroCastAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play_pause", "pause", "resume", "seek", "seek_back", "seek_forward",
		"volume_down", "mute", "volume_up",
		"prev_episode", "next_episode", "quality_menu",
		"speed_down", "speed_reset", "speed_up",
		"previous", "queue_next", "open_external", "fullscreen", "stop", "handoff_display",
		"favorite_start", "favorite_queue", "history_start", "history_queue":
		return true
	default:
		return false
	}
}

func (a *App) macroNeedsConfirm(macro store.Macro) bool {
	if macro.Confirm {
		return true
	}
	for _, step := range macro.Steps {
		if step.Type == "system" && isDangerous(step.Action) {
			return true
		}
	}
	return false
}
