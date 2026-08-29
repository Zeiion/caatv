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
)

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
	app       *App
	conn      net.Conn
	reader    *bufio.Reader
	sessionID string
	deviceID  string
	writeMu   sync.Mutex
	counterMu sync.Mutex
	counter   uint32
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
		go s.handleCommand(frame.method, frame.params)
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
	switch method {
	case "Play", "PlayUrl":
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 3})
		effectiveParams := nvaEffectivePlayParams(params, method)
		mediaURL, title, err := s.app.resolveNVAPlayURL(params, method)
		if err != nil {
			s.app.logger.Printf("nva resolve play failed: %v", err)
			s.app.logEvent("哔哩必连取流失败：%v", err)
			_ = s.sendCommand("OnPlayState", map[string]any{"playState": 7})
			return
		}
		request := castStartRequest{
			URL:           mediaURL,
			Title:         title,
			Source:        "哔哩必连",
			Mode:          "media",
			StartTime:     nvaPositiveNumberPointer(effectiveParams["seekTs"]),
			Speed:         nvaPlaybackSpeedPointer(effectiveParams["userDesireSpeed"]),
			SourceRefresh: newBilibiliNVARefreshSpec(effectiveParams),
		}
		if _, err := s.app.startCast(context.Background(), request, "哔哩必连"); err != nil {
			s.app.logger.Printf("nva start cast failed: %v", err)
			_ = s.sendCommand("OnPlayState", map[string]any{"playState": 7})
			return
		}
		_ = s.sendCommand("OnPlayState", map[string]any{"playState": 4})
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
	title := strings.TrimSpace(nvaString(params["title"]))
	if title == "" {
		title = "哔哩哔哩投屏"
	}
	if direct := strings.TrimSpace(nvaString(params["url"])); direct != "" {
		if normalized, _, err := normalizeCastURL(direct); err == nil {
			return normalized, title, nil
		}
	}
	effectiveParams := nvaEffectivePlayParams(params, method)
	if method == "PlayUrl" && newBilibiliNVARefreshSpec(effectiveParams) == nil {
		return "", title, errors.New("PlayUrl 未携带可播放地址")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return a.fetchBilibiliNVAURL(ctx, effectiveParams, title)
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
	mediaURL, _, err := a.fetchBilibiliNVAURL(ctx, nvaParamsFromRefresh(source), title)
	return mediaURL, err
}

func (a *App) fetchBilibiliNVAURL(ctx context.Context, params map[string]any, title string) (string, string, error) {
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
	values.Set("qn", firstNonEmpty(nvaString(params["userDesireQn"]), "80"))
	values.Set("ts", strconv.FormatInt(time.Now().Unix(), 10))
	unsigned := values.Encode()
	sum := md5.Sum([]byte(unsigned + nvaAppSecret))
	values.Set("sign", hex.EncodeToString(sum[:]))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.bilibili.com/x/tv/playurl?"+values.Encode(), nil)
	if err != nil {
		return "", title, err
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
			return "", title, errors.New("Bilibili 取流请求超时")
		}
		return "", title, errors.New("Bilibili 取流网络错误")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", title, fmt.Errorf("Bilibili 取流 HTTP %d", resp.StatusCode)
	}
	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			DURL []struct {
				URL string `json:"url"`
			} `json:"durl"`
			Dash struct {
				Video []struct {
					BaseURL string `json:"base_url"`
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
		return "", title, err
	}
	if result.Code != 0 {
		return "", title, fmt.Errorf("Bilibili 取流失败：%s (%d)", firstNonEmpty(result.Message, "未知错误"), result.Code)
	}
	candidates := []string{}
	if len(result.Data.DURL) > 0 {
		candidates = append(candidates, result.Data.DURL[0].URL)
	}
	if len(result.Data.Dash.Video) > 0 {
		candidates = append(candidates, result.Data.Dash.Video[0].BaseURL)
	}
	candidates = append(candidates, result.Data.LiveMobile.Stream)
	if len(result.Data.LiveStream.FLV) > 0 {
		candidates = append(candidates, result.Data.LiveStream.FLV[0])
	}
	for _, candidate := range candidates {
		if normalized, _, err := normalizeCastURL(candidate); err == nil {
			return normalized, title, nil
		}
	}
	return "", title, errors.New("Bilibili 返回中没有可播放地址")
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
