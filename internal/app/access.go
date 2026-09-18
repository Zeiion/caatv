package app

import (
	"caatv/internal/store"
	"net"
	"net/http"
	"strings"
)

func (a *App) requireMacroManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireLauncherManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireWakeManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) requireFileManager(w http.ResponseWriter, r *http.Request) (store.PairedDevice, bool) {
	if isHostLocalRequest(r) {
		return store.PairedDevice{Label: "Host Console"}, true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return store.PairedDevice{}, false
	}
	if !a.assertControllable(w, device.Token) {
		return store.PairedDevice{}, false
	}
	return device, true
}

func (a *App) requireFileAccess(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

func (a *App) requireFileMediaAccess(w http.ResponseWriter, r *http.Request) bool {
	if isLocalNetworkRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

func (a *App) requirePreviewAccess(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	_, ok := a.requirePairedDevice(w, r)
	return ok
}

func (a *App) requirePairedDevice(w http.ResponseWriter, r *http.Request) (store.PairedDevice, bool) {
	token := tokenFromRequest(r)
	if token == "" {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "未配对"})
		return store.PairedDevice{}, false
	}
	device, ok := a.store.ValidateToken(token)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "设备令牌无效"})
		return store.PairedDevice{}, false
	}
	return device, true
}

func (a *App) currentDevice(r *http.Request) (store.PairedDevice, bool) {
	token := tokenFromRequest(r)
	if token == "" {
		return store.PairedDevice{}, false
	}
	return a.store.ValidateToken(token)
}

func (a *App) assertControllable(w http.ResponseWriter, token string) bool {
	ok, _ := a.canControl(token)
	return ok
}

func isLoopbackRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func isHostLocalRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	return isLocalInterfaceIP(ip)
}

func isLocalInterfaceIP(ip net.IP) bool {
	interfaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, rawAddr := range addrs {
			var candidate net.IP
			switch addr := rawAddr.(type) {
			case *net.IPNet:
				candidate = addr.IP
			case *net.IPAddr:
				candidate = addr.IP
			}
			if candidate != nil && candidate.Equal(ip) {
				return true
			}
		}
	}
	return false
}

func (a *App) trustedLANPairAllowed(r *http.Request) bool {
	return a.store.TrustedLANEnabled() && isLocalNetworkRequest(r)
}

func isLocalNetworkRequest(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
		return true
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return false
	}
	return ip4[0] == 100 && ip4[1] >= 64 && ip4[1] <= 127
}

func tokenFromRequest(r *http.Request) string {
	if token := strings.TrimSpace(r.Header.Get("X-CAATV-Token")); token != "" {
		return token
	}
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
	}
	if token := strings.TrimSpace(r.URL.Query().Get("token")); token != "" {
		return token
	}
	if cookie, err := r.Cookie(authCookieName); err == nil {
		return strings.TrimSpace(cookie.Value)
	}
	return ""
}

func setAuthCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     authCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   60 * 60 * 24 * 365,
		SameSite: http.SameSiteLaxMode,
	})
}
