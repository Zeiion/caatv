package app

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"strings"
	"time"

	"caatv/internal/control"
)

type DiagnosticsResponse struct {
	GeneratedAt         time.Time                    `json:"generatedAt"`
	Local               bool                         `json:"local"`
	Actor               string                       `json:"actor,omitempty"`
	DeviceName          string                       `json:"deviceName"`
	HostID              string                       `json:"hostId"`
	Executor            string                       `json:"executor"`
	Platform            string                       `json:"platform"`
	PrimaryURL          string                       `json:"primaryURL"`
	URLs                []string                     `json:"urls"`
	TrustedLAN          bool                         `json:"trustedLAN"`
	ActiveController    string                       `json:"activeController,omitempty"`
	PairedDeviceCount   int                          `json:"pairedDeviceCount"`
	LauncherCount       int                          `json:"launcherCount"`
	TVProfileCount      int                          `json:"tvProfileCount"`
	MacroCount          int                          `json:"macroCount"`
	WakeTargetCount     int                          `json:"wakeTargetCount"`
	FileCount           int                          `json:"fileCount"`
	Displays            []control.DisplayInfo        `json:"displays"`
	DisplayError        string                       `json:"displayError,omitempty"`
	ForegroundWindow    control.ForegroundWindowInfo `json:"foregroundWindow,omitempty"`
	SceneSuggestion     *SceneSuggestion             `json:"sceneSuggestion,omitempty"`
	ForegroundError     string                       `json:"foregroundError,omitempty"`
	ScheduledShutdown   ScheduledShutdownInfo        `json:"scheduledShutdown"`
	Cast                CastStatus                   `json:"cast"`
	CastQueue           CastQueueResponse            `json:"castQueue"`
	CastCompatibility   CastCompatibilityInfo        `json:"castCompatibility"`
	Discovery           DiscoveryInfo                `json:"discovery"`
	WakeAdapters        []WakeAdapter                `json:"wakeAdapters"`
	Events              []Event                      `json:"events"`
	Log                 DiagnosticLog                `json:"log"`
	ProbeRequested      bool                         `json:"probeRequested"`
	ProbeAllowed        bool                         `json:"probeAllowed"`
	DisplayProbes       []DisplayProbeDiagnostic     `json:"displayProbes"`
	Checks              []DiagnosticCheck            `json:"checks"`
	Report              string                       `json:"report"`
	ValidationChecklist string                       `json:"validationChecklist"`
}

type DiagnosticCheck struct {
	Label  string `json:"label"`
	Status string `json:"status"`
	Value  string `json:"value"`
	Detail string `json:"detail,omitempty"`
}

type DiagnosticLog struct {
	Available bool     `json:"available"`
	Path      string   `json:"path,omitempty"`
	Lines     []string `json:"lines,omitempty"`
	Error     string   `json:"error,omitempty"`
}

type DisplayProbeDiagnostic struct {
	TargetID     string                       `json:"targetId"`
	Display      control.DisplayInfo          `json:"display"`
	Status       string                       `json:"status"`
	Error        string                       `json:"error,omitempty"`
	Capabilities *control.DisplayCapabilities `json:"capabilities,omitempty"`
}

func (a *App) handleDiagnostics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	local := isHostLocalRequest(r)
	actor := "桌面端"
	token := tokenFromRequest(r)
	if !local {
		device, ok := a.requirePairedDevice(w, r)
		if !ok {
			return
		}
		actor = device.Label
		token = device.Token
		_ = a.store.TouchDevice(device.Token)
	}

	probeRequested := parseBoolQuery(r.URL.Query().Get("probe"))
	probeAllowed := local
	if !probeAllowed && token != "" {
		probeAllowed, _ = a.canControl(token)
	}

	report := a.buildDiagnosticsReport(r.Context(), diagnosticsReportOptions{
		local:          local,
		actor:          actor,
		probeRequested: probeRequested,
		probeAllowed:   probeAllowed,
	})
	writeJSON(w, http.StatusOK, report)
}

type diagnosticsReportOptions struct {
	local          bool
	actor          string
	probeRequested bool
	probeAllowed   bool
}

func (a *App) buildDiagnosticsReport(ctx context.Context, opts diagnosticsReportOptions) DiagnosticsResponse {
	now := time.Now()
	_, activeLabel := a.activeController()
	displays, displayError := a.displaySnapshot(ctx)
	foreground, sceneSuggestion, foregroundError := a.foregroundSnapshot(ctx)
	wakeAdapters := listWakeAdapters()
	logInfo := a.diagnosticLog(opts.local)
	displayProbes := a.diagnosticDisplayProbes(ctx, displays, displayError, opts.probeRequested, opts.probeAllowed)
	castQueue := a.currentCastQueue()

	resp := DiagnosticsResponse{
		GeneratedAt:       now,
		Local:             opts.local,
		Actor:             opts.actor,
		DeviceName:        a.deviceName,
		HostID:            a.mdnsID,
		Executor:          a.executor.Name(),
		Platform:          runtime.GOOS,
		PrimaryURL:        a.primaryURL,
		URLs:              a.ListenURLs(),
		TrustedLAN:        a.store.TrustedLANEnabled(),
		ActiveController:  activeLabel,
		PairedDeviceCount: len(a.pairedDevicesSnapshot()),
		LauncherCount:     len(a.store.Launchers()),
		TVProfileCount:    len(a.store.TVProfiles()),
		MacroCount:        len(a.macrosSnapshot()),
		WakeTargetCount:   len(a.store.WakeTargets()),
		FileCount:         len(a.listSharedFiles()),
		Displays:          displays,
		DisplayError:      displayError,
		ForegroundWindow:  foreground,
		SceneSuggestion:   sceneSuggestion,
		ForegroundError:   foregroundError,
		ScheduledShutdown: a.currentScheduledShutdown(),
		Cast:              a.currentCastStatus(),
		CastQueue:         castQueue,
		CastCompatibility: a.currentCastCompatibility(),
		Discovery:         a.currentDiscovery(),
		WakeAdapters:      wakeAdapters,
		Events:            a.listEvents(),
		Log:               logInfo,
		ProbeRequested:    opts.probeRequested,
		ProbeAllowed:      opts.probeAllowed,
		DisplayProbes:     displayProbes,
	}
	resp.Checks = buildDiagnosticChecks(resp)
	resp.Report = formatDiagnosticsReport(resp)
	resp.ValidationChecklist = formatValidationChecklist(resp)
	return resp
}

func (a *App) diagnosticLog(local bool) DiagnosticLog {
	if !local {
		return DiagnosticLog{Available: false, Error: "运行日志仅本机 Host Console 可读"}
	}
	snapshot, err := a.logSnapshot(12)
	if err != nil {
		return DiagnosticLog{Available: false, Error: err.Error()}
	}
	return DiagnosticLog{Available: true, Path: snapshot.Path, Lines: snapshot.Lines}
}

func (a *App) diagnosticDisplayProbes(ctx context.Context, displays []control.DisplayInfo, displayError string, requested, allowed bool) []DisplayProbeDiagnostic {
	if !requested || displayError != "" || len(displays) == 0 {
		return []DisplayProbeDiagnostic{}
	}
	out := make([]DisplayProbeDiagnostic, 0, len(displays))
	if !allowed {
		for _, display := range displays {
			out = append(out, DisplayProbeDiagnostic{
				TargetID: displayTargetForDiagnostics(display),
				Display:  display,
				Status:   "skipped",
				Error:    "需要本机 Host Console 或已配对设备才能执行 DDC/CI 探测",
			})
		}
		return out
	}
	prober, ok := a.executor.(control.DisplayCapabilityProbe)
	if !ok {
		for _, display := range displays {
			out = append(out, DisplayProbeDiagnostic{
				TargetID: displayTargetForDiagnostics(display),
				Display:  display,
				Status:   "unsupported",
				Error:    "当前执行层不支持显示器能力探测",
			})
		}
		return out
	}
	for _, display := range displays {
		target := displayTargetForDiagnostics(display)
		probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		result, err := prober.DisplayCapabilities(probeCtx, target)
		cancel()
		item := DisplayProbeDiagnostic{
			TargetID: target,
			Display:  display,
		}
		if err != nil {
			item.Status = "error"
			item.Error = err.Error()
		} else {
			item.Status = "ok"
			if !result.Supported {
				item.Status = "warn"
			}
			resultCopy := result
			item.Capabilities = &resultCopy
		}
		out = append(out, item)
	}
	return out
}

func buildDiagnosticChecks(resp DiagnosticsResponse) []DiagnosticCheck {
	checks := []DiagnosticCheck{
		{
			Label:  "服务 API",
			Status: "ok",
			Value:  resp.DeviceName,
			Detail: resp.PrimaryURL,
		},
		{
			Label:  "执行层",
			Status: executorDiagnosticStatus(resp.Executor),
			Value:  fmt.Sprintf("%s · %s", blankDash(resp.Executor), blankDash(resp.Platform)),
			Detail: executorDiagnosticDetail(resp.Executor),
		},
		{
			Label:  "安全模式",
			Status: "ok",
			Value:  boolCN(resp.TrustedLAN, "可信局域网", "验证码模式"),
			Detail: fmt.Sprintf("已配对 %d 台设备，在线控制：%s", resp.PairedDeviceCount, blankDash(resp.ActiveController)),
		},
	}
	if resp.DisplayError != "" {
		checks = append(checks, DiagnosticCheck{Label: "显示器枚举", Status: "error", Value: "不可用", Detail: resp.DisplayError})
	} else {
		checks = append(checks, DiagnosticCheck{
			Label:  "显示器枚举",
			Status: boolStatus(len(resp.Displays) > 0),
			Value:  fmt.Sprintf("%d 个显示器", len(resp.Displays)),
			Detail: strings.Join(displayLabelsForDiagnostics(resp.Displays), " / "),
		})
	}
	if resp.ProbeRequested {
		checks = append(checks, ddcDiagnosticCheck(resp.DisplayProbes, resp.ProbeAllowed))
	}
	checks = append(checks,
		DiagnosticCheck{
			Label:  "前台窗口",
			Status: foregroundDiagnosticStatus(resp.ForegroundError, resp.ForegroundWindow),
			Value:  foregroundDiagnosticValue(resp.ForegroundWindow),
			Detail: foregroundDiagnosticDetail(resp.ForegroundWindow, resp.SceneSuggestion, resp.ForegroundError),
		},
		DiagnosticCheck{
			Label:  "投屏会话",
			Status: castSessionDiagnosticStatus(resp.Cast),
			Value:  castDiagnosticValue(resp.Cast),
			Detail: castSessionDiagnosticDetail(resp.Cast, len(resp.CastQueue.Items), resp.GeneratedAt),
		},
		DiagnosticCheck{
			Label:  "DLNA / DIAL",
			Status: boolStatus(resp.CastCompatibility.SSDPAvailable),
			Value:  resp.CastCompatibility.Status,
			Detail: castCompatibilityDiagnosticDetail(resp.CastCompatibility),
		},
	)
	checks = append(checks, castRouteDiagnosticChecks(resp.CastCompatibility.Routes)...)
	checks = append(checks,
		DiagnosticCheck{
			Label:  "局域网发现",
			Status: boolStatus(resp.Discovery.Available),
			Value:  resp.Discovery.Status,
			Detail: fmt.Sprintf("附近 CAATV 主机 %d 台", len(resp.Discovery.Devices)),
		},
		DiagnosticCheck{
			Label:  "WOL",
			Status: boolStatus(len(resp.WakeAdapters) > 0),
			Value:  fmt.Sprintf("%d 个网卡，%d 个目标", len(resp.WakeAdapters), resp.WakeTargetCount),
			Detail: wakeAdapterDiagnosticDetail(resp.WakeAdapters),
		},
		DiagnosticCheck{
			Label:  "运行日志",
			Status: boolStatus(resp.Log.Available),
			Value:  logDiagnosticValue(resp.Log),
			Detail: resp.Log.Error,
		},
	)
	return checks
}

func castRouteDiagnosticChecks(routes []CastRouteInfo) []DiagnosticCheck {
	if len(routes) == 0 {
		return []DiagnosticCheck{{
			Label:  "投屏技术路线",
			Status: "checking",
			Value:  "未声明",
			Detail: "等待 Host 回传路线摘要",
		}}
	}
	checks := make([]DiagnosticCheck, 0, len(routes))
	for _, route := range routes {
		checks = append(checks, DiagnosticCheck{
			Label:  blankDash(firstNonEmpty(route.Label, route.ID)),
			Status: castRouteDiagnosticStatus(route.Status),
			Value:  castRouteDiagnosticValue(route.Status),
			Detail: strings.Join(compactDiagnosticStrings([]string{route.UseCase, route.Boundary}), "；边界："),
		})
	}
	return checks
}

func castRouteDiagnosticStatus(status string) string {
	switch status {
	case "primary", "compatible":
		return "ok"
	case "unavailable":
		return "warn"
	default:
		return "info"
	}
}

func castRouteDiagnosticValue(status string) string {
	switch status {
	case "primary":
		return "主路径"
	case "enhanced":
		return "增强"
	case "compatible":
		return "兼容"
	case "unavailable":
		return "不可用"
	default:
		return blankDash(status)
	}
}

func ddcDiagnosticCheck(probes []DisplayProbeDiagnostic, allowed bool) DiagnosticCheck {
	if !allowed {
		return DiagnosticCheck{Label: "DDC/CI", Status: "warn", Value: "已跳过", Detail: "需要本机 Host Console 或已配对设备"}
	}
	if len(probes) == 0 {
		return DiagnosticCheck{Label: "DDC/CI", Status: "warn", Value: "未探测", Detail: "未读取到可探测显示器"}
	}
	supported := 0
	warn := 0
	for _, probe := range probes {
		if probe.Status == "ok" && probe.Capabilities != nil && probe.Capabilities.Supported {
			supported++
			continue
		}
		warn++
	}
	status := "ok"
	if warn > 0 {
		status = "warn"
	}
	return DiagnosticCheck{
		Label:  "DDC/CI",
		Status: status,
		Value:  fmt.Sprintf("%d/%d 支持", supported, len(probes)),
		Detail: strings.Join(displayProbeLabelsForDiagnostics(probes), " / "),
	}
}

func formatDiagnosticsReport(resp DiagnosticsResponse) string {
	var builder strings.Builder
	writeReportLine(&builder, "CAATV Diagnostics")
	writeReportLine(&builder, "Generated: %s", resp.GeneratedAt.Format(time.RFC3339))
	writeReportLine(&builder, "Actor: %s", blankDash(resp.Actor))
	writeReportLine(&builder, "Device: %s", blankDash(resp.DeviceName))
	writeReportLine(&builder, "Host ID: %s", blankDash(resp.HostID))
	writeReportLine(&builder, "Executor: %s / %s", blankDash(resp.Executor), blankDash(resp.Platform))
	writeReportLine(&builder, "Primary URL: %s", blankDash(resp.PrimaryURL))
	writeReportLine(&builder, "URLs: %s", strings.Join(resp.URLs, ", "))
	writeReportLine(&builder, "Security: %s, paired devices=%d, active controller=%s", boolCN(resp.TrustedLAN, "trusted LAN", "pair code"), resp.PairedDeviceCount, blankDash(resp.ActiveController))
	writeReportLine(&builder, "")

	writeReportLine(&builder, "Checks:")
	for _, check := range resp.Checks {
		detail := strings.TrimSpace(check.Detail)
		if detail != "" {
			writeReportLine(&builder, "- [%s] %s: %s (%s)", diagnosticStatusCN(check.Status), check.Label, blankDash(check.Value), detail)
		} else {
			writeReportLine(&builder, "- [%s] %s: %s", diagnosticStatusCN(check.Status), check.Label, blankDash(check.Value))
		}
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Displays:")
	if resp.DisplayError != "" {
		writeReportLine(&builder, "- ERROR: %s", resp.DisplayError)
	} else if len(resp.Displays) == 0 {
		writeReportLine(&builder, "- none")
	} else {
		for _, display := range resp.Displays {
			writeReportLine(&builder, "- %s", displayReportLine(display))
		}
	}

	if resp.ProbeRequested {
		writeReportLine(&builder, "")
		writeReportLine(&builder, "DDC/CI:")
		if len(resp.DisplayProbes) == 0 {
			writeReportLine(&builder, "- no probe result")
		}
		for _, probe := range resp.DisplayProbes {
			writeReportLine(&builder, "- %s", displayProbeReportLine(probe))
		}
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Foreground:")
	if resp.ForegroundError != "" {
		writeReportLine(&builder, "- ERROR: %s", resp.ForegroundError)
	} else {
		writeReportLine(&builder, "- %s", foregroundDiagnosticDetail(resp.ForegroundWindow, resp.SceneSuggestion, ""))
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Cast:")
	writeReportLine(&builder, "- Status: %s", castDiagnosticValue(resp.Cast))
	writeReportLine(&builder, "- Receiver: kind=%s, heartbeat=%s", blankDash(resp.Cast.ReceiverKind), castReceiverHeartbeatAge(resp.Cast, resp.GeneratedAt))
	writeReportLine(&builder, "- Presentation: status=%s, generation=%d, updated=%s", blankDash(resp.Cast.PresentationStatus), resp.Cast.PresentationSeq, diagnosticTime(resp.Cast.PresentationUpdatedAt))
	writeReportLine(&builder, "- Presentation Error: %s", blankDash(resp.Cast.PresentationError))
	writeReportLine(&builder, "- Cleanup Pending: %t", resp.Cast.CleanupPending)
	writeReportLine(&builder, "- Error: %s", blankDash(resp.Cast.Error))
	writeReportLine(&builder, "- Queue: %d item(s)", len(resp.CastQueue.Items))
	writeReportLine(&builder, "- Receiver Display: %s", blankDash(resp.Cast.ReceiverDisplayName))
	writeReportLine(&builder, "- Compatibility: %s", castCompatibilityDiagnosticDetail(resp.CastCompatibility))
	writeReportLine(&builder, "- DLNA HTTP: %s", dlnaHTTPRequestValidationSummary(resp.CastCompatibility.LastDLNAHTTPRequest))
	writeReportLine(&builder, "- Routes:")
	for _, line := range castCompatibilityRouteReportLines(resp.CastCompatibility.Routes) {
		writeReportLine(&builder, "  - %s", line)
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Discovery:")
	writeReportLine(&builder, "- Bonjour/mDNS: %s, devices=%d", blankDash(resp.Discovery.Status), len(resp.Discovery.Devices))
	for _, device := range resp.Discovery.Devices {
		writeReportLine(&builder, "- %s %s %s", blankDash(device.Name), blankDash(device.PrimaryURL), device.LastSeen.Format(time.RFC3339))
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "WOL:")
	writeReportLine(&builder, "- Targets: %d", resp.WakeTargetCount)
	for _, adapter := range resp.WakeAdapters {
		writeReportLine(&builder, "- %s %s %s", blankDash(adapter.Name), blankDash(adapter.MAC), blankDash(adapter.Broadcast))
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Recent Events:")
	if len(resp.Events) == 0 {
		writeReportLine(&builder, "- none")
	}
	for _, event := range resp.Events {
		writeReportLine(&builder, "- %s %s", event.At.Format(time.RFC3339), event.Message)
	}

	writeReportLine(&builder, "")
	writeReportLine(&builder, "Logs:")
	if resp.Log.Available {
		writeReportLine(&builder, "- Path: %s", resp.Log.Path)
		if len(resp.Log.Lines) == 0 {
			writeReportLine(&builder, "- no recent lines")
		}
		for _, line := range resp.Log.Lines {
			writeReportLine(&builder, "- %s", line)
		}
	} else {
		writeReportLine(&builder, "- unavailable: %s", blankDash(resp.Log.Error))
	}

	return strings.TrimRight(builder.String(), "\n")
}

func formatValidationChecklist(resp DiagnosticsResponse) string {
	var builder strings.Builder
	actor := strings.TrimSpace(resp.Actor)
	if actor == "" {
		actor = boolCN(resp.Local, "桌面端", "手机端")
	}
	probes := map[string]DisplayProbeDiagnostic{}
	for _, probe := range resp.DisplayProbes {
		target := strings.TrimSpace(probe.TargetID)
		if target == "" {
			target = displayTargetForDiagnostics(probe.Display)
		}
		if target != "" {
			probes[target] = probe
		}
	}

	writeReportLine(&builder, "CAATV Windows 现场验收清单")
	writeReportLine(&builder, "生成：%s", resp.GeneratedAt.Format(time.RFC3339))
	writeReportLine(&builder, "Host：%s", blankDash(resp.DeviceName))
	writeReportLine(&builder, "平台：%s · 执行层：%s", blankDash(resp.Platform), blankDash(resp.Executor))
	writeReportLine(&builder, "入口：%s", firstDiagnosticsURL(resp))
	writeReportLine(&builder, "发起设备：%s", blankDash(actor))
	writeReportLine(&builder, "")
	writeReportLine(&builder, "0. 桌面壳与服务")
	writeReportLine(&builder, "- [ ] 在 Windows 真机启动 Tauri 桌面壳，确认 sidecar 自动启动，Host Console 可打开")
	writeReportLine(&builder, "- [ ] 关闭窗口后应用留在托盘，托盘菜单可以重新打开和退出")
	writeReportLine(&builder, "- [ ] 开机自启开关可打开 / 关闭，重启后状态与设置一致")
	writeReportLine(&builder, "- [ ] 复制诊断报告并随验收结果一起保存")
	writeReportLine(&builder, "- [ ] Host Console、Desktop 和手机快速指令可复制 Host 配置备份；导入前有预检和确认，导入后启动器 / TV Mode / 宏 / WOL / 投屏收藏 / 最近投屏 / 显示器备注数量正确，且备份不包含配对 token")
	writeReportLine(&builder, "")
	writeReportLine(&builder, "1. 显示器与 E 编号")
	if resp.DisplayError != "" {
		writeReportLine(&builder, "- [ ] 显示器枚举失败：%s", resp.DisplayError)
	} else if len(resp.Displays) == 0 {
		writeReportLine(&builder, "- [ ] 未枚举到显示器：先确认 Windows 权限、执行层和物理连接")
	} else {
		writeReportLine(&builder, "- [ ] 手机端、Host Console、Desktop 复制 E 屏映射文本一致，包含 E 编号、备注、坐标、预览屏、当前投屏屏、默认投屏目标和前台窗口摘要")
		writeReportLine(&builder, "- [ ] 手机端 E 屏核对条点任意一行都会刷新对应预览；Flow Dock 和主屏 3×3 可固定“复制 E 屏映射”并一键复制")
		for _, display := range resp.Displays {
			target := displayTargetForDiagnostics(display)
			probe, ok := probes[target]
			writeReportLine(&builder, "- [ ] %s：识别覆盖到正确物理屏幕", displayCodeAndName(display))
			writeReportLine(&builder, "  - [ ] 预览刷新显示该屏画面，E 编号和备注无串屏")
			writeReportLine(&builder, "  - [ ] 当前应用可移动到此屏，手机端前台窗口 E 屏立即同步")
			writeReportLine(&builder, "  - [ ] DDC/CI：%s", displayValidationProbeSummary(probe, ok))
			writeReportLine(&builder, "  - [ ] 若 DDC/CI 支持，亮度、输入源、对比度、音量和开 / 休眠 / 关屏按预期工作；不支持时按钮保持禁用或有明确提示")
		}
	}
	writeReportLine(&builder, "")
	writeReportLine(&builder, "2. 手机端控制与投屏")
	writeReportLine(&builder, "- [ ] 手机扫码 / 地址访问完成配对，单击触控板会立即左键反馈，不需要双击才生效")
	writeReportLine(&builder, "- [ ] 快速指令能搜索显示器、启动器、投屏收藏、待播、上传文件、成员配置和 WOL")
	writeReportLine(&builder, "- [ ] 内容投屏到指定 E 屏，handoff 后当前投屏所在屏和默认投屏目标显示正确")
	writeReportLine(&builder, "- [ ] 本地音视频文件上传后可直接投屏，也可加入待播队列并自动下一条")
	writeReportLine(&builder, "")
	writeReportLine(&builder, "3. DLNA / DIAL / 电视发现")
	writeReportLine(&builder, "- [ ] 电视或投屏 App 能发现 CAATV：%s", blankDash(resp.CastCompatibility.Status))
	writeReportLine(&builder, "- [ ] 外部 DLNA / DIAL 证据分流：%s", castCompatibilityDiagnosticDetail(resp.CastCompatibility))
	writeReportLine(&builder, "- [ ] SSDP 搜索记录正常：%s", ssdpSearchValidationSummary(resp.CastCompatibility.LastSSDPSearch))
	writeReportLine(&builder, "- [ ] DLNA 描述 / SCPD 拉取记录正常：%s", dlnaHTTPRequestValidationSummary(resp.CastCompatibility.LastDLNAHTTPRequest))
	writeReportLine(&builder, "- [ ] DIAL 入口可访问：%s", blankDash(firstNonEmpty(resp.CastCompatibility.DIALAppURL, resp.CastCompatibility.DIALApplicationURL, resp.CastCompatibility.DIALDescriptionURL)))
	for _, line := range castCompatibilityRouteValidationLines(resp.CastCompatibility.Routes) {
		writeReportLine(&builder, "- [ ] %s", line)
	}
	writeReportLine(&builder, "- [ ] 电视端搜不到时点击“重发发现”，再确认路由器组播 / 防火墙 / 网络权限")
	writeReportLine(&builder, "")
	writeReportLine(&builder, "4. Wake-on-LAN 与恢复")
	writeReportLine(&builder, "- [ ] 本机网卡建议已读取：%s", wakeAdapterValidationSummary(resp.WakeAdapters))
	writeReportLine(&builder, "- [ ] 保存 WOL 目标后，从另一台仍在线的 CAATV 主机或 WOL 工具发送 Magic Packet 能唤醒电脑")
	writeReportLine(&builder, "- [ ] 记录限制：H5 手机页面不能在 CAATV 主机睡眠后直接发 UDP，原生移动端直发另行验证")
	writeReportLine(&builder, "")
	writeReportLine(&builder, "5. 结果")
	writeReportLine(&builder, "- [ ] 通过")
	writeReportLine(&builder, "- [ ] 有条件通过，备注：")
	writeReportLine(&builder, "- [ ] 未通过，附诊断报告和复现步骤：")
	return strings.TrimRight(builder.String(), "\n")
}

func displayValidationProbeSummary(probe DisplayProbeDiagnostic, ok bool) string {
	if !ok {
		return "未返回探测结果"
	}
	if probe.Error != "" {
		return fmt.Sprintf("%s，%s", blankDash(probe.Status), probe.Error)
	}
	if probe.Capabilities == nil {
		return blankDash(probe.Status)
	}
	capability := probe.Capabilities
	parts := []string{
		boolCN(capability.Supported, "支持", "未确认"),
		displayFeatureValidationValue("亮度", capability.Brightness),
		displayFeatureValidationValue("输入源", capability.InputSource),
		displayFeatureValidationValue("对比度", capability.Contrast),
		displayFeatureValidationValue("音量", capability.Volume),
		displayFeatureValidationValue("电源", capability.Power),
	}
	if capability.PhysicalMonitors > 0 {
		parts = append(parts, fmt.Sprintf("物理监视器 %d 个", capability.PhysicalMonitors))
	}
	if capability.Message != "" {
		parts = append(parts, capability.Message)
	}
	return strings.Join(compactDiagnosticStrings(parts), "，")
}

func displayFeatureValidationValue(label string, feature control.DisplayFeatureProbe) string {
	if !feature.Supported {
		if feature.Message != "" {
			return fmt.Sprintf("%s不支持：%s", label, feature.Message)
		}
		return label + "不支持"
	}
	value := label + "支持"
	if feature.Maximum > 0 {
		value = fmt.Sprintf("%s %d/%d", label, feature.Current, feature.Maximum)
	}
	if feature.Message != "" {
		value += "：" + feature.Message
	}
	return value
}

func ssdpSearchValidationSummary(info *SSDPSearchInfo) string {
	if info == nil {
		return "暂无搜索，现场打开电视投屏搜索后再刷新"
	}
	source := boolCN(info.Local, "本机诊断", "外部设备")
	requestMeta := ssdpSearchRequestMetadata(info)
	if requestMeta == "" {
		requestMeta = "-"
	}
	return fmt.Sprintf("已有搜索，%s，来源=%s，匹配=%s，响应=%d，写出错误=%d，请求=%s，LOCATION=%s", info.At.Format(time.RFC3339), source, boolCN(info.Matched, "是", "否"), info.Responses, info.ResponseErrors, requestMeta, ssdpSearchLocationSummary(info))
}

func ssdpSearchRequestMetadata(info *SSDPSearchInfo) string {
	if info == nil {
		return ""
	}
	parts := make([]string, 0, 4)
	if strings.TrimSpace(info.ST) != "" {
		parts = append(parts, "ST="+strings.TrimSpace(info.ST))
	}
	if strings.TrimSpace(info.UserAgent) != "" {
		parts = append(parts, info.UserAgent)
	}
	if strings.TrimSpace(info.MX) != "" {
		parts = append(parts, "MX="+strings.TrimSpace(info.MX))
	}
	if strings.TrimSpace(info.MAN) != "" {
		parts = append(parts, "MAN="+strings.TrimSpace(info.MAN))
	}
	return strings.Join(parts, "，")
}

func ssdpSearchLocationSummary(info *SSDPSearchInfo) string {
	if info == nil {
		return "-"
	}
	locations := make([]string, 0, len(info.ResponseLocations)+1)
	seen := map[string]bool{}
	for _, location := range info.ResponseLocations {
		location = strings.TrimSpace(location)
		if location == "" || seen[location] {
			continue
		}
		seen[location] = true
		locations = append(locations, location)
	}
	if location := strings.TrimSpace(info.LocationURL); location != "" && !seen[location] {
		locations = append([]string{location}, locations...)
	}
	if len(locations) == 0 {
		return "-"
	}
	return strings.Join(locations, "，")
}

func dlnaHTTPRequestValidationSummary(info *DLNAHTTPRequestInfo) string {
	if info == nil {
		return "暂无 HTTP 拉取，若已有 SSDP 搜索但这里为空，优先排查 SSDP 响应是否到达电视 / 控制端"
	}
	source := boolCN(info.Local, "本机诊断", "外部设备")
	return fmt.Sprintf("已有 HTTP 请求，%s，%s %s，动作=%s，来源=%s（%s）", info.At.Format(time.RFC3339), blankDash(info.Method), blankDash(info.Path), blankDash(info.Action), source, blankDash(info.RemoteAddr))
}

func wakeAdapterValidationSummary(adapters []WakeAdapter) string {
	if len(adapters) == 0 {
		return "未读取到网卡"
	}
	labels := make([]string, 0, len(adapters))
	for idx, adapter := range adapters {
		if idx >= 4 {
			break
		}
		label := firstNonEmpty(adapter.MAC, adapter.Name, adapter.Broadcast)
		if strings.TrimSpace(label) != "" {
			labels = append(labels, label)
		}
	}
	if len(labels) == 0 {
		return "未读取到网卡"
	}
	return strings.Join(labels, " / ")
}

func firstDiagnosticsURL(resp DiagnosticsResponse) string {
	if strings.TrimSpace(resp.PrimaryURL) != "" {
		return strings.TrimSpace(resp.PrimaryURL)
	}
	for _, url := range resp.URLs {
		if strings.TrimSpace(url) != "" {
			return strings.TrimSpace(url)
		}
	}
	return "-"
}

func displayTargetForDiagnostics(display control.DisplayInfo) string {
	if strings.TrimSpace(display.ID) != "" {
		return strings.TrimSpace(display.ID)
	}
	if display.Index > 0 {
		return fmt.Sprintf("display-%d", display.Index)
	}
	return strings.TrimSpace(display.DeviceName)
}

func displayLabelsForDiagnostics(displays []control.DisplayInfo) []string {
	labels := make([]string, 0, len(displays))
	for _, display := range displays {
		labels = append(labels, displayCodeAndName(display))
	}
	return labels
}

func displayProbeLabelsForDiagnostics(probes []DisplayProbeDiagnostic) []string {
	labels := make([]string, 0, len(probes))
	for _, probe := range probes {
		if probe.Capabilities != nil && probe.Capabilities.Supported {
			labels = append(labels, fmt.Sprintf("%s 支持", displayCodeAndName(probe.Display)))
			continue
		}
		if probe.Error != "" {
			labels = append(labels, fmt.Sprintf("%s %s", displayCodeAndName(probe.Display), probe.Error))
			continue
		}
		labels = append(labels, fmt.Sprintf("%s 未确认", displayCodeAndName(probe.Display)))
	}
	return labels
}

func displayReportLine(display control.DisplayInfo) string {
	parts := []string{
		displayCodeAndName(display),
		fmt.Sprintf("%dx%d", display.Width, display.Height),
		fmt.Sprintf("origin=%d,%d", display.X, display.Y),
		fmt.Sprintf("id=%s", blankDash(display.ID)),
	}
	if display.Primary {
		parts = append(parts, "primary")
	}
	if display.DeviceName != "" {
		parts = append(parts, "device="+display.DeviceName)
	}
	if display.MonitorID != "" {
		parts = append(parts, "monitor="+display.MonitorID)
	}
	return strings.Join(parts, " | ")
}

func displayProbeReportLine(probe DisplayProbeDiagnostic) string {
	if probe.Error != "" {
		return fmt.Sprintf("%s: %s", displayCodeAndName(probe.Display), probe.Error)
	}
	if probe.Capabilities == nil {
		return fmt.Sprintf("%s: %s", displayCodeAndName(probe.Display), blankDash(probe.Status))
	}
	capability := probe.Capabilities
	return fmt.Sprintf(
		"%s: supported=%t brightness=%s input=%s contrast=%s volume=%s power=%s physical=%d message=%s",
		displayCodeAndName(probe.Display),
		capability.Supported,
		displayFeatureReport(capability.Brightness),
		displayFeatureReport(capability.InputSource),
		displayFeatureReport(capability.Contrast),
		displayFeatureReport(capability.Volume),
		displayFeatureReport(capability.Power),
		capability.PhysicalMonitors,
		blankDash(capability.Message),
	)
}

func displayFeatureReport(feature control.DisplayFeatureProbe) string {
	if !feature.Supported {
		return "unsupported"
	}
	if feature.Maximum > 0 {
		return fmt.Sprintf("%d/%d", feature.Current, feature.Maximum)
	}
	return "supported"
}

func displayCodeAndName(display control.DisplayInfo) string {
	code := "E?"
	if display.Index > 0 {
		code = fmt.Sprintf("E%d", display.Index)
	}
	name := strings.TrimSpace(display.Alias)
	if name == "" {
		name = strings.TrimSpace(display.Name)
	}
	if name == "" {
		name = strings.TrimSpace(display.DeviceName)
	}
	if name == "" {
		return code
	}
	return code + " " + name
}

func foregroundDiagnosticStatus(err string, window control.ForegroundWindowInfo) string {
	if err != "" {
		return "warn"
	}
	if window.Title == "" && window.Process == "" {
		return "warn"
	}
	return "ok"
}

func foregroundDiagnosticValue(window control.ForegroundWindowInfo) string {
	if window.Title != "" {
		return window.Title
	}
	if window.Process != "" {
		return window.Process
	}
	return "-"
}

func foregroundDiagnosticDetail(window control.ForegroundWindowInfo, suggestion *SceneSuggestion, err string) string {
	if err != "" {
		return err
	}
	parts := []string{
		window.Process,
		window.ClassName,
		fmt.Sprintf("pid=%d", window.PID),
	}
	if window.DisplayIndex > 0 {
		parts = append(parts, fmt.Sprintf("E%d", window.DisplayIndex))
	}
	if window.DisplayName != "" {
		parts = append(parts, window.DisplayName)
	}
	if suggestion != nil {
		parts = append(parts, "建议："+suggestion.Label)
	}
	return strings.Join(compactDiagnosticStrings(parts), " · ")
}

func castDiagnosticValue(cast CastStatus) string {
	if !cast.Active {
		return "未投屏"
	}
	parts := []string{cast.Title, cast.Status, cast.Mode, cast.Source}
	return strings.Join(compactDiagnosticStrings(parts), " · ")
}

func castSessionDiagnosticStatus(cast CastStatus) string {
	if strings.EqualFold(cast.Status, "error") || strings.EqualFold(cast.PresentationStatus, "error") || cast.CleanupPending || cast.PresentationError != "" {
		return "warn"
	}
	return "ok"
}

func castSessionDiagnosticDetail(cast CastStatus, queueItems int, now time.Time) string {
	parts := []string{
		fmt.Sprintf("待播 %d 条", queueItems),
		"接收端 " + blankDash(cast.ReceiverKind),
		"心跳 " + castReceiverHeartbeatAge(cast, now),
		fmt.Sprintf("呈现 %s#%d", blankDash(cast.PresentationStatus), cast.PresentationSeq),
	}
	if cast.ReceiverDisplayID != "" || cast.ReceiverDisplayName != "" {
		parts = append(parts, "目标 "+blankDash(firstNonEmpty(cast.ReceiverDisplayName, cast.ReceiverDisplayID)))
	}
	if cast.Error != "" {
		parts = append(parts, "错误 "+cast.Error)
	}
	if cast.PresentationError != "" && cast.PresentationError != cast.Error {
		parts = append(parts, "呈现错误 "+cast.PresentationError)
	}
	if cast.CleanupPending {
		parts = append(parts, "窗口清理待重试")
	}
	return strings.Join(parts, " · ")
}

func castReceiverHeartbeatAge(cast CastStatus, now time.Time) string {
	if cast.ReceiverUpdatedAt.IsZero() {
		return "无"
	}
	age := now.Sub(cast.ReceiverUpdatedAt)
	if age < 0 {
		age = 0
	}
	return fmt.Sprintf("%s 前", age.Round(time.Second))
}

func diagnosticTime(value time.Time) string {
	if value.IsZero() {
		return "-"
	}
	return value.Format(time.RFC3339)
}

func castCompatibilityDiagnosticDetail(info CastCompatibilityInfo) string {
	dial := boolCN(info.DIALAvailable, "DIAL 可用", "DIAL 不可用")
	ssdp := boolCN(info.SSDPAvailable, "SSDP 可用", "SSDP 不可用")
	fcast := boolCN(info.FCastAvailable, fmt.Sprintf("FCast TCP %d 可用（%d 个发送端）", info.FCastPort, info.FCastClients), "FCast 不可用")
	mpv := boolCN(info.MPV.Available, "mpv 可用", "HTML5 降级")
	counts := castCompatibilityTrafficCounts(info)
	return fmt.Sprintf("%s，%s，%s，%s，DLNA 定向/ssdp:all/HTTP 外部 %d/%d/%d，DIAL 搜索/HTTP 外部 %d/%d，其他 SSDP 外部 %d，总搜索 %d，总 HTTP %d，路线 %d 条，订阅 %d，%s", ssdp, dial, fcast, mpv, counts.ExternalDLNASearches, counts.ExternalAllSSDPSearches, counts.ExternalDLNAHTTP, counts.ExternalDIALSearches, counts.ExternalDIALHTTP, counts.ExternalOtherSSDPSearches, len(info.RecentSSDPSearches), len(info.RecentDLNAHTTPRequests), len(info.Routes), info.EventSubscribers, blankDash(info.DIALAppURL))
}

type castCompatibilityTrafficCount struct {
	ExternalDLNASearches      int
	ExternalAllSSDPSearches   int
	ExternalDIALSearches      int
	ExternalOtherSSDPSearches int
	ExternalDLNAHTTP          int
	ExternalDIALHTTP          int
}

func castCompatibilityTrafficCounts(info CastCompatibilityInfo) castCompatibilityTrafficCount {
	var counts castCompatibilityTrafficCount
	for _, search := range info.RecentSSDPSearches {
		if search.Local {
			continue
		}
		if isDIALSSDPType(search.ST) {
			counts.ExternalDIALSearches++
		} else if strings.EqualFold(strings.TrimSpace(search.ST), "ssdp:all") && search.Matched {
			counts.ExternalAllSSDPSearches++
		} else if search.Matched {
			counts.ExternalDLNASearches++
		} else {
			counts.ExternalOtherSSDPSearches++
		}
	}
	for _, request := range info.RecentDLNAHTTPRequests {
		if request.Local {
			continue
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(request.Path)), "/dial/") {
			counts.ExternalDIALHTTP++
		} else {
			counts.ExternalDLNAHTTP++
		}
	}
	return counts
}

func castCompatibilityRouteReportLines(routes []CastRouteInfo) []string {
	if len(routes) == 0 {
		return []string{"未返回投屏技术路线"}
	}
	lines := make([]string, 0, len(routes))
	for _, route := range routes {
		lines = append(lines, fmt.Sprintf("%s [%s]：%s；边界：%s",
			blankDash(firstNonEmpty(route.Label, route.ID)),
			blankDash(route.Status),
			blankDash(route.UseCase),
			blankDash(route.Boundary),
		))
	}
	return lines
}

func castCompatibilityRouteValidationLines(routes []CastRouteInfo) []string {
	if len(routes) == 0 {
		return []string{"投屏技术路线未返回：确认 Host 已升级并重新复制诊断报告"}
	}
	lines := make([]string, 0, len(routes))
	for _, route := range routes {
		lines = append(lines, fmt.Sprintf("%s：%s；边界：%s",
			blankDash(firstNonEmpty(route.Label, route.ID)),
			blankDash(route.UseCase),
			blankDash(route.Boundary),
		))
	}
	return lines
}

func wakeAdapterDiagnosticDetail(adapters []WakeAdapter) string {
	if len(adapters) == 0 {
		return "未读取到本机网卡，可手动填写目标"
	}
	labels := []string{}
	for idx, adapter := range adapters {
		if idx >= 3 {
			break
		}
		labels = append(labels, strings.TrimSpace(adapter.Name+" "+adapter.MAC))
	}
	return strings.Join(compactDiagnosticStrings(labels), " / ")
}

func logDiagnosticValue(logInfo DiagnosticLog) string {
	if !logInfo.Available {
		return "不可读"
	}
	if len(logInfo.Lines) == 0 {
		return "无近期日志"
	}
	return fmt.Sprintf("%d 行", len(logInfo.Lines))
}

func executorDiagnosticStatus(executor string) string {
	if executor == "" {
		return "checking"
	}
	if executor == "noop" {
		return "warn"
	}
	return "ok"
}

func executorDiagnosticDetail(executor string) string {
	if executor == "" {
		return "等待执行层信息"
	}
	if executor == "noop" {
		return "演示模式，不会实际控制电脑"
	}
	return "系统执行层可调用"
}

func boolStatus(ok bool) string {
	if ok {
		return "ok"
	}
	return "warn"
}

func diagnosticStatusCN(status string) string {
	switch status {
	case "ok":
		return "正常"
	case "warn":
		return "注意"
	case "error":
		return "失败"
	case "checking":
		return "检查"
	default:
		return "信息"
	}
}

func boolCN(ok bool, yes, no string) string {
	if ok {
		return yes
	}
	return no
}

func blankDash(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "-"
	}
	return value
}

func compactDiagnosticStrings(values []string) []string {
	out := []string{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "pid=0" {
			out = append(out, value)
		}
	}
	return out
}

func writeReportLine(builder *strings.Builder, format string, args ...any) {
	if len(args) == 0 {
		builder.WriteString(format)
	} else {
		builder.WriteString(fmt.Sprintf(format, args...))
	}
	builder.WriteByte('\n')
}

func parseBoolQuery(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}
