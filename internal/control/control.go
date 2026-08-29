package control

import (
	"context"

	"caatv/internal/store"
)

type DisplayInfo struct {
	ID         string `json:"id"`
	Index      int    `json:"index"`
	Alias      string `json:"alias,omitempty"`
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

type DisplayFeatureProbe struct {
	Supported bool   `json:"supported"`
	Current   uint32 `json:"current,omitempty"`
	Maximum   uint32 `json:"maximum,omitempty"`
	Message   string `json:"message,omitempty"`
}

type DisplayCapabilities struct {
	TargetID         string              `json:"targetId"`
	DisplayIndex     int                 `json:"displayIndex,omitempty"`
	DisplayName      string              `json:"displayName,omitempty"`
	PhysicalMonitors int                 `json:"physicalMonitors,omitempty"`
	Supported        bool                `json:"supported"`
	Brightness       DisplayFeatureProbe `json:"brightness"`
	Contrast         DisplayFeatureProbe `json:"contrast"`
	InputSource      DisplayFeatureProbe `json:"inputSource"`
	Volume           DisplayFeatureProbe `json:"volume"`
	Power            DisplayFeatureProbe `json:"power"`
	Message          string              `json:"message,omitempty"`
}

type ScreenPreview struct {
	ContentType string
	Data        []byte
}

type DisplayCapabilityProbe interface {
	DisplayCapabilities(ctx context.Context, target string) (DisplayCapabilities, error)
}

// WindowTargetExecutor lets the app keep controlling a media window after the
// desktop shell or Host Console takes foreground focus.
type WindowTargetExecutor interface {
	FocusWindow(ctx context.Context, window ForegroundWindowInfo) error
	MoveWindowToDisplay(ctx context.Context, window ForegroundWindowInfo, target string) error
}

type MediaSessionInfo struct {
	ID              string  `json:"id"`
	AppID           string  `json:"appId"`
	Title           string  `json:"title,omitempty"`
	Artist          string  `json:"artist,omitempty"`
	AlbumTitle      string  `json:"albumTitle,omitempty"`
	Status          string  `json:"status,omitempty"`
	PositionSeconds float64 `json:"positionSeconds,omitempty"`
	DurationSeconds float64 `json:"durationSeconds,omitempty"`
	CanPlay         bool    `json:"canPlay,omitempty"`
	CanPause        bool    `json:"canPause,omitempty"`
	CanStop         bool    `json:"canStop,omitempty"`
	CanNext         bool    `json:"canNext,omitempty"`
	CanPrevious     bool    `json:"canPrevious,omitempty"`
	Active          bool    `json:"active,omitempty"`
	VolumeAvailable bool    `json:"volumeAvailable,omitempty"`
	Volume          float64 `json:"volume,omitempty"`
	Muted           bool    `json:"muted,omitempty"`
	AudioProcess    string  `json:"audioProcess,omitempty"`
}

type MediaSessionExecutor interface {
	MediaSessions(ctx context.Context) ([]MediaSessionInfo, error)
	ControlMediaSession(ctx context.Context, sessionID, action string) error
}

type MediaSessionVolumeExecutor interface {
	ControlMediaSessionVolume(ctx context.Context, sessionID, action string, value float64) error
}

type ForegroundWindowInfo struct {
	Title        string `json:"title"`
	Process      string `json:"process,omitempty"`
	ClassName    string `json:"className,omitempty"`
	PID          uint32 `json:"pid,omitempty"`
	X            int    `json:"x,omitempty"`
	Y            int    `json:"y,omitempty"`
	Width        int    `json:"width,omitempty"`
	Height       int    `json:"height,omitempty"`
	DisplayID    string `json:"displayId,omitempty"`
	DisplayIndex int    `json:"displayIndex,omitempty"`
	DisplayName  string `json:"displayName,omitempty"`
}

type Executor interface {
	Name() string
	Displays(ctx context.Context) ([]DisplayInfo, error)
	ScreenPreview(ctx context.Context, displayID string) (ScreenPreview, error)
	ForegroundWindow(ctx context.Context) (ForegroundWindowInfo, error)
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
