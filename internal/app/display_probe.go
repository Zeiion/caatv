package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"caatv/internal/control"
)

type displayProbeRequest struct {
	TargetID string `json:"targetId"`
}

type displayControlRequest struct {
	TargetID string          `json:"targetId"`
	Action   string          `json:"action"`
	Value    json.RawMessage `json:"value,omitempty"`
	Level    json.RawMessage `json:"level,omitempty"`
	Source   string          `json:"source,omitempty"`
	Code     string          `json:"code,omitempty"`
	Confirm  bool            `json:"confirm,omitempty"`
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

func (a *App) handleDisplayControl(w http.ResponseWriter, r *http.Request) {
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

	var req displayControlRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	action, err := displayControlSystemAction(req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := a.performAction(ctx, actionRequest{Type: "system", Action: action, Confirm: req.Confirm}); err != nil {
		a.logEvent("显示器控制失败：%s -> %s (%v)", actorLabel, action, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	a.logEvent("显示器控制：%s -> %s", actorLabel, action)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": action})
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

func displayControlSystemAction(req displayControlRequest) (string, error) {
	target := strings.TrimSpace(req.TargetID)
	if target == "" {
		return "", errors.New("显示器不能为空")
	}
	action := strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToLower(strings.TrimSpace(req.Action)))
	if action == "" {
		return "", errors.New("显示器动作不能为空")
	}

	switch action {
	case "brightness":
		level, err := displayControlLevel(req)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("display_brightness_%d_%s", level, target), nil
	case "contrast":
		level, err := displayControlLevel(req)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("display_contrast_%d_%s", level, target), nil
	case "volume":
		level, err := displayControlLevel(req)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("display_volume_%d_%s", level, target), nil
	case "input", "input_source", "source":
		source := firstNonEmpty(strings.TrimSpace(req.Source), displayControlText(req.Value))
		if source == "" {
			return "", errors.New("输入源不能为空")
		}
		return fmt.Sprintf("display_input_%s_%s", displayControlActionSegment(source), target), nil
	case "power":
		mode := strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToLower(displayControlText(req.Value)))
		switch mode {
		case "on", "wake":
			return "display_power_on_" + target, nil
		case "off":
			return "display_power_off_" + target, nil
		case "sleep":
			return "display_sleep_" + target, nil
		default:
			return "", errors.New("电源动作必须是 on、off、wake 或 sleep")
		}
	case "power_on", "on", "wake":
		return "display_power_on_" + target, nil
	case "power_off", "off":
		return "display_power_off_" + target, nil
	case "sleep", "power_sleep":
		return "display_sleep_" + target, nil
	case "vcp":
		code := firstNonEmpty(strings.TrimSpace(req.Code), displayControlText(req.Level))
		value := displayControlText(req.Value)
		if code == "" || value == "" {
			return "", errors.New("VCP 控制需要 code 和 value")
		}
		return fmt.Sprintf("display_vcp_%s_%s_%s", displayControlNumberSegment(code), displayControlNumberSegment(value), target), nil
	default:
		return "", fmt.Errorf("不支持的显示器动作：%s", req.Action)
	}
}

func displayControlLevel(req displayControlRequest) (int, error) {
	text := firstNonEmpty(displayControlText(req.Level), displayControlText(req.Value))
	if text == "" {
		return 0, errors.New("数值不能为空")
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, errors.New("数值格式错误")
	}
	level := int(value)
	if level < 0 {
		return 0, nil
	}
	if level > 100 {
		return 100, nil
	}
	return level, nil
}

func displayControlText(raw json.RawMessage) string {
	text := strings.TrimSpace(string(raw))
	if text == "" || strings.EqualFold(text, "null") {
		return ""
	}
	var decoded string
	if err := json.Unmarshal(raw, &decoded); err == nil {
		return strings.TrimSpace(decoded)
	}
	return text
}

func displayControlActionSegment(value string) string {
	replacer := strings.NewReplacer(" ", "", "_", "", "/", "", "\\", "", "-", "")
	return replacer.Replace(strings.TrimSpace(value))
}

func displayControlNumberSegment(value string) string {
	replacer := strings.NewReplacer(" ", "", "_", "")
	return replacer.Replace(strings.TrimSpace(value))
}

func resolveDisplayTarget(displays []control.DisplayInfo, target string) (control.DisplayInfo, bool) {
	if isWindowsDisplaySnapshot(displays, target) {
		display, err := control.ResolveWindowsDisplayTarget(displays, target)
		return display, err == nil
	}
	for _, display := range displays {
		if castDisplayMatches(display, target) {
			return display, true
		}
	}
	return control.DisplayInfo{}, false
}
