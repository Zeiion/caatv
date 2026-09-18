package app

import (
	"encoding/json"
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
	if got := untrustedRec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("untrusted origin must not receive cors access: %q", got)
	}

	remote := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4545/api/desktop-shell", nil)
	remote.RemoteAddr = "203.0.113.12:43122"
	remoteRec := httptest.NewRecorder()
	application.Routes().ServeHTTP(remoteRec, remote)
	if remoteRec.Code != http.StatusForbidden {
		t.Fatalf("remote status=%d, want %d", remoteRec.Code, http.StatusForbidden)
	}
}
