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

// CastReceiverPresenter is implemented by executors that can target the
// dedicated cast receiver window instead of moving whichever app happens to be
// in the foreground.
type CastReceiverPresenter interface {
	PresentCastReceiver(ctx context.Context, displayID string) error
}

// CastReceiverPresentationVerifier checks that the exact CAATV-owned media
// receiver window is still visible, non-minimized, and occupying the selected
// display. Verification must not move or focus a healthy window; the caller
// invokes PresentCastReceiver only when this check fails.
type CastReceiverPresentationVerifier interface {
	VerifyCastReceiverPresentation(ctx context.Context, displayID string) error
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
// page-mode casts. It keeps the page content, rather than only the receiver
// status window, on the display selected from the phone.
type CastExternalPresenter interface {
	OpenCastExternal(ctx context.Context, targetURL, displayID string) error
	PresentCastExternal(ctx context.Context, displayID string) error
	CloseCastExternal(ctx context.Context) error
}

// CastExternalPresentationVerifier checks the exact CAATV-owned page window
// after its initial presentation so minimize/move/close and display-topology
// changes cannot leave a healthy-looking cast with no visible picture.
type CastExternalPresentationVerifier interface {
	VerifyCastExternalPresentation(ctx context.Context, displayID string) error
}

// CastExternalInputBinding is an exact, point-in-time identity for the page
// window protected by the Windows input guard. ProcessCreatedFileTime is the
// native Windows process creation FILETIME token, not a wall-clock timestamp.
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

// CastExternalInputBindingReporter verifies and reports the exact page window
// currently protected by the input guard without injecting any user input.
type CastExternalInputBindingReporter interface {
	CurrentCastExternalInputBinding(ctx context.Context) (CastExternalInputBinding, error)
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
