package control

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"caatv/internal/store"
)

type NoopExecutor struct {
	logger *log.Logger
}

func NewNoopExecutor(logger *log.Logger) *NoopExecutor {
	return &NoopExecutor{logger: logger}
}

func (n *NoopExecutor) Name() string {
	return "noop"
}

func (n *NoopExecutor) Displays(context.Context) ([]DisplayInfo, error) {
	return []DisplayInfo{
		{
			ID:         "display-1",
			Index:      1,
			DeviceName: "NOOP-DISPLAY1",
			Name:       "演示显示器 1",
			Primary:    true,
			Width:      1920,
			Height:     1080,
		},
		{
			ID:         "display-2",
			Index:      2,
			DeviceName: "NOOP-DISPLAY2",
			Name:       "演示显示器 E2",
			X:          1920,
			Width:      3840,
			Height:     2160,
		},
	}, nil
}

func (n *NoopExecutor) DisplayCapabilities(ctx context.Context, target string) (DisplayCapabilities, error) {
	displays, _ := n.Displays(ctx)
	display := displays[0]
	for _, candidate := range displays {
		index := fmt.Sprintf("e%d", candidate.Index)
		if strings.EqualFold(target, candidate.ID) || strings.EqualFold(target, index) || strings.EqualFold(target, fmt.Sprintf("display-%d", candidate.Index)) {
			display = candidate
			break
		}
	}
	return DisplayCapabilities{
		TargetID:         display.ID,
		DisplayIndex:     display.Index,
		DisplayName:      display.Name,
		PhysicalMonitors: 1,
		Supported:        true,
		Brightness: DisplayFeatureProbe{
			Supported: true,
			Current:   50,
			Maximum:   100,
		},
		Contrast: DisplayFeatureProbe{
			Supported: true,
			Current:   70,
			Maximum:   100,
		},
		InputSource: DisplayFeatureProbe{
			Supported: true,
			Current:   0x11,
			Maximum:   0,
		},
		Volume: DisplayFeatureProbe{
			Supported: true,
			Current:   20,
			Maximum:   100,
		},
		Power: DisplayFeatureProbe{
			Supported: true,
			Current:   1,
			Maximum:   5,
		},
		Message: "noop demo",
	}, nil
}

func (n *NoopExecutor) ScreenPreview(ctx context.Context, displayID string) (ScreenPreview, error) {
	displays, _ := n.Displays(ctx)
	display := displays[0]
	for _, candidate := range displays {
		index := fmt.Sprintf("e%d", candidate.Index)
		if strings.EqualFold(displayID, candidate.ID) || strings.EqualFold(displayID, index) {
			display = candidate
			break
		}
	}
	width := display.Width
	if width <= 0 {
		width = 1280
	}
	height := display.Height
	if height <= 0 {
		height = 720
	}
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d"><rect width="100%%" height="100%%" fill="#10161c"/><rect x="32" y="32" width="%d" height="%d" rx="18" fill="#18212b" stroke="#79e5c6" stroke-opacity=".45" stroke-width="3"/><text x="64" y="120" fill="#e9f3f2" font-family="Segoe UI, Arial, sans-serif" font-size="56" font-weight="700">E%d %s</text><text x="64" y="190" fill="#aebbc0" font-family="Segoe UI, Arial, sans-serif" font-size="30">%dx%d · %s</text><text x="64" y="%d" fill="#79e5c6" font-family="Segoe UI, Arial, sans-serif" font-size="26">CAATV preview demo · %s</text></svg>`,
		width, height, width, height, maxNoopInt(width-64, 240), maxNoopInt(height-64, 180), display.Index, escapeNoopXML(display.Name), width, height, escapeNoopXML(display.DeviceName), maxNoopInt(height-72, 220), time.Now().Format("15:04:05"))
	return ScreenPreview{ContentType: "image/svg+xml; charset=utf-8", Data: []byte(svg)}, nil
}

func (n *NoopExecutor) ForegroundWindow(context.Context) (ForegroundWindowInfo, error) {
	return ForegroundWindowInfo{
		Title:        "Bilibili - Google Chrome",
		Process:      "chrome.exe",
		ClassName:    "Chrome_WidgetWin_1",
		PID:          1001,
		X:            160,
		Y:            96,
		Width:        1280,
		Height:       720,
		DisplayID:    "display-1",
		DisplayIndex: 1,
		DisplayName:  "演示显示器 1",
	}, nil
}

func (n *NoopExecutor) MovePointer(context.Context, float64, float64) error {
	n.logger.Printf("noop: move pointer")
	return nil
}

func (n *NoopExecutor) Click(_ context.Context, button string, double bool) error {
	n.logger.Printf("noop: click button=%s double=%t", button, double)
	return nil
}

func (n *NoopExecutor) ButtonDown(_ context.Context, button string) error {
	n.logger.Printf("noop: button down=%s", button)
	return nil
}

func (n *NoopExecutor) ButtonUp(_ context.Context, button string) error {
	n.logger.Printf("noop: button up=%s", button)
	return nil
}

func (n *NoopExecutor) Scroll(_ context.Context, delta int) error {
	n.logger.Printf("noop: scroll delta=%d", delta)
	return nil
}

func (n *NoopExecutor) KeyTap(_ context.Context, key string, modifiers []string) error {
	n.logger.Printf("noop: key=%s modifiers=%v", key, modifiers)
	return nil
}

func (n *NoopExecutor) SendText(_ context.Context, text string) error {
	n.logger.Printf("noop: text=%q", text)
	return nil
}

func (n *NoopExecutor) MediaCommand(_ context.Context, action string) error {
	n.logger.Printf("noop: media=%s", action)
	return nil
}

func (n *NoopExecutor) MediaSessions(context.Context) ([]MediaSessionInfo, error) {
	return []MediaSessionInfo{
		{ID: "demo-video", AppID: "Chrome", Title: "CAATV 演示视频", Artist: "Bilibili", Status: "playing", PositionSeconds: 125, DurationSeconds: 1800, CanPlay: true, CanPause: true, CanNext: true, CanPrevious: true, CanSeek: true, Active: true, VolumeAvailable: true, Volume: 0.72},
		{ID: "demo-music", AppID: "Spotify", Title: "演示音乐", Artist: "CAATV", Status: "paused", PositionSeconds: 42, DurationSeconds: 240, CanPlay: true, CanPause: true, CanNext: true, CanPrevious: true, CanSeek: true, VolumeAvailable: true, Volume: 0.48, Muted: true},
	}, nil
}

func (n *NoopExecutor) ControlMediaSession(_ context.Context, sessionID, action string) error {
	n.logger.Printf("noop: media session id=%s action=%s", sessionID, action)
	return nil
}

func (n *NoopExecutor) ControlMediaSessionVolume(_ context.Context, sessionID, action string, value float64) error {
	n.logger.Printf("noop: media session volume id=%s action=%s value=%.2f", sessionID, action, value)
	return nil
}

func (n *NoopExecutor) ControlMediaSessionPosition(_ context.Context, sessionID string, seconds float64) error {
	n.logger.Printf("noop: media session position id=%s seconds=%.3f", sessionID, seconds)
	return nil
}

func (n *NoopExecutor) SystemCommand(_ context.Context, action string) error {
	n.logger.Printf("noop: system=%s", action)
	return nil
}

func (n *NoopExecutor) Launch(_ context.Context, launcher store.Launcher) error {
	n.logger.Printf("noop: launch id=%s target=%s", launcher.ID, launcher.Target)
	return nil
}

func (n *NoopExecutor) StartTVMode(ctx context.Context, launcher store.Launcher, fullscreenKey string) error {
	n.logger.Printf("noop: tv mode id=%s key=%s", launcher.ID, fullscreenKey)
	return n.Launch(ctx, launcher)
}

func escapeNoopXML(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return replacer.Replace(value)
}

func maxNoopInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
