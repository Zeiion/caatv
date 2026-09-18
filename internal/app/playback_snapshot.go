package app

import (
	"caatv/internal/control"
	"context"
	"time"
)

func (a *App) displaySnapshot(parent context.Context) ([]control.DisplayInfo, string) {
	ctx, cancel := context.WithTimeout(parent, 2*time.Second)
	defer cancel()
	displays, err := a.executor.Displays(ctx)
	if err != nil {
		a.logger.Printf("display snapshot unavailable: %v", err)
		return nil, err.Error()
	}
	applyDisplayAliases(displays, a.store.DisplayAliases())
	return displays, ""
}

func (a *App) foregroundSnapshot(parent context.Context) (control.ForegroundWindowInfo, *SceneSuggestion, string) {
	ctx, cancel := context.WithTimeout(parent, 700*time.Millisecond)
	defer cancel()
	window, err := a.executor.ForegroundWindow(ctx)
	if err != nil {
		a.logger.Printf("foreground snapshot unavailable: %v", err)
		return control.ForegroundWindowInfo{}, nil, err.Error()
	}
	applyForegroundDisplayAlias(&window, a.store.DisplayAliases())
	suggestion := inferSceneSuggestion(window)
	a.rememberPlaybackWindow(window, suggestion)
	return window, suggestion, ""
}

func (a *App) startPlaybackObserver() {
	go func() {
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		for {
			a.observePlaybackWindow()
			select {
			case <-a.done:
				return
			case <-ticker.C:
			}
		}
	}()
}

func (a *App) observePlaybackWindow() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	window, err := a.executor.ForegroundWindow(ctx)
	if err != nil {
		return
	}
	a.rememberPlaybackWindow(window, inferSceneSuggestion(window))
}

func (a *App) rememberPlaybackWindow(window control.ForegroundWindowInfo, suggestion *SceneSuggestion) {
	if suggestion == nil || (suggestion.ID != "video_web" && suggestion.ID != "player") || window.PID == 0 {
		return
	}
	a.playbackMu.Lock()
	a.currentPlayback = &CurrentPlaybackInfo{Window: window, SeenAt: time.Now(), Kind: suggestion.ID}
	a.playbackMu.Unlock()
}

func (a *App) currentPlaybackSnapshot() *CurrentPlaybackInfo {
	a.playbackMu.RLock()
	current := a.currentPlayback
	a.playbackMu.RUnlock()
	if current == nil || time.Since(current.SeenAt) > 30*time.Minute {
		return nil
	}
	copy := *current
	applyForegroundDisplayAlias(&copy.Window, a.store.DisplayAliases())
	return &copy
}
