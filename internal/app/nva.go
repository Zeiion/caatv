package app

import (
	"bufio"
	"context"
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	nvaServiceType = "urn:app-bilibili-com:service:NirvanaControl:3"
	nvaAppKey      = "4ebafd7c4951b366"
	nvaAppSecret   = "8cb98205e9b2ad3669aad0fce12a4c13"
	nvaSendCommand = byte(0xe0)
	nvaReturn      = byte(0xc0)
	nvaPing        = byte(0xe4)
	nvaHighestQn   = 127
)

type bilibiliNVAPlayResult struct {
	URL            string
	Title          string
	QualityCode    int
	QualityLabel   string
	QualityOptions []CastQualityOption
}

type bilibiliNVASupportFormat struct {
	Quality            int    `json:"quality"`
	NewDescription     string `json:"new_description"`
	DisplayDescription string `json:"display_desc"`
	Description        string `json:"description"`
}

// WrapNVAListener lets net/http accept Bilibili's HTTP-shaped NVA/1.0 setup
// request. The projection handler hijacks that connection before any normal
// HTTP response is written and continues with the binary Nirvana protocol.
func WrapNVAListener(listener net.Listener) net.Listener {
	if listener == nil {
		return nil
	}
	return &nvaListener{Listener: listener}
}

type nvaListener struct {
	net.Listener
}

func (l *nvaListener) Accept() (net.Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &nvaProtocolConn{Conn: conn}, nil
}

type nvaProtocolConn struct {
	net.Conn
	mu          sync.Mutex
	reader      *bufio.Reader
	firstLine   []byte
	initialized bool
}

func (c *nvaProtocolConn) Read(p []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.initialized {
		c.initialized = true
		c.reader = bufio.NewReader(c.Conn)
		line, err := c.reader.ReadBytes('\n')
		if len(line) > 0 {
			line = []byte(strings.Replace(string(line), " NVA/1.0", " HTTP/1.0", 1))
			c.firstLine = line
		}
		if err != nil && len(c.firstLine) == 0 {
			return 0, err
		}
	}
	if len(c.firstLine) > 0 {
		n := copy(p, c.firstLine)
		c.firstLine = c.firstLine[n:]
		return n, nil
	}
	return c.reader.Read(p)
}

func (a *App) handleNVASCPD(w http.ResponseWriter, r *http.Request) {
	a.rememberDLNAHTTPRequest(r, "NirvanaControl SCPD")
	writeStringResponse(w, "text/xml; charset=utf-8", nvaServiceSCPD)
}

func (a *App) handleNVAControl(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	action := soapActionName(r.Header.Get("SOAPAction"))
	if action == "" {
		action = detectSOAPAction(body)
	}
	a.rememberDLNAHTTPRequest(r, firstNonEmpty(action, "NirvanaControl SOAP"))
	payload := ""
	switch action {
	case "GetAppInfo":
		payload = "<PackageName>com.xiaodianshi.tv.yst</PackageName><AppKey>0000000000000000</AppKey><Signature>0000000000000000</Signature><CurrentSignedIn>1</CurrentSignedIn>"
	case "PrepareForMirrorProjection":
		payload = "<ScreenWidth>1920</ScreenWidth><ScreenHeight>1080</ScreenHeight><PushUrl></PushUrl>"
	case "GetAccountInfo":
		payload = "<VipInfo>0</VipInfo>"
	case "GetPlayInfo":
		payload = "<Content>{}</Content>"
	}
	writeSOAPResponseNamespace(w, nvaServiceType, action, payload)
}

func (a *App) handleNVAEvent(w http.ResponseWriter, r *http.Request) {
	a.handleDLNAEvent("NirvanaControl")(w, r)
}

func (a *App) handleNVAProjection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "SETUP", "RESTORE", "STARTRESTORE":
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking unavailable", http.StatusInternalServerError)
		return
	}
	conn, buffered, err := hijacker.Hijack()
	if err != nil {
		return
	}
	_ = conn.SetDeadline(time.Time{})
	sessionID := strings.TrimSpace(r.Header.Get("Session"))
	deviceID := strings.TrimSpace(r.Header.Get("UUID"))
	response := strings.Join([]string{
		"NVA/1.0 200 OK",
		"NvaVersion: 1",
		"Session: " + sessionID,
		"Connection: Keep-Alive",
		"UUID: " + a.dlnaUUID,
		"Date: " + time.Now().UTC().Format(http.TimeFormat),
		"Content-Length: 0",
		"Server: Linux/3.0.0 UPnP/1.0 Platinum/1.0.5.13",
		"",
		"",
	}, "\r\n")
	if _, err := buffered.WriteString(response); err != nil {
		_ = conn.Close()
		return
	}
	if err := buffered.Flush(); err != nil {
		_ = conn.Close()
		return
	}
	a.rememberDLNAHTTPRequest(r, "NVA "+r.Method)
	a.logEvent("哔哩必连已连接：%s（%s）", firstNonEmpty(deviceID, "未知设备"), r.RemoteAddr)
	session := &nvaSession{app: a, conn: conn, reader: buffered.Reader, sessionID: sessionID, deviceID: deviceID}
	go session.serve()
}

type nvaSession struct {
	app           *App
	conn          net.Conn
	reader        *bufio.Reader
	sessionID     string
	deviceID      string
	writeMu       sync.Mutex
	counterMu     sync.Mutex
	counter       uint32
	playbackMu    sync.Mutex
	lastCastID    string
	lastPlayState int
	lastEndedID   string
}

type nvaFrame struct {
	kind    byte
	counter uint32
	method  string
	params  map[string]any
}

func (s *nvaSession) serve() {
	defer s.conn.Close()
	done := make(chan struct{})
	defer close(done)
	go s.pingLoop(done)
	go s.playbackLoop(done)
	for {
		_ = s.conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		frame, err := readNVAFrame(s.reader)
		if err != nil {
			if !errors.Is(err, io.EOF) && !errors.Is(err, net.ErrClosed) {
				s.app.logger.Printf("nva session read failed: %v", err)
			}
			return
		}
		if frame.kind == nvaPing || frame.kind == nvaReturn {
			continue
		}
		if frame.kind != nvaSendCommand || frame.method == "" {
			continue
		}
		if frame.method == "GetVolume" {
			volume, _ := s.app.currentRenderingControlState()
			_ = s.sendResponse(frame.counter, map[string]any{"volume": volume})
			continue
		}
		_ = s.sendResponse(frame.counter, nil)
		// Preserve wire order: a slow Play must not overtake a later Stop/Play.
		s.handleCommand(frame.method, frame.params)
	}
}

func (s *nvaSession) pingLoop(done <-chan struct{}) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			counter := s.nextCounter()
			packet := make([]byte, 6)
			packet[0] = nvaPing
			binary.BigEndian.PutUint32(packet[2:], counter)
			if err := s.write(packet); err != nil {
				return
			}
		}
	}
}

func (s *nvaSession) handleCommand(method string, params map[string]any) {
	s.playbackMu.Lock()
	defer s.playbackMu.Unlock()
	switch method {
	case "Play", "PlayUrl":
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 3})
		effectiveParams := nvaEffectivePlayParams(params, method)
		resolved, refresh, err := s.app.resolveNVAPlay(params, method)
		if err != nil {
			s.app.logger.Printf("nva resolve play failed: %v", err)
			s.app.logEvent("哔哩必连取流失败：%v", err)
			_ = s.sendCommand("OnPlayState", map[string]any{"playState": 7})
			return
		}
		request := castStartRequest{
			URL:           resolved.URL,
			Title:         resolved.Title,
			Source:        "哔哩必连",
			Mode:          "media",
			StartTime:     nvaPositiveNumberPointer(effectiveParams["seekTs"]),
			Speed:         nvaPlaybackSpeedPointer(effectiveParams["userDesireSpeed"]),
			SourceRefresh: refresh,
		}
		status, err := s.app.startCast(context.Background(), request, "哔哩必连")
		if err != nil {
			s.app.logger.Printf("nva start cast failed: %v", err)
			_ = s.sendCommand("OnPlayState", map[string]any{"playState": 7})
			return
		}
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 4})
		s.lastCastID, s.lastPlayState = status.ID, 4
		_ = s.sendCommand("PLAY_SUCCESS", nil)
	case "Pause":
		_, _ = s.app.controlCast(context.Background(), castControlRequest{Action: "pause"})
	case "Resume":
		_, _ = s.app.controlCast(context.Background(), castControlRequest{Action: "resume"})
	case "Stop":
		s.app.stopCast("哔哩必连")
	case "Seek":
		_, _ = s.app.controlCast(context.Background(), castControlRequest{Action: "seek", Value: nvaNumber(params["seekTs"])})
	case "SetVolume":
		s.app.applyDLNAVolume(context.Background(), int(nvaNumber(params["volume"])))
	case "SwitchSpeed":
		_, _ = s.app.controlCast(context.Background(), castControlRequest{Action: "set_speed", Value: nvaNumber(params["speed"])})
	case "SwitchQuality", "SwitchQn":
		requested := int(nvaNumber(firstNVAValue(params, "qn", "Qn", "quality", "userDesireQn")))
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 3})
		if _, err := s.app.switchBilibiliCastQuality(context.Background(), requested, "哔哩必连"); err != nil {
			s.app.logger.Printf("nva switch quality failed: %v", err)
			_ = s.sendCommand("OnPlayState", map[string]any{"playState": 7})
			return
		}
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 4})
	}
}

func readNVAFrame(reader *bufio.Reader) (nvaFrame, error) {
	for {
		kind, err := reader.ReadByte()
		if err != nil {
			return nvaFrame{}, err
		}
		if kind != nvaSendCommand && kind != nvaReturn && kind != nvaPing {
			continue
		}
		header := make([]byte, 5)
		if _, err := io.ReadFull(reader, header); err != nil {
			return nvaFrame{}, err
		}
		count := header[0]
		frame := nvaFrame{kind: kind, counter: binary.BigEndian.Uint32(header[1:])}
		if kind == nvaPing || (kind == nvaReturn && count == 0) {
			return frame, nil
		}
		if kind == nvaReturn {
			if count != 1 {
				return nvaFrame{}, fmt.Errorf("unsupported NVA return field count %d", count)
			}
			payload, err := readNVABytes(reader, 1<<20)
			if err != nil {
				return nvaFrame{}, err
			}
			_ = json.Unmarshal(payload, &frame.params)
			return frame, nil
		}
		if count != 2 && count != 3 {
			return nvaFrame{}, fmt.Errorf("unsupported NVA command field count %d", count)
		}
		fieldCount, err := reader.ReadByte()
		if err != nil || fieldCount != 1 {
			return nvaFrame{}, fmt.Errorf("invalid NVA command key count")
		}
		key, err := readNVAByteString(reader, 64)
		if err != nil || key != "Command" {
			return nvaFrame{}, fmt.Errorf("invalid NVA command key")
		}
		frame.method, err = readNVAByteString(reader, 128)
		if err != nil {
			return nvaFrame{}, err
		}
		if count == 3 {
			payload, err := readNVABytes(reader, 1<<20)
			if err != nil {
				return nvaFrame{}, err
			}
			if err := json.Unmarshal(payload, &frame.params); err != nil {
				return nvaFrame{}, fmt.Errorf("invalid NVA JSON: %w", err)
			}
		}
		return frame, nil
	}
}

func readNVAByteString(reader *bufio.Reader, max int) (string, error) {
	length, err := reader.ReadByte()
	if err != nil {
		return "", err
	}
	if int(length) > max {
		return "", fmt.Errorf("NVA string too long: %d", length)
	}
	data := make([]byte, int(length))
	_, err = io.ReadFull(reader, data)
	return string(data), err
}

func readNVABytes(reader *bufio.Reader, max int) ([]byte, error) {
	lengthBytes := make([]byte, 4)
	if _, err := io.ReadFull(reader, lengthBytes); err != nil {
		return nil, err
	}
	length := binary.BigEndian.Uint32(lengthBytes)
	if length > uint32(max) {
		return nil, fmt.Errorf("NVA payload too large: %d", length)
	}
	data := make([]byte, int(length))
	_, err := io.ReadFull(reader, data)
	return data, err
}

func (s *nvaSession) sendResponse(counter uint32, payload map[string]any) error {
	packet := []byte{nvaReturn, 0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(packet[2:], counter)
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		packet[1] = 1
		packet = appendNVABytes(packet, data)
	}
	return s.write(packet)
}

func (s *nvaSession) sendCommand(method string, payload map[string]any) error {
	methodBytes := []byte(method)
	if len(methodBytes) > 255 {
		return errors.New("NVA method too long")
	}
	fieldCount := byte(2)
	if payload != nil {
		fieldCount = 3
	}
	packet := []byte{nvaSendCommand, fieldCount, 0, 0, 0, 0, 1, 7}
	binary.BigEndian.PutUint32(packet[2:], s.nextCounter())
	packet = append(packet, []byte("Command")...)
	packet = append(packet, byte(len(methodBytes)))
	packet = append(packet, methodBytes...)
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		packet = appendNVABytes(packet, data)
	}
	return s.write(packet)
}

func appendNVABytes(packet, data []byte) []byte {
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(data)))
	packet = append(packet, length...)
	return append(packet, data...)
}

func (s *nvaSession) write(packet []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	_, err := s.conn.Write(packet)
	return err
}

func (s *nvaSession) nextCounter() uint32 {
	s.counterMu.Lock()
	defer s.counterMu.Unlock()
	s.counter++
	return s.counter
}

func (a *App) resolveNVAPlayURL(params map[string]any, method string) (string, string, error) {
	result, _, err := a.resolveNVAPlay(params, method)
	return result.URL, result.Title, err
}

func (a *App) resolveNVAPlay(params map[string]any, method string) (bilibiliNVAPlayResult, *castSourceRefreshSpec, error) {
	title := strings.TrimSpace(nvaString(params["title"]))
	if title == "" {
		title = "哔哩哔哩投屏"
	}
	direct := strings.TrimSpace(nvaString(params["url"]))
	if direct != "" {
		if normalized, _, err := normalizeCastURL(direct); err == nil {
			direct = normalized
		} else {
			direct = ""
		}
	}
	effectiveParams := nvaEffectivePlayParams(params, method)
	refresh := newBilibiliNVARefreshSpec(effectiveParams)
	if refresh == nil {
		if direct != "" {
			return bilibiliNVAPlayResult{URL: direct, Title: title}, nil, nil
		}
		if method == "PlayUrl" {
			return bilibiliNVAPlayResult{Title: title}, nil, errors.New("PlayUrl 未携带可播放地址")
		}
	}
	effectiveParams["userDesireQn"] = strconv.Itoa(nvaHighestQn)
	if refresh != nil {
		refresh.Params["userDesireQn"] = strconv.Itoa(nvaHighestQn)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	result, err := a.fetchBilibiliNVAURL(ctx, effectiveParams, title)
	if err != nil && direct != "" {
		return bilibiliNVAPlayResult{URL: direct, Title: title}, refresh, nil
	}
	if err != nil {
		return bilibiliNVAPlayResult{Title: title}, refresh, err
	}
	applyBilibiliNVAQuality(refresh, result)
	return result, refresh, nil
}

func nvaEffectivePlayParams(params map[string]any, method string) map[string]any {
	effective := make(map[string]any, len(params)+8)
	for key, value := range params {
		effective[key] = value
	}
	if method != "PlayUrl" {
		return effective
	}
	direct := strings.TrimSpace(nvaString(params["url"]))
	if direct == "" || len(direct) > 64<<10 {
		return effective
	}
	parsed, err := url.Parse(direct)
	if err != nil {
		return effective
	}
	extension := parsed.Query().Get("nva_ext")
	if extension == "" || len(extension) > 64<<10 {
		return effective
	}
	var envelope struct {
		Content map[string]any `json:"content"`
	}
	if err := json.Unmarshal([]byte(extension), &envelope); err != nil {
		if decoded, decodeErr := url.QueryUnescape(extension); decodeErr != nil || json.Unmarshal([]byte(decoded), &envelope) != nil {
			return effective
		}
	}
	for key, value := range envelope.Content {
		effective[key] = value
	}
	return effective
}

func newBilibiliNVARefreshSpec(params map[string]any) *castSourceRefreshSpec {
	const maxParamLength = 4096
	allowed := []string{"accessKey", "cid", "oid", "aid", "epId", "roomId", "userDesireQn"}
	values := make(map[string]string, len(allowed))
	for _, key := range allowed {
		value := nvaString(params[key])
		if value == "" || len(value) > maxParamLength || strings.ContainsAny(value, "\r\n\x00") {
			continue
		}
		values[key] = value
	}
	objectID := firstNonEmpty(values["roomId"], values["epId"], values["oid"], values["aid"])
	if objectID == "" || (values["cid"] == "" && values["roomId"] == "") {
		return nil
	}
	return &castSourceRefreshSpec{Kind: castSourceRefreshBilibiliNVA, Label: "Bilibili", Params: values}
}

func nvaParamsFromRefresh(source *castSourceRefreshSpec) map[string]any {
	params := make(map[string]any, len(source.Params))
	for key, value := range source.Params {
		params[key] = value
	}
	return params
}

func nvaPositiveNumberPointer(value any) *float64 {
	number := nvaNumber(value)
	if number <= 0 {
		return nil
	}
	return &number
}

func nvaPlaybackSpeedPointer(value any) *float64 {
	number := nvaNumber(value)
	if number < 0.25 || number > 4 {
		return nil
	}
	return &number
}

func (a *App) refreshCastSource(ctx context.Context, source *castSourceRefreshSpec, title string) (string, error) {
	if source == nil || source.Kind != castSourceRefreshBilibiliNVA {
		return "", errors.New("当前来源不支持自动换新地址")
	}
	result, err := a.fetchBilibiliNVAURL(ctx, nvaParamsFromRefresh(source), title)
	if err == nil {
		applyBilibiliNVAQuality(source, result)
	}
	return result.URL, err
}

func (a *App) fetchBilibiliNVAURL(ctx context.Context, params map[string]any, title string) (bilibiliNVAPlayResult, error) {
	empty := bilibiliNVAPlayResult{Title: title}
	values := url.Values{}
	accessKey := nvaString(params["accessKey"])
	values.Set("access_key", accessKey)
	values.Set("actionKey", "appkey")
	values.Set("appkey", nvaAppKey)
	values.Set("build", "36700100")
	values.Set("cid", nvaString(params["cid"]))
	values.Set("fourk", "1")
	values.Set("is_proj", "1")
	values.Set("mobile_access_key", accessKey)
	oid := firstNonEmpty(nvaString(params["oid"]), nvaString(params["aid"]))
	playURLType := "1"
	if epID := nvaString(params["epId"]); epID != "" && epID != "0" {
		oid = epID
		playURLType = "2"
	}
	if roomID := nvaString(params["roomId"]); roomID != "" && roomID != "0" {
		oid = roomID
		playURLType = "4"
	}
	values.Set("object_id", oid)
	values.Set("ogv_aid", nvaString(params["aid"]))
	values.Set("platform", "ios")
	values.Set("playurl_type", playURLType)
	values.Set("protocol", "0")
	values.Set("qn", firstNonEmpty(nvaString(params["userDesireQn"]), strconv.Itoa(nvaHighestQn)))
	values.Set("ts", strconv.FormatInt(time.Now().Unix(), 10))
	unsigned := values.Encode()
	sum := md5.Sum([]byte(unsigned + nvaAppSecret))
	values.Set("sign", hex.EncodeToString(sum[:]))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bilibili.com/x/tv/playurl?"+values.Encode(), nil)
	if err != nil {
		return empty, err
	}
	req.Header.Set("User-Agent", "CAATV/0.1")
	req.Header.Set("Referer", "https://www.bilibili.com/client")
	req.Header.Set("Origin", "https://www.bilibili.com")
	client := a.nvaHTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return empty, errors.New("Bilibili 取流请求超时")
		}
		return empty, errors.New("Bilibili 取流网络错误")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return empty, fmt.Errorf("Bilibili 取流 HTTP %d", resp.StatusCode)
	}
	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Quality           int                        `json:"quality"`
			AcceptQuality     []int                      `json:"accept_quality"`
			AcceptDescription []string                   `json:"accept_description"`
			SupportFormats    []bilibiliNVASupportFormat `json:"support_formats"`
			DURL              []struct {
				URL string `json:"url"`
			} `json:"durl"`
			Dash struct {
				Video []struct {
					ID           int    `json:"id"`
					Bandwidth    int    `json:"bandwidth"`
					BaseURL      string `json:"base_url"`
					BaseURLCamel string `json:"baseUrl"`
				} `json:"video"`
			} `json:"dash"`
			LiveMobile struct {
				Stream string `json:"stream"`
			} `json:"live_mobile"`
			LiveStream struct {
				FLV []string `json:"flv"`
			} `json:"live_stream"`
		} `json:"data"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&result); err != nil {
		return empty, err
	}
	if result.Code != 0 {
		return empty, fmt.Errorf("Bilibili 取流失败：%s (%d)", firstNonEmpty(result.Message, "未知错误"), result.Code)
	}
	candidates := []string{}
	if len(result.Data.DURL) > 0 {
		candidates = append(candidates, result.Data.DURL[0].URL)
	}
	for _, video := range result.Data.Dash.Video {
		if result.Data.Quality == 0 || video.ID == result.Data.Quality {
			candidates = append(candidates, firstNonEmpty(video.BaseURL, video.BaseURLCamel))
		}
	}
	for _, video := range result.Data.Dash.Video {
		candidates = append(candidates, firstNonEmpty(video.BaseURL, video.BaseURLCamel))
	}
	candidates = append(candidates, result.Data.LiveMobile.Stream)
	if len(result.Data.LiveStream.FLV) > 0 {
		candidates = append(candidates, result.Data.LiveStream.FLV[0])
	}
	for _, candidate := range candidates {
		if normalized, _, err := normalizeCastURL(candidate); err == nil {
			qualityCode := result.Data.Quality
			if qualityCode == 0 {
				qualityCode = nvaQualityCode(params["userDesireQn"])
			}
			options := buildBilibiliNVAQualityOptions(
				qualityCode,
				result.Data.AcceptQuality,
				result.Data.AcceptDescription,
				result.Data.SupportFormats,
			)
			return bilibiliNVAPlayResult{
				URL:            normalized,
				Title:          title,
				QualityCode:    qualityCode,
				QualityLabel:   bilibiliNVAQualityLabel(qualityCode),
				QualityOptions: options,
			}, nil
		}
	}
	return empty, errors.New("Bilibili 返回中没有可播放地址")
}

func buildBilibiliNVAQualityOptions(actual int, accepted []int, descriptions []string, formats []bilibiliNVASupportFormat) []CastQualityOption {
	labels := make(map[int]string, len(accepted)+len(formats)+1)
	for index, code := range accepted {
		if index < len(descriptions) {
			labels[code] = strings.TrimSpace(descriptions[index])
		}
	}
	for _, format := range formats {
		labels[format.Quality] = firstNonEmpty(
			strings.TrimSpace(format.NewDescription),
			strings.TrimSpace(format.DisplayDescription),
			strings.TrimSpace(format.Description),
			labels[format.Quality],
		)
	}
	if actual > 0 {
		if _, exists := labels[actual]; !exists {
			labels[actual] = bilibiliNVAQualityLabel(actual)
		}
	}
	codes := make([]int, 0, len(labels))
	for code := range labels {
		if code > 0 {
			codes = append(codes, code)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(codes)))
	options := make([]CastQualityOption, 0, len(codes))
	for _, code := range codes {
		options = append(options, CastQualityOption{
			Code:  code,
			Label: firstNonEmpty(labels[code], bilibiliNVAQualityLabel(code)),
		})
	}
	return options
}

func bilibiliNVAQualityLabel(code int) string {
	switch code {
	case 127:
		return "8K 超高清"
	case 126:
		return "杜比视界"
	case 125:
		return "HDR 真彩"
	case 120:
		return "4K 超清"
	case 116:
		return "1080P 60帧"
	case 112:
		return "1080P 高码率"
	case 80:
		return "1080P 高清"
	case 74:
		return "720P 60帧"
	case 64:
		return "720P 高清"
	case 32:
		return "480P 清晰"
	case 16:
		return "360P 流畅"
	case 6:
		return "240P 极速"
	default:
		if code > 0 {
			return fmt.Sprintf("画质 %d", code)
		}
		return "自动"
	}
}

func nvaQualityCode(value any) int {
	code, _ := strconv.Atoi(strings.TrimSpace(nvaString(value)))
	return code
}

func firstNVAValue(params map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, exists := params[key]; exists && strings.TrimSpace(nvaString(value)) != "" {
			return value
		}
	}
	return nil
}

func applyBilibiliNVAQuality(source *castSourceRefreshSpec, result bilibiliNVAPlayResult) {
	if source == nil {
		return
	}
	source.QualityCode = result.QualityCode
	source.QualityLabel = result.QualityLabel
	source.QualityOptions = append([]CastQualityOption(nil), result.QualityOptions...)
	if result.QualityCode > 0 {
		source.Params["userDesireQn"] = strconv.Itoa(result.QualityCode)
	}
}

func castQualityStateFromRefresh(source *castSourceRefreshSpec) (int, string, []CastQualityOption) {
	if source == nil || source.Kind != castSourceRefreshBilibiliNVA {
		return 0, "", nil
	}
	return source.QualityCode, source.QualityLabel, append([]CastQualityOption(nil), source.QualityOptions...)
}

func (a *App) switchBilibiliCastQuality(ctx context.Context, requested int, actor string) (CastStatus, error) {
	if requested <= 0 {
		return CastStatus{}, errors.New("请选择有效的 Bilibili 清晰度")
	}
	a.castMu.RLock()
	if !a.castSession.Active {
		a.castMu.RUnlock()
		return CastStatus{}, errors.New("当前没有正在播放的投屏")
	}
	sessionID := a.castSession.ID
	title := a.castSession.Title
	refresh := cloneCastSourceRefresh(a.castPrepared.SourceRefresh)
	position := a.castSession.PositionSeconds
	a.castMu.RUnlock()
	if refresh == nil || refresh.Kind != castSourceRefreshBilibiliNVA {
		return CastStatus{}, errors.New("当前投屏不支持切换 Bilibili 清晰度")
	}
	if len(refresh.QualityOptions) > 0 {
		supported := false
		for _, option := range refresh.QualityOptions {
			if option.Code == requested {
				supported = true
				break
			}
		}
		if !supported {
			return CastStatus{}, errors.New("当前视频不支持所选清晰度")
		}
	}
	refresh.Params["userDesireQn"] = strconv.Itoa(requested)
	result, err := a.fetchBilibiliNVAURL(ctx, nvaParamsFromRefresh(refresh), title)
	if err != nil {
		return CastStatus{}, err
	}
	applyBilibiliNVAQuality(refresh, result)

	now := time.Now()
	a.castMu.Lock()
	if !a.castSession.Active || a.castSession.ID != sessionID {
		a.castMu.Unlock()
		return CastStatus{}, errors.New("投屏内容已变化，请重新选择清晰度")
	}
	before := a.castSession
	a.castSession.URL = result.URL
	a.castSession.QualityCode, a.castSession.QualityLabel, a.castSession.QualityOptions = castQualityStateFromRefresh(refresh)
	a.castSession.Status = "loading"
	a.castSession.Error = ""
	a.castSession.Recovery = nil
	a.castSession.CommandSeq++
	a.castSession.Command = "reload"
	a.castSession.CommandValue = position
	a.castSession.ReceiverUpdatedAt = now
	a.castSession.UpdatedAt = now
	a.castPrepared.URL = result.URL
	a.castPrepared.SourceRefresh = cloneCastSourceRefresh(refresh)
	prepared := a.preparedCastFromCurrentLocked(a.castSession, position)
	status := a.castStatusResponseLocked()
	a.castMu.Unlock()
	a.logEvent("Bilibili 投屏清晰度已切换：%s → %s（%s）", bilibiliNVAQualityLabel(requested), firstNonEmpty(status.QualityLabel, "实际画质未知"), actor)
	return a.launchCastRetry(ctx, before, status, prepared), nil
}

func nvaString(value any) string {
	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case json.Number:
		return typed.String()
	case float64:
		if typed == float64(int64(typed)) {
			return strconv.FormatInt(int64(typed), 10)
		}
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	default:
		return ""
	}
}

func nvaNumber(value any) float64 {
	number, _ := strconv.ParseFloat(nvaString(value), 64)
	return number
}

const nvaServiceSCPD = `<?xml version="1.0" encoding="UTF-8"?>
<scpd xmlns="urn:schemas-upnp-org:service-1-0">
  <specVersion><major>1</major><minor>0</minor></specVersion>
  <actionList>
    <action><name>GetAppInfo</name><argumentList>
      <argument><name>PackageName</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_PackageName</relatedStateVariable></argument>
      <argument><name>AppKey</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_AppKey</relatedStateVariable></argument>
      <argument><name>Signature</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_Signature</relatedStateVariable></argument>
      <argument><name>CurrentSignedIn</name><direction>out</direction><relatedStateVariable>SignedIn</relatedStateVariable></argument>
    </argumentList></action>
    <action><name>LoginWithCode</name><argumentList><argument><name>Code</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedString</relatedStateVariable></argument></argumentList></action>
    <action><name>PrepareForMirrorProjection</name><argumentList>
      <argument><name>ScreenWidth</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_ScreenResolution</relatedStateVariable></argument>
      <argument><name>ScreenHeight</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_ScreenResolution</relatedStateVariable></argument>
      <argument><name>PushUrl</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedString</relatedStateVariable></argument>
    </argumentList></action>
    <action><name>GetPlayInfo</name><argumentList>
      <argument><name>Params</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedString</relatedStateVariable></argument>
      <argument><name>Content</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedString</relatedStateVariable></argument>
    </argumentList></action>
    <action><name>GetAccountInfo</name><argumentList><argument><name>VipInfo</name><direction>out</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedInt</relatedStateVariable></argument></argumentList></action>
    <action><name>SwitchQuality</name><argumentList><argument><name>Qn</name><direction>in</direction><relatedStateVariable>A_ARG_TYPE_UnlimitedInt</relatedStateVariable></argument></argumentList></action>
  </actionList>
  <serviceStateTable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_UnlimitedString</name><dataType>string</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_PackageName</name><dataType>string</dataType><defaultValue>com.xiaodianshi.tv.yst</defaultValue></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_AppKey</name><dataType>string</dataType><defaultValue>0000000000000000</defaultValue></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_Signature</name><dataType>string</dataType><defaultValue>0000000000000000</defaultValue></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_UnlimitedInt</name><dataType>i4</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>A_ARG_TYPE_ScreenResolution</name><dataType>ui4</dataType></stateVariable>
    <stateVariable sendEvents="no"><name>SignedIn</name><dataType>boolean</dataType><defaultValue>1</defaultValue></stateVariable>
  </serviceStateTable>
</scpd>`
