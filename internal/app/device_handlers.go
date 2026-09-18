package app

import (
	"encoding/json"
	"github.com/skip2/go-qrcode"
	"net/http"
	"strings"
)

func (a *App) handleTrustedLAN(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req trustedLANRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if err := a.store.SetTrustedLANEnabled(req.Enabled); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存可信局域网设置失败"})
		return
	}
	if req.Enabled {
		a.logEvent("可信局域网已开启，局域网设备可免配对码连接")
	} else {
		a.logEvent("可信局域网已关闭，新设备需要配对码")
	}
	writeJSON(w, http.StatusOK, map[string]bool{
		"trustedLAN":       req.Enabled,
		"requiresPairCode": !req.Enabled,
	})
}

func (a *App) handleDiscovery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isLocalNetworkRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method == http.MethodPost {
		a.sendMDNSQuery()
	}
	writeJSON(w, http.StatusOK, a.currentDiscovery())
}

func (a *App) handlePairedDeviceRename(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req pairedDeviceUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	label := sanitizeLabel(req.Label)
	device, err := a.store.RenamePairedDevice(strings.TrimSpace(req.ID), label)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.renameActiveController(device.Token, device.Label)
	a.logEvent("配对设备已重命名：%s", device.Label)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "device": sanitizePairedDevice(device)})
}

func (a *App) handlePairedDeviceDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req pairedDeviceDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	device, err := a.store.RemovePairedDevice(strings.TrimSpace(req.ID))
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.dropPairedDeviceControl(device.Token)
	a.logEvent("配对设备已解绑：%s", device.Label)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) handleTakeoverRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return
	}
	info := a.requestControlTakeover(device.Token, device.Label)
	_ = a.store.TouchDevice(device.Token)
	a.logEvent("协同控制已启用：%s 无需接管", device.Label)
	writeJSON(w, http.StatusOK, info)
}

func (a *App) handleTakeoverRespond(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	var req takeoverRespondRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	_, err := a.respondControlTakeover(req.ID, req.Approve)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "approved": req.Approve})
}

func (a *App) handleRefreshPairCode(w http.ResponseWriter, r *http.Request) {
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	a.setPairCode(randomPairCode())
	a.logEvent("配对码已刷新")
	writeJSON(w, http.StatusOK, map[string]string{
		"pairCode": a.pairCodeValue(),
	})
}

func (a *App) handleQRCode(w http.ResponseWriter, r *http.Request) {
	if !isHostLocalRequest(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	png, err := qrcode.Encode(a.pairURL(), qrcode.Medium, 256)
	if err != nil {
		http.Error(w, "failed to generate qr", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(png)
}

func (a *App) handlePair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req pairRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	trustedPair := strings.TrimSpace(req.Code) == "" && a.trustedLANPairAllowed(r)
	if strings.TrimSpace(req.Code) != a.pairCodeValue() && !trustedPair {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "配对码不正确"})
		return
	}

	label := sanitizeLabel(req.Label)
	device, err := a.store.PairDevice(label)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存配对信息失败"})
		return
	}

	if trustedPair {
		a.logEvent("可信局域网设备连接：%s", device.Label)
	} else {
		a.logEvent("新设备配对成功：%s", device.Label)
	}
	setAuthCookie(w, device.Token)
	writeJSON(w, http.StatusCreated, pairResponse{
		Token: device.Token,
		Label: device.Label,
	})
}
