package app

import (
	"caatv/internal/control"
	"caatv/internal/store"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/gorilla/websocket"
	"io/fs"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

type Options struct {
	// DisableNetworkServices keeps tests and embedded HTTP-only hosts off LAN discovery ports.
	DisableNetworkServices bool
	Addr                   string
	DeviceName             string
	Store                  *store.Store
	Executor               control.Executor
	Logger                 *log.Logger
	Assets                 fs.FS
}

type App struct {
	deviceName         string
	store              *store.Store
	executor           control.Executor
	logger             *log.Logger
	staticFS           fs.FS
	addr               string
	urls               []string
	primaryURL         string
	networkURLs        func() []string
	browserHelperToken string

	upgrader websocket.Upgrader

	pairMu   sync.RWMutex
	pairCode string

	controlMu       sync.RWMutex
	activeConnCount map[string]int
	activeLabels    map[string]string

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
	audioRoutingRevision   uint64
	applicationMu          sync.Mutex
	runningApplications    []control.RunningApplicationInfo
	applicationError       string
	applicationsUpdated    time.Time
	applicationsFetching   bool

	shutdownMu        sync.Mutex
	scheduledShutdown ScheduledShutdownInfo

	castMu                    sync.RWMutex
	castPlaybackModeMu        sync.Mutex
	castSession               CastStatus
	castQueue                 []CastQueueItem
	castBackStack             []CastQueueItem
	castQueueRevision         uint64
	castQueueLastChange       *CastQueueChange
	castQueueUndo             *castQueueUndoState
	castQueuePersisted        bool
	castQueuePlaybackMode     string
	castPlaybackModeActor     string
	castPlaybackModeChangedAt time.Time
	castReceiverRelaunchAt    time.Time
	castPrepared              preparedCastStart
	castRecoveryTimer         *time.Timer
	nvaHTTPClient             *http.Client
	mpv                       *mpvBackend
	browserMu                 sync.RWMutex
	browserSource             BrowserSource
	browserSources            map[string]BrowserSource
	browserCommand            BrowserCommand
	browserAutomationMu       sync.Mutex
	browserAutomationState    map[string]string
	browserRuleOverrides      map[string]browserPlaybackRuleOverride
	browserAudioFocusMu       sync.Mutex
	browserAudioFocus         browserAudioFocusRuntime
	browserAudioSuppressions  map[string]string
	dlnaUUID                  string
	dialUUID                  string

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
			CheckOrigin:     sameBrowserOrigin,
		},
		activeConnCount:          map[string]int{},
		activeLabels:             map[string]string{},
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
	helperSecret := make([]byte, 32)
	if _, err := rand.Read(helperSecret); err != nil {
		return nil, fmt.Errorf("browser helper credential: %w", err)
	}
	app.browserHelperToken = hex.EncodeToString(helperSecret)
	app.mpv = newMPVBackend(app)
	app.dlnaUUID = stableDLNAUUID(app.deviceName, app.primaryURL)
	app.dialUUID = stableDIALUUID(app.deviceName, app.primaryURL)
	app.mdnsID, err = opts.Store.EnsureReceiverID(stableMDNSID(app.deviceName, app.primaryURL))
	if err != nil {
		return nil, fmt.Errorf("persist receiver identity: %w", err)
	}
	app.logEvent("服务启动，主机名 %s，执行器 %s", opts.DeviceName, opts.Executor.Name())
	app.restorePersistedCastQueue(opts.Store.CastQueue())
	if !opts.DisableNetworkServices {
		app.networkURLs = func() []string { return discoverURLs(opts.Addr) }
		app.startDLNAResponder()
		app.startMDNSResponder()
		app.startFCastReceiver(":46899")
	}
	app.startCastReceiverWatchdog()
	app.startPlaybackObserver()
	app.startBrowserAudioFocusWatchdog()
	return app, nil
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
	})
}

func (a *App) PrimaryRemoteURL() string {
	if urls := a.ListenURLs(); len(urls) > 0 {
		return urls[0]
	}
	return a.primaryURL
}

func (a *App) ListenURLs() []string {
	if a.networkURLs != nil {
		return append([]string(nil), a.networkURLs()...)
	}
	out := make([]string, len(a.urls))
	copy(out, a.urls)
	return out
}

func (a *App) ExecutorName() string {
	return a.executor.Name()
}
