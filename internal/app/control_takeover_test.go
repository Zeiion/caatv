package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestPairedDevicesControlConcurrentlyWithoutTakeover(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	handler := application.Routes()
	first, err := application.store.PairDevice("Living Room Phone")
	if err != nil {
		t.Fatalf("pair first: %v", err)
	}
	second, err := application.store.PairDevice("Bedroom Phone")
	if err != nil {
		t.Fatalf("pair second: %v", err)
	}
	if !application.acquireControl(first.Token, first.Label) {
		t.Fatal("expected first device to connect")
	}
	if !application.acquireControl(second.Token, second.Label) {
		t.Fatal("expected second device to connect without preempting first")
	}

	firstAction := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", first.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if firstAction.Code != http.StatusOK {
		t.Fatalf("first device was blocked: status=%d body=%s", firstAction.Code, firstAction.Body.String())
	}
	secondAction := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", second.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if secondAction.Code != http.StatusOK {
		t.Fatalf("second device was blocked: status=%d body=%s", secondAction.Code, secondAction.Body.String())
	}

	request := doJSONTestRequest(t, handler, http.MethodPost, "/api/control/takeover/request", second.Token, nil)
	if request.Code != http.StatusOK {
		t.Fatalf("takeover request status=%d body=%s", request.Code, request.Body.String())
	}
	var info ControlTakeoverInfo
	decodeCastTestJSON(t, request.Body, &info)
	if info.Active || info.ID != "" {
		t.Fatalf("takeover should be disabled in collaborative mode: %+v", info)
	}

	host := doJSONTestRequest(t, handler, http.MethodGet, "/api/host", "", nil)
	if host.Code != http.StatusOK {
		t.Fatalf("host status=%d body=%s", host.Code, host.Body.String())
	}
	var hostInfo hostResponse
	decodeCastTestJSON(t, host.Body, &hostInfo)
	if hostInfo.ControlTakeover != nil {
		t.Fatalf("host exposed a takeover request: %+v", hostInfo.ControlTakeover)
	}
	if hostInfo.ActiveController != "Bedroom Phone、Living Room Phone" {
		t.Fatalf("unexpected controller summary: %q", hostInfo.ActiveController)
	}
	if len(hostInfo.PairedDevices) != 2 || !hostInfo.PairedDevices[0].Active || !hostInfo.PairedDevices[1].Active {
		t.Fatalf("both connected devices should be active: %+v", hostInfo.PairedDevices)
	}

	application.releaseControl(second.Token)
	firstAfterSecondDisconnects := doJSONTestRequest(t, handler, http.MethodPost, "/api/action", first.Token, map[string]any{
		"type": "key",
		"key":  "enter",
	})
	if firstAfterSecondDisconnects.Code != http.StatusOK {
		t.Fatalf("first device was preempted after second disconnected: status=%d body=%s", firstAfterSecondDisconnects.Code, firstAfterSecondDisconnects.Body.String())
	}
}

func TestTwoPairedDevicesKeepWebSocketsConnected(t *testing.T) {
	t.Parallel()

	application := newCastTestApp(t)
	server := httptest.NewServer(application.Routes())
	t.Cleanup(server.Close)
	first, err := application.store.PairDevice("First Phone")
	if err != nil {
		t.Fatalf("pair first: %v", err)
	}
	second, err := application.store.PairDevice("Second Phone")
	if err != nil {
		t.Fatalf("pair second: %v", err)
	}

	connect := func(deviceToken string) *websocket.Conn {
		t.Helper()
		wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws?token=" + url.QueryEscape(deviceToken)
		conn, response, dialErr := websocket.DefaultDialer.Dial(wsURL, nil)
		if dialErr != nil {
			status := 0
			if response != nil {
				status = response.StatusCode
			}
			t.Fatalf("dial websocket: status=%d err=%v", status, dialErr)
		}
		var ready map[string]string
		if readErr := conn.ReadJSON(&ready); readErr != nil {
			conn.Close()
			t.Fatalf("read ready: %v", readErr)
		}
		if ready["type"] != "ready" {
			conn.Close()
			t.Fatalf("unexpected ready payload: %+v", ready)
		}
		return conn
	}

	firstConn := connect(first.Token)
	t.Cleanup(func() { _ = firstConn.Close() })
	secondConn := connect(second.Token)
	t.Cleanup(func() { _ = secondConn.Close() })

	for index, conn := range []*websocket.Conn{firstConn, secondConn} {
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		if err := conn.WriteJSON(map[string]string{"type": "ping"}); err != nil {
			t.Fatalf("write ping for connection %d: %v", index+1, err)
		}
		var pong map[string]string
		if err := conn.ReadJSON(&pong); err != nil {
			t.Fatalf("read pong for connection %d: %v", index+1, err)
		}
		if pong["type"] != "pong" {
			t.Fatalf("unexpected pong for connection %d: %+v", index+1, pong)
		}
	}

	devices := application.pairedDevicesSnapshot()
	if len(devices) != 2 || !devices[0].Active || !devices[1].Active {
		t.Fatalf("both websocket controllers should remain online: %+v", devices)
	}
}

func doJSONTestRequest(t *testing.T, handler http.Handler, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("X-CAATV-Token", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
