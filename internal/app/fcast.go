package app

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	fcastPort            = 46899
	fcastProtocolVersion = 3
	fcastMaxPacketLength = 32000

	fcastOpcodePlay           = 1
	fcastOpcodePause          = 2
	fcastOpcodeResume         = 3
	fcastOpcodeStop           = 4
	fcastOpcodeSeek           = 5
	fcastOpcodePlaybackUpdate = 6
	fcastOpcodeVolumeUpdate   = 7
	fcastOpcodeSetVolume      = 8
	fcastOpcodePlaybackError  = 9
	fcastOpcodeSetSpeed       = 10
	fcastOpcodeVersion        = 11
	fcastOpcodePing           = 12
	fcastOpcodePong           = 13
	fcastOpcodeInitial        = 14
	fcastOpcodePlayUpdate     = 15
)

type fcastSession struct {
	app  *App
	conn net.Conn
	// writeMu keeps version negotiation, packet encoding and connection writes
	// consistent when the session reader and playback broadcaster run together.
	writeMu sync.Mutex
	version int
	remote  string
	closed  bool
}

type fcastPlayMessage struct {
	Container string            `json:"container"`
	URL       string            `json:"url,omitempty"`
	Content   string            `json:"content,omitempty"`
	Time      *float64          `json:"time,omitempty"`
	Volume    *float64          `json:"volume,omitempty"`
	Speed     *float64          `json:"speed,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
	Metadata  *fcastMetadata    `json:"metadata,omitempty"`
}

type fcastMetadata struct {
	Type         int            `json:"type"`
	Title        string         `json:"title,omitempty"`
	ThumbnailURL string         `json:"thumbnailUrl,omitempty"`
	Custom       map[string]any `json:"custom,omitempty"`
}

type fcastPlaylist struct {
	ContentType int                `json:"contentType"`
	Items       []fcastPlayMessage `json:"items"`
	Offset      *int               `json:"offset,omitempty"`
	Volume      *float64           `json:"volume,omitempty"`
	Speed       *float64           `json:"speed,omitempty"`
	Metadata    *fcastMetadata     `json:"metadata,omitempty"`
}

type fcastContent struct {
	Token       string
	Body        []byte
	ContentType string
}

type fcastSeekMessage struct {
	Time float64 `json:"time"`
}

type fcastSetVolumeMessage struct {
	Volume float64 `json:"volume"`
}

type fcastSetSpeedMessage struct {
	Speed float64 `json:"speed"`
}

func (a *App) startFCastReceiver(address string) {
	listener, err := net.Listen("tcp", address)
	if err != nil {
		a.fcastMu.Lock()
		a.fcastStatus = "FCast TCP 不可用：" + err.Error()
		a.fcastMu.Unlock()
		a.logger.Printf("fcast receiver unavailable: %v", err)
		return
	}
	a.fcastMu.Lock()
	a.fcastListener = listener
	a.fcastStatus = "FCast v3 已启动：TCP " + listener.Addr().String()
	a.fcastMu.Unlock()
	a.logEvent("FCast v3 接收器已启动：TCP %s", listener.Addr())
	go a.acceptFCastConnections(listener)
	go a.runFCastUpdates()
}

func (a *App) acceptFCastConnections(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-a.done:
				return
			default:
			}
			a.fcastMu.Lock()
			if a.fcastListener == listener {
				a.fcastStatus = "FCast TCP 接收失败：" + err.Error()
			}
			a.fcastMu.Unlock()
			return
		}
		if !isAllowedFCastAddr(conn.RemoteAddr()) {
			_ = conn.Close()
			continue
		}
		session := &fcastSession{app: a, conn: conn, version: 2, remote: conn.RemoteAddr().String()}
		a.fcastMu.Lock()
		a.fcastSessions[session] = struct{}{}
		a.fcastMu.Unlock()
		go session.run()
	}
}

func isAllowedFCastAddr(address net.Addr) bool {
	host, _, err := net.SplitHostPort(address.String())
	if err != nil {
		return false
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	v4 := ip.To4()
	return v4 != nil && v4[0] == 100 && v4[1] >= 64 && v4[1] <= 127
}

func (s *fcastSession) run() {
	defer s.close()
	_ = s.send(fcastOpcodeVersion, map[string]int{"version": fcastProtocolVersion})
	for {
		opcode, body, err := readFCastPacket(s.conn)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				s.app.logger.Printf("fcast packet from %s failed: %v", s.remote, err)
			}
			return
		}
		if err := s.handle(opcode, body); err != nil {
			s.app.logger.Printf("fcast opcode %d from %s failed: %v", opcode, s.remote, err)
			_ = s.send(fcastOpcodePlaybackError, map[string]string{"message": err.Error()})
		}
	}
}

func readFCastPacket(reader io.Reader) (byte, []byte, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(reader, header); err != nil {
		return 0, nil, err
	}
	length := binary.LittleEndian.Uint32(header)
	if length < 1 || length > fcastMaxPacketLength {
		return 0, nil, fmt.Errorf("FCast packet length %d is outside 1..%d", length, fcastMaxPacketLength)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(reader, payload); err != nil {
		return 0, nil, err
	}
	return payload[0], payload[1:], nil
}

func encodeFCastPacket(opcode byte, message any) ([]byte, error) {
	body := []byte(nil)
	var err error
	if message != nil {
		body, err = json.Marshal(message)
		if err != nil {
			return nil, err
		}
	}
	length := 1 + len(body)
	if length > fcastMaxPacketLength {
		return nil, fmt.Errorf("FCast packet exceeds %d bytes", fcastMaxPacketLength)
	}
	packet := make([]byte, 4+length)
	binary.LittleEndian.PutUint32(packet[:4], uint32(length))
	packet[4] = opcode
	copy(packet[5:], body)
	return packet, nil
}

func (s *fcastSession) send(opcode byte, message any) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if s.closed {
		return net.ErrClosed
	}
	if !s.supports(opcode) {
		return nil
	}
	message = fcastPayloadForVersion(opcode, message, s.version)
	packet, err := encodeFCastPacket(opcode, message)
	if err != nil {
		return err
	}
	_ = s.conn.SetWriteDeadline(time.Now().Add(3 * time.Second))
	_, err = s.conn.Write(packet)
	return err
}

// supports is called with writeMu held.
func (s *fcastSession) supports(opcode byte) bool {
	switch s.version {
	case 1:
		return opcode <= fcastOpcodeSetVolume
	case 2:
		return opcode <= fcastOpcodePong
	default:
		return opcode <= fcastOpcodePlayUpdate
	}
}

func fcastPayloadForVersion(opcode byte, message any, version int) any {
	if opcode == fcastOpcodePlaybackUpdate {
		if update, ok := message.(map[string]any); ok {
			copy := make(map[string]any, len(update))
			for key, value := range update {
				copy[key] = value
			}
			if version == 1 {
				delete(copy, "generationTime")
				delete(copy, "duration")
				delete(copy, "speed")
			}
			if version < 3 {
				delete(copy, "itemIndex")
			}
			return copy
		}
	}
	if opcode == fcastOpcodeVolumeUpdate && version == 1 {
		if update, ok := message.(map[string]any); ok {
			return map[string]any{"volume": update["volume"]}
		}
	}
	return message
}

func (s *fcastSession) handle(opcode byte, body []byte) error {
	switch opcode {
	case fcastOpcodePlay:
		var message fcastPlayMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return fmt.Errorf("invalid Play message: %w", err)
		}
		return s.app.playFCast(message)
	case fcastOpcodePause:
		_, err := s.app.controlCast(s.appContext(), castControlRequest{Action: "pause"})
		return err
	case fcastOpcodeResume:
		_, err := s.app.controlCast(s.appContext(), castControlRequest{Action: "resume"})
		return err
	case fcastOpcodeStop:
		s.app.stopCast("FCast")
		return nil
	case fcastOpcodeSeek:
		var message fcastSeekMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return err
		}
		_, err := s.app.controlCast(s.appContext(), castControlRequest{Action: "seek", Value: message.Time})
		return err
	case fcastOpcodeSetVolume:
		var message fcastSetVolumeMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return err
		}
		_, err := s.app.controlCast(s.appContext(), castControlRequest{Action: "set_volume", Value: clampUnit(message.Volume)})
		return err
	case fcastOpcodeSetSpeed:
		var message fcastSetSpeedMessage
		if err := json.Unmarshal(body, &message); err != nil {
			return err
		}
		if message.Speed <= 0 || message.Speed > 4 {
			return errors.New("invalid playback speed")
		}
		_, err := s.app.controlCast(s.appContext(), castControlRequest{Action: "set_speed", Value: message.Speed})
		return err
	case fcastOpcodeVersion:
		var message struct {
			Version int `json:"version"`
		}
		if err := json.Unmarshal(body, &message); err != nil {
			return err
		}
		version := fcastProtocolVersion
		if message.Version > 0 && message.Version < fcastProtocolVersion {
			version = message.Version
		}
		s.writeMu.Lock()
		s.version = version
		s.writeMu.Unlock()
		if version >= 3 {
			_ = s.send(fcastOpcodeInitial, s.app.fcastInitialMessage())
			s.app.sendFCastState(s)
		}
		return nil
	case fcastOpcodePing:
		return s.send(fcastOpcodePong, nil)
	case fcastOpcodePong, fcastOpcodeInitial:
		return nil
	default:
		return nil
	}
}

func (s *fcastSession) appContext() context.Context {
	return context.Background()
}

func (s *fcastSession) close() {
	s.writeMu.Lock()
	if !s.closed {
		s.closed = true
		_ = s.conn.Close()
	}
	s.writeMu.Unlock()
	s.app.fcastMu.Lock()
	delete(s.app.fcastSessions, s)
	s.app.fcastMu.Unlock()
}

func (a *App) playFCast(message fcastPlayMessage) error {
	play := message
	if strings.EqualFold(strings.TrimSpace(play.Container), "application/json") && play.Content != "" {
		var playlist fcastPlaylist
		if json.Unmarshal([]byte(play.Content), &playlist) == nil && len(playlist.Items) > 0 {
			index := 0
			if playlist.Offset != nil && *playlist.Offset >= 0 && *playlist.Offset < len(playlist.Items) {
				index = *playlist.Offset
			}
			play = playlist.Items[index]
			if play.Volume == nil {
				play.Volume = playlist.Volume
			}
			if play.Speed == nil {
				play.Speed = playlist.Speed
			}
			if play.Metadata == nil {
				play.Metadata = playlist.Metadata
			}
		}
	}
	if strings.TrimSpace(play.URL) == "" && play.Content == "" {
		return errors.New("FCast Play requires url or content")
	}
	mediaURL := strings.TrimSpace(play.URL)
	if mediaURL == "" {
		contentType, ok := fcastInlineContentType(play.Container)
		if !ok {
			return errors.New("FCast inline content must use an audio, video, HLS or DASH media type")
		}
		token := strconv.FormatInt(time.Now().UnixNano(), 36)
		a.fcastMu.Lock()
		a.fcastContent = fcastContent{Token: token, Body: []byte(play.Content), ContentType: contentType}
		a.fcastMu.Unlock()
		mediaURL = a.PrimaryRemoteURL() + "/api/fcast/content/" + token
	}
	title := "FCast"
	if play.Metadata != nil {
		title = firstNonEmpty(strings.TrimSpace(play.Metadata.Title), title)
	}
	request := castStartRequest{
		URL: mediaURL, Title: title, Source: "FCast", Mode: "media",
		Container: play.Container, Headers: play.Headers, StartTime: play.Time, Volume: play.Volume, Speed: play.Speed,
	}
	if play.Volume != nil {
		a.renderingMu.Lock()
		a.renderingVolume = clampDLNAVolume(int(clampUnit(*play.Volume)*100 + 0.5))
		a.renderingMuted = a.renderingVolume == 0
		a.renderingMu.Unlock()
	}
	status, err := a.startCast(context.Background(), request, "FCast")
	if err != nil {
		return err
	}
	a.fcastMu.Lock()
	a.fcastPlayData = &message
	a.fcastMu.Unlock()
	a.broadcastFCast(fcastOpcodePlayUpdate, map[string]any{"generationTime": time.Now().UnixMilli(), "playData": message})
	a.signalFCastState()
	if status.Error != "" {
		a.broadcastFCast(fcastOpcodePlaybackError, map[string]string{"message": status.Error})
	}
	return nil
}

func (a *App) handleFCastContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	token := strings.TrimPrefix(r.URL.Path, "/api/fcast/content/")
	a.fcastMu.RLock()
	content := a.fcastContent
	a.fcastMu.RUnlock()
	if token == "" || token != content.Token || len(content.Body) == 0 {
		http.NotFound(w, r)
		return
	}
	// Sender-controlled inline manifests share the control UI's origin. Never
	// allow HTML/SVG or a MIME-sniffed document to execute with host privileges.
	contentType, safe := fcastInlineContentType(content.ContentType)
	if !safe {
		contentType = "application/octet-stream"
		w.Header().Set("Content-Disposition", "attachment")
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Length", strconv.Itoa(len(content.Body)))
	if r.Method == http.MethodGet {
		_, _ = w.Write(content.Body)
	}
}

func fcastInlineContentType(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "application/octet-stream", true
	}
	mediaType, params, err := mime.ParseMediaType(value)
	if err != nil {
		return "", false
	}
	if strings.HasPrefix(mediaType, "audio/") || strings.HasPrefix(mediaType, "video/") {
		return mime.FormatMediaType(mediaType, params), true
	}
	switch mediaType {
	case "application/octet-stream", "application/vnd.apple.mpegurl", "application/x-mpegurl", "application/dash+xml":
		return mime.FormatMediaType(mediaType, params), true
	default:
		return "", false
	}
}

func (a *App) fcastInitialMessage() map[string]any {
	message := map[string]any{
		"displayName": a.deviceName,
		"appName":     "CAATV",
		"appVersion":  "0.1.0",
	}
	a.fcastMu.RLock()
	if a.fcastPlayData != nil {
		message["playData"] = *a.fcastPlayData
	}
	a.fcastMu.RUnlock()
	return message
}

func (a *App) signalFCastState() {
	if a.fcastUpdate == nil {
		return
	}
	select {
	case a.fcastUpdate <- struct{}{}:
	default:
	}
}

func (a *App) runFCastUpdates() {
	for {
		select {
		case <-a.done:
			return
		case <-a.fcastUpdate:
			a.sendFCastState(nil)
		}
	}
}

func (a *App) sendFCastState(target *fcastSession) {
	status := a.currentCastStatus()
	state := 0
	if status.Active {
		state = 1
		if strings.EqualFold(status.Status, "paused") {
			state = 2
		}
	}
	speed := status.PlaybackRate
	if speed <= 0 {
		speed = 1
	}
	playback := map[string]any{
		"generationTime": time.Now().UnixMilli(),
		"state":          state,
		"time":           status.PositionSeconds,
		"duration":       status.DurationSeconds,
		"speed":          speed,
	}
	a.renderingMu.Lock()
	volume := float64(a.renderingVolume) / 100
	a.renderingMu.Unlock()
	volumeUpdate := map[string]any{"generationTime": time.Now().UnixMilli(), "volume": volume}
	if target != nil {
		_ = target.send(fcastOpcodePlaybackUpdate, playback)
		_ = target.send(fcastOpcodeVolumeUpdate, volumeUpdate)
		return
	}
	a.broadcastFCast(fcastOpcodePlaybackUpdate, playback)
	a.broadcastFCast(fcastOpcodeVolumeUpdate, volumeUpdate)
}

func (a *App) broadcastFCast(opcode byte, message any) {
	a.fcastMu.RLock()
	sessions := make([]*fcastSession, 0, len(a.fcastSessions))
	for session := range a.fcastSessions {
		sessions = append(sessions, session)
	}
	a.fcastMu.RUnlock()
	for _, session := range sessions {
		if err := session.send(opcode, message); err != nil {
			session.close()
		}
	}
}

func (a *App) closeFCastReceiver() {
	a.fcastMu.Lock()
	listener := a.fcastListener
	a.fcastListener = nil
	sessions := make([]*fcastSession, 0, len(a.fcastSessions))
	for session := range a.fcastSessions {
		sessions = append(sessions, session)
	}
	a.fcastStatus = "FCast 已停止"
	a.fcastMu.Unlock()
	if listener != nil {
		_ = listener.Close()
	}
	for _, session := range sessions {
		session.close()
	}
}
