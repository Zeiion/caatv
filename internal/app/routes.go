package app

import (
	"encoding/json"
	"net/http"
	"runtime/debug"
	"time"
)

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
	mux.HandleFunc("/api/cast/bilibili", a.handleBilibiliCast)
	mux.HandleFunc("/api/cast/control", a.handleCastControl)
	mux.HandleFunc("/api/cast/receiver", a.handleCastReceiverUpdate)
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
		// The desktop supervisor only needs the local HTTP event loop. Avoid
		// snapshots, device queries and an access log write on every probe.
		if r.URL.Path == "/api/healthz" {
			if !isLoopbackRequest(r) {
				http.Error(w, "loopback only", http.StatusForbidden)
			} else if r.Method != http.MethodGet {
				w.Header().Set("Allow", http.MethodGet)
				w.WriteHeader(http.StatusMethodNotAllowed)
			} else {
				w.WriteHeader(http.StatusNoContent)
			}
			return
		}
		start := time.Now()
		mux.ServeHTTP(w, r)
		a.logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
	return a.recoverHTTP(a.protectBrowserRequests(handler))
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

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
