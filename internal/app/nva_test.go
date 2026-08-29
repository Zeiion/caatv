package app

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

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
