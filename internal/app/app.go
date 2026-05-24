package app

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"math/big"
	"net"
	"net/http"
	"net/url"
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

	controlMu       sync.RWMutex
	activeToken     string
	activeLabel     string
	activeConnCount map[string]int

	eventMu sync.Mutex
	events  []Event

	shutdownMu        sync.Mutex
	scheduledShutdown ScheduledShutdownInfo

	castMu      sync.RWMutex
	castSession CastStatus
	dlnaUUID    string
}

type Event struct {
	At      time.Time `json:"at"`
	Message string    `json:"message"`
}

type bootstrapResponse struct {
	DeviceName        string                `json:"deviceName"`
	Executor          string                `json:"executor"`
	Platform          string                `json:"platform"`
	PairCode          string                `json:"pairCode"`
	PairURL           string                `json:"pairURL"`
	PrimaryURL        string                `json:"primaryURL"`
	URLs              []string              `json:"urls"`
	Paired            bool                  `json:"paired"`
	DeviceLabel       string                `json:"deviceLabel,omitempty"`
	CanControl        bool                  `json:"canControl"`
	ControllerLabel   string                `json:"controllerLabel,omitempty"`
	TrustedLAN        bool                  `json:"trustedLAN"`
	RequiresPairCode  bool                  `json:"requiresPairCode"`
	Launchers         []store.Launcher      `json:"launchers"`
	TVProfiles        []store.TVProfile     `json:"tvProfiles"`
	NoopDescription   string                `json:"noopDescription,omitempty"`
	HostConsoleURL    string                `json:"hostConsoleURL"`
	SupportsHaptics   bool                  `json:"supportsHaptics"`
	DefaultTouchMode  string                `json:"defaultTouchMode"`
	ScheduledShutdown ScheduledShutdownInfo `json:"scheduledShutdown"`
	Cast              CastStatus            `json:"cast"`
}

type hostResponse struct {
	DeviceName        string                `json:"deviceName"`
	Executor          string                `json:"executor"`
	Platform          string                `json:"platform"`
	PairCode          string                `json:"pairCode"`
	PairURL           string                `json:"pairURL"`
	QRCodeURL         string                `json:"qrCodeURL"`
	PrimaryURL        string                `json:"primaryURL"`
	URLs              []string              `json:"urls"`
	ActiveController  string                `json:"activeController,omitempty"`
	TrustedLAN        bool                  `json:"trustedLAN"`
	RequiresPairCode  bool                  `json:"requiresPairCode"`
	PairedDevices     []store.PairedDevice  `json:"pairedDevices"`
	Launchers         []store.Launcher      `json:"launchers"`
	TVProfiles        []store.TVProfile     `json:"tvProfiles"`
	Events            []Event               `json:"events"`
	ScheduledShutdown ScheduledShutdownInfo `json:"scheduledShutdown"`
	Cast              CastStatus            `json:"cast"`
}

type ScheduledShutdownInfo struct {
	Active      bool      `json:"active"`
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
	Confirm   bool     `json:"confirm,omitempty"`
}

type wsMessage struct {
	Type   string  `json:"type"`
	DX     float64 `json:"dx,omitempty"`
	DY     float64 `json:"dy,omitempty"`
	Delta  int     `json:"delta,omitempty"`
	Button string  `json:"button,omitempty"`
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
		activeConnCount: map[string]int{},
	}
	app.dlnaUUID = stableDLNAUUID(app.deviceName, app.primaryURL)
	app.logEvent("服务启动，主机名 %s，执行器 %s", opts.DeviceName, opts.Executor.Name())
	app.startDLNAResponder()
	return app, nil
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/bootstrap", a.handleBootstrap)
	mux.HandleFunc("/api/pair", a.handlePair)
	mux.HandleFunc("/api/pair/refresh", a.handleRefreshPairCode)
	mux.HandleFunc("/api/pair/qr.png", a.handleQRCode)
	mux.HandleFunc("/api/security/trusted-lan", a.handleTrustedLAN)
	mux.HandleFunc("/api/host", a.handleHostInfo)
	mux.HandleFunc("/api/host/action", a.handleHostAction)
	mux.HandleFunc("/api/action", a.handleAction)
	mux.HandleFunc("/api/cast/status", a.handleCastStatus)
	mux.HandleFunc("/api/cast/start", a.handleCastStart)
	mux.HandleFunc("/api/cast/control", a.handleCastControl)
	mux.HandleFunc("/api/cast/stop", a.handleCastStop)
	mux.HandleFunc("/dlna/description.xml", a.handleDLNADescription)
	mux.HandleFunc("/dlna/avtransport.xml", a.handleDLNAAVTransportSCPD)
	mux.HandleFunc("/dlna/renderingcontrol.xml", a.handleDLNARenderingControlSCPD)
	mux.HandleFunc("/dlna/control/avtransport", a.handleDLNAAVTransportControl)
	mux.HandleFunc("/dlna/control/renderingcontrol", a.handleDLNARenderingControl)
	mux.HandleFunc("/ws", a.handleWS)
	mux.HandleFunc("/cast", a.handleCastPage)
	mux.HandleFunc("/desktop", a.handleDesktopPage)
	mux.HandleFunc("/host", a.handleHostPage)
	mux.HandleFunc("/manifest.webmanifest", a.handleStaticFile("manifest.webmanifest", "application/manifest+json"))
	mux.HandleFunc("/sw.js", a.handleStaticFile("sw.js", "application/javascript; charset=utf-8"))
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
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	a.serveStatic(w, "index.html", "text/html; charset=utf-8")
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
	canControl, controllerLabel := a.canControl(tokenFromRequest(r))
	trustedLAN := a.store.TrustedLANEnabled()
	requiresPairCode := !a.trustedLANPairAllowed(r)

	resp := bootstrapResponse{
		DeviceName:        a.deviceName,
		Executor:          a.executor.Name(),
		Platform:          runtime.GOOS,
		PairCode:          a.pairCodeValue(),
		PairURL:           a.pairURL(),
		PrimaryURL:        a.primaryURL,
		URLs:              a.ListenURLs(),
		Paired:            paired,
		CanControl:        canControl,
		ControllerLabel:   controllerLabel,
		TrustedLAN:        trustedLAN,
		RequiresPairCode:  requiresPairCode,
		Launchers:         a.store.Launchers(),
		TVProfiles:        a.store.TVProfiles(),
		HostConsoleURL:    a.primaryURL + "/host",
		SupportsHaptics:   true,
		DefaultTouchMode:  "button",
		ScheduledShutdown: a.currentScheduledShutdown(),
		Cast:              a.currentCastStatus(),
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
	resp := hostResponse{
		DeviceName:        a.deviceName,
		Executor:          a.executor.Name(),
		Platform:          runtime.GOOS,
		PairCode:          a.pairCodeValue(),
		PairURL:           a.pairURL(),
		QRCodeURL:         "/api/pair/qr.png",
		PrimaryURL:        a.primaryURL,
		URLs:              a.ListenURLs(),
		ActiveController:  controllerLabel,
		TrustedLAN:        trustedLAN,
		RequiresPairCode:  !trustedLAN,
		PairedDevices:     a.store.ListPairedDevices(),
		Launchers:         a.store.Launchers(),
		TVProfiles:        a.store.TVProfiles(),
		Events:            a.listEvents(),
		ScheduledShutdown: a.currentScheduledShutdown(),
		Cast:              a.currentCastStatus(),
	}
	writeJSON(w, http.StatusOK, resp)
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
	case "media":
		return a.executor.MediaCommand(ctx, req.Action)
	case "system":
		if isDangerous(req.Action) && !req.Confirm {
			return errors.New("危险操作需要确认")
		}
		if err := a.executor.SystemCommand(ctx, req.Action); err != nil {
			return err
		}
		a.recordSystemAction(req.Action)
		return nil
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
	default:
		return errors.New("未知动作类型")
	}
}

func (a *App) handleWS(w http.ResponseWriter, r *http.Request) {
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	if !a.acquireControl(device.Token, device.Label) {
		_, controllerLabel := a.activeController()
		writeJSON(w, http.StatusConflict, map[string]string{"error": "当前已被其他设备控制", "controller": controllerLabel})
		return
	}

	conn, err := a.upgrader.Upgrade(w, r, nil)
	if err != nil {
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
		_ = conn.Close()
		a.releaseControl(device.Token)
		a.logEvent("主控断开：%s（%s）", device.Label, disconnectReason)
	}()

	a.logEvent("主控连接：%s", device.Label)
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
		if err := a.handleWSMessage(r.Context(), msg); err != nil {
			if writeErr := writeWSJSON(map[string]string{"type": "error", "message": err.Error()}); writeErr != nil {
				disconnectReason = "写入错误消息失败：" + writeErr.Error()
				break
			}
		}
	}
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
	case "video_seek_forward":
		return a.executor.KeyTap(ctx, "right", nil)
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
	ok, controllerLabel := a.canControl(token)
	if ok {
		return true
	}
	writeJSON(w, http.StatusConflict, map[string]string{
		"error":      "当前已被其他设备控制",
		"controller": controllerLabel,
	})
	return false
}

func (a *App) acquireControl(token, label string) bool {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()

	if a.activeToken != "" && a.activeToken != token {
		return false
	}
	a.activeToken = token
	a.activeLabel = label
	a.activeConnCount[token]++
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
	if a.activeToken == token {
		a.activeToken = ""
		a.activeLabel = ""
	}
}

func (a *App) canControl(token string) (bool, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()

	if a.activeToken == "" || a.activeToken == token {
		return true, a.activeLabel
	}
	return false, a.activeLabel
}

func (a *App) activeController() (string, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()
	return a.activeToken, a.activeLabel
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
	return a.primaryURL + "/?pairCode=" + url.QueryEscape(a.pairCodeValue())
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
		aLocal := strings.Contains(a, "127.0.0.1")
		bLocal := strings.Contains(b, "127.0.0.1")
		switch {
		case aLocal && !bLocal:
			return 1
		case !aLocal && bLocal:
			return -1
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

func tokenFromRequest(r *http.Request) string {
	if token := strings.TrimSpace(r.Header.Get("X-CAATV-Token")); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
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
	if seconds, ok := shutdownScheduleSeconds(action); ok {
		now := time.Now()
		a.shutdownMu.Lock()
		a.scheduledShutdown = ScheduledShutdownInfo{
			Active:      true,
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

func shutdownScheduleSeconds(action string) (int, bool) {
	if !strings.HasPrefix(action, "shutdown_schedule_") {
		return 0, false
	}
	seconds, err := strconv.Atoi(strings.TrimPrefix(action, "shutdown_schedule_"))
	if err != nil || seconds <= 0 {
		return 0, false
	}
	return seconds, true
}

func isDangerous(action string) bool {
	switch action {
	case "sleep", "restart", "shutdown":
		return true
	default:
		return strings.HasPrefix(action, "shutdown_schedule_")
	}
}

func actionSummary(req actionRequest) string {
	switch req.Type {
	case "text":
		return "文本输入"
	case "key":
		return fmt.Sprintf("按键 %s", req.Key)
	case "shortcut":
		return req.Action
	case "media":
		return "媒体控制 " + req.Action
	case "system":
		return "系统控制 " + req.Action
	case "launcher":
		return "启动器 " + req.TargetID
	case "tv":
		return "TV Mode " + req.TargetID
	default:
		return req.Type
	}
}
