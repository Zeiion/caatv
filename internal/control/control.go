package control

import (
	"context"

	"caatv/internal/store"
)

type DisplayInfo struct {
	ID         string `json:"id"`
	Index      int    `json:"index"`
	DeviceName string `json:"deviceName"`
	Name       string `json:"name"`
	Adapter    string `json:"adapter,omitempty"`
	MonitorID  string `json:"monitorId,omitempty"`
	Primary    bool   `json:"primary"`
	X          int    `json:"x"`
	Y          int    `json:"y"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
}

type Executor interface {
	Name() string
	Displays(ctx context.Context) ([]DisplayInfo, error)
	MovePointer(ctx context.Context, dx, dy float64) error
	Click(ctx context.Context, button string, double bool) error
	ButtonDown(ctx context.Context, button string) error
	ButtonUp(ctx context.Context, button string) error
	Scroll(ctx context.Context, delta int) error
	KeyTap(ctx context.Context, key string, modifiers []string) error
	SendText(ctx context.Context, text string) error
	MediaCommand(ctx context.Context, action string) error
	SystemCommand(ctx context.Context, action string) error
	Launch(ctx context.Context, launcher store.Launcher) error
	StartTVMode(ctx context.Context, launcher store.Launcher, fullscreenKey string) error
}
