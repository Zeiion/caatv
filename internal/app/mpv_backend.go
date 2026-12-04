package app

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type MPVStatus struct {
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
	Running   bool   `json:"running"`
	PID       int    `json:"pid,omitempty"`
	Status    string `json:"status"`
	Error     string `json:"error,omitempty"`
}

type mpvPlayOptions struct {
	URL           string
	StartTime     float64
	Volume        *float64
	Speed         *float64
	Headers       map[string]string
	AudioDeviceID string
}

type mpvBackend struct {
	app       *App
	mu        sync.Mutex
	path      string
	cmd       *exec.Cmd
	conn      net.Conn
	reader    *bufio.Reader
	ipcPath   string
	sessionID string
	requestID int
	stopping  bool
	lastError string
	disabled  bool
}

func newMPVBackend(app *App) *mpvBackend {
	testBinary := strings.HasSuffix(strings.ToLower(os.Args[0]), ".test") || strings.HasSuffix(strings.ToLower(os.Args[0]), ".test.exe")
	disabled := testBinary && os.Getenv("CAATV_MPV_INTEGRATION_TEST") != "1"
	backend := &mpvBackend{app: app, disabled: disabled}
	if !disabled {
		backend.path = discoverMPVPath()
	}
	return backend
}

func discoverMPVPath() string {
	candidates := []string{strings.TrimSpace(os.Getenv("CAATV_MPV_PATH"))}
	if found, err := exec.LookPath("mpv"); err == nil {
		candidates = append(candidates, found)
	}
	if executable, err := os.Executable(); err == nil {
		base := filepath.Dir(executable)
		candidates = append(candidates, filepath.Join(base, "mpv.exe"), filepath.Join(base, "tools", "mpv.exe"))
	}
	if runtime.GOOS == "windows" {
		candidates = append(candidates,
			filepath.Join(os.Getenv("ProgramFiles"), "mpv", "mpv.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "mpv", "mpv.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Links", "mpv.exe"),
			filepath.Join(os.Getenv("USERPROFILE"), "scoop", "apps", "mpv", "current", "mpv.exe"),
		)
		wingetPattern := filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WinGet", "Packages", "mpv-player.mpv-CI.MSVC_*", "mpv.exe")
		if matches, err := filepath.Glob(wingetPattern); err == nil {
			candidates = append(candidates, matches...)
		}
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		// PATH may resolve mpv.com, a console wrapper spawning mpv.exe. Launch
		// the actual player so Stop owns the video process, not just its wrapper.
		if runtime.GOOS == "windows" && strings.EqualFold(filepath.Ext(candidate), ".com") {
			executable := strings.TrimSuffix(candidate, filepath.Ext(candidate)) + ".exe"
			if info, err := os.Stat(executable); err == nil && !info.IsDir() {
				candidate = executable
			}
		}
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if absolute, err := filepath.Abs(candidate); err == nil {
				return absolute
			}
			return candidate
		}
	}
	return ""
}

func (m *mpvBackend) Status() MPVStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	path := m.path
	if m.disabled {
		return MPVStatus{Status: "测试环境未启动 mpv"}
	}
	if path == "" {
		path = discoverMPVPath()
		m.path = path
	}
	status := MPVStatus{Available: path != "", Path: path, Error: m.lastError}
	if path == "" {
		status.Status = "未检测到 mpv，媒体投屏使用 HTML5 降级"
		return status
	}
	status.Status = "mpv 可用"
	if m.cmd != nil && m.cmd.Process != nil {
		status.Running = true
		status.PID = m.cmd.Process.Pid
		status.Status = "mpv 正在播放"
	}
	return status
}

func (m *mpvBackend) Start(sessionID string, options mpvPlayOptions) error {
	m.mu.Lock()
	if m.disabled {
		m.mu.Unlock()
		return errors.New("mpv 在当前环境已禁用")
	}
	if m.path == "" {
		m.path = discoverMPVPath()
	}
	path := m.path
	m.stopLocked(true)
	if path == "" {
		m.lastError = "未检测到 mpv"
		m.mu.Unlock()
		return errors.New(m.lastError)
	}
	ipcPath := mpvIPCPath(sessionID)
	args := mpvArguments(ipcPath, options)
	cmd := exec.Command(path, args...)
	configureMPVProcess(cmd)
	if err := cmd.Start(); err != nil {
		m.lastError = err.Error()
		m.mu.Unlock()
		return fmt.Errorf("启动 mpv：%w", err)
	}
	m.cmd = cmd
	m.ipcPath = ipcPath
	m.sessionID = sessionID
	m.stopping = false
	m.lastError = ""
	m.mu.Unlock()

	go m.waitProcess(cmd, sessionID)
	go m.connectAndMonitor(cmd, sessionID, ipcPath)
	return nil
}

func mpvIPCPath(sessionID string) string {
	clean := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, sessionID)
	if clean == "" {
		clean = strconv.FormatInt(time.Now().UnixNano(), 10)
	}
	if runtime.GOOS == "windows" {
		return `\\.\pipe\caatv-mpv-` + clean
	}
	return filepath.Join(os.TempDir(), "caatv-mpv-"+clean+".sock")
}

func mpvArguments(ipcPath string, options mpvPlayOptions) []string {
	args := []string{
		"--force-window=immediate",
		"--fullscreen=yes",
		// Keep EOF observable through IPC; a normal process exit can also mean
		// the user closed the window and must not trigger sender autoplay.
		"--keep-open=yes",
		"--no-terminal",
		"--input-ipc-server=" + ipcPath,
		"--title=CAATV Cast",
	}
	if options.StartTime > 0 {
		args = append(args, "--start="+strconv.FormatFloat(options.StartTime, 'f', 3, 64))
	}
	if options.Volume != nil {
		args = append(args, "--volume="+strconv.FormatFloat(clampUnit(*options.Volume)*100, 'f', 2, 64))
	}
	if options.Speed != nil && *options.Speed > 0 {
		args = append(args, "--speed="+strconv.FormatFloat(*options.Speed, 'f', 3, 64))
	}
	if audioDevice := mpvAudioDeviceName(options.AudioDeviceID); audioDevice != "" {
		args = append(args, "--audio-device="+audioDevice)
	}
	if len(options.Headers) > 0 {
		keys := make([]string, 0, len(options.Headers))
		for key := range options.Headers {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		headers := make([]string, 0, len(keys))
		for _, key := range keys {
			name := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(key, "\r", ""), "\n", ""))
			value := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(options.Headers[key], "\r", ""), "\n", ""))
			if name != "" {
				headers = append(headers, name+": "+value)
			}
		}
		if len(headers) > 0 {
			args = append(args, "--http-header-fields="+strings.Join(headers, ","))
		}
	}
	return append(args, "--", options.URL)
}

func mpvAudioDeviceName(endpointID string) string {
	endpointID = sanitizeAudioDeviceID(endpointID)
	open := strings.LastIndex(endpointID, "{")
	if open < 0 || !strings.HasSuffix(endpointID, "}") {
		return ""
	}
	guid := endpointID[open:]
	if len(guid) != 38 {
		return ""
	}
	for index, char := range guid {
		if index == 0 {
			if char != '{' {
				return ""
			}
			continue
		}
		if index == len(guid)-1 {
			if char != '}' {
				return ""
			}
			continue
		}
		if (char < '0' || char > '9') && (char < 'a' || char > 'f') && (char < 'A' || char > 'F') && char != '-' {
			return ""
		}
	}
	return "wasapi/" + strings.ToLower(guid)
}

func (m *mpvBackend) connectAndMonitor(cmd *exec.Cmd, sessionID, ipcPath string) {
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-m.app.done:
			return
		default:
		}
		m.mu.Lock()
		active := m.cmd == cmd && m.sessionID == sessionID
		m.mu.Unlock()
		if !active {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		conn, err := dialMPVIPC(ctx, ipcPath)
		cancel()
		if err == nil {
			m.mu.Lock()
			if m.cmd != cmd || m.sessionID != sessionID {
				m.mu.Unlock()
				_ = conn.Close()
				return
			}
			m.conn = conn
			m.reader = bufio.NewReader(conn)
			m.mu.Unlock()
			m.monitor(sessionID)
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	m.mu.Lock()
	if m.cmd == cmd && m.sessionID == sessionID {
		m.lastError = "mpv IPC 连接超时，播放可能继续但播控不可用"
	}
	m.mu.Unlock()
}

func (m *mpvBackend) monitor(sessionID string) {
	ticker := time.NewTicker(750 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-m.app.done:
			return
		case <-ticker.C:
			m.mu.Lock()
			active := m.cmd != nil && m.sessionID == sessionID
			m.mu.Unlock()
			if !active {
				return
			}
			position, posOK := m.propertyNumber("time-pos")
			duration, durationOK := m.propertyNumber("duration")
			speed, speedOK := m.propertyNumber("speed")
			paused, pauseOK := m.propertyBool("pause")
			ended, _ := m.propertyBool("eof-reached")
			if ended {
				m.mu.Lock()
				active = m.cmd != nil && m.sessionID == sessionID && !m.stopping
				if active {
					m.stopLocked(true)
				}
				m.mu.Unlock()
				if active {
					_, notify := m.app.updateCastFromReceiver(castReceiverUpdateRequest{
						ID: sessionID, Status: "ended", DurationSeconds: &duration,
					})
					m.app.signalFCastState()
					if notify {
						m.app.notifyDLNAEventSubscribers("AVTransport")
					}
				}
				return
			}
			if !posOK && !durationOK && !speedOK && !pauseOK {
				continue
			}
			status := "playing"
			if paused {
				status = "paused"
			}
			req := castReceiverUpdateRequest{ID: sessionID, Status: status}
			if posOK {
				req.PositionSeconds = &position
			}
			if durationOK {
				req.DurationSeconds = &duration
			}
			if speedOK {
				req.PlaybackRate = &speed
			}
			_, notify := m.app.updateCastFromReceiver(req)
			m.app.signalFCastState()
			if notify {
				m.app.notifyDLNAEventSubscribers("AVTransport")
			}
		}
	}
}

func (m *mpvBackend) propertyNumber(name string) (float64, bool) {
	value, err := m.request([]any{"get_property", name})
	if err != nil || value == nil {
		return 0, false
	}
	number, ok := value.(float64)
	return number, ok
}

func (m *mpvBackend) propertyBool(name string) (bool, bool) {
	value, err := m.request([]any{"get_property", name})
	if err != nil || value == nil {
		return false, false
	}
	result, ok := value.(bool)
	return result, ok
}

func (m *mpvBackend) request(command []any) (any, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.requestLocked(command)
}

func (m *mpvBackend) requestLocked(command []any) (any, error) {
	if m.conn == nil || m.reader == nil {
		return nil, errors.New("mpv IPC 尚未连接")
	}
	m.requestID++
	request := map[string]any{"command": command, "request_id": m.requestID}
	_ = m.conn.SetDeadline(time.Now().Add(800 * time.Millisecond))
	if err := json.NewEncoder(m.conn).Encode(request); err != nil {
		return nil, err
	}
	for {
		line, err := m.reader.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		var response struct {
			Data      any    `json:"data"`
			Error     string `json:"error"`
			RequestID int    `json:"request_id"`
		}
		if json.Unmarshal(line, &response) != nil || response.RequestID != m.requestID {
			continue
		}
		if response.Error != "" && response.Error != "success" {
			return nil, errors.New(response.Error)
		}
		return response.Data, nil
	}
}

// Gain is an amplitude multiplier in the remote and dB in mpv.
func (m *mpvBackend) setGain(sessionID string, gain float64) error {
	if !(gain >= 1 && gain <= 2) {
		return errors.New("声音放大范围为 100% 到 200%")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessionID != sessionID {
		return errors.New("投屏播放器已切换")
	}
	_, err := m.requestLocked([]any{"set_property", "volume-gain", 20 * math.Log10(gain)})
	if err != nil {
		return fmt.Errorf("播放器无法设置声音放大：%w", err)
	}
	return nil
}

func (m *mpvBackend) Control(action string, value float64) bool {
	var command []any
	switch action {
	case "pause":
		command = []any{"set_property", "pause", true}
	case "resume":
		command = []any{"set_property", "pause", false}
	case "play_pause":
		command = []any{"cycle", "pause"}
	case "seek":
		command = []any{"set_property", "time-pos", value}
	case "seek_back":
		command = []any{"seek", -10, "relative"}
	case "seek_forward":
		command = []any{"seek", 10, "relative"}
	case "volume_up":
		command = []any{"add", "volume", 8}
	case "volume_down":
		command = []any{"add", "volume", -8}
	case "mute":
		command = []any{"cycle", "mute"}
	case "fullscreen":
		command = []any{"cycle", "fullscreen"}
	case "speed_down":
		command = []any{"multiply", "speed", 0.8}
	case "speed_reset":
		command = []any{"set_property", "speed", 1.0}
	case "speed_up":
		command = []any{"multiply", "speed", 1.25}
	case "set_volume":
		command = []any{"set_property", "volume", clampUnit(value) * 100}
	case "set_speed":
		if value <= 0 || value > 4 {
			return false
		}
		command = []any{"set_property", "speed", value}
	case "stop":
		command = []any{"quit"}
	default:
		return false
	}
	_, err := m.request(command)
	return err == nil
}

func (m *mpvBackend) ControlAudioDevice(endpointID string) bool {
	device := "auto"
	if strings.TrimSpace(endpointID) != "" {
		device = mpvAudioDeviceName(endpointID)
		if device == "" {
			return false
		}
	}
	_, err := m.request([]any{"set_property", "audio-device", device})
	return err == nil
}

func (m *mpvBackend) waitProcess(cmd *exec.Cmd, sessionID string) {
	err := cmd.Wait()
	m.mu.Lock()
	if m.cmd != cmd {
		m.mu.Unlock()
		return
	}
	stopping := m.stopping
	if m.conn != nil {
		_ = m.conn.Close()
	}
	m.cmd = nil
	m.conn = nil
	m.reader = nil
	m.ipcPath = ""
	if err != nil && !stopping {
		m.lastError = err.Error()
	}
	m.mu.Unlock()
	if stopping {
		return
	}
	m.app.castMu.RLock()
	active := m.app.castSession.Active && m.app.castSession.ID == sessionID
	m.app.castMu.RUnlock()
	if active {
		m.app.updateCastFromReceiver(mpvProcessReceiverUpdate(sessionID, err))
		m.app.signalFCastState()
	}
}

func mpvProcessReceiverUpdate(sessionID string, err error) castReceiverUpdateRequest {
	if err == nil {
		return castReceiverUpdateRequest{ID: sessionID, Status: "stopped"}
	}
	return castReceiverUpdateRequest{
		ID:     sessionID,
		Status: "error",
		Error:  "mpv 播放进程异常退出：" + err.Error(),
	}
}

func (m *mpvBackend) showDanmaku(sessionID, content string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessionID != sessionID || m.stopping {
		return errBilibiliCastChanged
	}
	// JSON IPC argument arrays are literal (no input.conf property expansion).
	_, err := m.requestLocked([]any{"show-text", content, 4000, 0})
	return err
}

func (m *mpvBackend) stopSession(sessionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessionID == sessionID {
		m.stopLocked(true)
	}
}

func (m *mpvBackend) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stopLocked(true)
}

func (m *mpvBackend) stopLocked(stopping bool) {
	m.stopping = stopping
	if m.conn != nil {
		_ = m.conn.Close()
		m.conn = nil
		m.reader = nil
	}
	if m.cmd != nil && m.cmd.Process != nil {
		_ = m.cmd.Process.Kill()
	}
}

func (m *mpvBackend) Close() {
	m.Stop()
}

func clampUnit(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
