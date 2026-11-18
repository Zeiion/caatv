package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"caatv/internal/store"
)

type HostConfigBackupResponse struct {
	Schema                string                   `json:"schema"`
	Version               int                      `json:"version"`
	ExportedAt            time.Time                `json:"exportedAt"`
	HostID                string                   `json:"hostId"`
	DeviceName            string                   `json:"deviceName"`
	Executor              string                   `json:"executor"`
	Platform              string                   `json:"platform"`
	PrimaryURL            string                   `json:"primaryURL"`
	TrustedLAN            bool                     `json:"trustedLAN"`
	Launchers             []store.Launcher         `json:"launchers"`
	TVProfiles            []store.TVProfile        `json:"tvProfiles"`
	Macros                []store.Macro            `json:"macros"`
	WakeTargets           []store.WakeTarget       `json:"wakeTargets"`
	CastFavorites         []store.CastFavoriteItem `json:"castFavorites"`
	CastHistory           []store.CastHistoryItem  `json:"castHistory"`
	PlaybackRules         []store.PlaybackRule     `json:"playbackRules,omitempty"`
	DisplayAliases        map[string]string        `json:"displayAliases,omitempty"`
	CastQueuePlaybackMode string                   `json:"castQueuePlaybackMode,omitempty"`
	Counts                map[string]int           `json:"counts"`
}

type HostConfigImportResponse struct {
	OK       bool                      `json:"ok"`
	DryRun   bool                      `json:"dryRun,omitempty"`
	Imported store.ConfigImportSummary `json:"imported"`
	Backup   HostConfigBackupResponse  `json:"backup"`
}

func (a *App) handleConfigBackup(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if !isHostLocalRequest(r) {
			if _, paired := a.currentDevice(r); !paired {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		writeJSON(w, http.StatusOK, a.buildConfigBackup())
	case http.MethodPost:
		if !a.requireConfigManager(w, r) {
			return
		}
		var req HostConfigBackupResponse
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "配置备份格式错误"})
			return
		}
		state, err := a.sanitizeConfigBackup(req)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if parseBoolQuery(r.URL.Query().Get("dryRun")) {
			writeJSON(w, http.StatusOK, HostConfigImportResponse{
				OK:       true,
				DryRun:   true,
				Imported: configImportSummaryFromState(state),
				Backup:   a.buildConfigBackup(),
			})
			return
		}
		imported, err := a.store.ImportConfig(state)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "导入 Host 配置失败"})
			return
		}
		a.clearBrowserPlaybackRuleRuntimeState()
		a.reloadCastQueuePlaybackMode("配置导入")
		a.logEvent("Host 配置已导入：启动器 %d，宏 %d，WOL %d，投屏收藏 %d", imported.Launchers, imported.Macros, imported.WakeTargets, imported.CastFavorites)
		writeJSON(w, http.StatusOK, HostConfigImportResponse{
			OK:       true,
			Imported: imported,
			Backup:   a.buildConfigBackup(),
		})
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (a *App) buildConfigBackup() HostConfigBackupResponse {
	launchers := a.store.Launchers()
	tvProfiles := a.store.TVProfiles()
	macros := a.macrosSnapshot()
	wakeTargets := a.store.WakeTargets()
	castFavorites := a.store.CastFavorites()
	castHistory := a.store.CastHistory()
	playbackRules := a.store.PlaybackRules()
	displayAliases := a.store.DisplayAliases()
	return HostConfigBackupResponse{
		Schema:                "caatv.host-config.v1",
		Version:               1,
		ExportedAt:            time.Now(),
		HostID:                a.mdnsID,
		DeviceName:            a.deviceName,
		Executor:              a.executor.Name(),
		Platform:              runtime.GOOS,
		PrimaryURL:            a.PrimaryRemoteURL(),
		TrustedLAN:            a.store.TrustedLANEnabled(),
		Launchers:             launchers,
		TVProfiles:            tvProfiles,
		Macros:                macros,
		WakeTargets:           wakeTargets,
		CastFavorites:         castFavorites,
		CastHistory:           castHistory,
		PlaybackRules:         playbackRules,
		DisplayAliases:        displayAliases,
		CastQueuePlaybackMode: a.store.CastQueuePlaybackMode(),
		Counts: map[string]int{
			"launchers":      len(launchers),
			"tvProfiles":     len(tvProfiles),
			"macros":         len(macros),
			"wakeTargets":    len(wakeTargets),
			"castFavorites":  len(castFavorites),
			"castHistory":    len(castHistory),
			"playbackRules":  len(playbackRules),
			"displayAliases": len(displayAliases),
			"playbackMode":   1,
		},
	}
}

func (a *App) requireConfigManager(w http.ResponseWriter, r *http.Request) bool {
	if isHostLocalRequest(r) {
		return true
	}
	device, ok := a.requirePairedDevice(w, r)
	if !ok {
		return false
	}
	return a.assertControllable(w, device.Token)
}

func (a *App) sanitizeConfigBackup(input HostConfigBackupResponse) (store.State, error) {
	if input.Schema != "" && input.Schema != "caatv.host-config.v1" {
		return store.State{}, errors.New("不支持的 Host 配置备份格式")
	}
	var state store.State
	launcherIDs := map[string]bool{}
	tvProfileIDs := map[string]bool{}
	castFavoriteIDs := map[string]bool{}
	castHistoryIDs := map[string]bool{}

	for _, launcher := range a.store.Launchers() {
		launcherIDs[launcher.ID] = true
	}
	for idx, launcher := range input.Launchers {
		clean, err := sanitizeLauncher(launcher)
		if err != nil {
			return store.State{}, fmt.Errorf("启动器 %d：%w", idx+1, err)
		}
		if clean.ID == "" {
			clean.ID = "launcher-import-" + fmt.Sprint(idx+1)
		}
		clean.Order = launcher.Order
		clean.LastUsedAt = launcher.LastUsedAt
		state.Launchers = append(state.Launchers, clean)
		launcherIDs[clean.ID] = true
		if clean.Fullscreen {
			tvProfileIDs["tv-"+clean.ID] = true
		}
	}

	for _, profile := range a.store.TVProfiles() {
		tvProfileIDs[profile.ID] = true
	}
	for idx, profile := range input.TVProfiles {
		clean := store.TVProfile{
			ID:            sanitizeID(profile.ID),
			Name:          trimRunes(profile.Name, 40),
			LauncherID:    sanitizeID(profile.LauncherID),
			FullscreenKey: trimRunes(profile.FullscreenKey, 18),
		}
		if clean.LauncherID == "" || !launcherIDs[clean.LauncherID] {
			return store.State{}, fmt.Errorf("TV Mode %d：启动器不存在", idx+1)
		}
		if clean.ID == "" {
			clean.ID = "tv-" + clean.LauncherID
		}
		if clean.Name == "" {
			clean.Name = clean.LauncherID + " TV Mode"
		}
		if clean.FullscreenKey == "" {
			clean.FullscreenKey = "f11"
		}
		state.TVProfiles = append(state.TVProfiles, clean)
		tvProfileIDs[clean.ID] = true
	}

	for _, item := range a.store.CastFavorites() {
		castFavoriteIDs[item.ID] = true
		castFavoriteIDs[item.URL] = true
	}
	for idx, item := range input.CastFavorites {
		clean, err := sanitizeConfigCastFavorite(item)
		if err != nil {
			return store.State{}, fmt.Errorf("投屏收藏 %d：%w", idx+1, err)
		}
		state.CastFavorites = append(state.CastFavorites, clean)
		castFavoriteIDs[clean.ID] = true
		castFavoriteIDs[clean.URL] = true
	}

	for _, item := range a.store.CastHistory() {
		castHistoryIDs[item.ID] = true
		castHistoryIDs[item.URL] = true
	}
	for idx, item := range input.CastHistory {
		clean, err := sanitizeConfigCastHistory(item)
		if err != nil {
			return store.State{}, fmt.Errorf("最近投屏 %d：%w", idx+1, err)
		}
		state.CastHistory = append(state.CastHistory, clean)
		castHistoryIDs[clean.ID] = true
		castHistoryIDs[clean.URL] = true
	}
	state.PlaybackRules = append([]store.PlaybackRule(nil), input.PlaybackRules...)
	if strings.TrimSpace(input.CastQueuePlaybackMode) != "" {
		mode, ok := validateCastQueuePlaybackMode(input.CastQueuePlaybackMode)
		if !ok {
			return store.State{}, errors.New("投屏播放方式无效")
		}
		state.CastQueuePlaybackMode = mode
	}

	for idx, macro := range input.Macros {
		if macro.Builtin {
			continue
		}
		clean, err := a.sanitizeImportMacro(macro, importMacroRefs{
			launcherIDs:     launcherIDs,
			tvProfileIDs:    tvProfileIDs,
			castFavoriteIDs: castFavoriteIDs,
			castHistoryIDs:  castHistoryIDs,
		})
		if err != nil {
			return store.State{}, fmt.Errorf("宏命令 %d：%w", idx+1, err)
		}
		state.Macros = append(state.Macros, clean)
	}

	for idx, target := range input.WakeTargets {
		clean, err := sanitizeWakeTarget(wakeRequest{
			TargetID:  target.ID,
			Name:      target.Name,
			MAC:       target.MAC,
			Broadcast: target.Broadcast,
			Port:      target.Port,
		})
		if err != nil {
			return store.State{}, fmt.Errorf("WOL 目标 %d：%w", idx+1, err)
		}
		clean.CreatedAt = target.CreatedAt
		clean.LastUsedAt = target.LastUsedAt
		state.WakeTargets = append(state.WakeTargets, clean)
	}

	state.DisplayAliases = map[string]string{}
	for target, alias := range input.DisplayAliases {
		target = sanitizeCastTargetID(target)
		alias = trimRunes(alias, 24)
		if target == "" || alias == "" {
			continue
		}
		state.DisplayAliases[target] = alias
	}

	if len(state.Launchers) == 0 &&
		len(state.TVProfiles) == 0 &&
		len(state.Macros) == 0 &&
		len(state.WakeTargets) == 0 &&
		len(state.CastFavorites) == 0 &&
		len(state.CastHistory) == 0 &&
		len(state.PlaybackRules) == 0 &&
		len(state.DisplayAliases) == 0 &&
		state.CastQueuePlaybackMode == "" {
		return store.State{}, errors.New("配置备份里没有可导入内容")
	}
	return state, nil
}

func configImportSummaryFromState(state store.State) store.ConfigImportSummary {
	return store.ConfigImportSummary{
		Launchers:      len(state.Launchers),
		TVProfiles:     len(state.TVProfiles),
		Macros:         len(state.Macros),
		WakeTargets:    len(state.WakeTargets),
		CastFavorites:  len(state.CastFavorites),
		CastHistory:    len(state.CastHistory),
		PlaybackRules:  len(state.PlaybackRules),
		DisplayAliases: len(state.DisplayAliases),
		PlaybackMode:   boolCount(state.CastQueuePlaybackMode != ""),
	}
}

func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}

type importMacroRefs struct {
	launcherIDs     map[string]bool
	tvProfileIDs    map[string]bool
	castFavoriteIDs map[string]bool
	castHistoryIDs  map[string]bool
}

func (a *App) sanitizeImportMacro(input store.Macro, refs importMacroRefs) (store.Macro, error) {
	macro := store.Macro{
		ID:          sanitizeID(input.ID),
		Name:        trimRunes(input.Name, 36),
		Description: trimRunes(input.Description, 96),
		Category:    trimRunes(input.Category, 24),
		Icon:        trimRunes(input.Icon, 4),
		LastUsedAt:  input.LastUsedAt,
	}
	if macro.Name == "" {
		return store.Macro{}, errors.New("名称不能为空")
	}
	if macro.Category == "" {
		macro.Category = "custom"
	}
	if macro.Icon == "" {
		macro.Icon = "◇"
	}
	if len(input.Steps) == 0 {
		return store.Macro{}, errors.New("至少需要一个步骤")
	}
	if len(input.Steps) > 12 {
		return store.Macro{}, errors.New("最多 12 个步骤")
	}
	for idx, step := range input.Steps {
		cleanStep, err := a.sanitizeImportMacroStep(step, refs)
		if err != nil {
			return store.Macro{}, fmt.Errorf("第 %d 步：%w", idx+1, err)
		}
		macro.Steps = append(macro.Steps, cleanStep)
	}
	macro.Confirm = input.Confirm || a.macroNeedsConfirm(macro)
	return macro, nil
}

func (a *App) sanitizeImportMacroStep(step store.MacroStep, refs importMacroRefs) (store.MacroStep, error) {
	clean := store.MacroStep{
		Type:            strings.TrimSpace(step.Type),
		Action:          strings.TrimSpace(step.Action),
		Key:             strings.TrimSpace(step.Key),
		Modifiers:       sanitizeModifiers(step.Modifiers),
		Text:            trimRunes(step.Text, 500),
		TargetID:        strings.TrimSpace(step.TargetID),
		Value:           step.Value,
		DelayMS:         clampInt(step.DelayMS, 0, 3000),
		ContinueOnError: step.ContinueOnError,
	}
	switch clean.Type {
	case "text":
		if strings.TrimSpace(clean.Text) == "" {
			return store.MacroStep{}, errors.New("文本不能为空")
		}
	case "key":
		if clean.Key == "" {
			return store.MacroStep{}, errors.New("按键不能为空")
		}
	case "shortcut", "media", "system":
		if clean.Action == "" {
			return store.MacroStep{}, errors.New("动作不能为空")
		}
	case "launcher":
		clean.TargetID = sanitizeID(clean.TargetID)
		if clean.TargetID == "" || !refs.launcherIDs[clean.TargetID] {
			return store.MacroStep{}, errors.New("启动器不存在")
		}
	case "tv":
		clean.TargetID = sanitizeID(clean.TargetID)
		if clean.TargetID == "" || !refs.tvProfileIDs[clean.TargetID] {
			return store.MacroStep{}, errors.New("TV Mode 不存在")
		}
	case "cast":
		clean.Action = strings.ToLower(clean.Action)
		if !isMacroCastAction(clean.Action) {
			return store.MacroStep{}, errors.New("投屏动作不支持")
		}
		switch clean.Action {
		case "handoff_display":
			clean.TargetID = sanitizeCastTargetID(clean.TargetID)
			if clean.TargetID == "" {
				return store.MacroStep{}, errors.New("投屏显示器不能为空")
			}
		case "favorite_start", "favorite_queue":
			if clean.TargetID == "" || !refs.castFavoriteIDs[clean.TargetID] {
				return store.MacroStep{}, errors.New("投屏收藏不存在")
			}
		case "history_start", "history_queue":
			if clean.TargetID == "" || !refs.castHistoryIDs[clean.TargetID] {
				return store.MacroStep{}, errors.New("最近投屏不存在")
			}
		}
		if clean.Action == "seek" {
			clean.Value = clampSeconds(clean.Value)
		} else {
			clean.Value = 0
		}
	default:
		return store.MacroStep{}, errors.New("不支持的步骤类型")
	}
	if clean.ContinueOnError && clean.Type == "system" && isDangerous(clean.Action) {
		return store.MacroStep{}, errors.New("高风险步骤失败后不能继续")
	}
	return clean, nil
}

func sanitizeConfigCastFavorite(item store.CastFavoriteItem) (store.CastFavoriteItem, error) {
	item.URL = strings.TrimSpace(item.URL)
	if item.URL == "" {
		return store.CastFavoriteItem{}, errors.New("链接不能为空")
	}
	item.ID = sanitizeID(item.ID)
	if item.ID == "" {
		item.ID = store.CastFavoriteID(item.URL)
	}
	item.Title = trimRunes(item.Title, 80)
	item.Source = trimRunes(item.Source, 64)
	item.Mode = strings.TrimSpace(item.Mode)
	item.AudioDeviceID = sanitizeAudioDeviceID(item.AudioDeviceID)
	item.ReceiverDisplayID = sanitizeCastTargetID(item.ReceiverDisplayID)
	return item, nil
}

func sanitizeConfigCastHistory(item store.CastHistoryItem) (store.CastHistoryItem, error) {
	item.URL = strings.TrimSpace(item.URL)
	if item.URL == "" {
		return store.CastHistoryItem{}, errors.New("链接不能为空")
	}
	item.ID = sanitizeID(item.ID)
	if item.ID == "" {
		item.ID = store.CastHistoryID(item.URL)
	}
	item.Title = trimRunes(item.Title, 80)
	item.Source = trimRunes(item.Source, 64)
	item.Mode = strings.TrimSpace(item.Mode)
	item.AudioDeviceID = sanitizeAudioDeviceID(item.AudioDeviceID)
	item.ReceiverDisplayID = sanitizeCastTargetID(item.ReceiverDisplayID)
	if item.Count <= 0 {
		item.Count = 1
	}
	return item, nil
}
