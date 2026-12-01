package app

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDesktopShellReturnsCompactLocalStatusWithRestrictedCORS(t *testing.T) {
	application := newCastTestApp(t)
	if _, err := application.store.PairDevice("Living room phone"); err != nil {
		t.Fatalf("pair device: %v", err)
	}
	application.logEvent("desktop shell ready")

	req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4545/api/desktop-shell", nil)
	req.RemoteAddr = "127.0.0.1:43120"
	req.Header.Set("Origin", "http://tauri.localhost")
	rec := httptest.NewRecorder()
	application.Routes().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "http://tauri.localhost" {
		t.Fatalf("unexpected cors origin %q", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("unexpected cache control %q", got)
	}

	var response desktopShellResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if response.DeviceName != "CAATV Test" || response.PairCode == "" || response.PairURL == "" {
		t.Fatalf("missing desktop identity: %+v", response)
	}
	image, err := png.Decode(bytes.NewReader(response.PairQRPNG))
	if err != nil {
		t.Fatalf("decode desktop pairing QR: %v", err)
	}
	if image.Bounds().Dx() != 256 || image.Bounds().Dy() != 256 {
		t.Fatalf("unexpected QR dimensions: %v", image.Bounds())
	}
	qrPath := "http://127.0.0.1:4545/api/pair/qr.png"
	qr := httptest.NewRequest(http.MethodGet, qrPath, nil)
	qr.RemoteAddr = req.RemoteAddr
	webQR := httptest.NewRecorder()
	application.Routes().ServeHTTP(webQR, qr)
	if webQR.Code != http.StatusOK || !bytes.Equal(webQR.Body.Bytes(), response.PairQRPNG) {
		t.Fatalf("desktop and Host must show the same pairing QR (Host status=%d)", webQR.Code)
	}
	qr.Header.Set("Sec-Fetch-Site", "cross-site")
	blockedQR := httptest.NewRecorder()
	application.Routes().ServeHTTP(blockedQR, qr)
	if blockedQR.Code != http.StatusForbidden {
		t.Fatalf("cross-site image request status=%d", blockedQR.Code)
	}
	if len(response.PairedDevices) != 1 || response.PairedDevices[0].Token != "" {
		t.Fatalf("paired devices must be compact and sanitized: %+v", response.PairedDevices)
	}
	if len(response.Events) == 0 || len(response.Events) > 6 || response.Events[0].Message != "desktop shell ready" {
		t.Fatalf("unexpected events: %+v", response.Events)
	}

	untrusted := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4545/api/desktop-shell", nil)
	untrusted.RemoteAddr = "127.0.0.1:43121"
	untrusted.Header.Set("Origin", "https://example.com")
	untrustedRec := httptest.NewRecorder()
	application.Routes().ServeHTTP(untrustedRec, untrusted)
	if untrustedRec.Code != http.StatusForbidden {
		t.Fatalf("untrusted origin status=%d", untrustedRec.Code)
	}
	if got := untrustedRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("untrusted origin must not receive cors access: %q", got)
	}

	remote := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4545/api/desktop-shell", nil)
	remote.RemoteAddr = "203.0.113.12:43122"
	remote.Header.Set("Origin", "http://tauri.localhost")
	remoteRec := httptest.NewRecorder()
	application.Routes().ServeHTTP(remoteRec, remote)
	if remoteRec.Code != http.StatusForbidden {
		t.Fatalf("remote status=%d, want %d", remoteRec.Code, http.StatusForbidden)
	}

	application.setPairCode("765432")
	rotated := httptest.NewRecorder()
	application.Routes().ServeHTTP(rotated, req)
	var next desktopShellResponse
	if err := json.Unmarshal(rotated.Body.Bytes(), &next); err != nil {
		t.Fatalf("decode rotated snapshot: %v", err)
	}
	if next.PairURL == response.PairURL || bytes.Equal(next.PairQRPNG, response.PairQRPNG) {
		t.Fatal("pairing link and QR must update when the pairing code changes")
	}
}

func TestDesktopHealthProbe(t *testing.T) {
	handler := newCastTestApp(t).Routes()
	for _, tc := range []struct {
		method, peer string
		want         int
	}{
		{http.MethodGet, "127.0.0.1:12345", http.StatusNoContent},
		{http.MethodGet, "[::1]:12345", http.StatusNoContent},
		{http.MethodPost, "127.0.0.1:12345", http.StatusMethodNotAllowed},
		{http.MethodGet, "192.0.2.1:12345", http.StatusForbidden},
	} {
		req := httptest.NewRequest(tc.method, "/api/healthz", nil)
		req.RemoteAddr = tc.peer
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != tc.want || (tc.want == http.StatusNoContent && rec.Body.Len() != 0) {
			t.Fatalf("%s from %s returned %d %q", tc.method, tc.peer, rec.Code, rec.Body.String())
		}
	}
}
