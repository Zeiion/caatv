package app

import (
	"caatv/internal/store"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
)

func (a *App) performCastAction(ctx context.Context, req actionRequest) error {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if action == "" {
		return errors.New("投屏动作不能为空")
	}
	if !isMacroCastAction(action) {
		return errors.New("投屏动作不支持")
	}
	switch action {
	case "queue_next":
		_, err := a.playQueuedCast(ctx, "", "宏命令")
		return err
	case "favorite_start", "favorite_queue":
		item, found := a.store.FindCastFavorite(req.TargetID)
		if !found {
			return errors.New("投屏收藏不存在")
		}
		return a.performSavedCastMacroAction(ctx, action, castRequestFromFavorite(item))
	case "history_start", "history_queue":
		item, found := a.store.FindCastHistory(req.TargetID)
		if !found {
			return errors.New("最近投屏不存在")
		}
		return a.performSavedCastMacroAction(ctx, action, castRequestFromHistory(item))
	default:
		_, err := a.controlCast(ctx, castControlRequest{
			Action:   action,
			Value:    req.Value,
			TargetID: req.TargetID,
		})
		return err
	}
}

func (a *App) performSavedCastMacroAction(ctx context.Context, action string, req castStartRequest) error {
	switch action {
	case "favorite_queue", "history_queue":
		_, err := a.queueCast(req, "宏命令")
		return err
	default:
		_, err := a.startCast(ctx, req, "宏命令")
		return err
	}
}

func castRequestFromFavorite(item store.CastFavoriteItem) castStartRequest {
	return castStartRequest{
		URL:               item.URL,
		Title:             item.Title,
		Source:            firstNonEmpty(item.Source, "投屏收藏"),
		Mode:              item.Mode,
		AudioDeviceID:     item.AudioDeviceID,
		ReceiverDisplayID: item.ReceiverDisplayID,
		StartTime:         castResumeStartTime(item.ResumeSeconds),
	}
}

func castRequestFromHistory(item store.CastHistoryItem) castStartRequest {
	return castStartRequest{
		URL:               item.URL,
		Title:             item.Title,
		Source:            firstNonEmpty(item.Source, "最近投屏"),
		Mode:              item.Mode,
		AudioDeviceID:     item.AudioDeviceID,
		ReceiverDisplayID: item.ReceiverDisplayID,
		StartTime:         castResumeStartTime(item.ResumeSeconds),
	}
}

func castResumeStartTime(seconds float64) *float64 {
	if seconds <= 0 {
		return nil
	}
	seconds = clampSeconds(seconds)
	return &seconds
}

func (a *App) performMacro(ctx context.Context, macro store.Macro, confirmed bool) error {
	if a.macroNeedsConfirm(macro) && !confirmed {
		return errors.New("宏命令包含高风险动作，需要确认")
	}
	if len(macro.Steps) == 0 {
		return errors.New("宏命令没有步骤")
	}
	for idx, step := range macro.Steps {
		if step.DelayMS > 0 {
			timer := time.NewTimer(time.Duration(step.DelayMS) * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		req := actionRequest{
			Type:      step.Type,
			Action:    step.Action,
			Key:       step.Key,
			Modifiers: step.Modifiers,
			Text:      step.Text,
			TargetID:  step.TargetID,
			Value:     step.Value,
			Confirm:   confirmed,
		}
		if req.Type == "macro" {
			return fmt.Errorf("宏命令第 %d 步不能嵌套宏命令", idx+1)
		}
		if err := a.performAction(ctx, req); err != nil {
			if step.ContinueOnError {
				a.logEvent("宏命令第 %d 步失败后继续：%v", idx+1, err)
				continue
			}
			return fmt.Errorf("宏命令第 %d 步失败：%w", idx+1, err)
		}
	}
	return nil
}

func (a *App) macrosSnapshot() []store.Macro {
	macros := a.store.Macros()
	for idx := range macros {
		macros[idx].Confirm = a.macroNeedsConfirm(macros[idx])
	}
	return macros
}
