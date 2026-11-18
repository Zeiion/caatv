package app

import (
	"caatv/internal/store"
	"crypto/rand"
	"fmt"
	"math/big"
	"net/url"
	"slices"
	"strings"
)

func (a *App) acquireControl(token, label string) bool {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	if strings.TrimSpace(token) == "" {
		return false
	}
	a.activeConnCount[token]++
	a.activeLabels[token] = firstNonEmpty(strings.TrimSpace(label), "未命名设备")
	return true
}

func (a *App) releaseControl(token string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()

	if a.activeConnCount[token] > 1 {
		a.activeConnCount[token]--
		return
	}
	delete(a.activeConnCount, token)
	delete(a.activeLabels, token)
}

func (a *App) canControl(token string) (bool, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()
	return true, a.activeControllerSummaryLocked()
}

func (a *App) renameActiveController(token, label string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	if a.activeConnCount[token] > 0 {
		a.activeLabels[token] = firstNonEmpty(strings.TrimSpace(label), "未命名设备")
	}
}

func (a *App) dropPairedDeviceControl(token string) {
	a.controlMu.Lock()
	defer a.controlMu.Unlock()
	delete(a.activeConnCount, token)
	delete(a.activeLabels, token)
}

func (a *App) activeController() (string, string) {
	a.controlMu.RLock()
	defer a.controlMu.RUnlock()
	if len(a.activeConnCount) == 1 {
		for token := range a.activeConnCount {
			return token, a.activeLabels[token]
		}
	}
	return "", a.activeControllerSummaryLocked()
}

func (a *App) requestControlTakeover(token, label string) ControlTakeoverInfo {
	return ControlTakeoverInfo{Active: false}
}

func (a *App) respondControlTakeover(id string, approve bool) (ControlTakeoverInfo, error) {
	return ControlTakeoverInfo{Active: false}, nil
}

func (a *App) currentTakeoverInfo() *ControlTakeoverInfo {
	return nil
}

func (a *App) activeControllerSummaryLocked() string {
	labels := make([]string, 0, len(a.activeConnCount))
	for token, count := range a.activeConnCount {
		if count <= 0 {
			continue
		}
		labels = append(labels, firstNonEmpty(a.activeLabels[token], "未命名设备"))
	}
	slices.Sort(labels)
	if len(labels) == 0 {
		return ""
	}
	if len(labels) <= 3 {
		return strings.Join(labels, "、")
	}
	return strings.Join(labels[:3], "、") + fmt.Sprintf(" 等 %d 台设备", len(labels))
}

func (a *App) pairedDevicesSnapshot() []store.PairedDevice {
	devices := a.store.ListPairedDevices()
	a.controlMu.RLock()
	activeIDs := make(map[string]bool, len(a.activeConnCount))
	for token, count := range a.activeConnCount {
		if count > 0 {
			activeIDs[store.DeviceID(token)] = true
		}
	}
	a.controlMu.RUnlock()
	for idx := range devices {
		devices[idx].Active = devices[idx].ID != "" && activeIDs[devices[idx].ID]
	}
	return devices
}

func sanitizePairedDevice(device store.PairedDevice) store.PairedDevice {
	device.ID = store.DeviceID(device.Token)
	device.Token = ""
	return device
}

func (a *App) pairCodeValue() string {
	a.pairMu.RLock()
	defer a.pairMu.RUnlock()
	return a.pairCode
}

func (a *App) setPairCode(code string) {
	a.pairMu.Lock()
	defer a.pairMu.Unlock()
	a.pairCode = code
}

func (a *App) pairURL() string {
	return a.PrimaryRemoteURL() + "/remote?pairCode=" + url.QueryEscape(a.pairCodeValue())
}

func randomPairCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return "454545"
	}
	return fmt.Sprintf("%06d", n.Int64()+100000)
}
