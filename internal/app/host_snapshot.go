package app

import (
	"caatv/internal/control"
	"caatv/internal/store"
	"net/http"
	"runtime"
	"strings"

	"github.com/skip2/go-qrcode"
)

func (a *App) handleBootstrap(w http.ResponseWriter, r *http.Request) {
	device, paired := a.currentDevice(r)
	if paired {
		setAuthCookie(w, device.Token)
	}
	canControl, controllerLabel := a.canControl(tokenFromRequest(r))
	trustedLAN := a.store.TrustedLANEnabled()
	requiresPairCode := !a.trustedLANPairAllowed(r)
	if !paired && !isHostLocalRequest(r) {
		writeJSON(w, http.StatusOK, bootstrapResponse{
			HostID: a.mdnsID, DeviceName: a.deviceName, Executor: a.executor.Name(), Platform: runtime.GOOS,
			PrimaryURL: a.PrimaryRemoteURL(), URLs: a.ListenURLs(), TrustedLAN: trustedLAN, RequiresPairCode: requiresPairCode,
		})
		return
	}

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
		PrimaryURL:          a.PrimaryRemoteURL(),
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
		HostConsoleURL:      a.PrimaryRemoteURL() + "/host",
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
	if !isHostLocalRequest(r) {
		resp.PairCode = ""
		resp.PairURL = a.PrimaryRemoteURL() + "/remote"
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
	if !isHostLocalRequest(r) {
		if _, ok := a.requirePairedDevice(w, r); !ok {
			return
		}
	}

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
		BrowserHelperToken:  a.browserHelperToken,
		HostID:              a.mdnsID,
		DeviceName:          a.deviceName,
		Executor:            a.executor.Name(),
		Platform:            runtime.GOOS,
		PairCode:            a.pairCodeValue(),
		PairURL:             a.pairURL(),
		QRCodeURL:           "/api/pair/qr.png",
		PrimaryURL:          a.PrimaryRemoteURL(),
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
	if !isHostLocalRequest(r) {
		resp.PairCode = ""
		resp.PairURL = a.PrimaryRemoteURL() + "/remote"
		resp.QRCodeURL = ""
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
	pairURL := a.pairURL()
	// Serve the image through the scoped desktop snapshot. An image request
	// from the WebView would otherwise cross origins without an Origin header.
	pairQRPNG, _ := qrcode.Encode(pairURL, qrcode.Medium, 256)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, desktopShellResponse{
		DeviceName:       a.deviceName,
		Platform:         runtime.GOOS,
		PairCode:         a.pairCodeValue(),
		PairURL:          pairURL,
		PairQRPNG:        pairQRPNG,
		PrimaryURL:       a.PrimaryRemoteURL(),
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
