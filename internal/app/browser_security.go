package app

import (
	"crypto/subtle"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func sameBrowserOrigin(r *http.Request) bool {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" {
		return r.Header.Get("Sec-Fetch-Site") != "cross-site"
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Path != "" {
		return false
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return parsed.Scheme == scheme && strings.EqualFold(parsed.Host, r.Host)
}

func (a *App) validBrowserHelperToken(r *http.Request) bool {
	token := r.Header.Get("X-CAATV-Browser-Token")
	return token != "" && a.browserHelperToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(a.browserHelperToken)) == 1
}

// Host validation prevents a website from rebinding its own hostname to a
// local listener and then passing the same-origin comparison.
func (a *App) validBrowserHost(r *http.Request) bool {
	parsed, err := url.Parse("http://" + r.Host)
	if err != nil || parsed.User != nil {
		return false
	}
	host := strings.ToLower(strings.TrimSuffix(parsed.Hostname(), "."))
	if host == "localhost" {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || isLocalInterfaceIP(ip)
	}
	name, _ := os.Hostname()
	if name != "" && (strings.EqualFold(host, name) || strings.EqualFold(host, name+".local")) {
		return true
	}
	for _, address := range a.ListenURLs() {
		candidate, err := url.Parse(address)
		if err == nil && strings.EqualFold(host, candidate.Hostname()) {
			return true
		}
	}
	return false
}

// Browser origins supplement endpoint authentication. Native clients omit
// Origin; browsers may cross origins only through the scoped helper endpoint.
func (a *App) protectBrowserRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		sensitive := strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/ws" || (r.Method != http.MethodGet && r.Method != http.MethodHead)
		browserRequest := r.Header.Get("Origin") != "" || r.Header.Get("Sec-Fetch-Site") != ""
		if sensitive && browserRequest && !a.validBrowserHost(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "主机地址无效"})
			return
		}
		if sensitive && !sameBrowserOrigin(r) {
			helper := r.URL.Path == "/api/cast/browser-source" && (r.Method == http.MethodOptions || a.validBrowserHelperToken(r))
			origin := r.Header.Get("Origin")
			desktop := r.URL.Path == "/api/desktop-shell" && isHostLocalRequest(r) && (r.Method == http.MethodGet || r.Method == http.MethodOptions) && (origin == "http://tauri.localhost" || origin == "tauri://localhost")
			shareNavigation := (r.URL.Path == "/remote" || r.URL.Path == "/") && r.Method == http.MethodPost &&
				r.Header.Get("Sec-Fetch-Mode") == "navigate" && r.Header.Get("Sec-Fetch-Dest") == "document" && r.Header.Get("Sec-Fetch-User") == "?1"
			if !helper && !desktop && !shareNavigation {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "不允许来自其他网站的请求"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
