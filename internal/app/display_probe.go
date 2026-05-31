package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"caatv/internal/control"
)

type displayProbeRequest struct {
	TargetID string `json:"targetId"`
}

func (a *App) handleDisplayProbe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var actorLabel string
	if isHostLocalRequest(r) {
		actorLabel = "桌面端"
	} else {
		device, ok := a.requirePairedDevice(w, r)
		if !ok {
			return
		}
		if !a.assertControllable(w, device.Token) {
			return
		}
		actorLabel = device.Label
		_ = a.store.TouchDevice(device.Token)
	}

	var req displayProbeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	target := strings.TrimSpace(req.TargetID)
	if target == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "显示器不能为空"})
		return
	}
	prober, ok := a.executor.(control.DisplayCapabilityProbe)
	if !ok {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "当前执行层不支持显示器能力探测"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	result, err := prober.DisplayCapabilities(ctx, target)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			writeJSON(w, http.StatusGatewayTimeout, map[string]string{"error": "显示器能力探测超时"})
			return
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("显示器 DDC/CI 探测：%s -> E%d", actorLabel, result.DisplayIndex)
	writeJSON(w, http.StatusOK, result)
}

func (a *App) handleDisplayAlias(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	actorLabel := "桌面端"
	if !isHostLocalRequest(r) {
		device, ok := a.requirePairedDevice(w, r)
		if !ok {
			return
		}
		if !a.assertControllable(w, device.Token) {
			return
		}
		actorLabel = device.Label
		_ = a.store.TouchDevice(device.Token)
	}

	var req displayAliasRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	displays, displayError := a.displaySnapshot(r.Context())
	if displayError != "" {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "显示器信息不可用：" + displayError})
		return
	}
	display, ok := resolveDisplayTarget(displays, req.TargetID)
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "显示器不存在"})
		return
	}
	targets := displayAliasTargets(display)
	if len(targets) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "显示器缺少稳定编号"})
		return
	}
	alias := trimRunes(req.Alias, 24)
	aliases, err := a.store.SetDisplayAliases(targets, alias)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存显示器备注失败"})
		return
	}
	applyDisplayAliases(displays, aliases)
	a.logEvent("显示器备注已更新：%s -> %s %s", actorLabel, targets[0], alias)
	writeJSON(w, http.StatusOK, map[string]any{
		"displayAliases": aliases,
		"displays":       displays,
	})
}

func resolveDisplayTarget(displays []control.DisplayInfo, target string) (control.DisplayInfo, bool) {
	for _, display := range displays {
		if castDisplayMatches(display, target) {
			return display, true
		}
	}
	return control.DisplayInfo{}, false
}
