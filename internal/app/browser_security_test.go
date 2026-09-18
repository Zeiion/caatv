package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForeignWebsitesCannotUseHostPrivileges(t *testing.T) {
	a := newCastTestApp(t)
	paths := []string{"/api/host/action", "/api/security/trusted-lan", "/api/pair", "/api/pair/refresh", "/api/host", "/api/bootstrap", "/ws", "/dial/apps/CAATV"}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:4545"+path, strings.NewReader(`{"type":"media","action":"mute"}`))
			req.RemoteAddr = "127.0.0.1:12345"
			req.Header.Set("Origin", "https://attacker.example")
			response := httptest.NewRecorder()
			a.Routes().ServeHTTP(response, req)
			if response.Code != http.StatusForbidden {
				t.Fatalf("foreign origin status=%d", response.Code)
			}
		})
	}
}

func TestBrowserOriginValidation(t *testing.T) {
	for _, tc := range []struct {
		origin, site string
		want         bool
	}{
		{"http://127.0.0.1:4545", "same-origin", true}, {"", "", true},
		{"", "cross-site", false}, {"null", "", false}, {"https://127.0.0.1:4545", "", false},
		{"http://127.0.0.1:4546", "", false}, {"http://127.0.0.1:4545.attacker.example", "", false},
		{"http://user@127.0.0.1:4545", "", false}, {"http://127.0.0.1:4545/path", "", false},
	} {
		req := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:4545/ws", nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Sec-Fetch-Site", tc.site)
		if got := sameBrowserOrigin(req); got != tc.want {
			t.Errorf("origin=%q site=%q got=%v", tc.origin, tc.site, got)
		}
	}
}

func TestUnpairedClientCannotRetrieveEnrollmentSecrets(t *testing.T) {
	a := newCastTestApp(t)
	if err := a.store.SetTrustedLANEnabled(false); err != nil {
		t.Fatal(err)
	}
	handler := a.Routes()
	for _, tc := range []struct {
		path, method string
		status       int
	}{
		{"/api/bootstrap", http.MethodGet, http.StatusOK},
		{"/api/host", http.MethodGet, http.StatusUnauthorized},
		{"/api/pair/qr.png", http.MethodGet, http.StatusForbidden},
		{"/api/pair/refresh", http.MethodPost, http.StatusForbidden},
	} {
		req := httptest.NewRequest(tc.method, "http://192.168.1.2:4545"+tc.path, nil)
		req.RemoteAddr = "192.168.1.10:12345"
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, req)
		if response.Code != tc.status {
			t.Fatalf("%s status=%d", tc.path, response.Code)
		}
		if strings.Contains(response.Body.String(), a.pairCodeValue()) || strings.Contains(response.Body.String(), a.browserHelperToken) {
			t.Fatalf("%s leaked enrollment secret", tc.path)
		}
		if tc.path == "/api/bootstrap" {
			var data bootstrapResponse
			if err := json.Unmarshal(response.Body.Bytes(), &data); err != nil {
				t.Fatal(err)
			}
			if !data.RequiresPairCode || data.Paired || data.PairURL != "" || len(data.Launchers) > 0 || len(data.BrowserSources) > 0 {
				t.Fatalf("unexpected unpaired snapshot: %+v", data)
			}
		}
	}
}

func TestScopedBrowserHelperCredential(t *testing.T) {
	a := newCastTestApp(t)
	for _, tc := range []struct {
		name, path, method, token string
		status                    int
	}{
		{"report", "/api/cast/browser-source", http.MethodPost, a.browserHelperToken, http.StatusOK},
		{"poll", "/api/cast/browser-source", http.MethodGet, a.browserHelperToken, http.StatusOK},
		{"preflight", "/api/cast/browser-source", http.MethodOptions, "", http.StatusNoContent},
		{"missing", "/api/cast/browser-source", http.MethodPost, "", http.StatusForbidden},
		{"invalid", "/api/cast/browser-source", http.MethodGet, "wrong", http.StatusForbidden},
		{"host action", "/api/host/action", http.MethodPost, a.browserHelperToken, http.StatusForbidden},
		{"host secrets", "/api/host", http.MethodGet, a.browserHelperToken, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "http://127.0.0.1:4545"+tc.path, strings.NewReader(`{"pageId":"video-page","url":"https://video.example/watch","title":"Video"}`))
			req.RemoteAddr = "127.0.0.1:12345"
			req.Header.Set("Origin", "https://video.example")
			req.Header.Set("X-CAATV-Browser-Token", tc.token)
			response := httptest.NewRecorder()
			a.Routes().ServeHTTP(response, req)
			if response.Code != tc.status {
				t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
			}
		})
	}
	// Without an Origin, helper credentials still must not become control tokens.
	req := httptest.NewRequest(http.MethodPost, "http://192.168.1.2:4545/api/action", strings.NewReader(`{"type":"media","action":"mute"}`))
	req.RemoteAddr = "192.168.1.10:12345"
	req.Header.Set("X-CAATV-Token", a.browserHelperToken)
	response := httptest.NewRecorder()
	a.Routes().ServeHTTP(response, req)
	if response.Code != http.StatusUnauthorized {
		t.Fatal("helper credential granted paired-device privileges")
	}
}

func TestBrowserCannotRebindForeignHostname(t *testing.T) {
	a := newCastTestApp(t)
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		req := httptest.NewRequest(method, "http://attacker.example:4545/api/host", nil)
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		if method == http.MethodPost {
			req.Header.Set("Origin", "http://attacker.example:4545")
		}
		response := httptest.NewRecorder()
		a.Routes().ServeHTTP(response, req)
		if response.Code != http.StatusForbidden {
			t.Fatalf("DNS rebind %s status=%d", method, response.Code)
		}
	}
}

func TestUserInitiatedShareNavigationRemainsAvailable(t *testing.T) {
	a := newCastTestApp(t)
	for _, activated := range []bool{false, true} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:4545/remote", strings.NewReader("--share\r\nContent-Disposition: form-data; name=\"url\"\r\n\r\nhttps://video.example/movie.mp4\r\n--share--\r\n"))
		req.RemoteAddr = "127.0.0.1:12345"
		req.Header.Set("Content-Type", "multipart/form-data; boundary=share")
		req.Header.Set("Origin", "https://video.example")
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Sec-Fetch-Mode", "navigate")
		req.Header.Set("Sec-Fetch-Dest", "document")
		if activated {
			req.Header.Set("Sec-Fetch-User", "?1")
		}
		response := httptest.NewRecorder()
		a.Routes().ServeHTTP(response, req)
		if !activated && response.Code != http.StatusForbidden {
			t.Fatal("background cross-site share was allowed")
		}
		if activated && (response.Code != http.StatusSeeOther || !strings.Contains(response.Header().Get("Location"), "video.example")) {
			t.Fatalf("share navigation failed: %d %s", response.Code, response.Body.String())
		}
	}
}
