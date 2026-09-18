package app

import (
	"caatv/internal/store"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

func (a *App) handleMacros(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.macrosSnapshot())
	case http.MethodPost:
		if !a.requireMacroManager(w, r) {
			return
		}
		var req store.Macro
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		macro, err := a.sanitizeMacro(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertMacro(macro)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存宏命令失败"})
			return
		}
		saved.Confirm = a.macroNeedsConfirm(saved)
		a.logEvent("宏命令已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleMacroDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireMacroManager(w, r) {
		return
	}

	var req macroDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	id := strings.TrimSpace(req.ID)
	macro, found := a.store.FindMacro(id)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "宏命令不存在"})
		return
	}
	if err := a.store.DeleteMacro(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("宏命令已删除：%s", macro.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLaunchers(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, a.store.Launchers())
	case http.MethodPost:
		if !a.requireLauncherManager(w, r) {
			return
		}
		var req store.Launcher
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		launcher, err := sanitizeLauncher(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertLauncher(launcher)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存启动器失败"})
			return
		}
		a.logEvent("启动器已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleLauncherDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireLauncherManager(w, r) {
		return
	}
	var req launcherDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	id := strings.TrimSpace(req.ID)
	launcher, found := a.store.FindLauncher(id)
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "启动器不存在"})
		return
	}
	if err := a.store.DeleteLauncher(id); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("启动器已删除：%s", launcher.Name)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleLauncherReorder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireLauncherManager(w, r) {
		return
	}
	var req launcherReorderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	launchers, err := a.store.ReorderLaunchers(req.IDs)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("启动器顺序已更新")
	writeJSON(w, http.StatusOK, map[string]any{"launchers": launchers})
}

func (a *App) handleWakeTargets(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !a.requireWakeManager(w, r) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"targets":  a.store.WakeTargets(),
			"adapters": listWakeAdapters(),
		})
	case http.MethodPost:
		if !a.requireWakeManager(w, r) {
			return
		}
		var req wakeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
			return
		}
		target, err := sanitizeWakeTarget(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		saved, err := a.store.UpsertWakeTarget(target)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "保存唤醒目标失败"})
			return
		}
		a.logEvent("Wake-on-LAN 目标已保存：%s", saved.Name)
		writeJSON(w, http.StatusCreated, saved)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) handleWakeTargetDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireWakeManager(w, r) {
		return
	}

	var req wakeTargetDeleteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}
	if err := a.store.DeleteWakeTarget(strings.TrimSpace(req.ID)); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	a.logEvent("Wake-on-LAN 目标已删除")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (a *App) handleWakeSend(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !a.requireWakeManager(w, r) {
		return
	}

	var req wakeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请求格式错误"})
		return
	}

	var target store.WakeTarget
	if strings.TrimSpace(req.TargetID) != "" {
		found, ok := a.store.FindWakeTarget(strings.TrimSpace(req.TargetID))
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "唤醒目标不存在"})
			return
		}
		target = found
	} else {
		clean, err := sanitizeWakeTarget(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		target = clean
	}

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := sendWakePacketFunc(ctx, target); err != nil {
		a.logEvent("Wake-on-LAN 发送失败：%s (%v)", target.Name, err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if target.ID != "" {
		_ = a.store.MarkWakeTargetUsed(target.ID)
	}
	a.logEvent("Wake-on-LAN 已发送：%s -> %s:%d", target.Name, target.Broadcast, target.Port)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "target": target})
}
