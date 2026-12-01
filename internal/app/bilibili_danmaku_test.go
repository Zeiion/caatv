package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestBilibiliGuestPlaybackFallbacks(t *testing.T) {
	a := newCastTestApp(t)
	a.nvaHTTPClient = &http.Client{Transport: nvaRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.Host != "api.bilibili.com" || r.URL.Path != "/x/player/playurl" || len(r.URL.Query()) != 4 || r.Header.Get("Cookie") != "" {
			t.Fatalf("unexpected guest request %v", r.URL)
		}
		return &http.Response{StatusCode: 403, Body: io.NopCloser(strings.NewReader(""))}, nil
	})}
	p := map[string]any{"aid": "123", "cid": "456", "accessKey": "fixture-private", "seekTs": 42}
	result, refresh, err := a.resolveNVAPlay(p, "Play")
	if err != nil || refresh != nil || !result.OfficialPage || result.URL != "https://player.bilibili.com/player.html?aid=123&cid=456&danmaku=1&t=42" {
		t.Fatalf("%+v %v", result, err)
	}
	p["url"] = "https://media.example/test.mp4?z=%2f&nva_ext=private&access_key=private&a=2"
	result, _, err = a.resolveNVAPlay(p, "PlayUrl")
	if err != nil || result.OfficialPage || result.URL != "https://media.example/test.mp4?z=%2f&a=2" {
		t.Fatal(result, err)
	}
	if _, ok := nvaEffectivePlayParams(p, "PlayUrl")["accessKey"]; ok {
		t.Fatal("kept private field")
	}
	p["epId"] = "77"
	delete(p, "url")
	result, _, err = a.resolveNVAPlay(p, "Play")
	if err != nil || !result.OfficialPage || !strings.Contains(result.URL, "episodeId=77") {
		t.Fatal(result, err)
	}
}

func TestBilibiliOfficialTargets(t *testing.T) {
	v := bilibiliVideoFromNVA(map[string]any{"aid": "170001", "cid": "22", "accessKey": "private"})
	if got := v.playerURL(83.9); got != "https://player.bilibili.com/player.html?aid=170001&cid=22&danmaku=1&t=83" {
		t.Fatal(got)
	}
	a := newCastTestApp(t)
	a.nvaHTTPClient = &http.Client{Transport: nvaRoundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Method != "GET" || r.URL.String() != "https://api.bilibili.com/x/player/pagelist?aid=170001" || r.Header.Get("Cookie") != "" {
			t.Fatal(r)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"code":0,"data":[{"cid":11,"page":1},{"cid":22,"page":2}]}`))}, nil
	})}
	got, err := a.bilibiliPhoneURL(context.Background(), *v, 83.9)
	if err != nil || got != "https://www.bilibili.com/video/av170001/?p=2&t=83" {
		t.Fatal(got, err)
	}
	v.CID = "999"
	if got, err = a.bilibiliPhoneURL(context.Background(), *v, 0); err == nil || got != "" {
		t.Fatal("unknown part", got, err)
	}
	for _, tc := range []struct{ raw, want string }{
		{"https://m.bilibili.com/video/BV1B7411m7LV?p=3&access_key=secret", "https://www.bilibili.com/video/BV1B7411m7LV/?p=3&t=12"},
		{"https://www.bilibili.com/bangumi/play/ep123", "https://player.bilibili.com/player.html?danmaku=1&episodeId=123&t=12"},
		{"https://live.bilibili.com/99", "https://live.bilibili.com/99"},
		{"https://www.bilibili.com.example.org/video/BV1B7411m7LV", ""},
		{"https://www.bilibili.com/video/BV_invalid", ""},
		{"https://b23.tv/opaque", ""},
	} {
		u, _ := url.Parse(tc.raw)
		ref := bilibiliVideoFromURL(u)
		got := ""
		if ref != nil {
			got = ref.playerURL(12)
		}
		if got != tc.want {
			t.Errorf("%s: %q", tc.raw, got)
		}
	}
}

func TestBilibiliDanmakuDeliveryAndScope(t *testing.T) {
	a := newCastTestApp(t)
	cast, err := a.startCast(context.Background(), castStartRequest{URL: "https://media.example/test.mp4", Source: "哔哩必连", Mode: "media", bilibili: &bilibiliVideo{AID: "17", Page: "2"}}, "test")
	if err != nil {
		t.Fatal(err)
	}
	s := &nvaSession{app: a, ownedCastID: cast.ID}
	h := a.Routes()
	status := func() string { return doCastTestRequest(t, h, "GET", "/api/cast/status", nil).Body.String() }
	s.handleCommand("SendDanmaku", map[string]any{"content": "线上的本地测试"})
	if !strings.Contains(status(), "线上的本地测试") {
		t.Fatal("HTML5 receiver missed text")
	}
	s.handleCommand("SwitchDanmaku", map[string]any{"open": "false"})
	s.handleCommand("SendDanmaku", map[string]any{"content": "muted"})
	if strings.Contains(status(), "bilibiliOverlay") {
		t.Fatal("disabled overlay visible")
	}
	s.handleCommand("SwitchDanmaku", map[string]any{"open": true})
	control := func(id, action, text string) *httptest.ResponseRecorder {
		return doCastTestRequest(t, h, "POST", "/api/cast/bilibili", map[string]any{"id": id, "action": action, "text": text})
	}
	if control("old", "show", "旧消息").Code != 409 || control(cast.ID, "show", strings.Repeat("长", 121)).Code != 400 {
		t.Fatal("invalid message accepted")
	}
	if control(cast.ID, "show", "手机输入").Code != 200 {
		t.Fatal("phone delivery failed")
	}
	a.castMu.Lock()
	a.castSession.overlayUntil = time.Now().Add(-time.Second)
	a.castMu.Unlock()
	if strings.Contains(status(), "手机输入") {
		t.Fatal("expired message replayed")
	}
	client, peer := net.Pipe()
	defer peer.Close()
	a.mpv.mu.Lock()
	a.mpv.conn = client
	a.mpv.reader = bufio.NewReader(client)
	a.mpv.sessionID = cast.ID
	a.mpv.mu.Unlock()
	a.castMu.Lock()
	a.castSession.Backend = "mpv"
	a.castMu.Unlock()
	const msg = `本地 "${filename}" {\b1}`
	packet := make(chan []any, 1)
	go func() {
		var request struct {
			Command   []any
			RequestID int `json:"request_id"`
		}
		if json.NewDecoder(peer).Decode(&request) == nil {
			packet <- request.Command
			fmt.Fprintf(peer, "{\"error\":\"success\",\"request_id\":%d}\n", request.RequestID)
		}
	}()
	s.handleCommand("SendDanmaku", map[string]any{"content": msg, "action": "ignored"})
	select {
	case cmd := <-packet:
		if len(cmd) != 4 || cmd[0] != "show-text" || cmd[1] != msg || cmd[2] != 4000.0 {
			t.Fatal(cmd)
		}
	case <-time.After(time.Second):
		t.Fatal("no MPV IPC packet")
	}
	// Source changed: the old connection cannot overlay a different cast.
	a.castMu.Lock()
	a.castSession.ID = "other"
	a.castSession.Backend = "html5"
	a.castMu.Unlock()
	s.handleCommand("SendDanmaku", map[string]any{"content": "stale"})
	if strings.Contains(status(), "stale") {
		t.Fatal("cross-session overlay")
	}
	req := httptest.NewRequest("POST", "/api/cast/bilibili", strings.NewReader(`{"id":"other","action":"show","text":"unpaired"}`))
	req.RemoteAddr = "192.0.2.20:12345"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code < 400 {
		t.Fatal("unpaired request accepted")
	}
}

func TestBilibiliLocalMPV(t *testing.T) {
	if os.Getenv("CAATV_BILIBILI_MPV_TEST") != "1" {
		t.Skip("set CAATV_BILIBILI_MPV_TEST=1 for real MPV IPC")
	}
	binary := discoverMPVPath()
	if binary == "" {
		t.Fatal("MPV executable unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	id := fmt.Sprint(time.Now().UnixNano())
	socket := mpvIPCPath(id)
	cmd := exec.CommandContext(ctx, binary, "--no-config", "--no-terminal", "--vo=null", "--ao=null", "--pause", "--input-ipc-server="+socket, "av://lavfi:color=black:s=640x360:r=12")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); _ = cmd.Wait() }()
	var conn net.Conn
	for ctx.Err() == nil {
		var err error
		conn, err = dialMPVIPC(ctx, socket)
		if err == nil {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if conn == nil {
		t.Fatal("MPV IPC unavailable")
	}
	defer conn.Close()
	m := &mpvBackend{sessionID: id, conn: conn, reader: bufio.NewReader(conn)}
	if err := m.showDanmaku(id, "隔离测试 ${filename}"); err != nil {
		t.Fatal(err)
	}
	if err := m.showDanmaku(id, ""); err != nil {
		t.Fatal(err)
	}
}

func TestBilibiliMobileViewport(t *testing.T) {
	if os.Getenv("CAATV_BILIBILI_UI_TEST") != "1" {
		t.Skip("set CAATV_BILIBILI_UI_TEST=1 to run Playwright")
	}
	a := newCastTestApp(t)
	server := httptest.NewServer(a.Routes())
	defer server.Close()
	device, err := a.store.PairDevice("测试手机")
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.startCast(context.Background(), castStartRequest{URL: server.URL + "/test-track.wav", Title: "分P弹幕测试", Source: "哔哩必连", Mode: "media", StartTime: float64Pointer(41),
		bilibili: &bilibiliVideo{AID: "170001", CID: "22", Page: "2"}}, "test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "scripts/test-bilibili-danmaku.mjs", server.URL)
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), "CAATV_TEST_DEVICE="+device.Token)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%s\n%v", out, err)
	}
	t.Log(string(out))
}
