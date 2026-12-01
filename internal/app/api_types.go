package app

import (
	"caatv/internal/control"
	"caatv/internal/store"
	"time"
)

const authCookieName = "caatv_token"

const (
	androidAppDownloadPath = "downloads/CAATV-Mobile-0.2.3-debug.apk"
	androidAppFilename     = "CAATV-Mobile-0.2.3-debug.apk"
)

type Event struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

// AutomaticAction is a compact, user-facing explanation of a playback rule
// that CAATV applied (or tried to apply). It is intentionally separate from
// the verbose host event log so every controller can explain unexpected
// movement, fullscreen, speed, and caption changes without exposing logs.
type AutomaticAction struct {
	ID      string    `json:"id"`
	At      time.Time `json:"at"`
	Site    string    `json:"site"`
	Label   string    `json:"label"`
	PageID  string    `json:"pageId,omitempty"`
	Title   string    `json:"title,omitempty"`
	Reason  string    `json:"reason"`
	Effects []string  `json:"effects"`
	Error   string    `json:"error,omitempty"`
	CanUndo bool      `json:"canUndo,omitempty"`
	Undone  bool      `json:"undone,omitempty"`
}

type LogSnapshot struct {
	Path  string   `json:"path"`
	Lines []string `json:"lines"`
}

type ControlTakeoverInfo struct {
	Active            bool      `json:"active"`
	ID                string    `json:"id,omitempty"`
	RequesterLabel    string    `json:"requesterLabel,omitempty"`
	CurrentController string    `json:"currentController,omitempty"`
	RequestedAt       time.Time `json:"requestedAt,omitempty"`
	ExpiresAt         time.Time `json:"expiresAt,omitempty"`
}

type SceneSuggestion struct {
	ID         string `json:"id"`
	Label      string `json:"label"`
	Hint       string `json:"hint"`
	Tab        string `json:"tab"`
	Group      string `json:"group,omitempty"`
	Confidence string `json:"confidence"`
}

type CurrentPlaybackInfo struct {
	Window control.ForegroundWindowInfo `json:"window"`
	SeenAt time.Time                    `json:"seenAt"`
	Kind   string                       `json:"kind"`
}

const mediaGroupDuckedVolume = 0.15

type mediaGroupAudioRestore struct {
	SessionID      string
	AudioKey       string
	OriginalVolume float64
	DuckedVolume   float64
}

// MediaGroupState is shared by every controller. Restore counts only include
// changes made by CAATV, never sources the user had already paused or lowered.
type MediaGroupState struct {
	RestoreCount       int    `json:"restoreCount"`
	AudioRestoreCount  int    `json:"audioRestoreCount"`
	AudioFocusTargetID string `json:"audioFocusTargetId,omitempty"`
}

type bootstrapResponse struct {
	HostID              string                           `json:"hostId"`
	DeviceName          string                           `json:"deviceName"`
	Executor            string                           `json:"executor"`
	Platform            string                           `json:"platform"`
	PairCode            string                           `json:"pairCode"`
	PairURL             string                           `json:"pairURL"`
	PrimaryURL          string                           `json:"primaryURL"`
	URLs                []string                         `json:"urls"`
	Paired              bool                             `json:"paired"`
	DeviceLabel         string                           `json:"deviceLabel,omitempty"`
	CanControl          bool                             `json:"canControl"`
	ControllerLabel     string                           `json:"controllerLabel,omitempty"`
	ControlTakeover     *ControlTakeoverInfo             `json:"controlTakeover,omitempty"`
	TrustedLAN          bool                             `json:"trustedLAN"`
	RequiresPairCode    bool                             `json:"requiresPairCode"`
	Launchers           []store.Launcher                 `json:"launchers"`
	TVProfiles          []store.TVProfile                `json:"tvProfiles"`
	Macros              []store.Macro                    `json:"macros"`
	WakeTargets         []store.WakeTarget               `json:"wakeTargets"`
	WakeAdapters        []WakeAdapter                    `json:"wakeAdapters"`
	Files               []SharedFile                     `json:"files"`
	Displays            []control.DisplayInfo            `json:"displays"`
	DisplayError        string                           `json:"displayError,omitempty"`
	ForegroundWindow    control.ForegroundWindowInfo     `json:"foregroundWindow,omitempty"`
	CurrentPlayback     *CurrentPlaybackInfo             `json:"currentPlayback,omitempty"`
	MediaSessions       []control.MediaSessionInfo       `json:"mediaSessions,omitempty"`
	MediaSessionError   string                           `json:"mediaSessionError,omitempty"`
	MediaGroup          MediaGroupState                  `json:"mediaGroup"`
	AudioRouting        control.AudioRoutingSnapshot     `json:"audioRouting"`
	AudioRoutingError   string                           `json:"audioRoutingError,omitempty"`
	RunningApplications []control.RunningApplicationInfo `json:"runningApplications"`
	ApplicationError    string                           `json:"applicationError,omitempty"`
	SceneSuggestion     *SceneSuggestion                 `json:"sceneSuggestion,omitempty"`
	ForegroundError     string                           `json:"foregroundError,omitempty"`
	NoopDescription     string                           `json:"noopDescription,omitempty"`
	HostConsoleURL      string                           `json:"hostConsoleURL"`
	SupportsHaptics     bool                             `json:"supportsHaptics"`
	DefaultTouchMode    string                           `json:"defaultTouchMode"`
	ScheduledShutdown   ScheduledShutdownInfo            `json:"scheduledShutdown"`
	PlaybackTimer       PlaybackTimerInfo                `json:"playbackTimer"`
	Cast                CastStatus                       `json:"cast"`
	CastQueue           CastQueueResponse                `json:"castQueue"`
	CastHistory         []store.CastHistoryItem          `json:"castHistory"`
	CastFavorites       []store.CastFavoriteItem         `json:"castFavorites"`
	BrowserSource       *BrowserSource                   `json:"browserSource,omitempty"`
	BrowserSources      []BrowserSource                  `json:"browserSources,omitempty"`
	PlaybackRules       []store.PlaybackRule             `json:"playbackRules,omitempty"`
	AutomaticActions    []AutomaticAction                `json:"automaticActions,omitempty"`
	CastCompatibility   CastCompatibilityInfo            `json:"castCompatibility"`
	Discovery           DiscoveryInfo                    `json:"discovery"`
}

type hostResponse struct {
	BrowserHelperToken  string                           `json:"browserHelperToken,omitempty"`
	HostID              string                           `json:"hostId"`
	DeviceName          string                           `json:"deviceName"`
	Executor            string                           `json:"executor"`
	Platform            string                           `json:"platform"`
	PairCode            string                           `json:"pairCode"`
	PairURL             string                           `json:"pairURL"`
	QRCodeURL           string                           `json:"qrCodeURL"`
	PrimaryURL          string                           `json:"primaryURL"`
	URLs                []string                         `json:"urls"`
	ActiveController    string                           `json:"activeController,omitempty"`
	ControlTakeover     *ControlTakeoverInfo             `json:"controlTakeover,omitempty"`
	TrustedLAN          bool                             `json:"trustedLAN"`
	RequiresPairCode    bool                             `json:"requiresPairCode"`
	PairedDevices       []store.PairedDevice             `json:"pairedDevices"`
	Launchers           []store.Launcher                 `json:"launchers"`
	TVProfiles          []store.TVProfile                `json:"tvProfiles"`
	Macros              []store.Macro                    `json:"macros"`
	WakeTargets         []store.WakeTarget               `json:"wakeTargets"`
	WakeAdapters        []WakeAdapter                    `json:"wakeAdapters"`
	Files               []SharedFile                     `json:"files"`
	Displays            []control.DisplayInfo            `json:"displays"`
	DisplayError        string                           `json:"displayError,omitempty"`
	ForegroundWindow    control.ForegroundWindowInfo     `json:"foregroundWindow,omitempty"`
	CurrentPlayback     *CurrentPlaybackInfo             `json:"currentPlayback,omitempty"`
	MediaSessions       []control.MediaSessionInfo       `json:"mediaSessions,omitempty"`
	MediaSessionError   string                           `json:"mediaSessionError,omitempty"`
	MediaGroup          MediaGroupState                  `json:"mediaGroup"`
	AudioRouting        control.AudioRoutingSnapshot     `json:"audioRouting"`
	AudioRoutingError   string                           `json:"audioRoutingError,omitempty"`
	RunningApplications []control.RunningApplicationInfo `json:"runningApplications"`
	ApplicationError    string                           `json:"applicationError,omitempty"`
	SceneSuggestion     *SceneSuggestion                 `json:"sceneSuggestion,omitempty"`
	ForegroundError     string                           `json:"foregroundError,omitempty"`
	Events              []Event                          `json:"events"`
	ScheduledShutdown   ScheduledShutdownInfo            `json:"scheduledShutdown"`
	PlaybackTimer       PlaybackTimerInfo                `json:"playbackTimer"`
	Cast                CastStatus                       `json:"cast"`
	CastQueue           CastQueueResponse                `json:"castQueue"`
	CastHistory         []store.CastHistoryItem          `json:"castHistory"`
	CastFavorites       []store.CastFavoriteItem         `json:"castFavorites"`
	BrowserSource       *BrowserSource                   `json:"browserSource,omitempty"`
	BrowserSources      []BrowserSource                  `json:"browserSources,omitempty"`
	PlaybackRules       []store.PlaybackRule             `json:"playbackRules,omitempty"`
	AutomaticActions    []AutomaticAction                `json:"automaticActions,omitempty"`
	CastCompatibility   CastCompatibilityInfo            `json:"castCompatibility"`
	Discovery           DiscoveryInfo                    `json:"discovery"`
}

// desktopShellResponse is intentionally smaller than hostResponse. The Tauri
// window only needs enough information to explain the local receiver and
// desktop lifecycle; detailed computer controls remain in the Host tool.
type desktopShellResponse struct {
	DeviceName       string                      `json:"deviceName"`
	Platform         string                      `json:"platform"`
	PairCode         string                      `json:"pairCode"`
	PairURL          string                      `json:"pairURL"`
	PairQRPNG        []byte                      `json:"pairQRPNG,omitempty"`
	PrimaryURL       string                      `json:"primaryURL"`
	URLs             []string                    `json:"urls"`
	ActiveController string                      `json:"activeController,omitempty"`
	PairedDevices    []store.PairedDevice        `json:"pairedDevices"`
	Cast             CastStatus                  `json:"cast"`
	CastQueue        desktopShellQueueStatus     `json:"castQueue"`
	Receiver         desktopShellReceiverStatus  `json:"receiver"`
	Discovery        desktopShellDiscoveryStatus `json:"discovery"`
	Events           []Event                     `json:"events"`
}

type desktopShellQueueStatus struct {
	Count     int    `json:"count"`
	Max       int    `json:"max"`
	Persisted bool   `json:"persisted"`
	ModeLabel string `json:"modeLabel"`
}

type desktopShellReceiverStatus struct {
	DLNAAvailable  bool      `json:"dlnaAvailable"`
	DIALAvailable  bool      `json:"dialAvailable"`
	Status         string    `json:"status"`
	FCastAvailable bool      `json:"fcastAvailable"`
	FCastStatus    string    `json:"fcastStatus"`
	FCastPort      int       `json:"fcastPort"`
	FCastClients   int       `json:"fcastClients"`
	MPV            MPVStatus `json:"mpv"`
}

type desktopShellDiscoveryStatus struct {
	Available bool   `json:"available"`
	Status    string `json:"status"`
	Count     int    `json:"count"`
}

type CastCompatibilityInfo struct {
	SSDPAvailable          bool                  `json:"ssdpAvailable"`
	DIALAvailable          bool                  `json:"dialAvailable"`
	Status                 string                `json:"status"`
	UUID                   string                `json:"uuid"`
	DLNADescriptionURL     string                `json:"dlnaDescriptionURL"`
	DIALDescriptionURL     string                `json:"dialDescriptionURL"`
	DIALApplicationURL     string                `json:"dialApplicationURL"`
	DIALAppURL             string                `json:"dialAppURL"`
	Services               []string              `json:"services"`
	Routes                 []CastRouteInfo       `json:"routes"`
	EventSubscribers       int                   `json:"eventSubscribers"`
	LastSSDPSearch         *SSDPSearchInfo       `json:"lastSSDPSearch,omitempty"`
	RecentSSDPSearches     []SSDPSearchInfo      `json:"recentSSDPSearches,omitempty"`
	LastDLNAHTTPRequest    *DLNAHTTPRequestInfo  `json:"lastDLNAHTTPRequest,omitempty"`
	RecentDLNAHTTPRequests []DLNAHTTPRequestInfo `json:"recentDLNAHTTPRequests,omitempty"`
	LastSSDPAnnounce       *SSDPAnnounceInfo     `json:"lastSSDPAnnounce,omitempty"`
	FCastAvailable         bool                  `json:"fcastAvailable"`
	FCastStatus            string                `json:"fcastStatus"`
	FCastPort              int                   `json:"fcastPort"`
	FCastClients           int                   `json:"fcastClients"`
	MPV                    MPVStatus             `json:"mpv"`
}

type CastRouteInfo struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Status   string `json:"status"`
	UseCase  string `json:"useCase"`
	Boundary string `json:"boundary"`
}

type SSDPSearchInfo struct {
	At                time.Time `json:"at"`
	RemoteAddr        string    `json:"remoteAddr,omitempty"`
	Local             bool      `json:"local,omitempty"`
	ST                string    `json:"st"`
	MAN               string    `json:"man,omitempty"`
	MX                string    `json:"mx,omitempty"`
	UserAgent         string    `json:"userAgent,omitempty"`
	Matched           bool      `json:"matched"`
	Responses         int       `json:"responses"`
	ResponseErrors    int       `json:"responseErrors,omitempty"`
	LocationURL       string    `json:"locationURL,omitempty"`
	ResponseLocations []string  `json:"responseLocations,omitempty"`
}

type DLNAHTTPRequestInfo struct {
	At         time.Time `json:"at"`
	RemoteAddr string    `json:"remoteAddr,omitempty"`
	Local      bool      `json:"local,omitempty"`
	Method     string    `json:"method"`
	Path       string    `json:"path"`
	Action     string    `json:"action,omitempty"`
	UserAgent  string    `json:"userAgent,omitempty"`
}

type SSDPAnnounceInfo struct {
	At      time.Time `json:"at"`
	Actor   string    `json:"actor,omitempty"`
	Targets int       `json:"targets"`
}

type DiscoveryInfo struct {
	Available bool              `json:"available"`
	Status    string            `json:"status"`
	Devices   []DiscoveryDevice `json:"devices"`
}

type DiscoveryDevice struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Hostname   string    `json:"hostname,omitempty"`
	Address    string    `json:"address,omitempty"`
	Port       int       `json:"port,omitempty"`
	PrimaryURL string    `json:"primaryURL,omitempty"`
	URLs       []string  `json:"urls,omitempty"`
	Source     string    `json:"source"`
	LastSeen   time.Time `json:"lastSeen"`
}

type WakeAdapter struct {
	Name      string `json:"name"`
	MAC       string `json:"mac"`
	Address   string `json:"address,omitempty"`
	Broadcast string `json:"broadcast,omitempty"`
}

type ScheduledShutdownInfo struct {
	Active      bool      `json:"active"`
	Action      string    `json:"action,omitempty"`
	Label       string    `json:"label,omitempty"`
	Seconds     int       `json:"seconds,omitempty"`
	ScheduledAt time.Time `json:"scheduledAt,omitempty"`
	ShutdownAt  time.Time `json:"shutdownAt,omitempty"`
}

type pairRequest struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

type trustedLANRequest struct {
	Enabled bool `json:"enabled"`
}

type takeoverRespondRequest struct {
	ID      string `json:"id"`
	Approve bool   `json:"approve"`
}

type macroDeleteRequest struct {
	ID string `json:"id"`
}

type launcherDeleteRequest struct {
	ID string `json:"id"`
}

type launcherReorderRequest struct {
	IDs []string `json:"ids"`
}

type pairedDeviceUpdateRequest struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type pairedDeviceDeleteRequest struct {
	ID string `json:"id"`
}

type wakeTargetDeleteRequest struct {
	ID string `json:"id"`
}

type wakeRequest struct {
	TargetID  string `json:"targetId"`
	MAC       string `json:"mac"`
	Broadcast string `json:"broadcast"`
	Port      int    `json:"port"`
	Name      string `json:"name"`
}

type displayAliasRequest struct {
	TargetID string `json:"targetId"`
	Alias    string `json:"alias"`
}

type fileDeleteRequest struct {
	ID string `json:"id"`
}

type fileDeleteBatchRequest struct {
	IDs []string `json:"ids"`
}

type fileMoveBatchRequest struct {
	IDs    []string `json:"ids"`
	Folder string   `json:"folder"`
}

type fileDownloadBatchRequest struct {
	IDs []string `json:"ids"`
}

type fileRenameRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type pairResponse struct {
	Token string `json:"token"`
	Label string `json:"label"`
}

type actionRequest struct {
	Type      string   `json:"type"`
	Action    string   `json:"action"`
	Key       string   `json:"key,omitempty"`
	Modifiers []string `json:"modifiers,omitempty"`
	Text      string   `json:"text,omitempty"`
	Effect    string   `json:"effect,omitempty"`
	TargetID  string   `json:"targetId,omitempty"`
	Value     float64  `json:"value,omitempty"`
	Confirm   bool     `json:"confirm,omitempty"`
	DX        float64  `json:"dx,omitempty"`
	DY        float64  `json:"dy,omitempty"`
	Delta     int      `json:"delta,omitempty"`
	Button    string   `json:"button,omitempty"`
}

type wsMessage struct {
	Type   string  `json:"type"`
	DX     float64 `json:"dx,omitempty"`
	DY     float64 `json:"dy,omitempty"`
	Delta  int     `json:"delta,omitempty"`
	Button string  `json:"button,omitempty"`
}
