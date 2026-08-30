package control

import (
	"context"
	"errors"

	"caatv/internal/store"
)

type CastWindowCleanupError struct {
	Err error
}

func (e *CastWindowCleanupError) Error() string {
	if e == nil || e.Err == nil {
		return "cast window cleanup failed"
	}
	return e.Err.Error()
}

func (e *CastWindowCleanupError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func IsCastWindowCleanupError(err error) bool {
	var cleanupError *CastWindowCleanupError
	return errors.As(err, &cleanupError)
}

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

// CastReceiverCloser is implemented by executors that own a dedicated cast
// receiver process. It must only close the CAATV-owned receiver and must not
// affect the user's regular browser windows.
type CastReceiverCloser interface {
	CloseCastReceiver(ctx context.Context) error
}

// CastStartupCleaner removes CAATV-owned browser profiles left behind by a
// prior service crash before a new receiver can claim the display.
type CastStartupCleaner interface {
	CleanupStaleCastProfiles(ctx context.Context) error
}

// CastExternalPresenter opens and repositions the real browser window used for
// page-mode casts.
type CastExternalPresenter interface {
	OpenCastExternal(ctx context.Context, targetURL, displayID string) error
	PresentCastExternal(ctx context.Context, displayID string) error
	CloseCastExternal(ctx context.Context) error
}

// CastExternalPresentationVerifier verifies that the owned page window remains
// visible on its selected display.
type CastExternalPresentationVerifier interface {
	VerifyCastExternalPresentation(ctx context.Context, displayID string) error
}

// CastExternalInputBinding is an exact, point-in-time identity for the page
// window protected by the Windows input guard.
type CastExternalInputBinding struct {
	ProfilePath            string `json:"profilePath"`
	ExecutablePath         string `json:"executablePath"`
	ProcessID              uint32 `json:"processId"`
	ProcessCreatedFileTime uint64 `json:"processCreatedFileTime"`
	WindowHandle           uint64 `json:"windowHandle"`
	WindowX                int    `json:"windowX"`
	WindowY                int    `json:"windowY"`
	WindowWidth            int    `json:"windowWidth"`
	WindowHeight           int    `json:"windowHeight"`
}

type CastExternalInputBindingReporter interface {
	CurrentCastExternalInputBinding(ctx context.Context) (CastExternalInputBinding, error)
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
	CanSeek         bool    `json:"canSeek,omitempty"`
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

// MediaSessionPositionExecutor changes one system media session to an absolute
// playback position without depending on whichever window currently has focus.
type MediaSessionPositionExecutor interface {
	ControlMediaSessionPosition(ctx context.Context, sessionID string, seconds float64) error
}

// AudioDeviceInfo describes a Windows render endpoint that can receive audio.
// ID is the stable MMDevice endpoint ID used by Windows; MPVDevice is the
// corresponding mpv --audio-device value when one can be derived.
type AudioDeviceInfo struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	MPVDevice      string `json:"mpvDevice,omitempty"`
	Default        bool   `json:"default,omitempty"`
	Communications bool   `json:"communications,omitempty"`
}

// AudioApplicationInfo represents an active Windows audio session. Windows
// persists output routing by process, so ProcessID is the routing target while
// DeviceID identifies the endpoint currently carrying the session.
type AudioApplicationInfo struct {
	ProcessID     uint32  `json:"processId"`
	ProcessName   string  `json:"processName"`
	DisplayName   string  `json:"displayName,omitempty"`
	DeviceID      string  `json:"deviceId,omitempty"`
	DeviceName    string  `json:"deviceName,omitempty"`
	RouteDeviceID string  `json:"routeDeviceId,omitempty"`
	Volume        float64 `json:"volume"`
	Muted         bool    `json:"muted,omitempty"`
}

type AudioRoutingSnapshot struct {
	Available    bool                   `json:"available"`
	Policy       string                 `json:"policy,omitempty"`
	Devices      []AudioDeviceInfo      `json:"devices"`
	Applications []AudioApplicationInfo `json:"applications"`
	Status       string                 `json:"status"`
}

// AudioRoutingExecutor is optional because per-application output routing is a
// Windows capability. RouteAudioApplication accepts an empty device ID to
// restore the application's system-default output.
type AudioRoutingExecutor interface {
	AudioRouting(ctx context.Context) (AudioRoutingSnapshot, error)
	RouteAudioApplication(ctx context.Context, processID uint32, deviceID string) error
}

// RunningApplicationInfo describes a user-facing Windows application with at
// least one visible top-level window. Background services are deliberately not
// exposed as task-manager targets.
type RunningApplicationInfo struct {
	ProcessID       uint32   `json:"processId"`
	ProcessName     string   `json:"processName"`
	Title           string   `json:"title"`
	WindowTitles    []string `json:"windowTitles,omitempty"`
	WindowCount     int      `json:"windowCount"`
	Protected       bool     `json:"protected,omitempty"`
	ProtectedReason string   `json:"protectedReason,omitempty"`
}

// ApplicationManagerExecutor is optional because application enumeration and
// WM_CLOSE / TerminateProcess are Windows capabilities. expectedProcessName is
// checked immediately before the action to reduce PID-reuse risk.
type ApplicationManagerExecutor interface {
	RunningApplications(ctx context.Context) ([]RunningApplicationInfo, error)
	ControlApplication(ctx context.Context, processID uint32, expectedProcessName, action string) error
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
