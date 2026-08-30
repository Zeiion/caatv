package app

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

type nvaRoundTripFunc func(*http.Request) (*http.Response, error)

func (fn nvaRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func TestNVAServiceAndDirectPlayURL(t *testing.T) {
	t.Parallel()
	application := newCastTestApp(t)
	handler := application.Routes()

	scpd := doCastTestRequest(t, handler, http.MethodGet, "/dlna/NirvanaControl.xml", nil)
	if scpd.Code != http.StatusOK || !strings.Contains(scpd.Body.String(), "GetAppInfo") || !strings.Contains(scpd.Body.String(), "PrepareForMirrorProjection") {
		t.Fatalf("Nirvana SCPD status=%d body=%s", scpd.Code, scpd.Body.String())
	}

	envelope := `<?xml version="1.0" encoding="utf-8"?><s:Envelope xmlns:s="http://schemas.xmlsoap.org/soap/envelope/"><s:Body><u:GetAppInfo xmlns:u="urn:app-bilibili-com:service:NirvanaControl:3"></u:GetAppInfo></s:Body></s:Envelope>`
	req := httptest.NewRequest(http.MethodPost, "/NirvanaControl/action", strings.NewReader(envelope))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", `text/xml; charset="utf-8"`)
	req.Header.Set("SOAPAction", `"urn:app-bilibili-com:service:NirvanaControl:3#GetAppInfo"`)
	control := httptest.NewRecorder()
	handler.ServeHTTP(control, req)
	if control.Code != http.StatusOK || !strings.Contains(control.Body.String(), "com.xiaodianshi.tv.yst") || !strings.Contains(control.Body.String(), "<CurrentSignedIn>1</CurrentSignedIn>") {
		t.Fatalf("Nirvana GetAppInfo status=%d body=%s", control.Code, control.Body.String())
	}

	mediaURL, title, err := application.resolveNVAPlayURL(map[string]any{
		"url":   "https://example.com/video.m3u8?nva_ext=test",
		"title": "NVA sample",
	}, "PlayUrl")
	if err != nil || mediaURL != "https://example.com/video.m3u8?nva_ext=test" || title != "NVA sample" {
		t.Fatalf("direct NVA URL=%q title=%q err=%v", mediaURL, title, err)
	}
}

func TestNVAPlayURLExtractsRefreshContextAndPlaybackPreferences(t *testing.T) {
	t.Parallel()

	extension, err := json.Marshal(map[string]any{
		"content": map[string]any{
			"accessKey":       "secret-access-key",
			"aid":             "1234",
			"cid":             "5678",
			"epId":            "9012",
			"userDesireQn":    "112",
			"seekTs":          42.5,
			"userDesireSpeed": 1.5,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	direct := "https://upos-sz-mirror.example.com/video.m4s?" + url.Values{"nva_ext": {string(extension)}}.Encode()
	effective := nvaEffectivePlayParams(map[string]any{
		"url":   direct,
		"title": "测试番剧",
	}, "PlayUrl")
	refresh := newBilibiliNVARefreshSpec(effective)
	if refresh == nil || refresh.Kind != castSourceRefreshBilibiliNVA || refresh.Label != "Bilibili" {
		t.Fatalf("missing NVA refresh context: %+v", refresh)
	}
	if refresh.Params["accessKey"] != "secret-access-key" || refresh.Params["cid"] != "5678" || refresh.Params["epId"] != "9012" || refresh.Params["userDesireQn"] != "112" {
		t.Fatalf("unexpected NVA refresh parameters: %+v", refresh.Params)
	}
	seek := nvaPositiveNumberPointer(effective["seekTs"])
	speed := nvaPlaybackSpeedPointer(effective["userDesireSpeed"])
	if seek == nil || *seek != 42.5 || speed == nil || *speed != 1.5 {
		t.Fatalf("playback preferences seek=%v speed=%v", seek, speed)
	}
}

func TestBilibiliNVARequestsHighestAvailableQualityAndCanSwitch(t *testing.T) {
	application := newCastTestApp(t)
	queries := make(chan url.Values, 2)
	application.nvaHTTPClient = &http.Client{Transport: nvaRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		query := req.URL.Query()
		queries <- query
		actual := 120
		mediaURL := "https://media.example.com/video-4k.mp4"
		if query.Get("qn") == "80" {
			actual = 80
			mediaURL = "https://media.example.com/video-1080p.mp4"
		}
		body := fmt.Sprintf(`{
			"code": 0,
			"data": {
				"quality": %d,
				"accept_quality": [120, 116, 80],
				"accept_description": ["4K 超清", "1080P 60帧", "1080P 高清"],
				"durl": [{"url": %q}]
			}
		}`, actual, mediaURL)
		return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body)), Request: req}, nil
	})}
	extension, err := json.Marshal(map[string]any{"content": map[string]any{
		"accessKey": "secret-access-key", "aid": "1234", "cid": "5678", "userDesireQn": "32",
	}})
	if err != nil {
		t.Fatal(err)
	}
	direct := "https://low.example.com/video.mp4?" + url.Values{"nva_ext": {string(extension)}}.Encode()
	resolved, refresh, err := application.resolveNVAPlay(map[string]any{"url": direct, "title": "最高画质测试"}, "PlayUrl")
	if err != nil {
		t.Fatal(err)
	}
	initialQuery := <-queries
	if initialQuery.Get("qn") != "127" || resolved.URL != "https://media.example.com/video-4k.mp4" || resolved.QualityCode != 120 || resolved.QualityLabel != "4K 超清" {
		t.Fatalf("highest quality request=%v result=%+v", initialQuery, resolved)
	}
	if refresh == nil || refresh.QualityCode != 120 || len(refresh.QualityOptions) != 3 || refresh.Params["userDesireQn"] != "120" {
		t.Fatalf("missing actual quality metadata: %+v", refresh)
	}
	started, err := application.startCast(context.Background(), castStartRequest{
		URL: resolved.URL, Title: resolved.Title, Source: "哔哩必连", Mode: "media", SourceRefresh: refresh,
	}, "哔哩必连")
	if err != nil {
		t.Fatal(err)
	}
	application.castMu.Lock()
	application.castSession.PositionSeconds = 42
	application.castMu.Unlock()
	switched, err := application.switchBilibiliCastQuality(context.Background(), 80, "测试遥控器")
	if err != nil {
		t.Fatal(err)
	}
	switchQuery := <-queries
	if switchQuery.Get("qn") != "80" || switched.ID != started.ID || switched.URL != "https://media.example.com/video-1080p.mp4" || switched.QualityCode != 80 || switched.QualityLabel != "1080P 高清" || switched.Command != "reload" || switched.CommandValue != 42 {
		t.Fatalf("quality switch request=%v result=%+v", switchQuery, switched)
	}
	serialized, err := json.Marshal(switched)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "secret-access-key") {
		t.Fatalf("access key leaked into cast quality response: %s", serialized)
	}
}

func TestBilibiliNVAPlaybackFailureRefreshesURLBeforeRetry(t *testing.T) {
	application := newCastTestApp(t)
	handler := application.Routes()
	requestStarted := make(chan url.Values, 1)
	releaseRequest := make(chan struct{})
	var releaseOnce sync.Once
	defer releaseOnce.Do(func() { close(releaseRequest) })
	application.nvaHTTPClient = &http.Client{Transport: nvaRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		requestStarted <- req.URL.Query()
		select {
		case <-releaseRequest:
		case <-req.Context().Done():
			return nil, req.Context().Err()
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     make(http.Header),
			Body: io.NopCloser(strings.NewReader(`{
				"code": 0,
				"data": {"durl": [{"url": "https://fresh.example.com/episode.mp4?deadline=2"}]}
			}`)),
			Request: req,
		}, nil
	})}

	initial, err := application.startCast(context.Background(), castStartRequest{
		URL:       "https://old.example.com/episode.mp4?deadline=1",
		Title:     "NVA Episode",
		Source:    "哔哩必连",
		Mode:      "media",
		StartTime: float64Pointer(33),
		SourceRefresh: &castSourceRefreshSpec{
			Kind:  castSourceRefreshBilibiliNVA,
			Label: "Bilibili",
			Params: map[string]string{
				"accessKey":    "secret-access-key",
				"aid":          "1234",
				"cid":          "5678",
				"epId":         "9012",
				"userDesireQn": "112",
			},
		},
	}, "哔哩必连")
	if err != nil {
		t.Fatal(err)
	}
	failure := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "error", "error": "HTTP 403", "positionSeconds": 87,
	})
	var failed CastStatus
	decodeCastTestJSON(t, failure.Body, &failed)
	if failure.Code != http.StatusOK || failed.Recovery == nil || failed.Recovery.SourceRefreshState != castSourceRefreshAvailable {
		t.Fatalf("refreshable failure status=%d cast=%+v", failure.Code, failed)
	}
	if !application.executeAutomaticCastRetry(initial.ID, 1) {
		t.Fatal("automatic retry did not begin source refresh")
	}

	var query url.Values
	select {
	case query = <-requestStarted:
	case <-time.After(2 * time.Second):
		t.Fatal("Bilibili refresh request did not start")
	}
	refreshing := application.currentCastStatus()
	if refreshing.Recovery == nil || refreshing.Recovery.State != castRecoveryRefreshingSource || refreshing.Recovery.SourceRefreshState != castSourceRefreshing {
		t.Fatalf("missing shared source-refresh state: %+v", refreshing)
	}
	if refreshing.Recovery.CanRetry || refreshing.Recovery.CanSkip || refreshing.Recovery.CanCancel {
		t.Fatalf("refreshing source must not expose duplicate recovery actions: %+v", refreshing.Recovery)
	}
	serialized, err := json.Marshal(refreshing)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(serialized), "secret-access-key") {
		t.Fatalf("NVA access key leaked into cast status: %s", serialized)
	}
	busyRetry := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/control", map[string]any{"action": "retry_failed"})
	if busyRetry.Code != http.StatusBadRequest {
		t.Fatalf("duplicate retry should be rejected while refreshing: status=%d body=%s", busyRetry.Code, busyRetry.Body.String())
	}

	if query.Get("access_key") != "secret-access-key" || query.Get("cid") != "5678" || query.Get("object_id") != "9012" || query.Get("playurl_type") != "2" || query.Get("qn") != "112" || query.Get("sign") == "" {
		t.Fatalf("unexpected Bilibili refresh query: %v", query)
	}
	releaseOnce.Do(func() { close(releaseRequest) })
	deadline := time.Now().Add(2 * time.Second)
	var retrying CastStatus
	for time.Now().Before(deadline) {
		retrying = application.currentCastStatus()
		if retrying.Recovery != nil && retrying.Recovery.State == castRecoveryRetrying && retrying.Recovery.SourceRefreshState == castSourceRefreshed {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if retrying.URL != "https://fresh.example.com/episode.mp4?deadline=2" || retrying.Command != "reload" || retrying.CommandValue != 87 || retrying.ID != initial.ID || retrying.Recovery == nil || retrying.Recovery.SourceRefreshState != castSourceRefreshed {
		t.Fatalf("unexpected refreshed retry status: %+v", retrying)
	}
	recovered := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "playing", "positionSeconds": 88,
	})
	var restored CastStatus
	decodeCastTestJSON(t, recovered.Body, &restored)
	if recovered.Code != http.StatusOK || restored.Recovery == nil || restored.Recovery.State != castRecoveryRecovered || !strings.Contains(restored.Recovery.Message, "地址已更新") {
		t.Fatalf("refreshed playback did not close recovery: status=%d cast=%+v", recovered.Code, restored)
	}
}

func TestBilibiliNVARefreshNetworkErrorDoesNotLeakAccessKey(t *testing.T) {
	t.Parallel()
	application := newCastTestApp(t)
	application.nvaHTTPClient = &http.Client{Transport: nvaRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		return nil, errors.New("request failed for " + req.URL.String())
	})}
	_, err := application.refreshCastSource(context.Background(), &castSourceRefreshSpec{
		Kind: castSourceRefreshBilibiliNVA,
		Params: map[string]string{
			"accessKey": "secret-access-key",
			"cid":       "5678",
			"oid":       "1234",
		},
	}, "测试视频")
	if err == nil || strings.Contains(err.Error(), "secret-access-key") || err.Error() != "Bilibili 取流网络错误" {
		t.Fatalf("unsafe refresh error: %v", err)
	}
}

func TestDLNATemporaryURLAddsReprojectAdvice(t *testing.T) {
	t.Parallel()
	application := newCastTestApp(t)
	handler := application.Routes()
	initial, err := application.startCast(context.Background(), castStartRequest{
		URL:    "https://v26-dy-o-abtest.zjcdn.com/video/tos/cn/tos-cn-ve-15/?dy_q=temporary-signature",
		Title:  "抖音视频",
		Source: "DLNA",
		Mode:   "media",
	}, "DLNA")
	if err != nil {
		t.Fatal(err)
	}
	failure := doCastTestRequest(t, handler, http.MethodPost, "/api/cast/receiver", map[string]any{
		"id": initial.ID, "status": "error", "error": "HTTP 403",
	})
	var failed CastStatus
	decodeCastTestJSON(t, failure.Body, &failed)
	if failure.Code != http.StatusOK || failed.Recovery == nil || failed.Recovery.SourceRefreshLabel != "" || !strings.Contains(failed.Recovery.Advice, "手机 App 重新投屏") {
		t.Fatalf("missing temporary URL guidance: status=%d cast=%+v", failure.Code, failed)
	}
}

func float64Pointer(value float64) *float64 {
	return &value
}

func TestNVAFrameCodec(t *testing.T) {
	t.Parallel()
	params, _ := json.Marshal(map[string]any{"url": "https://example.com/video.mp4", "title": "Sample"})
	method := []byte("PlayUrl")
	packet := []byte{nvaSendCommand, 3, 0, 0, 0, 9, 1, 7}
	packet = append(packet, []byte("Command")...)
	packet = append(packet, byte(len(method)))
	packet = append(packet, method...)
	packet = appendNVABytes(packet, params)

	frame, err := readNVAFrame(bufio.NewReader(strings.NewReader(string(packet))))
	if err != nil {
		t.Fatal(err)
	}
	if frame.counter != 9 || frame.method != "PlayUrl" || nvaString(frame.params["url"]) != "https://example.com/video.mp4" {
		t.Fatalf("unexpected frame: %+v", frame)
	}
}

func TestNVAProtocolSetupOverWrappedHTTPListener(t *testing.T) {
	application := newCastTestApp(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: application.Routes()}
	done := make(chan error, 1)
	go func() { done <- server.Serve(WrapNVAListener(listener)) }()
	t.Cleanup(func() {
		_ = server.Close()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("NVA test server did not stop")
		}
	})

	conn, err := net.DialTimeout("tcp", listener.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	_, err = io.WriteString(conn, "SETUP /projection NVA/1.0\r\nSession: test-session\r\nUUID: phone-test\r\nConnection: Keep-Alive\r\nContent-Length: 0\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(conn)
	status, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(status) != "NVA/1.0 200 OK" {
		t.Fatalf("NVA setup status=%q err=%v", status, err)
	}
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}

	command := []byte{nvaSendCommand, 2, 0, 0, 0, 7, 1, 7}
	command = append(command, []byte("Command")...)
	command = append(command, byte(len("Pause")))
	command = append(command, []byte("Pause")...)
	if _, err := conn.Write(command); err != nil {
		t.Fatal(err)
	}
	response := make([]byte, 6)
	if _, err := io.ReadFull(reader, response); err != nil {
		t.Fatal(err)
	}
	if response[0] != nvaReturn || response[1] != 0 || binary.BigEndian.Uint32(response[2:]) != 7 {
		t.Fatalf("unexpected NVA response: %v", response)
	}
}
