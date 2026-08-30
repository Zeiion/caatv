package app

import (
	"archive/zip"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"math"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"caatv/internal/control"
	"caatv/internal/store"

	"github.com/gorilla/websocket"
	"github.com/skip2/go-qrcode"
)

type Options struct {
	Addr       string
	DeviceName string
	Store      *store.Store
	Executor   control.Executor
	Logger     *log.Logger
	Assets     fs.FS
}

const authCookieName = "caatv_token"

const (
	androidAppDownloadPath = "downloads/CAATV-Mobile-0.2.1-debug.apk"
	androidAppFilename     = "CAATV-Mobile-0.2.1-debug.apk"
)

type App struct {
	deviceName string
	store      *store.Store
	executor   control.Executor
	logger     *log.Logger
	staticFS   fs.FS
	addr       string
	urls       []string
	primaryURL string

	upgrader websocket.Upgrader

	pairMu   sync.RWMutex
	pairCode string

	controlMu         sync.RWMutex
	activeToken       string
	activeLabel       string
	activeConnCount   map[string]int
	activeLabels      map[string]string
	controlSwitching  bool
	controlWSSessions map[string]map[*wsControlSession]struct{}
	takeoverRequest   *controlTakeoverRequest

	eventMu                sync.Mutex
	events                 []Event
	automaticActionMu      sync.RWMutex
	automaticActions       []AutomaticAction
	playbackMu             sync.RWMutex
	currentPlayback        *CurrentPlaybackInfo
	playbackTimerMu        sync.Mutex
	playbackTimer          *time.Timer
	playbackTimerSeq       uint64
	playbackTimerState     PlaybackTimerInfo
	playbackTimerTarget    playbackTimerTarget
	mediaSessionMu         sync.Mutex
	mediaSessions          []control.MediaSessionInfo
	mediaSessionError      string
	mediaSessionsUpdated   time.Time
	mediaSessionsFetching  bool
	mediaSessionGeneration uint64
	mediaGroupActionMu     sync.Mutex
	mediaGroupMu           sync.Mutex
	mediaGroupPaused       map[string]struct{}
	mediaGroupDucked       map[string]mediaGroupAudioRestore
	mediaGroupAudioTarget  string
	audioRoutingMu         sync.Mutex
	audioRouting           control.AudioRoutingSnapshot
	audioRoutingError      string
	audioRoutingUpdated    time.Time
	audioRoutingFetching   bool
	applicationMu          sync.Mutex
	runningApplications    []control.RunningApplicationInfo
	applicationError       string
	applicationsUpdated    time.Time
	applicationsFetching   bool

	shutdownMu        sync.Mutex
	scheduledShutdown ScheduledShutdownInfo

	castOpMu                        sync.Mutex
	castMu                          sync.RWMutex
	castPlaybackModeMu              sync.Mutex
	castSession                     CastStatus
	castQueue                       []CastQueueItem
	castBackStack                   []CastQueueItem
	castQueueRevision               uint64
	castQueueLastChange             *CastQueueChange
	castQueueUndo                   *castQueueUndoState
	castQueuePersisted              bool
	castQueuePlaybackMode           string
	castPlaybackModeActor           string
	castPlaybackModeChangedAt       time.Time
	castReceiverRelaunchAt          time.Time
	castReceiverUnhealthySince      time.Time
	castReceiverUnhealthyStatus     string
	castPageCleanupPending          bool
	castReceiverCleanupPending      bool
	castReceiverReservation         string
	castNativeRestorePending        bool
	castAcceptanceBrowserLeaseToken string
	castAcceptanceBrowserLeaseUntil time.Time
	castPrepared                    preparedCastStart
	castRecoveryTimer               *time.Timer
	nvaHTTPClient                   *http.Client
	mpv                             *mpvBackend
	browserMu                       sync.RWMutex
	browserSource                   BrowserSource
	browserSources                  map[string]BrowserSource
	browserCommand                  BrowserCommand
	browserAutomationMu             sync.Mutex
	browserAutomationState          map[string]string
	browserRuleOverrides            map[string]browserPlaybackRuleOverride
	browserAudioFocusMu             sync.Mutex
	browserAudioFocus               browserAudioFocusRuntime
	browserAudioSuppressions        map[string]string
	dlnaUUID                        string
	dialUUID                        string

	renderingMu     sync.Mutex
	renderingVolume int
	renderingMuted  bool

	dlnaEventMu            sync.Mutex
	dlnaEventSubscriptions map[string]dlnaEventSubscription

	done                   chan struct{}
	closeOnce              sync.Once
	dlnaMu                 sync.Mutex
	dlnaStatus             string
	dlnaLastSearch         *SSDPSearchInfo
	dlnaRecentSearches     []SSDPSearchInfo
	dlnaLastHTTPRequest    *DLNAHTTPRequestInfo
	dlnaRecentHTTPRequests []DLNAHTTPRequestInfo
	dlnaLastAnnounce       *SSDPAnnounceInfo
	dlnaConn               ssdpPacketConn
	dlnaGroup              *net.UDPAddr

	mdnsMu      sync.RWMutex
	mdnsID      string
	mdnsStatus  string
	mdnsConn    *net.UDPConn
	mdnsDevices map[string]DiscoveryDevice

	fcastMu       sync.RWMutex
	fcastStatus   string
	fcastListener net.Listener
	fcastSessions map[*fcastSession]struct{}
	fcastPlayData *fcastPlayMessage
	fcastContent  fcastContent
	fcastUpdate   chan struct{}
}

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

type controlTakeoverRequest struct {
	ID           string
	Token        string
	Label        string
	CurrentLabel string
	RequestedAt  time.Time
	ExpiresAt    time.Time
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

type wsControlSession struct {
	mu      sync.Mutex
	conn    *websocket.Conn
	revoked bool
	pressed map[string]struct{}
}

func newWSControlSession(conn *websocket.Conn) *wsControlSession {
	return &wsControlSession{conn: conn, pressed: map[string]struct{}{}}
}

func New(opts Options) (*App, error) {
	if opts.Store == nil {
		return nil, errors.New("store is required")
	}
	if opts.Executor == nil {
		return nil, errors.New("executor is required")
	}
	if opts.Logger == nil {
		return nil, errors.New("logger is required")
	}

	staticFS, err := fs.Sub(opts.Assets, "static")
	if err != nil {
		return nil, fmt.Errorf("static fs: %w", err)
	}

	urls := discoverURLs(opts.Addr)
	primary := "http://127.0.0.1:4545"
	if len(urls) > 0 {
		primary = urls[0]
	}

	app := &App{
		deviceName: opts.DeviceName,
		store:      opts.Store,
		executor:   opts.Executor,
		logger:     opts.Logger,
		staticFS:   staticFS,
		addr:       opts.Addr,
		urls:       urls,
		primaryURL: primary,
		pairCode:   randomPairCode(),
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		activeConnCount:          map[string]int{},
		activeLabels:             map[string]string{},
		controlWSSessions:        map[string]map[*wsControlSession]struct{}{},
		mediaGroupPaused:         map[string]struct{}{},
		mediaGroupDucked:         map[string]mediaGroupAudioRestore{},
		browserSources:           map[string]BrowserSource{},
		browserAutomationState:   map[string]string{},
		browserRuleOverrides:     map[string]browserPlaybackRuleOverride{},
		browserAudioSuppressions: map[string]string{},
		renderingVolume:          50,
		dlnaEventSubscriptions:   map[string]dlnaEventSubscription{},
		done:                     make(chan struct{}),
		dlnaStatus:               "未启动",
		mdnsDevices:              map[string]DiscoveryDevice{},
		mdnsStatus:               "未启动",
		fcastStatus:              "未启动",
		fcastSessions:            map[*fcastSession]struct{}{},
		fcastUpdate:              make(chan struct{}, 1),
		castQueuePersisted:       true,
		castQueuePlaybackMode:    opts.Store.CastQueuePlaybackMode(),
		nvaHTTPClient:            http.DefaultClient,
	}
	app.mpv = newMPVBackend(app)
	app.dlnaUUID = stableDLNAUUID(app.deviceName, app.primaryURL)
	app.dialUUID = stableDIALUUID(app.deviceName, app.primaryURL)
	app.mdnsID = stableMDNSID(app.deviceName, app.primaryURL)
	app.cleanupStaleCastProfilesOnStartup()
	app.logEvent("服务启动，主机名 %s，执行器 %s", opts.DeviceName, opts.Executor.Name())
	app.restorePersistedCastQueue(opts.Store.CastQueue())
	app.startDLNAResponder()
	app.startMDNSResponder()
	app.startFCastReceiver(":46899")
	app.startCastReceiverWatchdog()
	app.startPlaybackObserver()
	app.startBrowserAudioFocusWatchdog()
	return app, nil
}

func (a *App) cleanupStaleCastProfilesOnStartup() {
	cleaner, ok := a.executor.(control.CastStartupCleaner)
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 16*time.Second)
	defer cancel()
	if err := cleaner.CleanupStaleCastProfiles(ctx); err != nil {
		a.logger.Printf("startup cast profile cleanup failed: %v", err)
	}
}

func (a *App) Close() {
	a.closeOnce.Do(func() {
		a.rememberCastProgress(a.currentCastStatus(), false, true)
		a.restoreBrowserAudioFocusOnClose()
		close(a.done)
		a.castMu.Lock()
		a.persistCastQueueLocked()
		a.stopCastRecoveryTimerLocked()
		a.castMu.Unlock()
		a.stopPlaybackTimer()
		a.closeFCastReceiver()
		if a.mpv != nil {
			a.mpv.Close()
		}

		a.dlnaMu.Lock()
		dlnaConn := a.dlnaConn
		dlnaGroup := a.dlnaGroup
		a.dlnaConn = nil
		a.dlnaGroup = nil
		if dlnaConn != nil {
			a.dlnaStatus = "DLNA / DIAL SSDP 已停止"
		}
		a.dlnaMu.Unlock()
		if dlnaConn != nil {
			if dlnaGroup != nil {
				a.sendSSDPByebye(dlnaConn, dlnaGroup)
			}
			_ = dlnaConn.Close()
		}

		a.mdnsMu.Lock()
		mdnsConn := a.mdnsConn
		a.mdnsConn = nil
		if a.mdnsStatus == "Bonjour 已启动" {
			a.mdnsStatus = "Bonjour 已停止"
		}
		a.mdnsMu.Unlock()
		if mdnsConn != nil {
			a.sendMDNSGoodbye(mdnsConn)
			_ = mdnsConn.Close()
		}
		a.castOpMu.Lock()
		defer a.castOpMu.Unlock()
		var castCleanup sync.WaitGroup
		if presenter, ok := a.executor.(control.CastExternalPresenter); ok {
			castCleanup.Add(1)
			go func() {
				defer castCleanup.Done()
				if err := presenter.CloseCastExternal(context.Background()); err != nil {
					a.logger.Printf("cast page cleanup failed: %v", err)
				}
			}()
		}
		if closer, ok := a.executor.(control.CastReceiverCloser); ok {
			castCleanup.Add(1)
			go func() {
				defer castCleanup.Done()
				if err := closer.CloseCastReceiver(context.Background()); err != nil {
					a.logger.Printf("cast receiver cleanup failed: %v", err)
				}
			}()
		}
		castCleanup.Wait()
	})
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/bootstrap", a.handleBootstrap)
	mux.HandleFunc("/api/pair", a.handlePair)
	mux.HandleFunc("/api/pair/refresh", a.handleRefreshPairCode)
	mux.HandleFunc("/api/pair/qr.png", a.handleQRCode)
	mux.HandleFunc("/api/security/trusted-lan", a.handleTrustedLAN)
	mux.HandleFunc("/api/control/takeover/request", a.handleTakeoverRequest)
	mux.HandleFunc("/api/control/takeover/respond", a.handleTakeoverRespond)
	mux.HandleFunc("/api/discovery", a.handleDiscovery)
	mux.HandleFunc("/api/devices/rename", a.handlePairedDeviceRename)
	mux.HandleFunc("/api/devices/delete", a.handlePairedDeviceDelete)
	mux.HandleFunc("/api/launchers", a.handleLaunchers)
	mux.HandleFunc("/api/launchers/delete", a.handleLauncherDelete)
	mux.HandleFunc("/api/launchers/reorder", a.handleLauncherReorder)
	mux.HandleFunc("/api/macros", a.handleMacros)
	mux.HandleFunc("/api/macros/delete", a.handleMacroDelete)
	mux.HandleFunc("/api/wake/targets", a.handleWakeTargets)
	mux.HandleFunc("/api/wake/targets/delete", a.handleWakeTargetDelete)
	mux.HandleFunc("/api/wake/send", a.handleWakeSend)
	mux.HandleFunc("/api/files", a.handleFiles)
	mux.HandleFunc("/api/files/batch", a.handleFilesBatch)
	mux.HandleFunc("/api/files/rename", a.handleFileRename)
	mux.HandleFunc("/api/files/delete", a.handleFileDelete)
	mux.HandleFunc("/api/files/delete-batch", a.handleFileDeleteBatch)
	mux.HandleFunc("/api/files/move-batch", a.handleFileMoveBatch)
	mux.HandleFunc("/api/files/clear", a.handleFileClear)
	mux.HandleFunc("/api/files/download", a.handleFileDownload)
	mux.HandleFunc("/api/files/download-batch", a.handleFileDownloadBatch)
	mux.HandleFunc("/api/files/media", a.handleFileMedia)
	mux.HandleFunc("/api/preview", a.handlePreview)
	mux.HandleFunc("/api/displays/probe", a.handleDisplayProbe)
	mux.HandleFunc("/api/displays/control", a.handleDisplayControl)
	mux.HandleFunc("/api/displays/alias", a.handleDisplayAlias)
	mux.HandleFunc("/api/events", a.handleEvents)
	mux.HandleFunc("/api/logs", a.handleLogs)
	mux.HandleFunc("/api/diagnostics", a.handleDiagnostics)
	mux.HandleFunc("/api/config/backup", a.handleConfigBackup)
	mux.HandleFunc("/api/desktop-shell", a.handleDesktopShell)
	mux.HandleFunc("/api/host", a.handleHostInfo)
	mux.HandleFunc("/api/host/action", a.handleHostAction)
	mux.HandleFunc("/api/mobile/media", a.handleMobileMedia)
	mux.HandleFunc("/api/action", a.handleAction)
	mux.HandleFunc("/api/audio/routing", a.handleAudioRouting)
	mux.HandleFunc("/api/applications", a.handleApplications)
	mux.HandleFunc("/api/cast/status", a.handleCastStatus)
	mux.HandleFunc("/api/cast/probe", a.handleCastProbe)
	mux.HandleFunc("/api/cast/start", a.handleCastStart)
	mux.HandleFunc("/api/cast/queue", a.handleCastQueue)
	mux.HandleFunc("/api/cast/queue/remove", a.handleCastQueueRemove)
	mux.HandleFunc("/api/cast/queue/play", a.handleCastQueuePlay)
	mux.HandleFunc("/api/cast/queue/next", a.handleCastQueueNext)
	mux.HandleFunc("/api/cast/queue/reorder", a.handleCastQueueReorder)
	mux.HandleFunc("/api/cast/queue/move", a.handleCastQueueMove)
	mux.HandleFunc("/api/cast/queue/batch", a.handleCastQueueBatch)
	mux.HandleFunc("/api/cast/queue/shuffle", a.handleCastQueueShuffle)
	mux.HandleFunc("/api/cast/queue/undo", a.handleCastQueueUndo)
	mux.HandleFunc("/api/cast/queue/playback-mode", a.handleCastQueuePlaybackMode)
	mux.HandleFunc("/api/cast/queue/display", a.handleCastQueueDisplay)
	mux.HandleFunc("/api/cast/queue/clear", a.handleCastQueueClear)
	mux.HandleFunc("/api/cast/history/remove", a.handleCastHistoryRemove)
	mux.HandleFunc("/api/cast/history/clear", a.handleCastHistoryClear)
	mux.HandleFunc("/api/cast/history/display", a.handleCastHistoryDisplay)
	mux.HandleFunc("/api/cast/favorites/save", a.handleCastFavoriteSave)
	mux.HandleFunc("/api/cast/favorites/display", a.handleCastFavoriteDisplay)
	mux.HandleFunc("/api/cast/favorites/remove", a.handleCastFavoriteRemove)
	mux.HandleFunc("/api/cast/favorites/clear", a.handleCastFavoriteClear)
	mux.HandleFunc("/api/cast/control", a.handleCastControl)
	mux.HandleFunc("/api/cast/receiver", a.handleCastReceiverUpdate)
	mux.HandleFunc("/api/cast/acceptance/receiver", a.handleCastAcceptanceReceiverLease)
	mux.HandleFunc("/api/cast/browser-source", a.handleCastBrowserSource)
	mux.HandleFunc("/api/playback/rules", a.handlePlaybackRules)
	mux.HandleFunc("/api/playback/rules/session", a.handlePlaybackRuleSession)
	mux.HandleFunc("/api/playback/rules/automatic-action", a.handlePlaybackAutomaticAction)
	mux.HandleFunc("/api/cast/compatibility", a.handleCastCompatibilityInfo)
	mux.HandleFunc("/api/cast/compatibility/announce", a.handleCastCompatibilityAnnounce)
	mux.HandleFunc("/api/fcast/content/", a.handleFCastContent)
	mux.HandleFunc("/api/cast/stop", a.handleCastStop)
	mux.HandleFunc("/dlna/description.xml", a.handleDLNADescription)
	mux.HandleFunc("/dlna/icon.png", a.handleDLNAIcon)
	mux.HandleFunc("/dlna/icon-120.png", a.handleDLNAIcon)
	mux.HandleFunc("/dlna/avtransport.xml", a.handleDLNAAVTransportSCPD)
	mux.HandleFunc("/dlna/renderingcontrol.xml", a.handleDLNARenderingControlSCPD)
	mux.HandleFunc("/dlna/connectionmanager.xml", a.handleDLNAConnectionManagerSCPD)
	mux.HandleFunc("/dlna/x-ms-mediareceiverregistrar.xml", a.handleDLNAMediaReceiverRegistrarSCPD)
	mux.HandleFunc("/dlna/NirvanaControl.xml", a.handleNVASCPD)
	mux.HandleFunc("/dlna/control/avtransport", a.handleDLNAAVTransportControl)
	mux.HandleFunc("/dlna/control/renderingcontrol", a.handleDLNARenderingControl)
	mux.HandleFunc("/dlna/control/connectionmanager", a.handleDLNAConnectionManager)
	mux.HandleFunc("/dlna/control/x-ms-mediareceiverregistrar", a.handleDLNAMediaReceiverRegistrar)
	mux.HandleFunc("/dlna/event/avtransport", a.handleDLNAEvent("AVTransport"))
	mux.HandleFunc("/dlna/event/renderingcontrol", a.handleDLNAEvent("RenderingControl"))
	mux.HandleFunc("/dlna/event/connectionmanager", a.handleDLNAEvent("ConnectionManager"))
	mux.HandleFunc("/dlna/event/x-ms-mediareceiverregistrar", a.handleDLNAEvent(msMediaReceiverRegistrarName))
	mux.HandleFunc("/NirvanaControl/action", a.handleNVAControl)
	mux.HandleFunc("/NirvanaControl/event", a.handleNVAEvent)
	mux.HandleFunc("/projection", a.handleNVAProjection)
	mux.HandleFunc("/dial/description.xml", a.handleDIALDescription)
	mux.HandleFunc("/dial/apps", a.handleDIALApps)
	mux.HandleFunc("/dial/apps/", a.handleDIALApp)
	mux.HandleFunc("/ws", a.handleWS)
	mux.HandleFunc("/remote", a.handleRemotePage)
	mux.HandleFunc("/cast", a.handleCastPage)
	mux.HandleFunc("/desktop", a.handleDesktopPage)
	mux.HandleFunc("/host", a.handleHostPage)
	mux.HandleFunc("/manifest.webmanifest", a.handleStaticFile("manifest.webmanifest", "application/manifest+json"))
	mux.HandleFunc("/sw.js", a.handleStaticFile("sw.js", "application/javascript; charset=utf-8"))
	mux.HandleFunc("/downloads/caatv-android.apk", a.handleAndroidAppDownload)
	mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(mustSub(a.staticFS, "assets")))))
	mux.HandleFunc("/", a.handleRemotePage)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		mux.ServeHTTP(w, r)
		a.logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
	return a.recoverHTTP(handler)
}

func (a *App) PrimaryRemoteURL() string {
	return a.primaryURL
}

func (a *App) ListenURLs() []string {
	out := make([]string, len(a.urls))
	copy(out, a.urls)
	return out
}

func (a *App) ExecutorName() string {
	return a.executor.Name()
}

func (a *App) recoverHTTP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				a.logger.Printf("http panic: %s %s: %v\n%s", r.Method, r.URL.Path, recovered, debug.Stack())
				http.Error(w, "internal server error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (a *App) handleRemotePage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/remote" {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		a.handleRemoteShareTarget(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.serveStatic(w, "index.html", "text/html; charset=utf-8")
}

func (a *App) handleRemoteShareTarget(w http.ResponseWriter, r *http.Request) {
	device, paired, pairError := a.shareTargetDevice(r)
	if paired {
		files, err := a.saveSharedFiles(w, r, device.Label)
		if err == nil {
			if device.Token != "" {
				_ = a.store.TouchDevice(device.Token)
			}
			ids := make([]string, 0, len(files))
			castable := false
			for _, file := range files {
				ids = append(ids, file.ID)
				if file.Castable {
					castable = true
				}
			}
			a.logEvent("分享文件已上传：%d 个（%s）", len(files), device.Label)
			params := url.Values{}
			params.Set("panel", "files")
			params.Set("group", "all")
			params.Set("sharedFile", files[0].ID)
			params.Set("sharedFiles", strings.Join(ids, ","))
			if castable {
				params.Set("castSharedFile", "1")
			}
			http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
			return
		}
		if !strings.Contains(err.Error(), "请选择要上传的文件") {
			a.redirectRemoteShareError(w, r, err.Error())
			return
		}
	} else if r.ContentLength > 1<<20 {
		a.redirectRemoteShareError(w, r, pairError)
		return
	} else {
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		_ = r.ParseMultipartForm(1 << 20)
	}

	sharedURL := firstNonEmpty(
		strings.TrimSpace(r.FormValue("url")),
		firstURLInText(r.FormValue("text")),
		firstURLInText(r.FormValue("share")),
		firstURLInText(r.FormValue("body")),
	)
	if sharedURL == "" {
		a.redirectRemoteShareError(w, r, firstNonEmpty(pairError, "分享内容里没有可投屏链接或文件"))
		return
	}

	params := url.Values{}
	params.Set("panel", "cast")
	params.Set("group", "start")
	params.Set("url", sharedURL)
	if title := strings.TrimSpace(firstNonEmpty(r.FormValue("title"), r.FormValue("name"))); title != "" {
		params.Set("title", trimRunes(title, 80))
	}
	http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
}

func (a *App) shareTargetDevice(r *http.Request) (store.PairedDevice, bool, string) {
	if isHostLocalRequest(r) {
		return store.PairedDevice{Label: "Host Console"}, true, ""
	}
	token := tokenFromRequest(r)
	if token == "" {
		return store.PairedDevice{}, false, "请先打开 CAATV 完成配对"
	}
	device, ok := a.store.ValidateToken(token)
	if !ok {
		return store.PairedDevice{}, false, "设备令牌无效，请重新配对"
	}
	return device, true, ""
}

func (a *App) redirectRemoteShareError(w http.ResponseWriter, r *http.Request, message string) {
	params := url.Values{}
	params.Set("panel", "files")
	params.Set("group", "all")
	params.Set("shareError", firstNonEmpty(message, "分享失败"))
	http.Redirect(w, r, "/remote?"+params.Encode(), http.StatusSeeOther)
}

func (a *App) handleHostPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "host.html", "text/html; charset=utf-8")
}

func (a *App) handleDesktopPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "desktop.html", "text/html; charset=utf-8")
}

func (a *App) handleCastPage(w http.ResponseWriter, r *http.Request) {
	a.serveStatic(w, "cast.html", "text/html; charset=utf-8")
}

func (a *App) handleStaticFile(name, contentType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		a.serveStatic(w, name, contentType)
	}
}

func (a *App) handleAndroidAppDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	data, err := fs.ReadFile(a.staticFS, androidAppDownloadPath)
	if err != nil {
		a.logger.Printf("android app download missing: %v", err)
		http.Error(w, "Android app package is not available", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, androidAppFilename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data)
}

func (a *App) serveStatic(w http.ResponseWriter, name, contentType string) {
	bytes, err := fs.ReadFile(a.staticFS, name)
	if err != nil {
		http.Error(w, "missing asset", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", contentType)
	if name == "sw.js" {
		w.Header().Set("Cache-Control", "no-cache")
	}
	_, _ = w.Write(bytes)
}

func (a *App) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	device, paired := a.currentDevice(r)
	if paired {
		setAuthCookie(w, device.Token)
	}
	canControl, controllerLabel := a.canControl(tokenFromRequest(r))
	trustedLAN := a.store.TrustedLANEnabled()
	requiresPairCode := !a.trustedLANPairAllowed(r)
	displays, displayError := a.displaySnapshot(r.Context())
	foreground, sceneSuggestion, foregroundError := control.ForegroundWindowInfo{}, (*SceneSuggestion)(nil), ""
	mediaSessions, mediaSessionError := []control.MediaSessionInfo(nil), ""
	mediaGroup := MediaGroupState{}
	audioRouting, audioRoutingError := control.AudioRoutingSnapshot{Devices: []control.AudioDeviceInfo{}, Applications: []control.AudioApplicationInfo{}, Status: "当前平台不支持应用音频路由"}, ""
	runningApplications, applicationError := []control.RunningApplicationInfo{}, ""
	automaticActions := []AutomaticAction(nil)
	wakeTargets := []store.WakeTarget{}
	wakeAdapters := []WakeAdapter{}
	files := []SharedFile{}
	if paired || isHostLocalRequest(r) {
		wakeTargets = a.store.WakeTargets()
		wakeAdapters = listWakeAdapters()
		files = a.listSharedFiles()
		foreground, sceneSuggestion, foregroundError = a.foregroundSnapshot(r.Context())
		mediaSessions, mediaSessionError = a.mediaSessionsSnapshot(r.Context())
		if mediaSessionError == "" {
			mediaGroup = a.mediaGroupSnapshot(mediaSessions)
		} else {
			mediaGroup = a.mediaGroupState()
		}
		audioRouting, audioRoutingError = a.audioRoutingSnapshot(r.Context())
		runningApplications, applicationError = a.runningApplicationsSnapshot(r.Context())
		automaticActions = a.listAutomaticActions()
	}

	resp := bootstrapResponse{
		HostID:              a.mdnsID,
		DeviceName:          a.deviceName,
		Executor:            a.executor.Name(),
		Platform:            runtime.GOOS,
		PairCode:            a.pairCodeValue(),
		PairURL:             a.pairURL(),
		PrimaryURL:          a.primaryURL,
		URLs:                a.ListenURLs(),
		Paired:              paired,
		CanControl:          canControl,
		ControllerLabel:     controllerLabel,
		ControlTakeover:     a.currentTakeoverInfo(),
		TrustedLAN:          trustedLAN,
		RequiresPairCode:    requiresPairCode,
		Launchers:           a.store.Launchers(),
		TVProfiles:          a.store.TVProfiles(),
		Macros:              a.macrosSnapshot(),
		WakeTargets:         wakeTargets,
		WakeAdapters:        wakeAdapters,
		Files:               files,
		Displays:            displays,
		DisplayError:        displayError,
		ForegroundWindow:    foreground,
		CurrentPlayback:     a.currentPlaybackSnapshot(),
		MediaSessions:       mediaSessions,
		MediaSessionError:   mediaSessionError,
		MediaGroup:          mediaGroup,
		AudioRouting:        audioRouting,
		AudioRoutingError:   audioRoutingError,
		RunningApplications: runningApplications,
		ApplicationError:    applicationError,
		SceneSuggestion:     sceneSuggestion,
		ForegroundError:     foregroundError,
		HostConsoleURL:      a.primaryURL + "/host",
		SupportsHaptics:     true,
		DefaultTouchMode:    "button",
		ScheduledShutdown:   a.currentScheduledShutdown(),
		PlaybackTimer:       a.currentPlaybackTimer(),
		Cast:                a.currentCastStatus(),
		CastQueue:           a.currentCastQueue(),
		CastHistory:         a.store.CastHistory(),
		CastFavorites:       a.store.CastFavorites(),
		BrowserSource:       a.currentBrowserSource(),
		BrowserSources:      a.currentBrowserSources(),
		PlaybackRules:       a.store.PlaybackRules(),
		AutomaticActions:    automaticActions,
		CastCompatibility:   a.currentCastCompatibility(),
		Discovery:           a.currentDiscovery(),
	}
	if paired {
		resp.DeviceLabel = device.Label
	}
	if a.executor.Name() == "noop" {
		resp.NoopDescription = "当前不是 Windows，动作会走演示模式，不会实际控制电脑。"
	}

	writeJSON(w, http.StatusOK, resp)
}

func (a *App) handleHostInfo(w http.ResponseWriter, r *http.Request) {
	_, controllerLabel := a.activeController()
	trustedLAN := a.store.TrustedLANEnabled()
	displays, displayError := a.displaySnapshot(r.Context())
	foreground, sceneSuggestion, foregroundError := a.foregroundSnapshot(r.Context())
	mediaSessions, mediaSessionError := a.mediaSessionsSnapshot(r.Context())
	mediaGroup := a.mediaGroupState()
	if mediaSessionError == "" {
		mediaGroup = a.mediaGroupSnapshot(mediaSessions)
	}
	audioRouting, audioRoutingError := a.audioRoutingSnapshot(r.Context())
	runningApplications, applicationError := a.runningApplicationsSnapshot(r.Context())
	resp := hostResponse{
		HostID:              a.mdnsID,
		DeviceName:          a.deviceName,
		Executor:            a.executor.Name(),
		Platform:            runtime.GOOS,
		PairCode:            a.pairCodeValue(),
		PairURL:             a.pairURL(),
		QRCodeURL:           "/api/pair/qr.png",
		PrimaryURL:          a.primaryURL,
		URLs:                a.ListenURLs(),
		ActiveController:    controllerLabel,
		ControlTakeover:     a.currentTakeoverInfo(),
		TrustedLAN:          trustedLAN,
		RequiresPairCode:    !trustedLAN,
		PairedDevices:       a.pairedDevicesSnapshot(),
		Launchers:           a.store.Launchers(),
		TVProfiles:          a.store.TVProfiles(),
		Macros:              a.macrosSnapshot(),
		WakeTargets:         a.store.WakeTargets(),
		WakeAdapters:        listWakeAdapters(),
		Files:               a.listSharedFiles(),
		Displays:            displays,
		DisplayError:        displayError,
		ForegroundWindow:    foreground,
		CurrentPlayback:     a.currentPlaybackSnapshot(),
		MediaSessions:       mediaSessions,
		MediaSessionError:   mediaSessionError,
		MediaGroup:          mediaGroup,
		AudioRouting:        audioRouting,
		AudioRoutingError:   audioRoutingError,
		RunningApplications: runningApplications,
		ApplicationError:    applicationError,
		SceneSuggestion:     sceneSuggestion,
		ForegroundError:     foregroundError,
		Events:              a.listEvents(),
		ScheduledShutdown:   a.currentScheduledShutdown(),
		PlaybackTimer:       a.currentPlaybackTimer(),
		Cast:                a.currentCastStatus(),
		CastQueue:           a.currentCastQueue(),
		CastHistory:         a.store.CastHistory(),
		CastFavorites:       a.store.CastFavorites(),
		BrowserSource:       a.currentBrowserSource(),
		BrowserSources:      a.currentBrowserSources(),
		PlaybackRules:       a.store.PlaybackRules(),
		AutomaticActions:    a.listAutomaticActions(),
		CastCompatibility:   a.currentCastCompatibility(),
		Discovery:           a.currentDiscovery(),
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *App) handleDesktopShell(w http.ResponseWriter, r *http.Request) {
	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin == "http://tauri.localhost" || origin == "tauri://localhost" {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Vary", "Origin")
	}
	if r.Method == http.MethodOptions {
		w.Header().Set("Access-Control-Allow-Methods", http.MethodGet)
		w.Header().Set("Access-Control-Allow-Headers", "Accept")
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	_, activeController := a.activeController()
	queue := a.currentCastQueue()
	compatibility := a.currentCastCompatibility()
	discovery := a.currentDiscovery()
	events := a.listEvents()
	if len(events) > 6 {
		events = events[:6]
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, desktopShellResponse{
		DeviceName:       a.deviceName,
		Platform:         runtime.GOOS,
		PairCode:         a.pairCodeValue(),
		PairURL:          a.pairURL(),
		PrimaryURL:       a.primaryURL,
		URLs:             a.ListenURLs(),
		ActiveController: activeController,
		PairedDevices:    a.pairedDevicesSnapshot(),
		Cast:             a.currentCastStatus(),
		CastQueue: desktopShellQueueStatus{
			Count:     len(queue.Items),
			Max:       queue.Max,
			Persisted: queue.Persisted,
			ModeLabel: queue.PlaybackModeLabel,
		},
		Receiver: desktopShellReceiverStatus{
			DLNAAvailable:  compatibility.SSDPAvailable,
			DIALAvailable:  compatibility.DIALAvailable,
			Status:         compatibility.Status,
			FCastAvailable: compatibility.FCastAvailable,
			FCastStatus:    compatibility.FCastStatus,
			FCastPort:      compatibility.FCastPort,
			FCastClients:   compatibility.FCastClients,
			MPV:            compatibility.MPV,
		},
		Discovery: desktopShellDiscoveryStatus{
			Available: discovery.Available,
			Status:    discovery.Status,
			Count:     len(discovery.Devices),
		},
		Events: events,
	})
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": a.listEvents()})
}

func (a *App) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	limit := boundedInt(r.URL.Query().Get("limit"), 120, 1, 300)
	snapshot, err := a.logSnapshot(limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, snapshot)
}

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

func (a *App) mediaSessionsSnapshot(parent context.Context) ([]control.MediaSessionInfo, string) {
	executor, ok := a.executor.(control.MediaSessionExecutor)
	if !ok {
		return nil, ""
	}

	a.mediaSessionMu.Lock()
	mediaSessionTTL := 8 * time.Second
	if a.mediaSessionError != "" {
		mediaSessionTTL = 2 * time.Second
	}
	if !a.mediaSessionsUpdated.IsZero() && time.Since(a.mediaSessionsUpdated) < mediaSessionTTL {
		sessions := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		errText := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return sessions, errText
	}
	if a.mediaSessionsFetching {
		sessions := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		errText := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return sessions, errText
	}
	a.mediaSessionsFetching = true
	generation := a.mediaSessionGeneration
	a.mediaSessionMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 2500*time.Millisecond)
	defer cancel()
	sessions, err := executor.MediaSessions(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.mediaSessionMu.Lock()
	if generation != a.mediaSessionGeneration {
		a.mediaSessionsUpdated = time.Time{}
		a.mediaSessionsFetching = false
		cached := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
		cachedError := a.mediaSessionError
		a.mediaSessionMu.Unlock()
		return cached, cachedError
	}
	if err == nil {
		a.mediaSessions = append([]control.MediaSessionInfo(nil), sessions...)
		a.mediaSessionsUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.mediaSessionsUpdated = time.Time{}
	} else {
		a.mediaSessionsUpdated = time.Now()
	}
	a.mediaSessionError = errText
	a.mediaSessionsFetching = false
	cached := append([]control.MediaSessionInfo(nil), a.mediaSessions...)
	a.mediaSessionMu.Unlock()
	return cached, errText
}

func (a *App) invalidateMediaSessions() {
	a.mediaSessionMu.Lock()
	a.mediaSessionGeneration++
	a.mediaSessionsUpdated = time.Time{}
	a.mediaSessionMu.Unlock()
}

func (a *App) mediaGroupSnapshot(sessions []control.MediaSessionInfo) MediaGroupState {
	available := make(map[string]struct{}, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			available[id] = struct{}{}
		}
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupPaused {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupPaused, id)
		}
	}
	for id := range a.mediaGroupDucked {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupDucked, id)
		}
	}
	if _, ok := available[a.mediaGroupAudioTarget]; !ok || len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	state := MediaGroupState{
		RestoreCount:       len(a.mediaGroupPaused),
		AudioRestoreCount:  len(a.mediaGroupDucked),
		AudioFocusTargetID: a.mediaGroupAudioTarget,
	}
	a.mediaGroupMu.Unlock()
	return state
}

func (a *App) mediaGroupState() MediaGroupState {
	a.mediaGroupMu.Lock()
	state := MediaGroupState{
		RestoreCount:       len(a.mediaGroupPaused),
		AudioRestoreCount:  len(a.mediaGroupDucked),
		AudioFocusTargetID: a.mediaGroupAudioTarget,
	}
	a.mediaGroupMu.Unlock()
	return state
}

func (a *App) setMediaGroupPaused(sessionID string, paused bool) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return
	}
	a.mediaGroupMu.Lock()
	if paused {
		a.mediaGroupPaused[sessionID] = struct{}{}
	} else {
		delete(a.mediaGroupPaused, sessionID)
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) mediaGroupPausedSnapshot(sessions []control.MediaSessionInfo) map[string]struct{} {
	byID := make(map[string]control.MediaSessionInfo, len(sessions))
	for _, session := range sessions {
		byID[strings.TrimSpace(session.ID)] = session
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupPaused {
		session, ok := byID[id]
		if !ok || strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
			delete(a.mediaGroupPaused, id)
		}
	}
	paused := make(map[string]struct{}, len(a.mediaGroupPaused))
	for id := range a.mediaGroupPaused {
		paused[id] = struct{}{}
	}
	a.mediaGroupMu.Unlock()
	return paused
}

func mediaSessionAudioKey(session control.MediaSessionInfo) string {
	for _, value := range []string{session.AudioProcess, session.AppID, session.ID} {
		value = strings.ToLower(strings.TrimSpace(value))
		value = strings.TrimSuffix(value, ".exe")
		if value != "" {
			return value
		}
	}
	return ""
}

func (a *App) setMediaGroupDucked(session control.MediaSessionInfo, originalVolume float64) {
	id := strings.TrimSpace(session.ID)
	key := mediaSessionAudioKey(session)
	if id == "" || key == "" {
		return
	}
	a.mediaGroupMu.Lock()
	a.mediaGroupDucked[id] = mediaGroupAudioRestore{
		SessionID:      id,
		AudioKey:       key,
		OriginalVolume: max(0, min(1, originalVolume)),
		DuckedVolume:   mediaGroupDuckedVolume,
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) clearMediaGroupDucked(sessionID string) {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return
	}
	a.mediaGroupMu.Lock()
	delete(a.mediaGroupDucked, sessionID)
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) setMediaGroupAudioTarget(sessionID string) {
	a.mediaGroupMu.Lock()
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	} else {
		a.mediaGroupAudioTarget = strings.TrimSpace(sessionID)
	}
	a.mediaGroupMu.Unlock()
}

func (a *App) mediaGroupDuckedSnapshot(sessions []control.MediaSessionInfo) map[string]mediaGroupAudioRestore {
	available := make(map[string]struct{}, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			available[id] = struct{}{}
		}
	}
	a.mediaGroupMu.Lock()
	for id := range a.mediaGroupDucked {
		if _, ok := available[id]; !ok {
			delete(a.mediaGroupDucked, id)
		}
	}
	if len(a.mediaGroupDucked) == 0 {
		a.mediaGroupAudioTarget = ""
	}
	ducked := make(map[string]mediaGroupAudioRestore, len(a.mediaGroupDucked))
	for id, restore := range a.mediaGroupDucked {
		ducked[id] = restore
	}
	a.mediaGroupMu.Unlock()
	return ducked
}

func mediaGroupSessionLabel(session control.MediaSessionInfo) string {
	for _, value := range []string{session.AppID, session.Title, session.ID} {
		if value = strings.TrimSpace(value); value != "" {
			return value
		}
	}
	return "媒体来源"
}

func (a *App) audioRoutingSnapshot(parent context.Context) (control.AudioRoutingSnapshot, string) {
	executor, ok := a.executor.(control.AudioRoutingExecutor)
	if !ok {
		return control.AudioRoutingSnapshot{
			Devices: []control.AudioDeviceInfo{}, Applications: []control.AudioApplicationInfo{},
			Status: "当前平台不支持应用音频路由",
		}, ""
	}

	a.audioRoutingMu.Lock()
	audioRoutingTTL := 8 * time.Second
	if a.audioRoutingError != "" {
		audioRoutingTTL = 2 * time.Second
	}
	if !a.audioRoutingUpdated.IsZero() && time.Since(a.audioRoutingUpdated) < audioRoutingTTL {
		snapshot := cloneAudioRoutingSnapshot(a.audioRouting)
		errText := a.audioRoutingError
		a.audioRoutingMu.Unlock()
		return snapshot, errText
	}
	if a.audioRoutingFetching {
		snapshot := cloneAudioRoutingSnapshot(a.audioRouting)
		errText := a.audioRoutingError
		a.audioRoutingMu.Unlock()
		return snapshot, errText
	}
	a.audioRoutingFetching = true
	a.audioRoutingMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 4*time.Second)
	defer cancel()
	snapshot, err := executor.AudioRouting(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.audioRoutingMu.Lock()
	if err == nil {
		a.audioRouting = cloneAudioRoutingSnapshot(snapshot)
		a.audioRoutingUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.audioRoutingUpdated = time.Time{}
	} else {
		a.audioRoutingUpdated = time.Now()
	}
	a.audioRoutingError = errText
	a.audioRoutingFetching = false
	cached := cloneAudioRoutingSnapshot(a.audioRouting)
	a.audioRoutingMu.Unlock()
	return cached, errText
}

func cloneAudioRoutingSnapshot(snapshot control.AudioRoutingSnapshot) control.AudioRoutingSnapshot {
	copy := snapshot
	copy.Devices = append([]control.AudioDeviceInfo(nil), snapshot.Devices...)
	copy.Applications = append([]control.AudioApplicationInfo(nil), snapshot.Applications...)
	if copy.Devices == nil {
		copy.Devices = []control.AudioDeviceInfo{}
	}
	if copy.Applications == nil {
		copy.Applications = []control.AudioApplicationInfo{}
	}
	return copy
}

func (a *App) invalidateAudioRouting() {
	a.audioRoutingMu.Lock()
	a.audioRoutingUpdated = time.Time{}
	a.audioRoutingMu.Unlock()
}

func (a *App) handleAudioRouting(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		if _, ok := a.requirePairedDevice(w, r); !ok {
			return
		}
	}
	snapshot, errText := a.audioRoutingSnapshot(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"audioRouting": snapshot, "audioRoutingError": errText})
}

func (a *App) runningApplicationsSnapshot(parent context.Context) ([]control.RunningApplicationInfo, string) {
	executor, ok := a.executor.(control.ApplicationManagerExecutor)
	if !ok {
		return []control.RunningApplicationInfo{}, "当前平台不支持应用管理"
	}

	a.applicationMu.Lock()
	ttl := 4 * time.Second
	if a.applicationError != "" {
		ttl = 2 * time.Second
	}
	if !a.applicationsUpdated.IsZero() && time.Since(a.applicationsUpdated) < ttl {
		applications := cloneRunningApplications(a.runningApplications)
		errText := a.applicationError
		a.applicationMu.Unlock()
		return applications, errText
	}
	if a.applicationsFetching {
		applications := cloneRunningApplications(a.runningApplications)
		errText := a.applicationError
		a.applicationMu.Unlock()
		return applications, errText
	}
	a.applicationsFetching = true
	a.applicationMu.Unlock()

	ctx, cancel := context.WithTimeout(parent, 1500*time.Millisecond)
	defer cancel()
	applications, err := executor.RunningApplications(ctx)
	errText := ""
	if err != nil {
		errText = err.Error()
	}

	a.applicationMu.Lock()
	if err == nil {
		a.runningApplications = cloneRunningApplications(applications)
		a.applicationsUpdated = time.Now()
	} else if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil || parent.Err() != nil {
		a.applicationsUpdated = time.Time{}
	} else {
		a.applicationsUpdated = time.Now()
	}
	a.applicationError = errText
	a.applicationsFetching = false
	cached := cloneRunningApplications(a.runningApplications)
	a.applicationMu.Unlock()
	return cached, errText
}

func cloneRunningApplications(applications []control.RunningApplicationInfo) []control.RunningApplicationInfo {
	cloned := append([]control.RunningApplicationInfo(nil), applications...)
	if cloned == nil {
		return []control.RunningApplicationInfo{}
	}
	for index := range cloned {
		cloned[index].WindowTitles = append([]string(nil), applications[index].WindowTitles...)
	}
	return cloned
}

func (a *App) invalidateRunningApplications() {
	a.applicationMu.Lock()
	a.applicationsUpdated = time.Time{}
	a.applicationMu.Unlock()
}

func (a *App) handleApplications(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		if _, ok := a.requirePairedDevice(w, r); !ok {
			return
		}
	}
	applications, errText := a.runningApplicationsSnapshot(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"runningApplications": applications, "applicationError": errText})
}

func applyDisplayAliases(displays []control.DisplayInfo, aliases map[string]string) {
	if len(displays) == 0 {
		return
	}
	for idx := range displays {
		displays[idx].Alias = ""
		displays[idx].Alias = displayAliasFor(displays[idx], aliases)
	}
}

func applyForegroundDisplayAlias(window *control.ForegroundWindowInfo, aliases map[string]string) {
	if window == nil || len(aliases) == 0 {
		return
	}
	for _, candidate := range foregroundDisplayAliasTargets(*window) {
		if alias := strings.TrimSpace(aliases[strings.TrimSpace(candidate)]); alias != "" {
			window.DisplayName = alias
			return
		}
	}
}

func displayAliasFor(display control.DisplayInfo, aliases map[string]string) string {
	if len(aliases) == 0 {
		return ""
	}
	for _, candidate := range displayAliasTargets(display) {
		if alias := strings.TrimSpace(aliases[strings.TrimSpace(candidate)]); alias != "" {
			return alias
		}
	}
	return ""
}

func displayAliasTargets(display control.DisplayInfo) []string {
	targets := []string{
		display.ID,
		display.DeviceName,
		display.MonitorID,
	}
	if display.Index > 0 {
		index := strconv.Itoa(display.Index)
		targets = append(targets, "display-"+index, "e"+index, index)
	}
	return compactUniqueStrings(targets)
}

func foregroundDisplayAliasTargets(window control.ForegroundWindowInfo) []string {
	targets := []string{window.DisplayID}
	if window.DisplayIndex > 0 {
		index := strconv.Itoa(window.DisplayIndex)
		targets = append(targets, "display-"+index, "e"+index, index)
	}
	return compactUniqueStrings(targets)
}

func compactUniqueStrings(values []string) []string {
	out := make([]string, 0, len(values))
	seen := map[string]bool{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		out = append(out, value)
		seen[value] = true
	}
	return out
}

func inferSceneSuggestion(window control.ForegroundWindowInfo) *SceneSuggestion {
	haystack := strings.ToLower(strings.Join([]string{window.Title, window.Process, window.ClassName}, " "))
	if strings.TrimSpace(haystack) == "" {
		return nil
	}

	switch {
	case containsAny(haystack, "chrome", "msedge", "edge", "firefox", "brave", "opera", "vivaldi", "browser"):
		if containsAny(haystack, "bilibili", "youtube", "netflix", "iqiyi", "youku", "tencent video", "腾讯视频", "爱奇艺", "优酷", "哔哩哔哩", "b 站") {
			return &SceneSuggestion{ID: "video_web", Label: "视频网页", Hint: "切到视频面板", Tab: "media", Group: "playback", Confidence: "high"}
		}
		return &SceneSuggestion{ID: "browser", Label: "浏览器", Hint: "切到浏览器控制", Tab: "browser", Group: "navigation", Confidence: "high"}
	case containsAny(haystack, "potplayer", "vlc", "mpv", "player", "media player", "movies", "film", "video"):
		return &SceneSuggestion{ID: "player", Label: "播放器", Hint: "切到视频面板", Tab: "media", Group: "playback", Confidence: "high"}
	case containsAny(haystack, "explorer.exe", "cabinetwclass", "progman", "workerw", "shell_traywnd"):
		return &SceneSuggestion{ID: "desktop", Label: "桌面 / 文件", Hint: "切到键盘与快捷键", Tab: "keyboard", Group: "shortcuts", Confidence: "medium"}
	case containsAny(haystack, "code.exe", "notepad", "word", "excel", "powerpnt", "wps", "winword", "textinput", "edit"):
		return &SceneSuggestion{ID: "typing", Label: "输入窗口", Hint: "切到键盘输入", Tab: "keyboard", Group: "all", Confidence: "medium"}
	default:
		return &SceneSuggestion{ID: "general", Label: "当前窗口", Hint: "使用遥控盘或触控板", Tab: "keyboard", Group: "all", Confidence: "low"}
	}
}

func containsAny(value string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(value, strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func (a *App) handleTrustedLAN(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req trustedLANRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if err := a.store.SetTrustedLANEnabled(req.Enabled); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存可信局域网设置失败"})
		return
	}
	if req.Enabled {
		a.logEvent("可信局域网已开启，局域网设备可免配对码连接")
	} else {
		a.logEvent("可信局域网已关闭，新设备需要配对码")
	}
	writeJSON(w, http.StatusOK, map[string]bool{
		"trustedLAN":       req.Enabled,
		"requiresPairCode": !req.Enabled,
	})
}

func (a *App) handleDiscovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPost {
		a.sendMDNSQuery()
	}
	writeJSON(w, http.StatusOK, a.currentDiscovery())
}

func (a *App) handlePairedDeviceRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req pairedDeviceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	label := sanitizeLabel(req.Label)
	device, err := a.store.RenamePairedDevice(strings.TrimSpace(req.ID), label)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.renameActiveController(device.Token, device.Label)
	a.logEvent("配对设备已重命名：%s", device.Label)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "device": sanitizePairedDevice(device)})
}

func (a *App) handlePairedDeviceDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req pairedDeviceDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	device, err := a.store.RemovePairedDevice(strings.TrimSpace(req.ID))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.dropPairedDeviceControl(device.Token)
	a.logEvent("配对设备已解绑：%s", device.Label)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleMacros(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.macrosSnapshot())
	case http.MethodPost:
		if !a.requireMacroManager(w, r) {
			return
		}
		var req store.Macro
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		macro, err := a.sanitizeMacro(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertMacro(macro)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存宏命令失败"})
			return
		}
		saved.Confirm = a.macroNeedsConfirm(saved)
		a.logEvent("宏命令已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleMacroDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireMacroManager(w, r) {
		return
	}

	var req macroDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	id := strings.TrimSpace(req.ID)
	macro, found := a.store.FindMacro(id)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "宏命令不存在"})
		return
	}
	if err := a.store.DeleteMacro(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("宏命令已删除：%s", macro.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLaunchers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.store.Launchers())
	case http.MethodPost:
		if !a.requireLauncherManager(w, r) {
			return
		}
		var req store.Launcher
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		launcher, err := sanitizeLauncher(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertLauncher(launcher)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存启动器失败"})
			return
		}
		a.logEvent("启动器已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleLauncherDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireLauncherManager(w, r) {
		return
	}
	var req launcherDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	id := strings.TrimSpace(req.ID)
	launcher, found := a.store.FindLauncher(id)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "启动器不存在"})
		return
	}
	if err := a.store.DeleteLauncher(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("启动器已删除：%s", launcher.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLauncherReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireLauncherManager(w, r) {
		return
	}
	var req launcherReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	launchers, err := a.store.ReorderLaunchers(req.IDs)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("启动器顺序已更新")
	writeJSON(w, http.StatusOK, map[string]any{"launchers": launchers})
}

func (a *App) handleWakeTargets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !a.requireWakeManager(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"targets":  a.store.WakeTargets(),
			"adapters": listWakeAdapters(),
		})
	case http.MethodPost:
		if !a.requireWakeManager(w, r) {
			return
		}
		var req wakeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		target, err := sanitizeWakeTarget(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertWakeTarget(target)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存唤醒目标失败"})
			return
		}
		a.logEvent("Wake-on-LAN 目标已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleWakeTargetDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireWakeManager(w, r) {
		return
	}

	var req wakeTargetDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if err := a.store.DeleteWakeTarget(strings.TrimSpace(req.ID)); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("Wake-on-LAN 目标已删除")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleWakeSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireWakeManager(w, r) {
		return
	}

	var req wakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	var target store.WakeTarget
	if strings.TrimSpace(req.TargetID) != "" {
		found, ok := a.store.FindWakeTarget(strings.TrimSpace(req.TargetID))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "唤醒目标不存在"})
			return
		}
		target = found
	} else {
		clean, err := sanitizeWakeTarget(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		target = clean
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := sendWakePacketFunc(ctx, target); err != nil {
		a.logEvent("Wake-on-LAN 发送失败：%s (%v)", target.Name, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if target.ID != "" {
		_ = a.store.MarkWakeTargetUsed(target.ID)
	}
	a.logEvent("Wake-on-LAN 已发送：%s -> %s:%d", target.Name, target.Broadcast, target.Port)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "target": target})
}

func (a *App) handleFiles(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !a.requireFileAccess(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"files": a.listSharedFiles()})
	case http.MethodPost:
		device, ok := a.requireFileManager(w, r)
		if !ok {
			return
		}
		file, err := a.saveSharedFile(w, r, device.Label)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		_ = a.store.TouchDevice(device.Token)
		a.logEvent("文件已上传：%s（%s）", file.Name, device.Label)
		writeJSON(w, http.StatusCreated, file)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleFilesBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	device, ok := a.requireFileManager(w, r)
	if !ok {
		return
	}
	files, err := a.saveSharedFiles(w, r, device.Label)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	_ = a.store.TouchDevice(device.Token)
	a.logEvent("文件已批量上传：%d 个（%s）", len(files), device.Label)
	writeJSON(w, http.StatusCreated, map[string]any{"files": files, "count": len(files)})
}

func (a *App) handleFileRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileRenameRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "文件名不能为空"})
		return
	}
	file, oldName, err := a.renameSharedFile(strings.TrimSpace(req.ID), req.Name)
	if err != nil {
		status := http.StatusInternalServerError
		if err.Error() == "文件不存在" || err.Error() == "文件 ID 无效" {
			status = http.StatusNotFound
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if summary, err := a.syncSharedFileCastTitles(file); err != nil {
		a.logger.Printf("sync file cast titles failed: %v", err)
	} else if summary.Total() > 0 {
		a.logEvent("本地媒体投屏标题已同步：%s（%d 处）", file.Name, summary.Total())
	}
	if oldName == file.Name {
		a.logEvent("文件名已确认：%s", file.Name)
	} else {
		a.logEvent("文件已重命名：%s -> %s", oldName, file.Name)
	}
	writeJSON(w, http.StatusOK, file)
}

func (a *App) handleFileDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	file, err := a.deleteSharedFile(strings.TrimSpace(req.ID))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
		a.logger.Printf("remove file cast references failed: %v", err)
	} else if summary.Total() > 0 {
		a.logEvent("本地媒体投屏引用已同步移除：%s（%d 处）", file.Name, summary.Total())
	}
	a.logEvent("文件已删除：%s", file.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleFileDeleteBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileDeleteBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要删除的文件"})
		return
	}
	files, err := a.deleteSharedFiles(req.IDs)
	references := 0
	for _, file := range files {
		if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
			a.logger.Printf("remove file cast references failed: %v", err)
		} else {
			references += summary.Total()
		}
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if references > 0 {
			a.logEvent("文件已批量删除：%d 个，投屏引用 %d 处", len(files), references)
		} else {
			a.logEvent("文件已批量删除：%d 个", len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "references": references})
}

func (a *App) handleFileMoveBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	var req fileMoveBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要移动的文件"})
		return
	}
	files, folder, err := a.moveSharedFiles(req.IDs, req.Folder)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if folder == "" {
			a.logEvent("文件已移动到根目录：%d 个", len(files))
		} else {
			a.logEvent("文件已移动到目录：%s（%d 个）", folder, len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "folder": folder, "files": files})
}

func (a *App) handleFileClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if _, ok := a.requireFileManager(w, r); !ok {
		return
	}

	files, err := a.clearSharedFiles()
	references := 0
	for _, file := range files {
		if summary, err := a.removeSharedFileCastReferences(file.ID); err != nil {
			a.logger.Printf("remove file cast references failed: %v", err)
		} else {
			references += summary.Total()
		}
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(files) > 0 {
		if references > 0 {
			a.logEvent("文件已清空：%d 个，投屏引用 %d 处", len(files), references)
		} else {
			a.logEvent("文件已清空：%d 个", len(files))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "count": len(files), "references": references})
}

func (a *App) handleFileDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileAccess(w, r) {
		return
	}
	file, path, err := a.sharedFileByID(strings.TrimSpace(r.URL.Query().Get("id")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Content-Disposition", contentDispositionAttachment(file.Name))
	http.ServeFile(w, r, path)
}

func (a *App) handleFileDownloadBatch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileAccess(w, r) {
		return
	}

	var req fileDownloadBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if len(req.IDs) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请选择要下载的文件"})
		return
	}
	entries, err := a.sharedFileArchiveEntries(req.IDs)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if len(entries) == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "文件不存在"})
		return
	}

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", contentDispositionAttachment("caatv-files.zip"))
	w.Header().Set("Cache-Control", "no-store")
	archive := zip.NewWriter(w)
	for _, entry := range entries {
		header, err := zip.FileInfoHeader(entry.Info)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("create zip header failed: %v", err)
			return
		}
		header.Name = entry.ArchiveName
		header.Method = zip.Deflate
		part, err := archive.CreateHeader(header)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("create zip entry failed: %v", err)
			return
		}
		input, err := os.Open(entry.Path)
		if err != nil {
			_ = archive.Close()
			a.logger.Printf("open zip source failed: %v", err)
			return
		}
		_, copyErr := io.Copy(part, input)
		closeErr := input.Close()
		if copyErr != nil || closeErr != nil {
			_ = archive.Close()
			if copyErr != nil {
				a.logger.Printf("copy zip source failed: %v", copyErr)
			} else {
				a.logger.Printf("close zip source failed: %v", closeErr)
			}
			return
		}
	}
	if err := archive.Close(); err != nil {
		a.logger.Printf("close zip archive failed: %v", err)
		return
	}
	a.logEvent("文件已打包下载：%d 个", len(entries))
}

func (a *App) handleFileMedia(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireFileMediaAccess(w, r) {
		return
	}
	file, path, err := a.sharedFileByID(strings.TrimSpace(r.URL.Query().Get("id")))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if !file.Castable {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "文件不是可投屏的音视频"})
		return
	}
	w.Header().Set("Content-Type", file.ContentType)
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFile(w, r, path)
}

func (a *App) handlePreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requirePreviewAccess(w, r) {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	preview, err := a.executor.ScreenPreview(ctx, strings.TrimSpace(r.URL.Query().Get("display")))
	if err != nil {
		a.logEvent("画面预览失败：%v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	contentType := preview.ContentType
	if contentType == "" {
		contentType = "image/jpeg"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(preview.Data)
}

func (a *App) handleTakeoverRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	info := a.requestControlTakeover(device.Token, device.Label)
	_ = a.store.TouchDevice(device.Token)
	a.logEvent("协同控制已启用：%s 无需接管", device.Label)
	writeJSON(w, http.StatusOK, info)
}

func (a *App) handleTakeoverRespond(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req takeoverRespondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	_, err := a.respondControlTakeover(req.ID, req.Approve)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "approved": req.Approve})
}

func (a *App) handleRefreshPairCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.setPairCode(randomPairCode())
	a.logEvent("配对码已刷新")
	writeJSON(w, http.StatusOK, map[string]string{
		"pairCode": a.pairCodeValue(),
	})
}

func (a *App) handleQRCode(w http.ResponseWriter, r *http.Request) {
	png, err := qrcode.Encode(a.pairURL(), qrcode.Medium, 256)
	if err != nil {
		http.Error(w, "failed to generate qr", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func (a *App) handlePair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req pairRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	trustedPair := strings.TrimSpace(req.Code) == "" && a.trustedLANPairAllowed(r)
	if strings.TrimSpace(req.Code) != a.pairCodeValue() && !trustedPair {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "配对码不正确"})
		return
	}

	label := sanitizeLabel(req.Label)
	device, err := a.store.PairDevice(label)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存配对信息失败"})
		return
	}

	if trustedPair {
		a.logEvent("可信局域网设备连接：%s", device.Label)
	} else {
		a.logEvent("新设备配对成功：%s", device.Label)
	}
	setAuthCookie(w, device.Token)
	writeJSON(w, http.StatusCreated, pairResponse{
		Token: device.Token,
		Label: device.Label,
	})
}

func (a *App) handleAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	if !a.assertControllable(w, device.Token) {
		return
	}

	var req actionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	err := a.performAction(ctx, req)
	if err != nil {
		a.logEvent("动作失败：%s %s (%v)", req.Type, req.Action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	_ = a.store.TouchDevice(device.Token)
	a.logEvent("动作执行：%s -> %s", device.Label, actionSummary(req))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleHostAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req actionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := a.performAction(ctx, req); err != nil {
		a.logEvent("桌面动作失败：%s %s (%v)", req.Type, req.Action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	a.logEvent("桌面动作执行：%s", actionSummary(req))
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) performAction(ctx context.Context, req actionRequest) error {
	switch req.Type {
	case "text":
		if strings.TrimSpace(req.Text) == "" {
			return errors.New("文本不能为空")
		}
		return a.executor.SendText(ctx, req.Text)
	case "key":
		return a.executor.KeyTap(ctx, req.Key, req.Modifiers)
	case "shortcut":
		return a.runShortcut(ctx, req.Action)
	case "video":
		return a.performVideoAction(ctx, req.Action, req.TargetID, req.Value)
	case "browser_episode":
		if strings.ToLower(strings.TrimSpace(req.Action)) != "select" {
			return errors.New("不支持的浏览器选集动作")
		}
		return a.queueBrowserEpisodeSelection(req.TargetID, req.Text)
	case "browser_chapter":
		if strings.ToLower(strings.TrimSpace(req.Action)) != "seek" {
			return errors.New("不支持的浏览器章节动作")
		}
		return a.queueBrowserChapterSelection(req.TargetID, req.Value)
	case "media":
		return a.executor.MediaCommand(ctx, req.Action)
	case "playback_timer":
		return a.performPlaybackTimerAction(ctx, req)
	case "media_group":
		return a.performMediaGroupAction(ctx, req)
	case "media_session":
		a.mediaGroupActionMu.Lock()
		defer a.mediaGroupActionMu.Unlock()
		if isMediaSessionPositionAction(req.Action) {
			executor, ok := a.executor.(control.MediaSessionPositionExecutor)
			if !ok {
				return errors.New("系统媒体精确进度不可用")
			}
			if err := executor.ControlMediaSessionPosition(ctx, strings.TrimSpace(req.TargetID), req.Value); err != nil {
				return err
			}
			a.invalidateMediaSessions()
			return nil
		}
		if isMediaSessionVolumeAction(req.Action) {
			executor, ok := a.executor.(control.MediaSessionVolumeExecutor)
			if !ok {
				return errors.New("应用独立音量不可用")
			}
			if err := executor.ControlMediaSessionVolume(ctx, strings.TrimSpace(req.TargetID), req.Action, req.Value); err != nil {
				return err
			}
			a.noteManualMediaSessionVolume(req.TargetID)
			a.clearMediaGroupDucked(req.TargetID)
			a.invalidateMediaSessions()
			return nil
		}
		executor, ok := a.executor.(control.MediaSessionExecutor)
		if !ok {
			return errors.New("系统媒体会话不可用")
		}
		if err := executor.ControlMediaSession(ctx, strings.TrimSpace(req.TargetID), req.Action); err != nil {
			return err
		}
		if mediaSessionActionOverridesGroup(req.Action) {
			a.setMediaGroupPaused(req.TargetID, false)
		}
		a.invalidateMediaSessions()
		return nil
	case "audio_route":
		executor, ok := a.executor.(control.AudioRoutingExecutor)
		if !ok {
			return errors.New("应用音频路由不可用")
		}
		processID, err := strconv.ParseUint(strings.TrimSpace(req.TargetID), 10, 32)
		if err != nil || processID == 0 {
			return errors.New("音频应用进程无效")
		}
		if err := executor.RouteAudioApplication(ctx, uint32(processID), strings.TrimSpace(req.Text)); err != nil {
			return err
		}
		a.invalidateAudioRouting()
		a.invalidateMediaSessions()
		return nil
	case "application":
		executor, ok := a.executor.(control.ApplicationManagerExecutor)
		if !ok {
			return errors.New("应用管理不可用")
		}
		if !req.Confirm {
			return errors.New("关闭应用需要确认")
		}
		processID, err := strconv.ParseUint(strings.TrimSpace(req.TargetID), 10, 32)
		if err != nil || processID == 0 {
			return errors.New("应用进程无效")
		}
		action := strings.ToLower(strings.TrimSpace(req.Action))
		if action != "close" && action != "force_kill" {
			return errors.New("不支持的应用管理动作")
		}
		if err := executor.ControlApplication(ctx, uint32(processID), strings.TrimSpace(req.Text), action); err != nil {
			return err
		}
		a.invalidateRunningApplications()
		a.invalidateAudioRouting()
		a.invalidateMediaSessions()
		return nil
	case "cast":
		return a.performCastAction(ctx, req)
	case "pointer":
		return a.performPointerAction(ctx, req)
	case "system":
		if isDangerous(req.Action) && !req.Confirm {
			return errors.New("危险操作需要确认")
		}
		if err := a.executor.SystemCommand(ctx, req.Action); err != nil {
			return err
		}
		a.recordSystemAction(req.Action)
		return nil
	case "scene":
		return a.performSceneAction(ctx, req)
	case "launcher":
		launcher, found := a.store.FindLauncher(req.TargetID)
		if !found {
			return errors.New("启动器不存在")
		}
		if err := a.executor.Launch(ctx, launcher); err != nil {
			return err
		}
		return a.store.MarkLauncherUsed(launcher.ID)
	case "tv":
		profile, found := a.store.FindTVProfile(req.TargetID)
		if !found {
			return errors.New("TV Mode 不存在")
		}
		launcher, found := a.store.FindLauncher(profile.LauncherID)
		if !found {
			return errors.New("TV Mode 目标启动器不存在")
		}
		if err := a.executor.StartTVMode(ctx, launcher, profile.FullscreenKey); err != nil {
			return err
		}
		return a.store.MarkLauncherUsed(launcher.ID)
	case "macro":
		macro, found := a.store.FindMacro(req.TargetID)
		if !found {
			return errors.New("宏命令不存在")
		}
		if err := a.performMacro(ctx, macro, req.Confirm); err != nil {
			return err
		}
		return a.store.MarkMacroUsed(macro.ID)
	default:
		return errors.New("未知动作类型")
	}
}

func isMediaSessionVolumeAction(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "set_volume", "toggle_mute", "mute", "unmute":
		return true
	default:
		return false
	}
}

func isMediaSessionPositionAction(action string) bool {
	return strings.EqualFold(strings.TrimSpace(action), "set_position")
}

func mediaSessionActionOverridesGroup(action string) bool {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "play_pause", "play", "resume", "pause", "stop":
		return true
	default:
		return false
	}
}

func (a *App) performMediaGroupAction(ctx context.Context, req actionRequest) error {
	err := a.performMediaGroupActionInternal(ctx, req)
	if err == nil {
		a.noteManualMediaGroupAction(req.Action, req.TargetID)
	}
	return err
}

func (a *App) performMediaGroupActionInternal(ctx context.Context, req actionRequest) error {
	executor, ok := a.executor.(control.MediaSessionExecutor)
	if !ok {
		return errors.New("系统媒体会话不可用")
	}
	a.mediaGroupActionMu.Lock()
	defer a.mediaGroupActionMu.Unlock()

	sessions, err := executor.MediaSessions(ctx)
	if err != nil {
		return fmt.Errorf("读取播放来源：%w", err)
	}
	byID := make(map[string]control.MediaSessionInfo, len(sessions))
	for _, session := range sessions {
		if id := strings.TrimSpace(session.ID); id != "" {
			byID[id] = session
		}
	}
	tracked := a.mediaGroupPausedSnapshot(sessions)
	ducked := a.mediaGroupDuckedSnapshot(sessions)
	action := strings.ToLower(strings.TrimSpace(req.Action))
	targetID := strings.TrimSpace(req.TargetID)
	volumeExecutor, volumeSupported := a.executor.(control.MediaSessionVolumeExecutor)

	controlSession := func(session control.MediaSessionInfo, command string) error {
		if err := executor.ControlMediaSession(ctx, session.ID, command); err != nil {
			return fmt.Errorf("%s：%w", mediaGroupSessionLabel(session), err)
		}
		return nil
	}
	pauseSessions := func(items []control.MediaSessionInfo) error {
		var failures []error
		for _, session := range items {
			if err := controlSession(session, "pause"); err != nil {
				failures = append(failures, err)
				continue
			}
			a.setMediaGroupPaused(session.ID, true)
		}
		return errors.Join(failures...)
	}
	controlVolume := func(session control.MediaSessionInfo, value float64) error {
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		if err := volumeExecutor.ControlMediaSessionVolume(ctx, session.ID, "set_volume", value); err != nil {
			return fmt.Errorf("%s：%w", mediaGroupSessionLabel(session), err)
		}
		return nil
	}

	switch action {
	case "pause_all":
		playing := make([]control.MediaSessionInfo, 0, len(sessions))
		for _, session := range sessions {
			if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				continue
			}
			if !session.CanPause {
				return fmt.Errorf("%s 不支持暂停，未执行", mediaGroupSessionLabel(session))
			}
			playing = append(playing, session)
		}
		if len(playing) == 0 {
			return errors.New("当前没有正在播放的来源")
		}
		err = pauseSessions(playing)
	case "resume_paused":
		if len(tracked) == 0 {
			return errors.New("没有由 CAATV 暂停的来源")
		}
		toResume := make([]control.MediaSessionInfo, 0, len(tracked))
		for id := range tracked {
			session, found := byID[id]
			if !found {
				continue
			}
			if !session.CanPlay {
				return fmt.Errorf("%s 当前不能恢复，未执行", mediaGroupSessionLabel(session))
			}
			toResume = append(toResume, session)
		}
		slices.SortFunc(toResume, func(left, right control.MediaSessionInfo) int {
			return strings.Compare(left.ID, right.ID)
		})
		var failures []error
		for _, session := range toResume {
			if controlErr := controlSession(session, "play"); controlErr != nil {
				failures = append(failures, controlErr)
				continue
			}
			a.setMediaGroupPaused(session.ID, false)
		}
		err = errors.Join(failures...)
	case "focus_session":
		target, found := byID[targetID]
		if !found {
			return errors.New("要播放的来源不存在")
		}
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") && !target.CanPlay {
			return fmt.Errorf("%s 当前不能播放", mediaGroupSessionLabel(target))
		}
		others := make([]control.MediaSessionInfo, 0, len(sessions))
		for _, session := range sessions {
			if session.ID == targetID || !strings.EqualFold(strings.TrimSpace(session.Status), "playing") {
				continue
			}
			if !session.CanPause {
				return fmt.Errorf("%s 不支持暂停，未执行", mediaGroupSessionLabel(session))
			}
			others = append(others, session)
		}
		if pauseErr := pauseSessions(others); pauseErr != nil {
			err = pauseErr
			break
		}
		a.setMediaGroupPaused(targetID, false)
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") {
			err = controlSession(target, "play")
		}
	case "duck_others":
		target, found := byID[targetID]
		if !found {
			return errors.New("要突出声音的来源不存在")
		}
		if !strings.EqualFold(strings.TrimSpace(target.Status), "playing") {
			return fmt.Errorf("%s 尚未播放，不能突出声音", mediaGroupSessionLabel(target))
		}
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		targetAudioKey := mediaSessionAudioKey(target)
		if targetAudioKey == "" {
			return fmt.Errorf("%s 缺少音频应用标识", mediaGroupSessionLabel(target))
		}

		changed := false
		for id, restore := range ducked {
			if restore.AudioKey != targetAudioKey {
				continue
			}
			session, exists := byID[id]
			if exists && !session.VolumeAvailable {
				return fmt.Errorf("%s 当前不能恢复独立音量", mediaGroupSessionLabel(session))
			}
			if exists && math.Abs(session.Volume-restore.DuckedVolume) <= 0.08 {
				if volumeErr := controlVolume(session, restore.OriginalVolume); volumeErr != nil {
					return volumeErr
				}
			}
			a.clearMediaGroupDucked(id)
			delete(ducked, id)
			changed = true
		}

		trackedAudioKeys := map[string]struct{}{}
		for _, restore := range ducked {
			trackedAudioKeys[restore.AudioKey] = struct{}{}
		}
		seenAudioKeys := map[string]struct{}{targetAudioKey: {}}
		var failures []error
		for _, session := range sessions {
			if !strings.EqualFold(strings.TrimSpace(session.Status), "playing") || !session.VolumeAvailable || session.Muted {
				continue
			}
			audioKey := mediaSessionAudioKey(session)
			if audioKey == "" {
				continue
			}
			if _, seen := seenAudioKeys[audioKey]; seen {
				continue
			}
			seenAudioKeys[audioKey] = struct{}{}
			if _, alreadyDucked := trackedAudioKeys[audioKey]; alreadyDucked {
				continue
			}
			if session.Volume <= mediaGroupDuckedVolume+0.03 {
				continue
			}
			if volumeErr := controlVolume(session, mediaGroupDuckedVolume); volumeErr != nil {
				failures = append(failures, volumeErr)
				continue
			}
			a.setMediaGroupDucked(session, session.Volume)
			trackedAudioKeys[audioKey] = struct{}{}
			changed = true
		}
		err = errors.Join(failures...)
		state := a.mediaGroupState()
		if state.AudioRestoreCount == 0 {
			a.setMediaGroupAudioTarget("")
			if !changed && err == nil {
				return errNoOtherMediaToDuck
			}
		} else {
			a.setMediaGroupAudioTarget(targetID)
		}
	case "restore_ducked":
		if !volumeSupported {
			return errors.New("应用独立音量不可用")
		}
		if len(ducked) == 0 {
			return errors.New("没有由 CAATV 压低的应用音量")
		}
		ids := make([]string, 0, len(ducked))
		for id := range ducked {
			ids = append(ids, id)
		}
		slices.Sort(ids)
		var failures []error
		for _, id := range ids {
			restore := ducked[id]
			session, found := byID[id]
			if !found {
				a.clearMediaGroupDucked(id)
				continue
			}
			if !session.VolumeAvailable {
				failures = append(failures, fmt.Errorf("%s 当前不能恢复独立音量", mediaGroupSessionLabel(session)))
				continue
			}
			if math.Abs(session.Volume-restore.DuckedVolume) > 0.08 {
				// The user or another application changed the volume after CAATV
				// lowered it. Preserve that newer choice instead of overwriting it.
				a.clearMediaGroupDucked(id)
				continue
			}
			if volumeErr := controlVolume(session, restore.OriginalVolume); volumeErr != nil {
				failures = append(failures, volumeErr)
				continue
			}
			a.clearMediaGroupDucked(id)
		}
		err = errors.Join(failures...)
	default:
		return errors.New("不支持的多来源播放动作")
	}
	a.invalidateMediaSessions()
	return err
}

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
	case "video_seek", "video_speed_down", "video_speed_reset", "video_speed_up", "video_captions_toggle", "video_quality_menu", "video_page_mute", "video_set_volume", "video_helper_fullscreen":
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

func (a *App) performPointerAction(ctx context.Context, req actionRequest) error {
	switch req.Action {
	case "move":
		return a.executor.MovePointer(ctx, req.DX, req.DY)
	case "scroll":
		return a.executor.Scroll(ctx, req.Delta)
	case "click":
		return a.executor.Click(ctx, req.Button, false)
	case "double_click":
		return a.executor.Click(ctx, req.Button, true)
	case "down":
		return a.executor.ButtonDown(ctx, req.Button)
	case "up":
		return a.executor.ButtonUp(ctx, req.Button)
	case "locate":
		for index, dx := range []float64{72, -144, 144, -144, 144, -72} {
			if err := a.executor.MovePointer(ctx, dx, 0); err != nil {
				return err
			}
			if index == 5 {
				break
			}
			timer := time.NewTimer(45 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
		}
		return nil
	default:
		return errors.New("未知指针动作")
	}
}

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

func (a *App) requireMacroManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireLauncherManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireWakeManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireFileManager(w http.ResponseWriter, r *http.Request) (store.PairedDevice, bool) {
	if isHostLocalRequest(r) {
		return store.PairedDevice{Label: "Host Console"}, true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return store.PairedDevice{}, false
	}
	if !a.assertControllable(w, device.Token) {
		return store.PairedDevice{}, false
	}
	return device, true
}

func (a *App) requireFileAccess(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

func (a *App) requireFileMediaAccess(w http.ResponseWriter, r *http.Request) bool {
	if isLocalNetworkRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

func (a *App) requirePreviewAccess(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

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

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	a.acquireControl(device.Token, device.Label)

	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
		a.releaseControl(device.Token)
		return
	}
	session := newWSControlSession(conn)
	if !a.registerWSControlSession(device.Token, session) {
		_ = conn.Close()
		a.releaseControl(device.Token)
		return
	}

	var writeMu sync.Mutex
	writeWSJSON := func(payload any) error {
		writeMu.Lock()
		defer writeMu.Unlock()
		_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
		return conn.WriteJSON(payload)
	}

	done := make(chan struct{})
	pingTicker := time.NewTicker(30 * time.Second)
	disconnectReason := "连接结束"
	defer func() {
		close(done)
		pingTicker.Stop()
		releaseCtx, cancelRelease := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelRelease()
		for _, releaseErr := range session.revoke(releaseCtx, a.executor) {
			a.logger.Printf("ws pointer release failed: label=%q remote=%s err=%v", device.Label, r.RemoteAddr, releaseErr)
		}
		a.unregisterWSControlSession(device.Token, session)
		a.releaseControl(device.Token)
		a.logEvent("控制设备断开：%s（%s）", device.Label, disconnectReason)
	}()

	a.logEvent("控制设备连接：%s", device.Label)
	_ = a.store.TouchDevice(device.Token)

	conn.SetReadLimit(2048)
	_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error {
		return conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	})
	if err := writeWSJSON(map[string]string{"type": "ready"}); err != nil {
		disconnectReason = "写入就绪消息失败：" + err.Error()
		return
	}

	go func() {
		for {
			select {
			case <-pingTicker.C:
				writeMu.Lock()
				_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
				err := conn.WriteMessage(websocket.PingMessage, nil)
				writeMu.Unlock()
				if err != nil {
					a.logger.Printf("ws ping failed: label=%q remote=%s err=%v", device.Label, r.RemoteAddr, err)
					_ = conn.Close()
					return
				}
			case <-done:
				return
			}
		}
	}()

	for {
		var msg wsMessage
		if err := conn.ReadJSON(&msg); err != nil {
			disconnectReason = describeWSClose(err)
			a.logger.Printf("ws disconnected: label=%q remote=%s reason=%s", device.Label, r.RemoteAddr, disconnectReason)
			break
		}

		_ = conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		session.mu.Lock()
		if session.revoked {
			session.mu.Unlock()
			disconnectReason = "主控已切换给其他设备"
			break
		}
		if _, stillPaired := a.store.ValidateToken(device.Token); !stillPaired {
			session.mu.Unlock()
			_ = writeWSJSON(map[string]string{"type": "device_removed"})
			disconnectReason = "配对设备已解绑"
			break
		}
		if response, ok := wsHeartbeatResponse(msg); ok {
			session.mu.Unlock()
			if err := writeWSJSON(response); err != nil {
				disconnectReason = "写入心跳响应失败：" + err.Error()
				break
			}
			continue
		}
		handleErr := a.handleWSMessage(r.Context(), msg)
		trackWSPointerButton(session.pressed, msg, handleErr)
		session.mu.Unlock()
		if handleErr != nil {
			if writeErr := writeWSJSON(map[string]string{"type": "error", "message": handleErr.Error()}); writeErr != nil {
				disconnectReason = "写入错误消息失败：" + writeErr.Error()
				break
			}
		}
	}
}

func trackWSPointerButton(pressed map[string]struct{}, msg wsMessage, actionErr error) {
	if actionErr != nil {
		return
	}
	button := strings.ToLower(strings.TrimSpace(msg.Button))
	if button == "" {
		return
	}
	switch msg.Type {
	case "pointer.down":
		pressed[button] = struct{}{}
	case "pointer.up":
		delete(pressed, button)
	}
}

func releaseWSPointerButtons(ctx context.Context, executor control.Executor, pressed map[string]struct{}) []error {
	buttons := make([]string, 0, len(pressed))
	for button := range pressed {
		buttons = append(buttons, button)
	}
	slices.Sort(buttons)

	errs := make([]error, 0, len(buttons))
	for _, button := range buttons {
		if err := executor.ButtonUp(ctx, button); err != nil {
			errs = append(errs, fmt.Errorf("release %s: %w", button, err))
			continue
		}
		delete(pressed, button)
	}
	return errs
}

func (session *wsControlSession) revoke(ctx context.Context, executor control.Executor) []error {
	session.mu.Lock()
	session.revoked = true
	conn := session.conn
	pressed := session.pressed
	session.pressed = map[string]struct{}{}
	session.mu.Unlock()

	if conn != nil {
		_ = conn.Close()
	}
	errs := releaseWSPointerButtons(ctx, executor, pressed)
	if len(pressed) > 0 {
		session.mu.Lock()
		for button := range pressed {
			session.pressed[button] = struct{}{}
		}
		session.mu.Unlock()
	}
	return errs
}

func wsHeartbeatResponse(msg wsMessage) (map[string]string, bool) {
	if msg.Type != "ping" {
		return nil, false
	}
	return map[string]string{"type": "pong"}, true
}

func (a *App) handleWSMessage(ctx context.Context, msg wsMessage) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	switch msg.Type {
	case "pointer.move":
		return a.executor.MovePointer(ctx, msg.DX, msg.DY)
	case "pointer.scroll":
		return a.executor.Scroll(ctx, msg.Delta)
	case "pointer.click":
		return a.executor.Click(ctx, msg.Button, false)
	case "pointer.double_click":
		return a.executor.Click(ctx, msg.Button, true)
	case "pointer.down":
		return a.executor.ButtonDown(ctx, msg.Button)
	case "pointer.up":
		return a.executor.ButtonUp(ctx, msg.Button)
	case "ping":
		return nil
	default:
		return fmt.Errorf("unknown ws message: %s", msg.Type)
	}
}

func describeWSClose(err error) string {
	var closeErr *websocket.CloseError
	if errors.As(err, &closeErr) {
		switch closeErr.Code {
		case websocket.CloseNormalClosure:
			return "客户端正常关闭"
		case websocket.CloseGoingAway:
			return "客户端离开页面或网络切换"
		case websocket.CloseNoStatusReceived:
			return "连接关闭，未提供关闭码"
		}
		if closeErr.Text != "" {
			return fmt.Sprintf("关闭码 %d：%s", closeErr.Code, closeErr.Text)
		}
		return fmt.Sprintf("关闭码 %d", closeErr.Code)
	}

	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "读超时或心跳超时"
	}
	if errors.Is(err, net.ErrClosed) {
		return "连接已关闭"
	}
	return err.Error()
}

func (a *App) runShortcut(ctx context.Context, action string) error {
	switch action {
	case "alt_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"alt"})
	case "desktop":
		return a.executor.KeyTap(ctx, "d", []string{"win"})
	case "browser_back":
		return a.executor.KeyTap(ctx, "left", []string{"alt"})
	case "browser_forward":
		return a.executor.KeyTap(ctx, "right", []string{"alt"})
	case "browser_refresh":
		return a.executor.KeyTap(ctx, "r", []string{"ctrl"})
	case "browser_new_tab":
		return a.executor.KeyTap(ctx, "t", []string{"ctrl"})
	case "browser_close_tab":
		return a.executor.KeyTap(ctx, "w", []string{"ctrl"})
	case "browser_reopen_tab":
		return a.executor.KeyTap(ctx, "t", []string{"ctrl", "shift"})
	case "browser_next_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"ctrl"})
	case "browser_prev_tab":
		return a.executor.KeyTap(ctx, "tab", []string{"ctrl", "shift"})
	case "browser_address":
		return a.executor.KeyTap(ctx, "l", []string{"ctrl"})
	case "browser_fullscreen":
		return a.executor.KeyTap(ctx, "f11", nil)
	case "browser_zoom_in":
		return a.executor.KeyTap(ctx, "plus", []string{"ctrl"})
	case "browser_zoom_out":
		return a.executor.KeyTap(ctx, "minus", []string{"ctrl"})
	case "browser_page_up":
		return a.executor.KeyTap(ctx, "pageup", nil)
	case "browser_page_down":
		return a.executor.KeyTap(ctx, "pagedown", nil)
	case "video_seek_back":
		return a.executor.KeyTap(ctx, "left", nil)
	case "video_seek_back_30":
		for range 3 {
			if err := a.executor.KeyTap(ctx, "left", nil); err != nil {
				return err
			}
		}
		return nil
	case "video_seek_forward":
		return a.executor.KeyTap(ctx, "right", nil)
	case "video_seek_forward_30":
		for range 3 {
			if err := a.executor.KeyTap(ctx, "right", nil); err != nil {
				return err
			}
		}
		return nil
	case "video_danmaku_toggle":
		return a.executor.KeyTap(ctx, "d", nil)
	case "video_web_fullscreen":
		return a.executor.KeyTap(ctx, "w", nil)
	case "video_player_fullscreen":
		return a.executor.KeyTap(ctx, "f", nil)
	case "video_prev_episode":
		return a.executor.KeyTap(ctx, "bracketleft", nil)
	case "video_next_episode":
		return a.executor.KeyTap(ctx, "bracketright", nil)
	case "space":
		return a.executor.KeyTap(ctx, "space", nil)
	default:
		return fmt.Errorf("unsupported shortcut: %s", action)
	}
}

func (a *App) requirePairedDevice(w http.ResponseWriter, r *http.Request) (store.PairedDevice, bool) {
	token := tokenFromRequest(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
		return store.PairedDevice{}, false
	}
	device, ok := a.store.ValidateToken(token)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "设备令牌无效"})
		return store.PairedDevice{}, false
	}
	return device, true
}

func (a *App) currentDevice(r *http.Request) (store.PairedDevice, bool) {
	token := tokenFromRequest(r)
	if token == "" {
		return store.PairedDevice{}, false
	}
	return a.store.ValidateToken(token)
}

func (a *App) assertControllable(w http.ResponseWriter, token string) bool {
	ok, _ := a.canControl(token)
	return ok
}

func (a *App) acquireControl(token, label string) bool {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	if strings.TrimSpace(token) == "" {
		return false
	}
	a.activeConnCount[token]++
	a.activeLabels[token] = firstNonEmpty(strings.TrimSpace(label), "未命名设备")
	return true
}

func (a *App) releaseControl(token string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()

	if a.activeConnCount[token] > 1 {
		a.activeConnCount[token]--
		return
	}
	delete(a.activeConnCount, token)
	delete(a.activeLabels, token)
}

func (a *App) canControl(token string) (bool, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()
	return true, a.activeControllerSummaryLocked()
}

func (a *App) registerWSControlSession(token string, session *wsControlSession) bool {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	if a.controlSwitching || a.activeToken != token {
		return false
	}
	if a.controlWSSessions == nil {
		a.controlWSSessions = map[string]map[*wsControlSession]struct{}{}
	}
	if a.controlWSSessions[token] == nil {
		a.controlWSSessions[token] = map[*wsControlSession]struct{}{}
	}
	a.controlWSSessions[token][session] = struct{}{}
	return true
}

func (a *App) unregisterWSControlSession(token string, session *wsControlSession) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	sessions := a.controlWSSessions[token]
	delete(sessions, session)
	if len(sessions) == 0 {
		delete(a.controlWSSessions, token)
	}
}

func (a *App) renameActiveController(token, label string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	if a.activeConnCount[token] > 0 {
		a.activeLabels[token] = firstNonEmpty(strings.TrimSpace(label), "未命名设备")
	}
}

func (a *App) dropPairedDeviceControl(token string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	delete(a.activeConnCount, token)
	delete(a.activeLabels, token)
}

func (a *App) activeController() (string, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()
	if len(a.activeConnCount) == 1 {
		for token := range a.activeConnCount {
			return token, a.activeLabels[token]
		}
	}
	return "", a.activeControllerSummaryLocked()
}

func (a *App) requestControlTakeover(token, label string) ControlTakeoverInfo {
	return ControlTakeoverInfo{Active: false}
}

func (a *App) respondControlTakeover(id string, approve bool) (ControlTakeoverInfo, error) {
	return ControlTakeoverInfo{Active: false}, nil
}

func (a *App) currentTakeoverInfo() *ControlTakeoverInfo {
	return nil
}

func (a *App) activeControllerSummaryLocked() string {
	labels := make([]string, 0, len(a.activeConnCount))
	for token, count := range a.activeConnCount {
		if count <= 0 {
			continue
		}
		labels = append(labels, firstNonEmpty(a.activeLabels[token], "未命名设备"))
	}
	slices.Sort(labels)
	if len(labels) == 0 {
		return ""
	}
	if len(labels) <= 3 {
		return strings.Join(labels, "、")
	}
	return strings.Join(labels[:3], "、") + fmt.Sprintf(" 等 %d 台设备", len(labels))
}

func (a *App) pairedDevicesSnapshot() []store.PairedDevice {
	devices := a.store.ListPairedDevices()
	a.controlMu.RLock()
	activeIDs := make(map[string]bool, len(a.activeConnCount))
	for token, count := range a.activeConnCount {
		if count > 0 {
			activeIDs[store.DeviceID(token)] = true
		}
	}
	a.controlMu.RUnlock()
	for idx := range devices {
		devices[idx].Active = devices[idx].ID != "" && activeIDs[devices[idx].ID]
	}
	return devices
}

func sanitizePairedDevice(device store.PairedDevice) store.PairedDevice {
	device.ID = store.DeviceID(device.Token)
	device.Token = ""
	return device
}

func (a *App) pairCodeValue() string {
	a.pairMu.RLock()
	defer a.pairMu.RUnlock()
	return a.pairCode
}

func (a *App) setPairCode(code string) {
	a.pairMu.Lock()
	defer a.pairMu.Unlock()
	a.pairCode = code
}

func (a *App) pairURL() string {
	return a.primaryURL + "/remote?pairCode=" + url.QueryEscape(a.pairCodeValue())
}

func (a *App) logEvent(format string, args ...any) {
	message := fmt.Sprintf(format, args...)
	a.logger.Println(message)

	a.eventMu.Lock()
	defer a.eventMu.Unlock()

	a.events = append([]Event{{
		At:      time.Now(),
		Message: message,
	}}, a.events...)
	if len(a.events) > 32 {
		a.events = a.events[:32]
	}
}

func (a *App) listEvents() []Event {
	a.eventMu.Lock()
	defer a.eventMu.Unlock()

	out := make([]Event, len(a.events))
	copy(out, a.events)
	return out
}

func (a *App) logSnapshot(limit int) (LogSnapshot, error) {
	logPath := filepath.Join(a.store.DataDir(), "logs", "caatv.log")
	lines, err := readRecentLines(logPath, limit, 256*1024)
	if err != nil {
		return LogSnapshot{}, err
	}
	return LogSnapshot{Path: logPath, Lines: lines}, nil
}

func readRecentLines(path string, limit int, maxBytes int64) ([]string, error) {
	if limit <= 0 {
		limit = 120
	}
	file, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("读取日志失败: %w", err)
	}
	defer file.Close()

	stat, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("读取日志状态失败: %w", err)
	}
	start := int64(0)
	if stat.Size() > maxBytes {
		start = stat.Size() - maxBytes
	}
	if _, err := file.Seek(start, 0); err != nil {
		return nil, fmt.Errorf("定位日志失败: %w", err)
	}
	buffer, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("读取日志失败: %w", err)
	}

	content := strings.ReplaceAll(string(buffer), "\r\n", "\n")
	lines := strings.Split(content, "\n")
	if start > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	if len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	if lines == nil {
		return []string{}, nil
	}
	return lines, nil
}

func boundedInt(raw string, fallback, minValue, maxValue int) int {
	value, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		value = fallback
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func discoverURLs(addr string) []string {
	port := parsePort(addr)
	candidates := []string{}

	host := parseHost(addr)
	if host != "" && host != "0.0.0.0" && host != "::" {
		candidates = append(candidates, fmt.Sprintf("http://%s:%s", host, port))
	}

	interfaces, _ := net.Interfaces()
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, rawAddr := range addrs {
			var ip net.IP
			switch addr := rawAddr.(type) {
			case *net.IPNet:
				ip = addr.IP
			case *net.IPAddr:
				ip = addr.IP
			}
			if ip == nil {
				continue
			}
			ip = ip.To4()
			if ip == nil || ip.IsLoopback() {
				continue
			}
			candidates = append(candidates, fmt.Sprintf("http://%s:%s", ip.String(), port))
		}
	}

	candidates = append(candidates, fmt.Sprintf("http://127.0.0.1:%s", port))
	seen := map[string]struct{}{}
	out := []string{}
	for _, candidate := range candidates {
		if _, ok := seen[candidate]; ok {
			continue
		}
		seen[candidate] = struct{}{}
		out = append(out, candidate)
	}
	slices.SortStableFunc(out, func(a, b string) int {
		aPriority := hostURLPriority(a)
		bPriority := hostURLPriority(b)
		switch {
		case aPriority < bPriority:
			return -1
		case aPriority > bPriority:
			return 1
		case a < b:
			return -1
		case a > b:
			return 1
		default:
			return 0
		}
	})
	return out
}

func hostURLPriority(rawURL string) int {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return 80
	}
	host := parsed.Hostname()
	if strings.EqualFold(host, "localhost") {
		return 90
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return 30
	}
	if ip.IsLoopback() {
		return 90
	}
	ip4 := ip.To4()
	if ip4 == nil {
		if ip.IsPrivate() {
			return 5
		}
		return 20
	}
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		return 0
	case ip4[0] == 10:
		return 1
	case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
		return 2
	case ip4[0] == 100 && ip4[1]&0xc0 == 64:
		return 50
	case ip4[0] == 169 && ip4[1] == 254:
		return 60
	default:
		return 20
	}
}

func parsePort(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return strings.TrimPrefix(addr, ":")
	}
	if host, port, err := net.SplitHostPort(addr); err == nil {
		_ = host
		return port
	}
	return "4545"
}

func parseHost(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return ""
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	if strings.HasPrefix(host, "[") && strings.HasSuffix(host, "]") {
		return strings.Trim(host, "[]")
	}
	return host
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isHostLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	return isLocalInterfaceIP(ip)
}

func isLocalInterfaceIP(ip net.IP) bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, rawAddr := range addrs {
			var candidate net.IP
			switch addr := rawAddr.(type) {
			case *net.IPNet:
				candidate = addr.IP
			case *net.IPAddr:
				candidate = addr.IP
			}
			if candidate != nil && candidate.Equal(ip) {
				return true
			}
		}
	}
	return false
}

func (a *App) trustedLANPairAllowed(r *http.Request) bool {
	return a.store.TrustedLANEnabled() && isLocalNetworkRequest(r)
}

func isLocalNetworkRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	return ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
}

func randomPairCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "454545"
	}
	return fmt.Sprintf("%06d", n.Int64()+100000)
}

func sanitizeLabel(label string) string {
	label = strings.TrimSpace(label)
	if label == "" {
		label = "Phone Remote"
	}
	if len([]rune(label)) > 24 {
		label = string([]rune(label)[:24])
	}
	return label
}

func sanitizeID(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	var builder strings.Builder
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z':
			builder.WriteRune(char)
		case char >= 'A' && char <= 'Z':
			builder.WriteRune(char)
		case char >= '0' && char <= '9':
			builder.WriteRune(char)
		case char == '-' || char == '_':
			builder.WriteRune(char)
		}
	}
	out := builder.String()
	if len(out) > 48 {
		return out[:48]
	}
	return out
}

func trimRunes(value string, limit int) string {
	value = strings.TrimSpace(value)
	if limit <= 0 {
		return value
	}
	runes := []rune(value)
	if len(runes) > limit {
		return string(runes[:limit])
	}
	return value
}

func sanitizeModifiers(modifiers []string) []string {
	allowed := map[string]bool{
		"alt": true, "ctrl": true, "shift": true, "win": true,
	}
	out := []string{}
	seen := map[string]bool{}
	for _, modifier := range modifiers {
		modifier = strings.ToLower(strings.TrimSpace(modifier))
		if !allowed[modifier] || seen[modifier] {
			continue
		}
		seen[modifier] = true
		out = append(out, modifier)
	}
	return out
}

func clampInt(value, minValue, maxValue int) int {
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

func tokenFromRequest(r *http.Request) string {
	if token := strings.TrimSpace(r.Header.Get("X-CAATV-Token")); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	if token := strings.TrimSpace(r.URL.Query().Get("token")); token != "" {
		return token
	}
	if cookie, err := r.Cookie(authCookieName); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 365,
		SameSite: http.SameSiteLaxMode,
	})
}

func firstURLInText(value string) string {
	for _, field := range strings.Fields(value) {
		candidate := strings.Trim(field, " \t\r\n\"'<>[](){}，。；、.,;!?:")
		if strings.HasPrefix(strings.ToLower(candidate), "http://") || strings.HasPrefix(strings.ToLower(candidate), "https://") {
			return candidate
		}
	}
	return ""
}

func mustSub(root fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(root, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (a *App) currentScheduledShutdown() ScheduledShutdownInfo {
	a.shutdownMu.Lock()
	defer a.shutdownMu.Unlock()

	if a.scheduledShutdown.Active && !a.scheduledShutdown.ShutdownAt.IsZero() && time.Now().After(a.scheduledShutdown.ShutdownAt) {
		a.scheduledShutdown = ScheduledShutdownInfo{}
	}
	return a.scheduledShutdown
}

func (a *App) recordSystemAction(action string) {
	if seconds, powerAction, ok := powerScheduleSeconds(action); ok {
		now := time.Now()
		a.shutdownMu.Lock()
		a.scheduledShutdown = ScheduledShutdownInfo{
			Active:      true,
			Action:      powerAction,
			Label:       scheduledPowerLabel(powerAction),
			Seconds:     seconds,
			ScheduledAt: now,
			ShutdownAt:  now.Add(time.Duration(seconds) * time.Second),
		}
		a.shutdownMu.Unlock()
		return
	}

	switch action {
	case "shutdown_cancel", "shutdown", "restart":
		a.shutdownMu.Lock()
		a.scheduledShutdown = ScheduledShutdownInfo{}
		a.shutdownMu.Unlock()
	}
}

func powerScheduleSeconds(action string) (int, string, bool) {
	powerAction := ""
	rawSeconds := ""
	switch {
	case strings.HasPrefix(action, "shutdown_schedule_"):
		powerAction = "shutdown"
		rawSeconds = strings.TrimPrefix(action, "shutdown_schedule_")
	case strings.HasPrefix(action, "restart_schedule_"):
		powerAction = "restart"
		rawSeconds = strings.TrimPrefix(action, "restart_schedule_")
	default:
		return 0, "", false
	}
	seconds, err := strconv.Atoi(rawSeconds)
	if err != nil || seconds <= 0 {
		return 0, "", false
	}
	return seconds, powerAction, true
}

func scheduledPowerLabel(action string) string {
	switch action {
	case "restart":
		return "重启"
	default:
		return "关机"
	}
}

func isDangerous(action string) bool {
	normalized := strings.ToLower(strings.TrimSpace(action))
	switch normalized {
	case "sleep", "restart", "shutdown", "display_off":
		return true
	default:
		return strings.HasPrefix(normalized, "shutdown_schedule_") ||
			strings.HasPrefix(normalized, "restart_schedule_") ||
			strings.HasPrefix(normalized, "display_power_off_") ||
			strings.HasPrefix(normalized, "display_sleep_") ||
			isDangerousDisplayVCPAction(normalized)
	}
}

func isDangerousDisplayVCPAction(action string) bool {
	if !strings.HasPrefix(action, "display_vcp_") {
		return false
	}
	rest := strings.TrimPrefix(action, "display_vcp_")
	codeText, rest, ok := strings.Cut(rest, "_")
	if !ok {
		return false
	}
	valueText, _, ok := strings.Cut(rest, "_")
	if !ok {
		return false
	}
	code, err := parseDisplayActionUint(codeText)
	if err != nil || code != 0xD6 {
		return false
	}
	value, err := parseDisplayActionUint(valueText)
	return err == nil && value != 0x01
}

func parseDisplayActionUint(value string) (uint64, error) {
	text := strings.TrimSpace(value)
	base := 10
	digits := text
	if strings.HasPrefix(strings.ToLower(digits), "0x") {
		base = 16
		digits = digits[2:]
	} else if strings.ContainsAny(strings.ToLower(digits), "abcdef") {
		base = 16
	}
	return strconv.ParseUint(digits, base, 32)
}

func actionSummary(req actionRequest) string {
	switch req.Type {
	case "text":
		return "文本输入"
	case "key":
		return fmt.Sprintf("按键 %s", req.Key)
	case "shortcut":
		return req.Action
	case "video":
		return "当前播放 " + req.Action
	case "media":
		return "媒体控制 " + req.Action
	case "media_session":
		return "媒体会话 " + req.TargetID + " " + req.Action
	case "media_group":
		return "多来源媒体 " + req.Action + " " + req.TargetID
	case "cast":
		return "投屏控制 " + req.Action
	case "pointer":
		return "指针 " + req.Action
	case "system":
		return "系统控制 " + req.Action
	case "scene":
		return "场景 " + req.Action + " " + req.TargetID
	case "launcher":
		return "启动器 " + req.TargetID
	case "tv":
		return "TV Mode " + req.TargetID
	case "macro":
		return "宏命令 " + req.TargetID
	default:
		return req.Type
	}
}
