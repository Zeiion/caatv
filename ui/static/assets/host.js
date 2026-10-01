const hostUI = {};
let hostPreviewDisplayID = "";
let hostCastBookmarklet = "";
let hostCastSnippet = "";
let lastHostInfo = null;
let hostDiagnosticsRunning = false;
let hostDiagnosticsHasRun = false;
let hostDisplayCapabilities = {};
let hostSelectedFileIDs = new Set();
let hostRefreshSequence = 0;
let hostQueueRevisionReady = false;
let hostQueueRevisionSeen = 0;
let hostQueueNotice = null;
let hostQueueNoticeTimer = 0;
let hostCastRecoveryKey = "";
let hostApplicationRenderKey = "";
let hostApplicationActionPending = false;
let hostPowerConfirmResolve = null;
let hostPowerConfirmTimer = 0;
const hostEpisodePickerOpen = new Set();
const HOST_PANEL_STATE_KEY = "caatv.host.panel-state.v2";
const HOST_VIDEO_FILE_EXTENSIONS = new Set(["mp4", "m4v", "mov", "webm", "ogv", "mkv"]);
const HOST_AUDIO_FILE_EXTENSIONS = new Set(["mp3", "m4a", "aac", "wav", "flac", "ogg"]);

document.addEventListener("DOMContentLoaded", () => {
  cacheHostUI();
  setupHostTools();
  setupHostPanelDisclosures();
  setupHostPowerConfirmation();
  bindHostEvents();
  window.CAATVHoldSeek?.install({
    formatSeconds: formatHostMediaTime,
    commit: commitHostHoldSeek,
    error: (error) => {
      const message = error?.message || "跳转失败，请重试";
      if (hostUI.mediaSessionStatus) hostUI.mediaSessionStatus.textContent = message;
    },
  });
  refreshHostInfo();
  refreshHostLogs();
  window.setInterval(refreshHostInfo, 4000);
});

function cacheHostUI() {
  hostUI.grid = document.querySelector(".host-grid");
  hostUI.refreshPairCodeButton = document.getElementById("refreshPairCodeButton");
  hostUI.pairCodeValue = document.getElementById("pairCodeValue");
  hostUI.pairUrlValue = document.getElementById("pairUrlValue");
  hostUI.qrImage = document.getElementById("qrImage");
  hostUI.activeControllerValue = document.getElementById("activeControllerValue");
  hostUI.hostMetaValue = document.getElementById("hostMetaValue");
  hostUI.trustedLanToggle = document.getElementById("trustedLanToggle");
  hostUI.trustedLanNote = document.getElementById("trustedLanNote");
  hostUI.urlList = document.getElementById("urlList");
  hostUI.pairedDeviceList = document.getElementById("pairedDeviceList");
  hostUI.launcherList = document.getElementById("launcherList");
  hostUI.tvProfileList = document.getElementById("tvProfileList");
  hostUI.macroList = document.getElementById("macroList");
  hostUI.fileList = document.getElementById("hostFileList");
  hostUI.fileSearchInput = document.getElementById("hostFileSearchInput");
  hostUI.fileTypeFilter = document.getElementById("hostFileTypeFilter");
  hostUI.fileFolderFilter = document.getElementById("hostFileFolderFilter");
  hostUI.fileFolderTrail = document.getElementById("hostFileFolderTrail");
  hostUI.fileFolderBrowser = document.getElementById("hostFileFolderBrowser");
  hostUI.fileSortSelect = document.getElementById("hostFileSortSelect");
  hostUI.fileSelectVisibleButton = document.getElementById("hostFileSelectVisibleButton");
  hostUI.fileClearSelectionButton = document.getElementById("hostFileClearSelectionButton");
  hostUI.fileCastSelectedButton = document.getElementById("hostFileCastSelectedButton");
  hostUI.fileQueueSelectedButton = document.getElementById("hostFileQueueSelectedButton");
  hostUI.fileFavoriteSelectedButton = document.getElementById("hostFileFavoriteSelectedButton");
  hostUI.fileCopySelectedLinksButton = document.getElementById("hostFileCopySelectedLinksButton");
  hostUI.fileMoveSelectedButton = document.getElementById("hostFileMoveSelectedButton");
  hostUI.fileDownloadSelectedButton = document.getElementById("hostFileDownloadSelectedButton");
  hostUI.fileDeleteSelectedButton = document.getElementById("hostFileDeleteSelectedButton");
  hostUI.fileClearButton = document.getElementById("hostFileClearButton");
  hostUI.castBookmarkletLink = document.getElementById("hostCastBookmarkletLink");
  hostUI.castCopyBookmarkletButton = document.getElementById("hostCastCopyBookmarkletButton");
  hostUI.castCopySnippetButton = document.getElementById("hostCastCopySnippetButton");
  hostUI.castHelperStatus = document.getElementById("hostCastHelperStatus");
  hostUI.castSourceList = document.getElementById("hostCastSourceList");
  hostUI.mediaSessionPanel = document.getElementById("hostMediaSessionPanel");
  hostUI.mediaSessionStatus = document.getElementById("hostMediaSessionStatus");
  hostUI.mediaSessionList = document.getElementById("hostMediaSessionList");
  hostUI.mediaGroupActions = document.getElementById("hostMediaGroupActions");
  hostUI.mediaPauseAllButton = document.getElementById("hostMediaPauseAllButton");
  hostUI.mediaResumeButton = document.getElementById("hostMediaResumeButton");
  hostUI.mediaAudioRestoreButton = document.getElementById("hostMediaAudioRestoreButton");
  hostUI.audioRoutingPanel = document.getElementById("hostAudioRoutingPanel");
  hostUI.audioRoutingStatus = document.getElementById("hostAudioRoutingStatus");
  hostUI.audioRoutingList = document.getElementById("hostAudioRoutingList");
  hostUI.defaultAudioDevice = document.getElementById("hostDefaultAudioDevice");
  hostUI.applicationPanel = document.getElementById("hostApplicationPanel");
  hostUI.applicationStatus = document.getElementById("hostApplicationStatus");
  hostUI.applicationList = document.getElementById("hostApplicationList");
  hostUI.powerStatus = document.getElementById("hostPowerStatus");
  hostUI.powerMinutes = document.getElementById("hostPowerMinutes");
  hostUI.powerSchedule = document.querySelector("[data-host-power-schedule]");
  hostUI.powerButtons = [...document.querySelectorAll("[data-host-power]")];
  hostUI.diagnosticsStatus = document.getElementById("hostDiagnosticsStatus");
  hostUI.diagnosticsRunButton = document.getElementById("hostDiagnosticsRunButton");
  hostUI.diagnosticsCopyReportButton = document.getElementById("hostDiagnosticsCopyReportButton");
  hostUI.diagnosticsCopyCompatibilityButton = document.getElementById("hostDiagnosticsCopyCompatibilityButton");
  hostUI.configCopyBackupButton = document.getElementById("hostConfigCopyBackupButton");
  hostUI.configImportInput = document.getElementById("hostConfigImportInput");
  hostUI.configImportPasteButton = document.getElementById("hostConfigImportPasteButton");
  hostUI.configImportButton = document.getElementById("hostConfigImportButton");
  hostUI.configImportPreview = document.getElementById("hostConfigImportPreview");
  hostUI.diagnosticsCopyValidationButton = document.getElementById("hostDiagnosticsCopyValidationButton");
  hostUI.diagnosticsAnnounceButton = document.getElementById("hostDiagnosticsAnnounceButton");
  hostUI.diagnosticsList = document.getElementById("hostDiagnosticsList");
  hostUI.displayList = document.getElementById("hostDisplayList");
  hostUI.displayCopyMapButton = document.getElementById("hostDisplayCopyMapButton");
  hostUI.displayIdentifyAllButton = document.getElementById("hostDisplayIdentifyAllButton");
  hostUI.previewImage = document.getElementById("hostPreviewImage");
  hostUI.previewStatus = document.getElementById("hostPreviewStatus");
  hostUI.previewRefreshButton = document.getElementById("hostPreviewRefreshButton");
  hostUI.wakeTargetList = document.getElementById("hostWakeTargetList");
  hostUI.wakeAdapterList = document.getElementById("hostWakeAdapterList");
  hostUI.wakeNameInput = document.getElementById("hostWakeNameInput");
  hostUI.wakeMacInput = document.getElementById("hostWakeMacInput");
  hostUI.wakeBroadcastInput = document.getElementById("hostWakeBroadcastInput");
  hostUI.wakePortInput = document.getElementById("hostWakePortInput");
  hostUI.wakeSaveButton = document.getElementById("hostWakeSaveButton");
  hostUI.discoveryList = document.getElementById("hostDiscoveryList");
  hostUI.queueChange = document.getElementById("hostQueueChange");
  hostUI.queueChangeLabel = document.getElementById("hostQueueChangeLabel");
  hostUI.queueChangeSummary = document.getElementById("hostQueueChangeSummary");
  hostUI.queueUndoButton = document.getElementById("hostQueueUndoButton");
  hostUI.queueSyncStatus = document.getElementById("hostQueueSyncStatus");
  hostUI.castRecoveryStatus = document.getElementById("hostCastRecoveryStatus");
  hostUI.queuePreview = document.getElementById("hostQueuePreview");
  hostUI.queuePreviewCount = document.getElementById("hostQueuePreviewCount");
  hostUI.queuePreviewList = document.getElementById("hostQueuePreviewList");
	hostUI.queuePlaybackModeButtons = [...document.querySelectorAll("[data-host-playback-mode]")];
	hostUI.queueShuffleButton = document.getElementById("hostQueueShuffleButton");
	hostUI.queueShuffleHint = document.getElementById("hostQueueShuffleHint");
  hostUI.castRecovery = document.getElementById("hostCastRecovery");
  hostUI.castRecoveryActor = document.getElementById("hostCastRecoveryActor");
  hostUI.castRecoveryMessage = document.getElementById("hostCastRecoveryMessage");
  hostUI.castRecoveryReason = document.getElementById("hostCastRecoveryReason");
  hostUI.castRecoveryRetry = document.getElementById("hostCastRecoveryRetry");
  hostUI.castRecoverySkip = document.getElementById("hostCastRecoverySkip");
  hostUI.castRecoveryCancel = document.getElementById("hostCastRecoveryCancel");
  hostUI.eventList = document.getElementById("eventList");
  hostUI.logStatus = document.getElementById("hostLogStatus");
  hostUI.logRefreshButton = document.getElementById("hostLogRefreshButton");
  hostUI.logList = document.getElementById("hostLogList");
}

function setupHostTools() {
  const tool = new URLSearchParams(window.location.search).get("tool");
  const panels = [...document.querySelectorAll(".host-grid > .host-panel")];
  const selected = panels.find((panel) => panel.dataset.tool === tool);
  if (new URLSearchParams(window.location.search).get("from") === "desktop") {
    const back = document.querySelector(".tools-back");
    back.href = "/desktop";
    back.textContent = "‹ 返回桌面";
  }
  if (!selected) return;
  document.body.classList.add("tool-page");
  const feedback = document.getElementById("hostMetaValue");
  feedback.setAttribute("role", "status");
  feedback.classList.add("tool-feedback");
  document.querySelector(".host-grid").before(feedback);
  panels.forEach((panel) => panel.classList.toggle("host-tool-hidden", panel !== selected));
  selected.setAttribute("data-host-panel-open", "");
  selected.querySelector("h3")?.setAttribute("aria-level", "1");
  document.title = `${selected.querySelector("h3")?.textContent || "工具"} · CAATV`;
}

function setupHostPanelDisclosures() {
  let savedState = {};
  try {
    savedState = JSON.parse(localStorage.getItem(HOST_PANEL_STATE_KEY) || "{}") || {};
  } catch {
    savedState = {};
  }

  document.querySelectorAll(".host-grid > .host-panel").forEach((panel, index) => {
    if (!panel.id) panel.id = `hostPanel${index + 1}`;
    const header = panel.querySelector(":scope > .panel-header");
    if (!header) return;
    const toggle = document.createElement("button");
    toggle.className = "host-panel-toggle";
    toggle.type = "button";
    toggle.setAttribute("aria-label", "展开或收起此分区");
    header.append(toggle);
    const initialOpen = document.body.classList.contains("tool-page") ? true : Object.hasOwn(savedState, panel.id)
      ? Boolean(savedState[panel.id])
      : panel.hasAttribute("data-host-panel-open");
    setHostPanelExpanded(panel, toggle, initialOpen);
    toggle.addEventListener("click", () => {
      setHostPanelExpanded(panel, toggle, panel.classList.contains("is-collapsed"));
      saveHostPanelState();
    });
  });

  document.querySelectorAll("[data-host-panel-jump]").forEach((button) => {
    button.addEventListener("click", () => {
      const panel = document.getElementById(button.dataset.hostPanelJump || "");
      if (!panel) return;
      const toggle = panel.querySelector(":scope > .panel-header > .host-panel-toggle");
      if (toggle) setHostPanelExpanded(panel, toggle, true);
      saveHostPanelState();
      panel.scrollIntoView({ behavior: "smooth", block: "start" });
      const heading = panel.querySelector(":scope > .panel-header h3");
      if (heading) {
        heading.tabIndex = -1;
        window.setTimeout(() => heading.focus({ preventScroll: true }), 260);
      }
    });
  });
}

function setHostPanelExpanded(panel, toggle, expanded) {
  panel.classList.toggle("is-collapsed", !expanded);
  toggle.setAttribute("aria-expanded", String(expanded));
  toggle.textContent = expanded ? "收起" : "展开";
}

function saveHostPanelState() {
  const state = {};
  document.querySelectorAll(".host-grid > .host-panel[id]").forEach((panel) => {
    state[panel.id] = !panel.classList.contains("is-collapsed");
  });
  try {
    localStorage.setItem(HOST_PANEL_STATE_KEY, JSON.stringify(state));
  } catch {
    // Storage can be disabled without affecting the current view.
  }
}

function finishHostPowerConfirmation(confirmed) {
  clearTimeout(hostPowerConfirmTimer);
  hostPowerConfirmTimer = 0;
  const holdButton = document.getElementById("hostPowerConfirmHold");
  const fill = document.getElementById("hostPowerConfirmFill");
  holdButton?.classList.remove("is-holding");
  if (fill) {
    fill.style.transitionDuration = "0ms";
    fill.style.transform = "scaleX(0)";
  }
  const resolve = hostPowerConfirmResolve;
  hostPowerConfirmResolve = null;
  const dialog = document.getElementById("hostPowerConfirmDialog");
  if (dialog?.open) dialog.close();
  resolve?.(confirmed);
}

function cancelHostPowerConfirmationHold() {
  if (!hostPowerConfirmTimer) return;
  clearTimeout(hostPowerConfirmTimer);
  hostPowerConfirmTimer = 0;
  const holdButton = document.getElementById("hostPowerConfirmHold");
  const fill = document.getElementById("hostPowerConfirmFill");
  holdButton?.classList.remove("is-holding");
  if (fill) {
    fill.style.transitionDuration = "140ms";
    fill.style.transform = "scaleX(0)";
  }
}

function startHostPowerConfirmationHold(event) {
  event.preventDefault();
  if (hostPowerConfirmTimer) return;
  const holdButton = document.getElementById("hostPowerConfirmHold");
  const fill = document.getElementById("hostPowerConfirmFill");
  if (!holdButton || !fill) return;
  if (event.pointerId !== undefined) {
    try { holdButton.setPointerCapture(event.pointerId); } catch { /* Pointer capture is optional. */ }
  }
  holdButton.classList.add("is-holding");
  fill.style.transitionDuration = "1200ms";
  fill.style.transform = "scaleX(1)";
  hostPowerConfirmTimer = window.setTimeout(() => {
    hostPowerConfirmTimer = 0;
    navigator.vibrate?.(35);
    finishHostPowerConfirmation(true);
  }, 1200);
}

function confirmHostPowerAction(title, message) {
  if (hostPowerConfirmResolve) finishHostPowerConfirmation(false);
  const dialog = document.getElementById("hostPowerConfirmDialog");
  const titleElement = document.getElementById("hostPowerConfirmTitle");
  const messageElement = document.getElementById("hostPowerConfirmMessage");
  if (!dialog || !titleElement || !messageElement) return Promise.resolve(false);
  titleElement.textContent = title;
  messageElement.textContent = message;
  return new Promise((resolve) => {
    hostPowerConfirmResolve = resolve;
    dialog.showModal();
    document.getElementById("hostPowerConfirmCancel")?.focus({ preventScroll: true });
  });
}

function setupHostPowerConfirmation() {
  const dialog = document.getElementById("hostPowerConfirmDialog");
  const holdButton = document.getElementById("hostPowerConfirmHold");
  const cancelButton = document.getElementById("hostPowerConfirmCancel");
  if (!dialog || !holdButton || !cancelButton) return;
  holdButton.addEventListener("pointerdown", startHostPowerConfirmationHold);
  ["pointerup", "pointercancel", "lostpointercapture", "pointerleave"].forEach((name) => {
    holdButton.addEventListener(name, cancelHostPowerConfirmationHold);
  });
  holdButton.addEventListener("keydown", (event) => {
    if ((event.key === "Enter" || event.key === " ") && !event.repeat) startHostPowerConfirmationHold(event);
  });
  holdButton.addEventListener("keyup", (event) => {
    if (event.key === "Enter" || event.key === " ") cancelHostPowerConfirmationHold();
  });
  cancelButton.addEventListener("click", () => finishHostPowerConfirmation(false));
  dialog.addEventListener("cancel", (event) => {
    event.preventDefault();
    finishHostPowerConfirmation(false);
  });
  dialog.addEventListener("close", () => {
    if (hostPowerConfirmResolve) finishHostPowerConfirmation(false);
  });
}

function bindHostEvents() {
  hostUI.refreshPairCodeButton.addEventListener("click", async () => {
    hostUI.refreshPairCodeButton.disabled = true;
    try {
      await hostRequest("/api/pair/refresh", { method: "POST" });
      await refreshHostInfo();
    } finally {
      hostUI.refreshPairCodeButton.disabled = false;
    }
  });
  hostUI.trustedLanToggle.addEventListener("change", async () => {
    hostUI.trustedLanToggle.disabled = true;
    try {
      await hostRequest("/api/security/trusted-lan", {
        method: "POST",
        body: { enabled: hostUI.trustedLanToggle.checked },
      });
      await refreshHostInfo();
    } catch (error) {
      hostUI.trustedLanNote.textContent = error.message;
      await refreshHostInfo();
    } finally {
      hostUI.trustedLanToggle.disabled = false;
    }
  });
  hostUI.powerButtons.forEach((button) => button.addEventListener("click", () => controlHostPower(button)));
  hostUI.powerSchedule?.addEventListener("submit", (event) => {
    event.preventDefault();
    scheduleHostPower(event.currentTarget, event.submitter?.dataset.hostPowerScheduleAction || "shutdown");
  });
  hostUI.displayCopyMapButton?.addEventListener("click", copyHostDisplayMap);
  hostUI.displayIdentifyAllButton?.addEventListener("click", identifyAllHostDisplays);
  hostUI.previewRefreshButton?.addEventListener("click", refreshHostPreview);
  hostUI.wakeSaveButton?.addEventListener("click", saveHostWakeTarget);
  hostUI.fileSelectVisibleButton?.addEventListener("click", selectVisibleHostFiles);
  hostUI.fileClearSelectionButton?.addEventListener("click", clearHostFileSelection);
  hostUI.fileCastSelectedButton?.addEventListener("click", castSelectedHostFiles);
  hostUI.fileQueueSelectedButton?.addEventListener("click", queueSelectedHostFiles);
  hostUI.fileFavoriteSelectedButton?.addEventListener("click", favoriteSelectedHostFiles);
  hostUI.fileCopySelectedLinksButton?.addEventListener("click", copySelectedHostFileLinks);
  hostUI.fileMoveSelectedButton?.addEventListener("click", moveSelectedHostFiles);
  hostUI.fileDownloadSelectedButton?.addEventListener("click", downloadSelectedHostFiles);
  hostUI.fileDeleteSelectedButton?.addEventListener("click", deleteSelectedHostFiles);
  hostUI.fileClearButton?.addEventListener("click", clearHostFiles);
  hostUI.fileSearchInput?.addEventListener("input", () => renderHostFiles(lastHostInfo?.files || []));
  hostUI.fileTypeFilter?.addEventListener("change", () => renderHostFiles(lastHostInfo?.files || []));
  hostUI.fileFolderFilter?.addEventListener("change", () => renderHostFiles(lastHostInfo?.files || []));
  hostUI.fileSortSelect?.addEventListener("change", () => renderHostFiles(lastHostInfo?.files || []));
  hostUI.logRefreshButton?.addEventListener("click", refreshHostLogs);
  hostUI.queueUndoButton?.addEventListener("click", undoHostQueueChange);
	hostUI.queuePlaybackModeButtons.forEach((button) => button.addEventListener("click", () => setHostQueuePlaybackMode(button)));
	hostUI.queueShuffleButton?.addEventListener("click", shuffleHostQueue);
  hostUI.castRecoveryRetry?.addEventListener("click", () => controlHostCastRecovery("retry_failed", hostUI.castRecoveryRetry));
  hostUI.castRecoverySkip?.addEventListener("click", () => controlHostCastRecovery("skip_failed", hostUI.castRecoverySkip));
  hostUI.castRecoveryCancel?.addEventListener("click", () => controlHostCastRecovery("cancel_recovery", hostUI.castRecoveryCancel));
  hostUI.diagnosticsRunButton?.addEventListener("click", runHostDiagnostics);
  hostUI.diagnosticsCopyReportButton?.addEventListener("click", copyHostDiagnosticsReport);
  hostUI.diagnosticsCopyCompatibilityButton?.addEventListener("click", copyHostCompatibilityReport);
  hostUI.configCopyBackupButton?.addEventListener("click", copyHostConfigBackup);
  hostUI.configImportPasteButton?.addEventListener("click", pasteHostConfigBackupFromClipboard);
  hostUI.configImportButton?.addEventListener("click", importHostConfigBackup);
  hostUI.configImportInput?.addEventListener("input", () => {
    if (hostUI.configImportInput.value.trim()) {
      setHostConfigImportPreview("待预检", "导入前会先检查可合并内容。", "pending");
    } else {
      clearHostConfigImportPreview();
    }
  });
  hostUI.diagnosticsCopyValidationButton?.addEventListener("click", copyHostValidationChecklist);
  hostUI.diagnosticsAnnounceButton?.addEventListener("click", announceHostCompatibility);
  hostUI.castCopyBookmarkletButton?.addEventListener("click", () => copyHostText(hostCastBookmarklet, hostUI.castHelperStatus, "已复制按钮"));
  hostUI.castCopySnippetButton?.addEventListener("click", () => copyHostText(hostCastSnippet, hostUI.castHelperStatus, "已复制脚本"));
  hostUI.mediaPauseAllButton?.addEventListener("click", () => controlHostMediaGroup("pause_all", "", hostUI.mediaPauseAllButton));
  hostUI.mediaResumeButton?.addEventListener("click", () => controlHostMediaGroup("resume_paused", "", hostUI.mediaResumeButton));
  hostUI.mediaAudioRestoreButton?.addEventListener("click", () => controlHostMediaGroup("restore_ducked", "", hostUI.mediaAudioRestoreButton));
  hostUI.defaultAudioDevice?.addEventListener("change", async () => {
    const previous = hostUI.defaultAudioDevice.dataset.currentDeviceId || "";
    hostUI.defaultAudioDevice.disabled = true;
    try {
      await hostRequest("/api/host/action", {
        method: "POST",
        body: { type: "audio_default", text: hostUI.defaultAudioDevice.value },
      });
      await new Promise((resolve) => window.setTimeout(resolve, 700));
      await refreshHostInfo({ force: true });
    } catch (error) {
      hostUI.audioRoutingStatus.textContent = error.message;
      hostUI.defaultAudioDevice.value = previous;
    } finally {
      hostUI.defaultAudioDevice.disabled = false;
    }
  });
}

async function refreshHostInfo(options = {}) {
  if (!options.force && isHostDisplayAliasEditing()) {
    return;
  }
  const sequence = ++hostRefreshSequence;
  try {
    const data = await hostRequest("/api/host");
    if (sequence !== hostRefreshSequence) return;
    document.getElementById("toolLoadError").hidden = true;
    renderHostInfo(data);
  } catch (error) {
    if (sequence !== hostRefreshSequence) return;
    hostUI.hostMetaValue.textContent = error.message;
    const feedback = document.getElementById("toolLoadError");
    feedback.textContent = `加载失败：${error.message}。请检查电脑连接后刷新。`;
    feedback.hidden = false;
  }
}

function renderHostInfo(data) {
  observeHostQueueRevision(data.castQueue);
  lastHostInfo = data;
  hostUI.pairCodeValue.textContent = data.pairCode;
  hostUI.pairUrlValue.href = data.pairURL;
  hostUI.pairUrlValue.textContent = data.pairURL;
  hostUI.qrImage.src = `${data.qrCodeURL}?pair=${encodeURIComponent(data.pairCode)}&ts=${Date.now()}`;
  hostUI.activeControllerValue.textContent = data.activeController || "暂无在线设备";
  if (!document.body.classList.contains("tool-page")) {
    hostUI.hostMetaValue.textContent = `${data.deviceName} · ${data.executor} · ${data.platform} · ${data.trustedLAN ? "可信局域网" : "验证码模式"}`;
  } else if (!hostUI.hostMetaValue.textContent) {
    hostUI.hostMetaValue.textContent = `已连接 · ${data.deviceName}`;
  }
  hostUI.trustedLanToggle.checked = Boolean(data.trustedLAN);
  hostUI.trustedLanNote.textContent = data.trustedLAN ? "开启后局域网设备免配对码连接" : "关闭后新设备需要输入配对码";
  hostUI.refreshPairCodeButton.disabled = Boolean(data.trustedLAN);
  renderHostPowerStatus(data.scheduledShutdown || {});
  renderURLList(data.urls || []);
  renderStack(hostUI.pairedDeviceList, data.pairedDevices || [], (device) => {
    return createDeviceItem(device);
  }, "暂无已配对设备");

  renderStack(hostUI.launcherList, data.launchers || [], (launcher) => {
    return createStackItem(launcher.name, [
      `类型：${launcher.kind}`,
      `目标：${launcher.target}`,
      launcher.description || "无描述",
    ]);
  }, "暂无启动器");

  renderStack(hostUI.tvProfileList, data.tvProfiles || [], (profile) => {
    return createStackItem(profile.name, [
      `启动器：${profile.launcherId}`,
      `全屏键：${profile.fullscreenKey || "无"}`,
    ]);
  }, "暂无 TV Mode");

  renderStack(hostUI.macroList, data.macros || [], (macro) => {
    return createStackItem(`${macro.icon || "◇"} ${macro.name}`, [
      macro.description || `${macro.steps?.length || 0} 个步骤`,
      macro.confirm ? "执行前需要确认" : "直接执行",
      macro.builtin ? "内置按钮" : "自定义按钮",
    ]);
  }, "暂无自定义宏");

  renderHostFiles(data.files || []);
  renderCastHelper(data);
  renderHostMediaSessions(data.mediaSessions || [], data.mediaSessionError || "", data.mediaGroup || {});
  renderHostAudioRouting(data.audioRouting || {}, data.audioRoutingError || "");
  renderHostApplications(data.runningApplications || [], data.applicationError || "");

  if (data.displayError) {
    if (hostUI.displayCopyMapButton) {
      hostUI.displayCopyMapButton.disabled = false;
    }
    if (hostUI.displayIdentifyAllButton) {
      hostUI.displayIdentifyAllButton.disabled = true;
    }
    renderStack(hostUI.displayList, [], () => null, `显示器信息不可用：${data.displayError}`);
  } else {
    const displays = data.displays || [];
    if (hostUI.displayCopyMapButton) {
      hostUI.displayCopyMapButton.disabled = displays.length === 0;
    }
    if (hostUI.displayIdentifyAllButton) {
      hostUI.displayIdentifyAllButton.disabled = displays.length === 0;
    }
    const primary = displays.find((display) => display.primary) || displays[0];
    if (primary && !hostPreviewDisplayID) {
      hostPreviewDisplayID = hostDisplayTarget(primary);
    }
    renderStack(hostUI.displayList, displays, (display) => {
      return createHostDisplayItem(display);
    }, "暂无显示器信息");
    updateHostPreviewControls();
  }

  renderHostWake(data.wakeTargets || [], data.wakeAdapters || [], data.deviceName || "CAATV");
  renderDiscovery(hostUI.discoveryList, data.discovery);
  renderHostQueueChange(data.castQueue);
  renderHostCastRecovery(data.cast || {}, data.castQueue || {});

  renderStack(hostUI.eventList, data.events || [], (event) => {
    return createStackItem(event.message, [formatTime(event.at)]);
  }, "暂无事件");
  renderPassiveHostDiagnostics(data);
}

function renderHostPowerStatus(schedule = {}) {
  if (!hostUI.powerStatus) return;
  if (!schedule.active) {
    hostUI.powerStatus.textContent = "未设置定时任务";
  } else {
    const label = schedule.label || (schedule.action === "restart" ? "重启" : "关机");
    const at = new Date(schedule.shutdownAt || 0);
    const timeLabel = Number.isFinite(at.getTime())
      ? at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })
      : "稍后";
    hostUI.powerStatus.textContent = `已设置 ${timeLabel} ${label}`;
  }
  const cancelButton = hostUI.powerButtons?.find((button) => button.dataset.hostPower === "shutdown_cancel");
  if (cancelButton) cancelButton.hidden = !schedule.active;
}

async function controlHostPower(button) {
  const action = button.dataset.hostPower || "";
  const copy = {
    display_on: ["打开屏幕", "", "已发送亮屏信号"],
    display_off: ["关闭屏幕", "屏幕将关闭；手机和 Host 页面仍可用“打开屏幕”恢复。", "屏幕已关闭"],
    lock: ["锁定电脑", "", "电脑已锁定"],
    sleep: ["让电脑睡眠", "睡眠后需要由电脑硬件或局域网唤醒能力恢复。", "电脑即将睡眠"],
    restart: ["立即重启", "所有应用将关闭，未保存内容可能丢失。", "电脑即将重启"],
    shutdown: ["立即关机", "所有应用将关闭，未保存内容可能丢失。", "电脑即将关机"],
    shutdown_cancel: ["取消定时", "", "已取消定时任务"],
  }[action];
  if (!copy) return;
  const dangerous = ["display_off", "sleep", "restart", "shutdown"].includes(action);
  if (dangerous && !await confirmHostPowerAction(copy[0], copy[1])) return;
  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action, confirm: dangerous },
    });
    if (hostUI.powerStatus) hostUI.powerStatus.textContent = copy[2] || copy[0];
    if (!["shutdown", "restart", "sleep"].includes(action)) await refreshHostInfo({ force: true });
  } catch (error) {
    if (hostUI.powerStatus) hostUI.powerStatus.textContent = error.message;
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

async function scheduleHostPower(form, action) {
  const minutes = Math.round(Number(hostUI.powerMinutes?.value));
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
    if (hostUI.powerStatus) hostUI.powerStatus.textContent = "请输入 1 到 720 分钟";
    hostUI.powerMinutes?.focus();
    return;
  }
  const normalizedAction = action === "restart" ? "restart" : "shutdown";
  const label = normalizedAction === "restart" ? "重启" : "关机";
  if (!await confirmHostPowerAction(`定时${label}`, `确认 ${minutes} 分钟后自动${label}？`)) return;
  const button = form.querySelector(`[data-host-power-schedule-action="${normalizedAction}"]`);
  if (!button) return;
  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action: `${normalizedAction}_schedule_${minutes * 60}`, confirm: true },
    });
    if (hostUI.powerStatus) hostUI.powerStatus.textContent = `已设置 ${minutes} 分钟后${label}`;
    await refreshHostInfo({ force: true });
  } catch (error) {
    if (hostUI.powerStatus) hostUI.powerStatus.textContent = error.message;
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

function renderPassiveHostDiagnostics(data) {
  if (!hostUI.diagnosticsList || hostDiagnosticsRunning || hostDiagnosticsHasRun) {
    return;
  }
  renderHostDiagnostics(buildBaseHostDiagnostics(data), "就绪 · 点击运行自检");
}

async function runHostDiagnostics() {
  if (!hostUI.diagnosticsRunButton || hostDiagnosticsRunning) {
    return;
  }
  hostDiagnosticsRunning = true;
  hostUI.diagnosticsRunButton.disabled = true;
  hostUI.diagnosticsStatus.textContent = "自检中";

  const baseData = lastHostInfo || {};
  renderHostDiagnostics([
    ...buildBaseHostDiagnostics(baseData),
    createDiagnostic("运行日志", "checking", "读取中", "检查本机日志接口"),
    createDiagnostic("DDC/CI", "checking", "探测中", "逐个检查显示器能力"),
  ], "自检中");

  try {
    const data = await hostRequest("/api/host");
    renderHostInfo(data);
    const [logsItem, displayItems] = await Promise.all([
      probeHostLogs(),
      probeHostDisplays(data),
    ]);
    hostDiagnosticsHasRun = true;
    renderHostDiagnostics([
      ...buildBaseHostDiagnostics(data),
      logsItem,
      ...displayItems,
    ], `上次自检 · ${formatTime(new Date().toISOString())}`);
  } catch (error) {
    hostDiagnosticsHasRun = true;
    renderHostDiagnostics([
      createDiagnostic("服务 API", "error", "不可用", error.message),
      ...buildBaseHostDiagnostics(baseData),
    ], "自检失败");
  } finally {
    hostDiagnosticsRunning = false;
    hostUI.diagnosticsRunButton.disabled = false;
  }
}

async function copyHostCompatibilityReport() {
  const text = hostCompatibilityReportText(lastHostInfo?.castCompatibility);
  await copyHostText(text, hostUI.diagnosticsStatus, "兼容摘要已复制");
}

async function copyHostDiagnosticsReport() {
  if (!hostUI.diagnosticsCopyReportButton) {
    return;
  }
  hostUI.diagnosticsCopyReportButton.disabled = true;
  const previous = hostUI.diagnosticsCopyReportButton.textContent;
  hostUI.diagnosticsCopyReportButton.textContent = "生成中";
  if (hostUI.diagnosticsStatus) {
    hostUI.diagnosticsStatus.textContent = "诊断报告生成中";
  }
  try {
    const report = await hostRequest("/api/diagnostics?probe=1");
    applyHostDiagnosticsReport(report);
    await copyHostText(report.report || "", hostUI.diagnosticsStatus, "诊断报告已复制");
  } catch (error) {
    if (hostUI.diagnosticsStatus) {
      hostUI.diagnosticsStatus.textContent = error.message || "诊断报告生成失败";
    }
  } finally {
    hostUI.diagnosticsCopyReportButton.disabled = false;
    hostUI.diagnosticsCopyReportButton.textContent = previous;
  }
}

async function copyHostConfigBackup() {
  if (!hostUI.configCopyBackupButton) {
    return;
  }
  hostUI.configCopyBackupButton.disabled = true;
  const previous = hostUI.configCopyBackupButton.textContent;
  hostUI.configCopyBackupButton.textContent = "生成中";
  if (hostUI.diagnosticsStatus) {
    hostUI.diagnosticsStatus.textContent = "配置备份生成中";
  }
  try {
    const backup = await hostRequest("/api/config/backup");
    await copyHostText(JSON.stringify(backup, null, 2), hostUI.diagnosticsStatus, configBackupStatusText(backup));
  } catch (error) {
    if (hostUI.diagnosticsStatus) {
      hostUI.diagnosticsStatus.textContent = error.message || "配置备份生成失败";
    }
  } finally {
    hostUI.configCopyBackupButton.disabled = false;
    hostUI.configCopyBackupButton.textContent = previous;
  }
}

function configBackupStatusText(backup = {}) {
  const counts = backup.counts || {};
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(counts[key] || 0), 0);
  return total ? `配置备份已复制（${total} 项）` : "配置备份已复制";
}

async function pasteHostConfigBackupFromClipboard() {
  if (!hostUI.configImportInput) {
    return;
  }
  hostUI.configImportPasteButton.disabled = true;
  try {
    const text = await readHostClipboardText();
    if (!text) {
      hostUI.diagnosticsStatus.textContent = "剪贴板为空";
      setHostConfigImportPreview("剪贴板为空", "请复制 Host 配置备份后再粘贴。", "error");
      return;
    }
    hostUI.configImportInput.value = text;
    hostUI.diagnosticsStatus.textContent = "配置已粘贴";
    setHostConfigImportPreview("配置已粘贴", "点击导入会先预检可合并内容。", "pending");
  } catch (error) {
    hostUI.diagnosticsStatus.textContent = error.message || "读取剪贴板失败";
    setHostConfigImportPreview("读取剪贴板失败", error.message || "请手动粘贴配置备份。", "error");
  } finally {
    hostUI.configImportPasteButton.disabled = false;
  }
}

async function importHostConfigBackup() {
  if (!hostUI.configImportInput || !hostUI.configImportButton) {
    return;
  }
  const raw = hostUI.configImportInput.value.trim();
  if (!raw) {
    hostUI.diagnosticsStatus.textContent = "请先粘贴配置备份";
    setHostConfigImportPreview("缺少配置备份", "请先粘贴 Host 配置 JSON。", "error");
    return;
  }
  let backup;
  try {
    backup = JSON.parse(raw);
  } catch {
    hostUI.diagnosticsStatus.textContent = "配置备份不是有效 JSON";
    setHostConfigImportPreview("格式错误", "粘贴内容不是有效 JSON，不能导入。", "error");
    return;
  }
  hostUI.diagnosticsStatus.textContent = "配置预检中";
  setHostConfigImportPreview("配置预检中", "正在检查备份内容，不会写入当前 Host。", "pending");
  let preview;
  try {
    preview = await hostRequest("/api/config/backup?dryRun=1", {
      method: "POST",
      body: backup,
    });
  } catch (error) {
    hostUI.diagnosticsStatus.textContent = error.message || "配置预检失败";
    setHostConfigImportPreview("预检失败", error.message || "配置备份不可导入。", "error");
    return;
  }
  const previewText = hostConfigImportPreviewText(preview.imported, backup);
  hostUI.diagnosticsStatus.textContent = previewText;
  renderHostConfigImportPreview(preview.imported, backup, "ok");
  if (!window.confirm(`${previewText}\n\n继续导入？`)) {
    return;
  }
  hostUI.configImportButton.disabled = true;
  const previous = hostUI.configImportButton.textContent;
  hostUI.configImportButton.textContent = "导入中";
  hostUI.diagnosticsStatus.textContent = "配置导入中";
  try {
    const response = await hostRequest("/api/config/backup", {
      method: "POST",
      body: backup,
    });
    hostUI.configImportInput.value = "";
    hostUI.diagnosticsStatus.textContent = configImportStatusText(response.imported);
    renderHostConfigImportPreview(response.imported, backup, "ok", "导入完成");
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.diagnosticsStatus.textContent = error.message || "配置导入失败";
    setHostConfigImportPreview("导入失败", error.message || "Host 配置导入失败。", "error");
  } finally {
    hostUI.configImportButton.disabled = false;
    hostUI.configImportButton.textContent = previous;
  }
}

async function readHostClipboardText() {
  if (!navigator.clipboard?.readText) {
    throw new Error("当前浏览器不能读取剪贴板，请手动粘贴");
  }
  return navigator.clipboard.readText();
}

function configImportStatusText(imported = {}) {
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(imported[key] || 0), 0);
  return total ? `配置已导入（${total} 项）` : "配置已导入";
}

function hostConfigImportPreviewText(imported = {}, backup = {}) {
  const source = backup.deviceName ? `来源 ${backup.deviceName}，` : "";
  const entries = hostConfigImportCountEntries(imported);
  return `${source}将合并 ${entries.length ? entries.join("，") : "0 项"}；不会导入配对设备或 token`;
}

function hostConfigImportCountEntries(imported = {}) {
  return [
    ["launchers", "启动器"],
    ["tvProfiles", "TV Mode"],
    ["macros", "宏"],
    ["wakeTargets", "WOL"],
    ["castFavorites", "投屏收藏"],
    ["castHistory", "最近投屏"],
    ["displayAliases", "显示器备注"],
  ]
    .map(([key, label]) => [Number(imported[key] || 0), label])
    .filter(([value]) => value > 0)
    .map(([value, label]) => `${label} ${value}`);
}

function setHostConfigImportPreview(title, detail = "", status = "pending", entries = []) {
  if (!hostUI.configImportPreview) {
    return;
  }
  hostUI.configImportPreview.classList.remove("hidden", "is-ok", "is-error", "is-pending");
  hostUI.configImportPreview.classList.add(`is-${status}`);
  const titleNode = document.createElement("strong");
  titleNode.textContent = title;
  const children = [titleNode];
  if (detail) {
    const detailNode = document.createElement("p");
    detailNode.textContent = detail;
    children.push(detailNode);
  }
  if (entries.length) {
    const chips = document.createElement("div");
    chips.className = "host-config-import-counts";
    entries.forEach((entry) => {
      const chip = document.createElement("span");
      chip.className = "host-config-import-count";
      chip.textContent = entry;
      chips.appendChild(chip);
    });
    children.push(chips);
  }
  hostUI.configImportPreview.replaceChildren(...children);
}

function renderHostConfigImportPreview(imported = {}, backup = {}, status = "ok", title = "预检通过") {
  const source = backup.deviceName ? `来源：${backup.deviceName}。` : "";
  const entries = hostConfigImportCountEntries(imported);
  const detail = `${source}${entries.length ? "将合并下列配置。" : "没有可导入内容。"}不会导入配对设备或 token。`;
  setHostConfigImportPreview(title, detail, status, entries);
}

function clearHostConfigImportPreview() {
  if (!hostUI.configImportPreview) {
    return;
  }
  hostUI.configImportPreview.classList.add("hidden");
  hostUI.configImportPreview.replaceChildren();
}

async function copyHostValidationChecklist() {
  if (!hostUI.diagnosticsCopyValidationButton) {
    return;
  }
  hostUI.diagnosticsCopyValidationButton.disabled = true;
  const previous = hostUI.diagnosticsCopyValidationButton.textContent;
  hostUI.diagnosticsCopyValidationButton.textContent = "生成中";
  if (hostUI.diagnosticsStatus) {
    hostUI.diagnosticsStatus.textContent = "验收清单生成中";
  }
  try {
    const report = await hostRequest("/api/diagnostics?probe=1");
    applyHostDiagnosticsReport(report);
    await copyHostText(report.validationChecklist || buildHostValidationChecklist(report), hostUI.diagnosticsStatus, "验收清单已复制");
  } catch (error) {
    if (hostUI.diagnosticsStatus) {
      hostUI.diagnosticsStatus.textContent = error.message || "验收清单生成失败";
    }
  } finally {
    hostUI.diagnosticsCopyValidationButton.disabled = false;
    hostUI.diagnosticsCopyValidationButton.textContent = previous;
  }
}

function buildHostValidationChecklist(report = {}) {
  const displays = Array.isArray(report.displays) ? report.displays : [];
  const probes = new Map((report.displayProbes || []).map((probe) => [probe.targetId || hostDisplayActionTarget(probe.display), probe]));
  const urls = [report.primaryURL, ...(report.urls || [])].filter(Boolean);
  const castCompatibility = report.castCompatibility || {};
  const wakeAdapters = Array.isArray(report.wakeAdapters) ? report.wakeAdapters : [];
  const lines = [
    "CAATV Windows 现场验收清单",
    `生成：${formatTime(report.generatedAt || new Date().toISOString())}`,
    `Host：${report.deviceName || "-"}`,
    `平台：${report.platform || "-"} · 执行层：${report.executor || "-"}`,
    `入口：${urls[0] || window.location.origin}`,
    "",
    "0. 桌面壳与服务",
    "- [ ] 在 Windows 真机启动 Tauri 桌面壳，确认 sidecar 自动启动，Host Console 可打开",
    "- [ ] 关闭窗口后应用留在托盘，托盘菜单可以重新打开和退出",
    "- [ ] 开机自启开关可打开 / 关闭，重启后状态与设置一致",
    "- [ ] 复制诊断报告并随验收结果一起保存",
    "- [ ] Host Console、Desktop 和手机快速指令可复制 Host 配置备份；导入前有预检和确认，导入后启动器 / TV Mode / 宏 / WOL / 投屏收藏 / 最近投屏 / 显示器备注数量正确，且备份不包含配对 token",
    "",
    "1. 显示器与 E 编号",
  ];

  if (!displays.length) {
    lines.push("- [ ] 未枚举到显示器：先确认 Windows 权限、执行层和物理连接");
  } else {
    lines.push("- [ ] 手机端、Host Console、Desktop 复制 E 屏映射文本一致，包含 E 编号、备注、坐标、预览屏、当前投屏屏、默认投屏目标和前台窗口摘要");
    lines.push("- [ ] 手机端 E 屏核对条点任意一行都会刷新对应预览；Flow Dock 和主屏 3×3 可固定“复制 E 屏映射”并一键复制");
    displays.forEach((display) => {
      const target = hostDisplayActionTarget(display);
      const probe = probes.get(target);
      lines.push(`- [ ] ${displayShortLabel(display)}：识别覆盖到正确物理屏幕`);
      lines.push(`  - [ ] 预览刷新显示该屏画面，E 编号和备注无串屏`);
      lines.push(`  - [ ] 当前应用可移动到此屏，手机端前台窗口 E 屏立即同步`);
      lines.push(`  - [ ] DDC/CI：${hostValidationProbeSummary(probe)}`);
      lines.push(`  - [ ] 若 DDC/CI 支持，亮度 25 / 50 / 75 / 100 和开 / 关屏按预期工作；不支持时按钮保持禁用或有明确提示`);
    });
  }

  lines.push(
    "",
    "2. 手机端控制与投屏",
    "- [ ] 手机扫码 / 地址访问完成配对，单击触控板会立即左键反馈，不需要双击才生效",
    "- [ ] 快速指令能搜索显示器、启动器、投屏收藏、待播、上传文件、成员配置和 WOL",
    "- [ ] 内容投屏到指定 E 屏，handoff 后当前投屏所在屏和默认投屏目标显示正确",
    "- [ ] 本地音视频文件上传后可直接投屏，也可加入待播队列并自动下一条",
    "",
    "3. DLNA / DIAL / 电视发现",
    `- [ ] 电视或投屏 App 能发现 CAATV：${castCompatibility.status || "当前状态未知"}`,
    `- [ ] SSDP 搜索记录正常：${castCompatibility.lastSSDPSearch ? "已有搜索" : "暂无搜索，现场打开电视投屏搜索后再刷新"}`,
    `- [ ] DIAL 入口可访问：${castCompatibility.dialAppURL || castCompatibility.dialApplicationURL || "-"}`,
    ...hostCompatibilityRouteValidationLines(castCompatibility.routes),
    "- [ ] 电视端搜不到时点击“重发发现”，再确认路由器组播 / 防火墙 / 网络权限",
    "",
    "4. Wake-on-LAN 与恢复",
    `- [ ] 本机网卡建议已读取：${wakeAdapters.length ? wakeAdapters.map((adapter) => adapter.mac || adapter.name).filter(Boolean).slice(0, 4).join(" / ") : "未读取到网卡"}`,
    "- [ ] 保存 WOL 目标后，从另一台仍在线的 CAATV 主机或 WOL 工具发送 Magic Packet 能唤醒电脑",
    "- [ ] 记录限制：H5 手机页面不能在 CAATV 主机睡眠后直接发 UDP，原生移动端直发另行验证",
    "",
    "5. 结果",
    "- [ ] 通过",
    "- [ ] 有条件通过，备注：",
    "- [ ] 未通过，附诊断报告和复现步骤：",
  );
  return lines.join("\n");
}

function hostCompatibilityRouteValidationLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- [ ] 投屏技术路线未返回：确认 Host 已升级并重新复制诊断报告"];
  }
  return routes.map((route) => `- [ ] ${route.label || route.id || "投屏路线"}：${route.useCase || "-"}；边界：${route.boundary || "-"}`);
}

function hostValidationProbeSummary(probe) {
  if (!probe) {
    return "未返回探测结果";
  }
  if (probe.error) {
    return `${probe.status || "error"}，${probe.error}`;
  }
  const capabilities = probe.capabilities || {};
  const brightness = capabilities.brightness?.supported ? hostValidationCapabilityValue("亮度", capabilities.brightness) : "亮度不支持";
  const power = capabilities.power?.supported ? "电源支持" : "电源不支持";
  return `${capabilities.supported ? "支持" : "未确认"}，${brightness}，${power}${capabilities.message ? `，${capabilities.message}` : ""}`;
}

function hostValidationCapabilityValue(label, feature) {
  const max = Number(feature?.maximum || 0);
  return max > 0 ? `${label} ${feature.current ?? "-"}/${max}` : `${label}支持`;
}

function applyHostDiagnosticsReport(report) {
  if (!report) {
    return;
  }
  lastHostInfo = {
    ...(lastHostInfo || {}),
    displays: Array.isArray(report.displays) ? report.displays : lastHostInfo?.displays,
    displayError: report.displayError || "",
    castCompatibility: report.castCompatibility || lastHostInfo?.castCompatibility,
    wakeAdapters: Array.isArray(report.wakeAdapters) ? report.wakeAdapters : lastHostInfo?.wakeAdapters,
    discovery: report.discovery || lastHostInfo?.discovery,
  };
  if (Array.isArray(report.displayProbes)) {
    report.displayProbes.forEach((probe) => {
      const target = probe.targetId || hostDisplayActionTarget(probe.display);
      if (!target) {
        return;
      }
      hostDisplayCapabilities[target] = probe.capabilities || { error: probe.error || "未返回 DDC/CI 探测结果" };
    });
    refreshHostDisplaysFromState();
  }
  if (Array.isArray(report.checks) && report.checks.length) {
    renderHostDiagnostics(report.checks, `报告已生成 · ${formatTime(report.generatedAt || new Date().toISOString())}`);
  }
}

async function announceHostCompatibility() {
  if (!hostUI.diagnosticsAnnounceButton) {
    return;
  }
  hostUI.diagnosticsAnnounceButton.disabled = true;
  const previous = hostUI.diagnosticsAnnounceButton.textContent;
  hostUI.diagnosticsAnnounceButton.textContent = "重发中";
  if (hostUI.diagnosticsStatus) {
    hostUI.diagnosticsStatus.textContent = "发现公告重发中";
  }
  try {
    const info = await hostRequest("/api/cast/compatibility/announce", { method: "POST" });
    lastHostInfo = {
      ...(lastHostInfo || {}),
      castCompatibility: info,
    };
    renderHostDiagnostics(buildBaseHostDiagnostics(lastHostInfo), `发现公告已重发 · ${formatTime(new Date().toISOString())}`);
  } catch (error) {
    if (hostUI.diagnosticsStatus) {
      hostUI.diagnosticsStatus.textContent = error.message || "发现公告重发失败";
    }
  } finally {
    hostUI.diagnosticsAnnounceButton.disabled = false;
    hostUI.diagnosticsAnnounceButton.textContent = previous;
  }
}

function buildBaseHostDiagnostics(data) {
  const displays = data.displays || [];
  const discovery = data.discovery || {};
  const discoveryDevices = discovery.devices || [];
  const wakeAdapters = data.wakeAdapters || [];
  const castCompatibility = data.castCompatibility || {};
  const baseURL = normalizeHostBaseURL(data.primaryURL || window.location.origin);
  const checks = [
    createDiagnostic(
      "服务 API",
      data.deviceName ? "ok" : "checking",
      data.deviceName || "等待 Host 信息",
      data.primaryURL || window.location.origin,
    ),
    createDiagnostic(
      "执行层",
      !data.executor ? "checking" : data.executor === "noop" ? "warn" : "ok",
      `${data.executor || "-"} · ${data.platform || "-"}`,
      !data.executor ? "等待执行层信息" : data.executor === "noop" ? "演示模式，不会实际控制电脑" : "系统执行层可调用",
    ),
  ];

  if (data.displayError) {
    checks.push(createDiagnostic("显示器枚举", "error", "不可用", data.displayError));
  } else {
    checks.push(createDiagnostic(
      "显示器枚举",
      displays.length ? "ok" : "warn",
      displays.length ? `${displays.length} 个显示器` : "未读取到显示器",
      displays.length ? displays.map(displayShortLabel).join(" / ") : "检查系统权限或执行层",
    ));
  }

  checks.push(createDiagnostic(
    "局域网发现",
    discovery.available ? "ok" : "warn",
    discovery.status || "Bonjour 状态未知",
    `${discoveryDevices.length} 台 CAATV 主机`,
  ));
  checks.push(createDiagnostic(
    "投屏入口",
    "ok",
    `${baseURL}/cast`,
    data.browserSource?.url ? "浏览器来源已上报" : "接收页可用，浏览器来源未上报",
  ));
  checks.push(...hostCastRouteDiagnostics(castCompatibility.routes));
  checks.push(createDiagnostic(
    "DLNA / DIAL",
    castCompatibility.ssdpAvailable ? "ok" : "warn",
    castCompatibility.status || "兼容层状态未知",
    castCompatibility.dialAvailable ? castCompatibilityDetail(castCompatibility) : "DIAL HTTP 入口不可用",
  ));
  checks.push(createDiagnostic(
    "唤醒网卡",
    wakeAdapters.length ? "ok" : "warn",
    wakeAdapters.length ? `${wakeAdapters.length} 个本机网卡` : "未读取到网卡",
    wakeAdapters.slice(0, 3).map((adapter) => adapter.mac || adapter.name).filter(Boolean).join(" / ") || "Wake-on-LAN 目标仍可手动填写",
  ));
  return checks;
}

function hostCastRouteDiagnostics(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return [createDiagnostic("投屏技术路线", "checking", "未声明", "等待 Host 回传路线摘要")];
  }
  return routes.map((route) => createDiagnostic(
    route.label || route.id || "投屏路线",
    hostCastRouteStatus(route.status),
    hostCastRouteStatusLabel(route.status),
    [route.useCase, route.boundary ? `边界：${route.boundary}` : ""].filter(Boolean).join(" · "),
  ));
}

function hostCastRouteStatus(status) {
  switch (status) {
    case "primary":
    case "compatible":
      return "ok";
    case "enhanced":
      return "info";
    case "unavailable":
      return "warn";
    default:
      return "info";
  }
}

function hostCastRouteStatusLabel(status) {
  switch (status) {
    case "primary":
      return "主路径";
    case "enhanced":
      return "增强";
    case "compatible":
      return "兼容";
    case "unavailable":
      return "不可用";
    default:
      return status || "信息";
  }
}

function hostCompatibilityReportText(info) {
  if (!info) {
    return "";
  }
  const services = Array.isArray(info.services) ? info.services.join(", ") : "";
  const search = info.lastSSDPSearch || null;
  const recentSearches = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches : [];
  const lastHTTP = info.lastDLNAHTTPRequest || null;
  const recentHTTP = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests : [];
  const externalSearches = recentSearches.filter((item) => !item.local);
  const externalHTTP = recentHTTP.filter((item) => !item.local);
  const announce = info.lastSSDPAnnounce || null;
  return [
    "CAATV Cast Compatibility",
    `Status: ${info.status || "-"}`,
    `SSDP: ${info.ssdpAvailable ? "available" : "unavailable"}`,
    `Last SSDP Search: ${search ? hostSSDPSearchReportLine(search) : "-"}`,
    `Recent SSDP Searches: ${recentSearches.length ? recentSearches.map(hostSSDPSearchReportLine).join(" | ") : "-"}`,
    `External SSDP Searches: ${externalSearches.length ? externalSearches.map(hostSSDPSearchReportLine).join(" | ") : "-"}`,
    `Last DLNA HTTP: ${lastHTTP ? hostDLNAHTTPRequestReportLine(lastHTTP) : "-"}`,
    `Recent DLNA HTTP: ${recentHTTP.length ? recentHTTP.map(hostDLNAHTTPRequestReportLine).join(" | ") : "-"}`,
    `External DLNA HTTP: ${externalHTTP.length ? externalHTTP.map(hostDLNAHTTPRequestReportLine).join(" | ") : "-"}`,
    `Last SSDP Announce: ${announce ? `${announce.actor || "-"} at ${announce.at || "-"} (${Number(announce.targets || 0)} targets)` : "-"}`,
    `DIAL: ${info.dialAvailable ? "available" : "unavailable"}`,
    `DIAL App: ${info.dialAppURL || info.dialApplicationURL || "-"}`,
    `DLNA Description: ${info.dlnaDescriptionURL || "-"}`,
    `UUID: ${info.uuid || "-"}`,
    `Services: ${services || "-"}`,
    "Routes:",
    ...hostCompatibilityRouteLines(info.routes),
    `Event Subscribers: ${Number(info.eventSubscribers || 0)}`,
  ].join("\n");
}

function hostCompatibilityRouteLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- -"];
  }
  return routes.map((route) => `- ${route.label || route.id || "Route"} [${route.status || "info"}]: ${route.useCase || "-"} Boundary: ${route.boundary || "-"}`);
}

function renderHostQueueChange(queue = {}) {
  renderHostQueuePreview(queue);
  const change = queue?.lastChange;
  if (!hostUI.queueChange || !hostUI.queueChangeLabel || !hostUI.queueChangeSummary || !hostUI.queueUndoButton) {
    return;
  }
  const notice = hostQueueExternalNotice(queue);
  hostUI.queueChange.classList.toggle("hidden", !change);
  hostUI.queueChange.classList.toggle("is-external", Boolean(notice));
  hostUI.queueChangeLabel.textContent = notice ? `${notice.actor} 已更新队列` : "最近队列操作";
  if (!change) {
    hostUI.queueChangeSummary.textContent = "";
    hostUI.queueUndoButton.hidden = true;
    hostUI.queueUndoButton.dataset.revision = "";
    return;
  }
  hostUI.queueChangeSummary.textContent = [change.actor || "电脑", change.action || "已更新", change.itemTitle || ""].filter(Boolean).join(" · ");
  hostUI.queueUndoButton.hidden = !change.undoAvailable;
  hostUI.queueUndoButton.dataset.revision = String(Number(change.revision) || Number(queue.revision) || 0);
}

function observeHostQueueRevision(queue = {}) {
  const revision = Number(queue?.revision) || 0;
  if (!hostQueueRevisionReady) {
    hostQueueRevisionReady = true;
    hostQueueRevisionSeen = revision;
    return;
  }
  if (revision < hostQueueRevisionSeen) {
    hostQueueRevisionSeen = revision;
    clearHostQueueNotice();
    return;
  }
  if (revision === hostQueueRevisionSeen) return;
  hostQueueRevisionSeen = revision;
  const change = queue?.lastChange;
  const actor = String(change?.actor || "").trim();
  if (!change || !actor || actor === "Host Web") {
    clearHostQueueNotice();
    return;
  }
  hostQueueNotice = { revision, actor };
  clearTimeout(hostQueueNoticeTimer);
  if (hostUI.queueSyncStatus) {
    hostUI.queueSyncStatus.textContent = [actor, change.action || "更新了队列", change.itemTitle || ""].filter(Boolean).join(" · ");
  }
  hostQueueNoticeTimer = window.setTimeout(() => {
    if (hostQueueNotice?.revision !== revision) return;
    clearHostQueueNotice();
    renderHostQueueChange(lastHostInfo?.castQueue || {});
  }, 12000);
}

function clearHostQueueNotice() {
  clearTimeout(hostQueueNoticeTimer);
  hostQueueNoticeTimer = 0;
  hostQueueNotice = null;
  if (hostUI.queueSyncStatus) hostUI.queueSyncStatus.textContent = "";
}

function hostQueueExternalNotice(queue = {}) {
  return hostQueueNotice?.revision === (Number(queue?.revision) || 0) ? hostQueueNotice : null;
}

function renderHostQueuePreview(queue = {}) {
  if (!hostUI.queuePreview || !hostUI.queuePreviewCount || !hostUI.queuePreviewList) {
    return;
  }
	const items = Array.isArray(queue?.items) ? queue.items : [];
	hostUI.queuePreview.classList.remove("hidden");
	const persistence = queue.persisted === false ? "暂未保存" : "重启后保留";
	hostUI.queuePreviewCount.textContent = `${items.length} 条 · ${queue.playbackModeLabel || "顺序播放"} · ${persistence}`;
	const activeMode = queue.playbackMode || "sequence";
	hostUI.queuePlaybackModeButtons?.forEach((button) => {
	  const selected = button.dataset.hostPlaybackMode === activeMode;
	  button.setAttribute("aria-pressed", String(selected));
	});
	if (hostUI.queueShuffleButton) {
	  hostUI.queueShuffleButton.classList.toggle("hidden", items.length < 2);
	  if (hostUI.queueShuffleHint) hostUI.queueShuffleHint.textContent = `随机重排 ${items.length} 条，不影响当前播放`;
	}
  hostUI.queuePreviewList.replaceChildren(...items.slice(0, 3).map((item, index) => {
    const row = document.createElement("li");
    const order = document.createElement("span");
    order.textContent = String(index + 1).padStart(2, "0");
    const copy = document.createElement("span");
    const title = document.createElement("strong");
    title.textContent = item.title || hostQueueURLLabel(item.url);
    const meta = document.createElement("small");
    const source = item.source || hostQueueURLLabel(item.url);
    const actor = String(item.addedBy || "").trim();
    meta.textContent = [source, actor && actor !== source ? `${actor} 添加` : ""].filter(Boolean).join(" · ");
    copy.append(title, meta);
    row.append(order, copy);
    return row;
  }));
}

function hostCastRecoveryModel(cast = {}, queue = {}) {
  const recovery = cast?.recovery || null;
  if (!recovery && cast?.status !== "error" && !cast?.error) return null;
  const items = Array.isArray(queue?.items) ? queue.items : [];
  const state = recovery?.state || "failed";
  const attempt = Number(recovery?.attempt) || 0;
  const maxAttempts = Number(recovery?.maxAttempts) || 2;
  const refreshLabel = String(recovery?.sourceRefreshLabel || "").trim();
  const busy = ["refreshing_source", "retrying"].includes(state);
  const seconds = recovery?.nextAt
    ? Math.max(1, Math.ceil((new Date(recovery.nextAt).getTime() - Date.now()) / 1000))
    : 0;
  let message = recovery?.message || "播放失败，可重试当前内容";
  if (state === "waiting_retry" && seconds) message = refreshLabel
    ? `${refreshLabel} 地址可更新，${seconds} 秒后换新并重试（${attempt}/${maxAttempts}）`
    : `播放失败，${seconds} 秒后自动重试（${attempt}/${maxAttempts}）`;
  if (state === "waiting_skip" && seconds) message = `自动恢复仍失败，${seconds} 秒后播放下一条`;
  const terminal = ["failed", "cancelled"].includes(state);
  const positive = ["recovered", "skipped"].includes(state);
  return {
    state,
    message,
    reason: [recovery?.reason || cast?.error || "", recovery?.advice || ""].filter(Boolean).join(" · "),
    actor: recovery?.actor || "电脑播放器",
    canRetry: Boolean(!busy && (recovery?.canRetry || terminal || cast?.status === "error")),
    canSkip: Boolean(!busy && (recovery?.canSkip || ((terminal || cast?.status === "error") && items.length))),
    canCancel: Boolean(recovery?.canCancel),
    terminal,
    busy,
    positive,
    updatedAt: recovery?.updatedAt || cast?.updatedAt || "",
  };
}

function renderHostCastRecovery(cast = {}, queue = {}) {
  if (!hostUI.castRecovery) return;
  const info = hostCastRecoveryModel(cast, queue);
  hostUI.castRecovery.classList.toggle("hidden", !info);
  hostUI.castRecovery.classList.remove("is-progress", "is-error", "is-ok");
  if (!info) {
    if (hostCastRecoveryKey) {
      hostCastRecoveryKey = "";
      if (hostUI.castRecoveryStatus) hostUI.castRecoveryStatus.textContent = "";
    }
    return;
  }
  hostUI.castRecovery.classList.add(info.positive ? "is-ok" : info.terminal ? "is-error" : "is-progress");
  hostUI.castRecoveryActor.textContent = info.actor;
  hostUI.castRecoveryMessage.textContent = info.message;
  hostUI.castRecoveryReason.textContent = info.reason;
  hostUI.castRecoveryReason.classList.toggle("hidden", !info.reason);
  hostUI.castRecoveryRetry.classList.toggle("hidden", !info.canRetry);
  hostUI.castRecoverySkip.classList.toggle("hidden", !info.canSkip);
  hostUI.castRecoveryCancel.classList.toggle("hidden", !info.canCancel);

  const key = [info.state, info.message, info.reason, info.updatedAt].join("|");
  if (key !== hostCastRecoveryKey) {
    hostCastRecoveryKey = key;
    if (hostUI.castRecoveryStatus) {
      hostUI.castRecoveryStatus.setAttribute("role", info.terminal ? "alert" : "status");
      hostUI.castRecoveryStatus.textContent = [info.message, info.reason].filter(Boolean).join("。");
    }
  }
}

async function controlHostCastRecovery(action, source) {
  const controls = [hostUI.castRecoveryRetry, hostUI.castRecoverySkip, hostUI.castRecoveryCancel].filter(Boolean);
  controls.forEach((button) => { button.disabled = true; });
  try {
    const cast = await hostRequest("/api/cast/control", { method: "POST", body: { action } });
    if (lastHostInfo) lastHostInfo.cast = cast;
    renderHostCastRecovery(cast, lastHostInfo?.castQueue || {});
    hostUI.hostMetaValue.textContent = action === "retry_failed" ? "正在重试当前内容" : action === "skip_failed" ? "已跳过失败内容" : "已停止自动处理";
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "播放恢复操作失败";
    source?.focus();
  } finally {
    controls.forEach((button) => { button.disabled = false; });
  }
}

async function setHostQueuePlaybackMode(button) {
	const controls = hostUI.queuePlaybackModeButtons || [];
	controls.forEach((control) => { control.disabled = true; });
	try {
	  const queue = await hostRequest("/api/cast/queue/playback-mode", { method: "POST", body: { mode: button.dataset.hostPlaybackMode } });
	  if (lastHostInfo) lastHostInfo.castQueue = queue;
	  renderHostQueueChange(queue);
	  hostUI.hostMetaValue.textContent = `已设为${queue.playbackModeLabel || button.textContent}`;
	} catch (error) {
	  hostUI.hostMetaValue.textContent = error.message || "播放方式设置失败";
	} finally {
	  controls.forEach((control) => { control.disabled = false; });
	}
}

async function shuffleHostQueue() {
	const button = hostUI.queueShuffleButton;
	if (!button) return;
	button.disabled = true;
	button.setAttribute("aria-busy", "true");
	try {
	  const queue = await hostRequest("/api/cast/queue/shuffle", { method: "POST" });
	  if (lastHostInfo) lastHostInfo.castQueue = queue;
	  renderHostQueueChange(queue);
	  hostUI.hostMetaValue.textContent = `已打乱 ${queue.items?.length || 0} 条待播，可撤销`;
	} catch (error) {
	  hostUI.hostMetaValue.textContent = error.message || "打乱待播失败";
	} finally {
	  button.disabled = false;
	  button.removeAttribute("aria-busy");
	}
}

function hostQueueURLLabel(value) {
  try {
    return new URL(value).hostname.replace(/^www\./, "");
  } catch {
    return String(value || "未知来源");
  }
}

async function undoHostQueueChange() {
  const button = hostUI.queueUndoButton;
  if (!button || !button.dataset.revision) {
    return;
  }
  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/cast/queue/undo", { method: "POST", body: { revision: Number(button.dataset.revision) || 0 } });
    hostUI.hostMetaValue.textContent = "已撤销最近一次队列操作";
    await refreshHostInfo();
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "撤销失败";
    await refreshHostInfo();
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

function hostMediaSessionAppLabel(appID) {
  const value = String(appID || "").toLowerCase();
  if (value.includes("playbridge")) return "PlayBridge";
  if (value.includes("spotify")) return "Spotify";
  if (value.includes("chrome")) return "Chrome";
  if (value.includes("edge")) return "Edge";
  if (value.includes("firefox")) return "Firefox";
  return String(appID || "媒体").replace(/\.exe$/i, "");
}

function formatHostMediaTime(value) {
  const seconds = Math.max(0, Math.floor(Number(value) || 0));
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const rest = String(seconds % 60).padStart(2, "0");
  return hours ? `${hours}:${String(minutes).padStart(2, "0")}:${rest}` : `${minutes}:${rest}`;
}

function hostMediaSessionAudioKey(session = {}) {
  return String(session.audioProcess || session.appId || session.id || "").toLowerCase().replace(/\.exe$/, "");
}

function hostCanDuckOtherMedia(sessions, target) {
  if (!target || String(target.status).toLowerCase() !== "playing") return false;
  const targetKey = hostMediaSessionAudioKey(target);
  return sessions.some((session) => session.id !== target.id
    && String(session.status).toLowerCase() === "playing"
    && session.volumeAvailable
    && !session.muted
    && Number(session.volume) > .18
    && hostMediaSessionAudioKey(session) !== targetKey);
}

function renderHostMediaSessions(sessions, errorMessage, group = {}) {
  if (!hostUI.mediaSessionPanel || !hostUI.mediaSessionList) return;
  hostUI.mediaSessionPanel.hidden = sessions.length === 0;
  if (!sessions.length) return;

  const playing = sessions.filter((session) => String(session.status).toLowerCase() === "playing").length;
  const restoreCount = Number(group.restoreCount) || 0;
  const audioRestoreCount = Number(group.audioRestoreCount) || 0;
  hostUI.mediaSessionStatus.textContent = `${sessions.length} 个播放来源${playing ? ` · ${playing} 个正在播放` : ""}${errorMessage ? " · 状态可能已过期" : ""}`;
  hostUI.mediaGroupActions.hidden = sessions.length < 2;
  hostUI.mediaPauseAllButton.disabled = playing === 0;
  hostUI.mediaResumeButton.hidden = restoreCount === 0;
  hostUI.mediaResumeButton.textContent = restoreCount > 0 ? `恢复 ${restoreCount} 个` : "恢复";
  hostUI.mediaAudioRestoreButton.hidden = audioRestoreCount === 0;
  hostUI.mediaAudioRestoreButton.textContent = audioRestoreCount > 0 ? `恢复音量 ${audioRestoreCount}` : "恢复音量";
  hostUI.mediaSessionList.replaceChildren(...sessions.map((session) => createHostMediaSessionItem(session, sessions, group)));
}

function createHostMediaSessionItem(session, sessions = [], group = {}) {
  const appName = hostMediaSessionAppLabel(session.appId);
  const status = String(session.status).toLowerCase() === "playing" ? "正在播放" : "已暂停";
  const item = createStackItem(session.title || appName, [
    [session.artist, appName, status].filter(Boolean).join(" · "),
  ]);
  item.classList.add("host-media-session-item");
  item.classList.toggle("is-active", Boolean(session.active));

  const actions = document.createElement("div");
  actions.className = "device-actions host-media-session-actions";
  const position = Math.max(0, Number(session.positionSeconds) || 0);
  const duration = Math.max(0, Number(session.durationSeconds) || 0);
  const seekable = Boolean(session.canSeek) && duration > 0;
  [
    ["previous", "上一项", session.canPrevious, 0],
    ["set_position", "快退 30s", seekable, Math.max(0, position - 30)],
    ["seek_back", "快退 10s", seekable, 0],
    ["play_pause", String(session.status).toLowerCase() === "playing" ? "暂停" : "播放", session.canPlay || session.canPause, 0],
    ["seek_forward", "快进 10s", seekable, 0],
    ["set_position", "快进 30s", seekable, Math.min(duration, position + 30)],
    ["next", "下一项", session.canNext, 0],
  ].forEach(([action, label, enabled, value]) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "action-button";
    button.textContent = label;
    button.disabled = !enabled;
    if ((action === "seek_back" || action === "seek_forward") && seekable) {
      button.dataset.holdSeek = "";
      button.dataset.holdSeekKind = "media_session";
      button.dataset.holdSeekDirection = action === "seek_back" ? "-1" : "1";
      button.dataset.holdSeekPosition = String(position);
      button.dataset.holdSeekDuration = String(duration);
      button.dataset.holdSeekTarget = session.id;
      button.setAttribute("aria-label", `${label.replace(/s$/, " 秒")}，长按预览`);
    }
    button.addEventListener("click", () => controlHostMediaSession(session, action, button, value));
    actions.appendChild(button);
  });
  if (sessions.length > 1) {
    const focus = document.createElement("button");
    const focusUseful = String(session.status).toLowerCase() !== "playing" || sessions.some((candidate) => candidate.id !== session.id && String(candidate.status).toLowerCase() === "playing");
    focus.type = "button";
    focus.className = "action-button";
    focus.textContent = "只播此项";
    focus.disabled = !focusUseful;
    focus.dataset.hostMediaGroup = "focus_session";
    focus.addEventListener("click", () => controlHostMediaGroup("focus_session", session.id, focus));
    actions.classList.add("has-group-action");
    actions.appendChild(focus);
    const duck = document.createElement("button");
    const audioFocused = group.audioFocusTargetId === session.id && Number(group.audioRestoreCount) > 0;
    const duckUseful = hostCanDuckOtherMedia(sessions, session);
    duck.type = "button";
    duck.className = "action-button";
    duck.textContent = audioFocused && !duckUseful ? "声音已突出" : "压低其他";
    duck.disabled = !duckUseful;
    duck.dataset.hostMediaGroup = "duck_others";
    duck.setAttribute("aria-pressed", audioFocused ? "true" : "false");
    duck.addEventListener("click", () => controlHostMediaGroup("duck_others", session.id, duck));
    actions.appendChild(duck);
  }
  item.appendChild(actions);
  if (session.canSeek && Number(session.durationSeconds) > 0) {
    item.appendChild(createHostMediaSessionTimeline(session));
  }
  if (session.volumeAvailable) {
    item.appendChild(createHostMediaSessionVolume(session));
  }
  item.appendChild(createHostMediaSessionAudioRoute(session));
  return item;
}

function hostMediaSessionAudioApplication(session = {}) {
  const processNames = String(session.audioProcess || "")
    .split(",")
    .map((value) => value.trim().toLowerCase().replace(/\.exe$/, ""))
    .filter(Boolean);
  if (!processNames.length) return null;
  return (lastHostInfo?.audioRouting?.applications || []).find((application) => {
    const processName = String(application.processName || "").trim().toLowerCase().replace(/\.exe$/, "");
    return processNames.includes(processName);
  }) || null;
}

function createHostMediaSessionAudioRoute(session = {}) {
  const devices = lastHostInfo?.audioRouting?.devices || [];
  const application = hostMediaSessionAudioApplication(session);
  const enabled = devices.length > 1 && Boolean(application?.processId);
  const control = document.createElement("label");
  control.className = "host-audio-route-control";
  control.dataset.hostMediaAudioRoute = "";
  const title = document.createElement("span");
  title.textContent = "声音去向（按应用）";
  const select = document.createElement("select");
  select.setAttribute("aria-label", `${hostMediaSessionAppLabel(session.appId)} 声音去向`);
  if (application) {
    const defaultOption = document.createElement("option");
    defaultOption.value = "";
    defaultOption.textContent = "跟随系统默认";
    select.appendChild(defaultOption);
    devices.forEach((device) => {
      const option = document.createElement("option");
      option.value = device.id;
      option.textContent = `${device.name || "音频输出"}${device.default ? "（默认）" : ""}`;
      select.appendChild(option);
    });
    select.value = application.routeDeviceId || "";
  } else {
    const option = document.createElement("option");
    option.value = "";
    option.textContent = devices.length < 2 ? "需要至少两个输出设备" : "等待应用开始播放";
    select.appendChild(option);
  }
  select.disabled = !enabled;
  select.addEventListener("change", async () => {
    const previous = application.routeDeviceId || "";
    select.disabled = true;
    try {
      await hostRequest("/api/host/action", {
        method: "POST",
        body: { type: "audio_route", targetId: String(application.processId), text: select.value },
      });
      await new Promise((resolve) => window.setTimeout(resolve, 900));
      await refreshHostInfo({ force: true });
    } catch (error) {
      hostUI.mediaSessionStatus.textContent = error.message;
      select.value = previous;
    } finally {
      select.disabled = false;
    }
  });
  control.append(title, select);
  return control;
}

function createHostMediaSessionTimeline(session) {
  const control = document.createElement("label");
  control.className = "host-source-timeline";
  const duration = Math.max(0, Math.floor(Number(session.durationSeconds) || 0));
  const position = Math.max(0, Math.min(duration, Math.floor(Number(session.positionSeconds) || 0)));
  const title = document.createElement("span");
  title.textContent = "播放进度";
  const output = document.createElement("output");
  output.textContent = `${formatHostMediaTime(position)} / ${formatHostMediaTime(duration)}`;
  title.appendChild(output);
  const slider = document.createElement("input");
  slider.type = "range";
  slider.min = "0";
  slider.max = String(duration);
  slider.step = "1";
  slider.value = String(position);
  slider.dataset.currentPosition = String(position);
  slider.setAttribute("aria-label", `${hostMediaSessionAppLabel(session.appId)} 播放进度`);
  slider.addEventListener("input", () => {
    output.textContent = `${formatHostMediaTime(slider.value)} / ${formatHostMediaTime(duration)}`;
  });
  slider.addEventListener("change", async () => {
    const previous = slider.dataset.currentPosition || "0";
    const ok = await controlHostMediaSession(session, "set_position", slider, Number(slider.value));
    if (!ok) {
      slider.value = previous;
      output.textContent = `${formatHostMediaTime(previous)} / ${formatHostMediaTime(duration)}`;
      return;
    }
    slider.dataset.currentPosition = slider.value;
  });
  control.append(title, slider);
  return control;
}

function createHostMediaSessionVolume(session) {
  const control = document.createElement("div");
  control.className = `host-source-volume${session.muted ? " is-muted" : ""}`;
  const mute = document.createElement("button");
  mute.type = "button";
  mute.className = "action-button";
  mute.textContent = session.muted ? "已静音" : "静音";
  mute.setAttribute("aria-pressed", session.muted ? "true" : "false");
  mute.addEventListener("click", () => controlHostMediaSession(session, "toggle_mute", mute));
  const label = document.createElement("label");
  const value = Math.round(Math.max(0, Math.min(1, Number(session.volume) || 0)) * 100);
  const title = document.createElement("span");
  title.textContent = `${hostMediaSessionAppLabel(session.appId)} 应用音量`;
  const output = document.createElement("output");
  output.textContent = `${value}%`;
  title.appendChild(output);
  const slider = document.createElement("input");
  slider.type = "range";
  slider.min = "0";
  slider.max = "100";
  slider.step = "1";
  slider.value = String(value);
  slider.setAttribute("aria-label", `${hostMediaSessionAppLabel(session.appId)} 应用音量`);
  slider.addEventListener("input", () => { output.textContent = `${slider.value}%`; });
  slider.addEventListener("change", () => controlHostMediaSession(session, "set_volume", slider, Number(slider.value) / 100));
  label.append(title, slider);
  control.append(mute, label);
  return control;
}

async function controlHostMediaSession(session, action, control, value = 0) {
  control.disabled = true;
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "media_session", targetId: session.id, action, value },
    });
    await refreshHostInfo({ force: true });
    return true;
  } catch (error) {
    hostUI.mediaSessionStatus.textContent = error.message;
    return false;
  } finally {
    control.disabled = false;
  }
}

async function controlHostMediaGroup(action, targetId, control) {
  const controls = [...hostUI.mediaSessionPanel.querySelectorAll(".host-media-group-actions button, [data-host-media-group]")];
  controls.forEach((button) => { button.disabled = true; });
  control?.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "media_group", action, targetId },
    });
  } catch (error) {
    hostUI.mediaSessionStatus.textContent = error.message;
  } finally {
    control?.removeAttribute("aria-busy");
    await refreshHostInfo({ force: true });
  }
}

function renderHostAudioRouting(routing, errorMessage) {
  if (!hostUI.audioRoutingPanel || !hostUI.audioRoutingList) return;
  const devices = routing.devices || [];
  const applications = routing.applications || [];
  hostUI.audioRoutingPanel.hidden = devices.length === 0 && !errorMessage;
  hostUI.audioRoutingStatus.textContent = errorMessage || routing.status || `${devices.length} 个输出设备`;
  if (hostUI.defaultAudioDevice) {
    const current = devices.find((device) => device.default) || devices[0];
    if (document.activeElement !== hostUI.defaultAudioDevice) {
      const key = JSON.stringify(devices.map((device) => [device.id, device.name, device.default]));
      if (hostUI.defaultAudioDevice.dataset.renderKey !== key) {
        hostUI.defaultAudioDevice.replaceChildren(...devices.map((device) => {
          const option = document.createElement("option");
          option.value = device.id;
          option.textContent = `${device.name || "音频输出"}${device.default ? "（当前）" : ""}`;
          return option;
        }));
        hostUI.defaultAudioDevice.dataset.renderKey = key;
      }
      hostUI.defaultAudioDevice.value = current?.id || "";
      hostUI.defaultAudioDevice.dataset.currentDeviceId = current?.id || "";
    }
    hostUI.defaultAudioDevice.disabled = devices.length === 0;
  }
  if (!applications.length) {
    renderStack(hostUI.audioRoutingList, [], () => null, "打开一个正在播放声音的应用后，可在这里选择它的扬声器");
    return;
  }
  hostUI.audioRoutingList.replaceChildren(...applications.map((application) => createHostAudioRoutingItem(application, devices)));
}

function createHostAudioRoutingItem(application, devices) {
  const label = hostAudioApplicationLabel(application);
  const volume = Math.round(Math.max(0, Math.min(1, Number(application.volume) || 0)) * 100);
  const item = createStackItem(label, [
    `当前从 ${application.deviceName || "系统默认"} 播放 · ${volume}%${application.muted ? " · 静音" : ""}`,
  ]);
  item.classList.add("host-audio-route-item");
  const route = document.createElement("label");
  route.className = "host-audio-route-control";
  const title = document.createElement("span");
  title.textContent = "播放扬声器";
  const select = document.createElement("select");
  const defaultOption = document.createElement("option");
  defaultOption.value = "";
  defaultOption.textContent = "跟随系统默认";
  select.appendChild(defaultOption);
  devices.forEach((device) => {
    const option = document.createElement("option");
    option.value = device.id;
    option.textContent = `${device.name || "音频输出"}${device.default ? "（默认）" : ""}`;
    select.appendChild(option);
  });
  select.value = application.routeDeviceId || "";
  select.addEventListener("change", async () => {
    select.disabled = true;
    try {
      await hostRequest("/api/host/action", {
        method: "POST",
        body: { type: "audio_route", targetId: String(application.processId), text: select.value },
      });
      await new Promise((resolve) => window.setTimeout(resolve, 900));
      await refreshHostInfo({ force: true });
    } catch (error) {
      hostUI.audioRoutingStatus.textContent = error.message;
      select.value = application.routeDeviceId || "";
    } finally {
      select.disabled = false;
    }
  });
  route.append(title, select);
  item.appendChild(route);
  return item;
}

function hostAudioApplicationLabel(application = {}) {
  const process = String(application.processName || "").trim();
  const key = process.toLowerCase().replace(/\.exe$/, "");
  const known = { chrome: "Chrome", msedge: "Edge", firefox: "Firefox", playbridge_desktop: "PlayBridge", spotify: "Spotify", steam: "Steam", vlc: "VLC" };
  if (known[key]) return known[key];
  const display = String(application.displayName || "").trim();
  if (display && !/^(package:|@\{|\{)/i.test(display)) return display;
  return process || `进程 ${application.processId}`;
}

function renderHostApplications(applications, errorMessage) {
  if (!hostUI.applicationList || !hostUI.applicationStatus) return;
  hostUI.applicationStatus.textContent = errorMessage || `${applications.length} 个窗口应用 · 优先正常关闭`;
  const renderKey = JSON.stringify([applications, errorMessage || ""]);
  if (renderKey === hostApplicationRenderKey || hostApplicationActionPending || hostUI.applicationList.contains(document.activeElement)) return;
  hostApplicationRenderKey = renderKey;
  renderStack(hostUI.applicationList, applications, (application) => createHostApplicationItem(application), errorMessage || "当前没有可管理的窗口应用");
}

function createHostApplicationItem(application) {
  const process = String(application.processName || "应用");
  const title = String(application.title || process);
  const detail = application.protectedReason || `${process} · PID ${Number(application.processId) || 0}${Number(application.windowCount) > 1 ? ` · ${Number(application.windowCount)} 个窗口` : ""}`;
  const item = createStackItem(title, [detail]);
  item.classList.add("host-application-item");
  item.dataset.processId = String(Number(application.processId) || 0);
  if (application.protected) {
    item.classList.add("is-protected");
    const protectedLabel = document.createElement("span");
    protectedLabel.className = "host-application-protected";
    protectedLabel.textContent = "已保护";
    item.appendChild(protectedLabel);
    return item;
  }
  const actions = document.createElement("div");
  actions.className = "host-application-actions";
  const close = document.createElement("button");
  close.type = "button";
  close.className = "action-button";
  close.textContent = "正常关闭";
  close.addEventListener("click", () => controlHostApplication(application, "close", actions));
  const force = document.createElement("button");
  force.type = "button";
  force.className = "action-button action-danger";
  force.textContent = "强制结束";
  force.addEventListener("click", () => controlHostApplication(application, "force_kill", actions));
  actions.append(close, force);
  item.appendChild(actions);
  return item;
}

async function controlHostApplication(application, action, controls) {
  const title = application.title || application.processName || "这个应用";
  const force = action === "force_kill";
  const message = force
    ? `强制结束“${title}”？\n\n未保存内容会丢失，仅在普通关闭无响应时使用。`
    : `确认关闭“${title}”？\n\n应用仍可询问是否保存未保存内容。`;
  if (!window.confirm(message)) return;
  const buttons = controls.querySelectorAll("button");
  hostApplicationActionPending = true;
  buttons.forEach((button) => { button.disabled = true; });
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "application", action, targetId: String(application.processId || ""), text: application.processName || "", confirm: true },
    });
    hostUI.applicationStatus.textContent = force ? "应用已强制结束" : "已请求应用正常关闭";
    await new Promise((resolve) => window.setTimeout(resolve, 900));
    hostApplicationActionPending = false;
    hostApplicationRenderKey = "";
    document.activeElement?.blur?.();
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.applicationStatus.textContent = error.message;
  } finally {
    hostApplicationActionPending = false;
    buttons.forEach((button) => { if (button.isConnected) button.disabled = false; });
  }
}

function hostSSDPSearchReportLine(search) {
  const errors = Number(search.responseErrors || 0);
  const extras = [
    search.local ? "local" : "external",
    search.matched ? "matched" : "ignored",
    `${Number(search.responses || 0)} responses`,
    errors > 0 ? `${errors} errors` : "",
    search.mx ? `mx ${search.mx}` : "",
    search.userAgent ? `ua ${search.userAgent}` : "",
    search.locationURL ? `location ${search.locationURL}` : "",
  ].filter(Boolean).join(", ");
  return `${search.st || "-"} from ${search.remoteAddr || "-"} (${extras})`;
}

function hostDLNAHTTPRequestReportLine(request) {
  return `${request.method || "-"} ${request.path || "-"} from ${request.remoteAddr || "-"} (${request.local ? "local" : "external"}, ${request.action || "-"})`;
}

async function probeHostLogs() {
  try {
    const snapshot = await hostRequest("/api/logs?limit=8");
    const lines = snapshot.lines || [];
    return createDiagnostic(
      "运行日志",
      "ok",
      lines.length ? `${lines.length} 行可读` : "可读取",
      snapshot.path || "本机日志接口正常",
    );
  } catch (error) {
    return createDiagnostic("运行日志", "warn", "不可读", error.message);
  }
}

async function probeHostDisplays(data) {
  if (data.displayError) {
    return [createDiagnostic("DDC/CI", "error", "跳过", data.displayError)];
  }
  const displays = data.displays || [];
  if (!displays.length) {
    return [createDiagnostic("DDC/CI", "warn", "无显示器", "先确认显示器枚举")];
  }
  const results = await Promise.all(displays.map(async (display) => {
    try {
      const result = await hostRequest("/api/displays/probe", {
        method: "POST",
        body: { targetId: display.id || `display-${display.index}` },
      });
      return { display, result };
    } catch (error) {
      return { display, error };
    }
  }));
  return results.map(({ display, result, error }) => {
    const label = `DDC ${displayShortLabel(display)}`;
    if (error) {
      return createDiagnostic(label, "warn", "探测失败", error.message);
    }
    const brightness = result.brightness?.supported ? capabilityValue("亮度", result.brightness) : "亮度不可用";
    const power = result.power?.supported ? capabilityValue("电源", result.power) : "电源不可用";
    return createDiagnostic(
      label,
      result.supported ? "ok" : "warn",
      result.supported ? "支持" : "不支持",
      [brightness, power, result.message].filter(Boolean).join(" · "),
    );
  });
}

function createDiagnostic(label, status, value, detail) {
  return {
    label,
    status,
    value,
    detail,
  };
}

function renderHostDiagnostics(items, statusText) {
  if (!hostUI.diagnosticsList) {
    return;
  }
  if (hostUI.diagnosticsStatus && statusText) {
    hostUI.diagnosticsStatus.textContent = statusText;
  }
  hostUI.diagnosticsList.replaceChildren(...items.map(createDiagnosticItem));
}

function createDiagnosticItem(item) {
  const element = document.createElement("div");
  element.className = `diagnostic-item is-${item.status || "info"}`;

  const badge = document.createElement("span");
  badge.className = "diagnostic-badge";
  badge.textContent = diagnosticStatusLabel(item.status);
  element.appendChild(badge);

  const copy = document.createElement("div");
  copy.className = "diagnostic-copy";
  const title = document.createElement("strong");
  title.textContent = item.label;
  copy.appendChild(title);
  const value = document.createElement("span");
  value.textContent = item.value || "-";
  copy.appendChild(value);
  if (item.detail) {
    const detail = document.createElement("small");
    detail.textContent = item.detail;
    copy.appendChild(detail);
  }
  element.appendChild(copy);
  return element;
}

function diagnosticStatusLabel(status) {
  switch (status) {
    case "ok":
      return "正常";
    case "warn":
      return "注意";
    case "error":
      return "失败";
    case "checking":
      return "检查";
    default:
      return "信息";
  }
}

function displayShortLabel(display) {
  const index = Number(display.index || 0);
  const name = display.alias || display.name || display.deviceName || display.monitorId || display.id || "显示器";
  return `E${index || "?"} · ${name}`;
}

async function copyHostDisplayMap() {
  await copyHostText(hostDisplayMapText(lastHostInfo), hostUI.previewStatus || hostUI.diagnosticsStatus, "E 屏映射已复制");
}

function hostDisplayMapText(info = {}) {
  const displays = Array.isArray(info.displays) ? [...info.displays].sort((a, b) => (a.index || 0) - (b.index || 0)) : [];
  if (!displays.length && !info.displayError) {
    return "";
  }
  const lines = [
    "CAATV E Display Map",
    `Generated: ${new Date().toLocaleString("zh-CN", { hour12: false })}`,
    `Host: ${info.deviceName || "-"}`,
  ];
  if (info.displayError) {
    lines.push(`Display Error: ${info.displayError}`);
  }
  const foreground = info.foregroundWindow || null;
  if (foreground || info.foregroundError) {
    lines.push(`Foreground: ${foreground?.title || foreground?.process || "-"}${foreground?.displayIndex ? ` (E${foreground.displayIndex})` : ""}`);
    if (info.foregroundError) {
      lines.push(`Foreground Error: ${info.foregroundError}`);
    }
  }
  const activeCast = displays.find((display) => hostDisplayTarget(display) === info.cast?.receiverDisplayId);
  if (info.castReceiverDisplayId) {
    const defaultCast = displays.find((display) => hostDisplayTarget(display) === info.castReceiverDisplayId);
    lines.push(`Default Cast Display: ${defaultCast ? displayShortLabel(defaultCast) : info.castReceiverDisplayId}`);
  }
  lines.push(`Current Cast Display: ${activeCast ? displayShortLabel(activeCast) : "-"}`);
  lines.push("Displays:");
  displays.forEach((display) => {
    const target = hostDisplayTarget(display);
    const flags = [
      display.primary ? "primary" : "",
      target && target === hostPreviewDisplayID ? "preview" : "",
      target && info.castReceiverDisplayId && target === info.castReceiverDisplayId ? "default-cast" : "",
      target && info.cast?.receiverDisplayId && target === info.cast.receiverDisplayId ? "current-cast" : "",
    ].filter(Boolean);
    lines.push(`- ${displayShortLabel(display)}: ${display.width || "?"}x${display.height || "?"} @ ${display.x ?? 0},${display.y ?? 0}${flags.length ? ` [${flags.join(", ")}]` : ""}`);
    lines.push(`  System: ${display.name || display.deviceName || display.monitorId || display.id || "-"}`);
    lines.push(`  Target: ${target || "-"}`);
  });
  return lines.join("\n");
}

function displayCodeLabel(display) {
  return `E${Number(display.index || 0) || "?"}`;
}

function createHostDisplayItem(display) {
  const item = createStackItem(displayShortLabel(display), [
    display.primary ? "主屏" : "扩展屏",
    display.width && display.height ? `${display.width}×${display.height}` : "分辨率未知",
    `坐标：${display.x ?? 0},${display.y ?? 0}`,
    display.alias && display.name ? `系统：${display.name}` : "",
    display.deviceName || display.monitorId || display.id,
  ].filter(Boolean));
  const targetId = hostDisplayTarget(display);
  item.classList.add("host-display-item");
  item.dataset.targetId = targetId;
  item.classList.toggle("is-active", targetId && targetId === hostPreviewDisplayID);

  const actions = document.createElement("div");
  actions.className = "device-actions host-display-actions";

  const preview = document.createElement("button");
  preview.type = "button";
  preview.className = "action-button";
  preview.textContent = "预览";
  preview.disabled = !targetId;
  preview.addEventListener("click", () => selectHostPreviewDisplay(display));
  actions.appendChild(preview);

  const identify = document.createElement("button");
  identify.type = "button";
  identify.className = "action-button";
  identify.textContent = "识别";
  identify.disabled = !targetId;
  identify.addEventListener("click", () => identifyHostDisplay(display, identify));
  actions.appendChild(identify);

  const move = document.createElement("button");
  move.type = "button";
  move.className = "action-button";
  move.textContent = "移应用";
  move.disabled = !targetId;
  move.addEventListener("click", () => moveHostForegroundToDisplay(display, move));
  actions.appendChild(move);

  const present = document.createElement("button");
  present.type = "button";
  present.className = "action-button";
  present.textContent = "移屏播放";
  present.title = "把当前内容移到此屏并进入合适的全屏模式";
  present.disabled = !targetId;
  present.addEventListener("click", () => presentHostForegroundOnDisplay(display, present));
  actions.appendChild(present);

  item.appendChild(actions);
  item.appendChild(createHostDisplayDDCControls(display));

  const row = document.createElement("form");
  row.className = "display-alias-row host-display-alias-row";

  const input = document.createElement("input");
  input.type = "text";
  input.maxLength = 32;
  input.value = display.alias || "";
  input.placeholder = `给 E${Number(display.index || 0) || "?"} 备注`;
  input.setAttribute("aria-label", "显示器备注");
  input.className = "host-display-alias-input";
  input.dataset.targetId = targetId;
  row.appendChild(input);

  const save = document.createElement("button");
  save.type = "submit";
  save.className = "action-button";
  save.textContent = "保存";
  row.appendChild(save);

  const clear = document.createElement("button");
  clear.type = "button";
  clear.className = "action-button";
  clear.textContent = "清除";
  clear.disabled = !display.alias;
  clear.addEventListener("click", () => {
    input.value = "";
    saveHostDisplayAlias(display, "", [input, save, clear]);
  });
  row.appendChild(clear);

  row.addEventListener("submit", (event) => {
    event.preventDefault();
    saveHostDisplayAlias(display, input.value, [input, save, clear]);
  });
  item.appendChild(row);
  return item;
}

function createHostDisplayDDCControls(display) {
  const targetId = hostDisplayActionTarget(display);
  const group = document.createElement("div");
  group.className = "display-control-group host-display-ddc";

  const head = document.createElement("div");
  head.className = "display-control-head";
  const title = document.createElement("strong");
  title.textContent = "DDC/CI";
  head.appendChild(title);
  const summary = document.createElement("span");
  summary.textContent = hostDisplayCapabilitySummary(display);
  head.appendChild(summary);
  group.appendChild(head);

  const brightnessRow = document.createElement("div");
  brightnessRow.className = "display-action-row display-action-row-hardware";
  brightnessRow.appendChild(createHostDisplayButton("检测", () => probeHostDisplayCapability(display), !targetId));
  [25, 50, 75, 100].forEach((level) => {
    const blocked = hostDisplayDDCBlockReason(display, "brightness");
    const button = createHostDisplayButton(`${level}%`, () => {
      runHostDisplayDDCAction(display, "brightness", `display_brightness_${level}_${targetId}`, `${displayShortLabel(display)} 亮度 ${level}%`);
    }, !targetId || Boolean(blocked));
    button.title = blocked || `设置 ${displayShortLabel(display)} 亮度 ${level}%`;
    brightnessRow.appendChild(button);
  });
  group.appendChild(brightnessRow);

  const powerRow = document.createElement("div");
  powerRow.className = "display-action-row display-action-row-power";
  const powerBlocked = hostDisplayDDCBlockReason(display, "power");
  const off = createHostDisplayButton("关闭此屏", () => {
    runHostDisplayDDCAction(display, "power", `display_power_off_${targetId}`, `${displayShortLabel(display)} 关闭屏`, hostDisplayPowerOffConfirmMessage(display));
  }, !targetId || Boolean(powerBlocked));
  off.classList.add("action-danger");
  off.title = powerBlocked || `关闭 ${displayShortLabel(display)}`;
  powerRow.appendChild(off);

  const on = createHostDisplayButton("打开此屏", () => {
    runHostDisplayDDCAction(display, "power", `display_power_on_${targetId}`, `${displayShortLabel(display)} 打开屏`);
  }, !targetId || Boolean(powerBlocked));
  on.title = powerBlocked || `打开 ${displayShortLabel(display)}`;
  powerRow.appendChild(on);
  group.appendChild(powerRow);
  return group;
}

function createHostDisplayButton(label, action, disabled) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = label;
  button.disabled = Boolean(disabled);
  button.addEventListener("click", action);
  return button;
}

function selectHostPreviewDisplay(display) {
  const targetId = hostDisplayTarget(display);
  if (!targetId) {
    return;
  }
  hostPreviewDisplayID = targetId;
  updateHostPreviewControls();
  refreshHostPreview();
}

async function identifyHostDisplay(display, button) {
  const targetId = hostDisplayActionTarget(display) || hostDisplayTarget(display);
  if (!targetId) {
    return;
  }
  button.disabled = true;
  const label = displayCodeLabel(display);
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = `正在识别 ${label}`;
  }
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action: `display_identify_${targetId}` },
    });
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = `已识别 ${label}`;
    }
  } catch (error) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  } finally {
    button.disabled = false;
  }
}

async function identifyAllHostDisplays() {
  if (!hostUI.displayIdentifyAllButton) {
    return;
  }
  if (lastHostInfo?.displayError || !(lastHostInfo?.displays || []).length) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = lastHostInfo?.displayError || "没有可识别的 E 屏";
    }
    return;
  }
  hostUI.displayIdentifyAllButton.disabled = true;
  const previous = hostUI.displayIdentifyAllButton.textContent;
  hostUI.displayIdentifyAllButton.textContent = "识别中";
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = "正在识别全部 E 屏";
  }
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action: "display_identify_all" },
    });
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = "已识别全部 E 屏";
    }
  } catch (error) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  } finally {
    hostUI.displayIdentifyAllButton.disabled = false;
    hostUI.displayIdentifyAllButton.textContent = previous;
  }
}

async function moveHostForegroundToDisplay(display, button) {
  const targetId = hostDisplayActionTarget(display) || hostDisplayTarget(display);
  if (!targetId) {
    return;
  }
  button.disabled = true;
  const label = displayShortLabel(display);
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = `当前应用移到 ${label} 中`;
  }
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action: `window_move_display_${targetId}` },
    });
    hostPreviewDisplayID = hostDisplayTarget(display);
    updateHostPreviewControls();
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = `当前应用已移到 ${label}`;
    }
    await refreshHostInfo({ force: true });
  } catch (error) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  } finally {
    button.disabled = false;
  }
}

function updateHostPreviewControls() {
  const display = selectedHostPreviewDisplay();
  const label = display ? displayCodeLabel(display) : "当前屏";
  if (hostUI.previewRefreshButton) {
    hostUI.previewRefreshButton.textContent = `刷新 ${label}`;
  }
  if (hostUI.previewImage) {
    hostUI.previewImage.alt = display ? `${displayShortLabel(display)} 画面预览` : "Host 画面预览";
  }
  document.querySelectorAll(".host-display-item").forEach((item) => {
    item.classList.toggle("is-active", Boolean(item.dataset.targetId && item.dataset.targetId === hostPreviewDisplayID));
  });
}

function selectedHostPreviewDisplay() {
  const displays = lastHostInfo?.displays || [];
  return displays.find((display) => hostDisplayTarget(display) === hostPreviewDisplayID) || null;
}

function hostDisplayTarget(display) {
  const index = Number(display.index || 0);
  return display.id || display.deviceName || display.monitorId || (index ? `display-${index}` : "");
}

function hostDisplayActionTarget(display) {
  const index = Number(display?.index || 0);
  return display?.id || (index ? `display-${index}` : "");
}

async function probeHostDisplayCapability(display) {
  const targetId = hostDisplayActionTarget(display);
  if (!targetId) {
    return;
  }
  hostDisplayCapabilities[targetId] = { loading: true };
  renderHostDisplaysFromLastInfo();
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = `正在检测 ${displayCodeLabel(display)}`;
  }
  try {
    const result = await hostRequest("/api/displays/probe", {
      method: "POST",
      body: { targetId },
    });
    hostDisplayCapabilities[targetId] = result;
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = hostDisplayCapabilityToast(result);
    }
  } catch (error) {
    hostDisplayCapabilities[targetId] = { error: error.message };
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  }
  renderHostDisplaysFromLastInfo();
}

async function runHostDisplayDDCAction(display, feature, action, label, confirmMessage = "") {
  const blocked = hostDisplayDDCBlockReason(display, feature);
  if (blocked) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = blocked;
    }
    return;
  }
  const confirm = Boolean(confirmMessage);
  if (confirmMessage && !window.confirm(confirmMessage)) {
    return;
  }
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = `${label} 中`;
  }
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action, confirm },
    });
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = `${label} 已发送`;
    }
    await refreshHostInfo({ force: true });
  } catch (error) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  }
}

function renderHostDisplaysFromLastInfo() {
  if (!lastHostInfo || lastHostInfo.displayError || !hostUI.displayList) {
    return;
  }
  const displays = lastHostInfo.displays || [];
  renderStack(hostUI.displayList, displays, (display) => createHostDisplayItem(display), "暂无显示器信息");
  updateHostPreviewControls();
}

function hostDisplayCapabilityResult(display) {
  const targetId = hostDisplayActionTarget(display);
  return targetId ? hostDisplayCapabilities[targetId] : null;
}

function hostDisplayCapabilitySummary(display) {
  const result = hostDisplayCapabilityResult(display);
  if (!result) {
    return "未检测";
  }
  if (result.loading) {
    return "检测中";
  }
  if (result.error) {
    return "检测失败";
  }
  const brightness = result.brightness?.supported ? capabilityValue("亮度", result.brightness) : "亮度不可用";
  const power = result.power?.supported ? "电源可控" : "电源不可用";
  return `${result.supported ? "可用" : "未确认"} · ${brightness} · ${power}`;
}

function hostDisplayDDCBlockReason(display, feature) {
  const result = hostDisplayCapabilityResult(display);
  if (!result) {
    return "";
  }
  if (result.loading) {
    return "DDC/CI 检测中，请稍候";
  }
  if (result.error) {
    return `DDC/CI 检测失败：${result.error}`;
  }
  if (result[feature]?.supported) {
    return "";
  }
  const label = feature === "power" ? "电源" : "亮度";
  return `检测结果显示 ${displayShortLabel(display)} 不支持 DDC/CI ${label}控制`;
}

function hostDisplayCapabilityToast(result) {
  if (!result?.supported) {
    return result?.message || "未确认 DDC/CI 支持";
  }
  const details = [];
  if (result.brightness?.supported) {
    details.push(capabilityValue("亮度", result.brightness));
  }
  if (result.power?.supported) {
    details.push("电源可控");
  }
  return `E${result.displayIndex || "?"} DDC/CI：${details.join("，") || "可用"}`;
}

function hostDisplayPowerOffConfirmMessage(display) {
  const notes = [];
  if (display?.primary) {
    notes.push("主屏");
  }
  if (hostDisplayTarget(display) === hostPreviewDisplayID) {
    notes.push("当前预览屏");
  }
  const scope = notes.length ? `这是${notes.join("、")}。` : "";
  return `确认关闭 ${displayShortLabel(display)}？${scope}如果显示器不支持远程唤醒，可能需要手动打开。`;
}

function isHostDisplayAliasEditing() {
  return document.activeElement?.classList?.contains("host-display-alias-input");
}

async function saveHostDisplayAlias(display, aliasValue, controls) {
  const targetId = hostDisplayTarget(display);
  if (!targetId) {
    return;
  }
  controls.forEach((control) => {
    control.disabled = true;
  });
  try {
    await hostRequest("/api/displays/alias", {
      method: "POST",
      body: { targetId, alias: aliasValue.trim() },
    });
    await refreshHostInfo({ force: true });
  } catch (error) {
    const input = controls.find((control) => control.matches?.("input"));
    if (input) {
      input.setCustomValidity(error.message);
      input.reportValidity();
      window.setTimeout(() => input.setCustomValidity(""), 2400);
    }
  } finally {
    controls.forEach((control) => {
      control.disabled = false;
    });
  }
}

function capabilityValue(label, feature) {
  if (feature.maximum) {
    return `${label} ${feature.current ?? "-"}/${feature.maximum}`;
  }
  return `${label} 可用`;
}

function castCompatibilityDetail(info) {
  const services = (info.services || []).slice(0, 4).join(" / ");
  const appURL = info.dialAppURL || info.dialApplicationURL || "/dial/apps/CAATV";
	const subscribers = Number(info.eventSubscribers || 0);
	const search = info.lastSSDPSearch;
	const recentCount = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches.length : 0;
	const externalSearches = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches.filter((item) => !item.local) : [];
	const externalDIALSearches = externalSearches.filter((item) => item.st === "urn:dial-multiscreen-org:service:dial:1");
	const externalDLNASearches = externalSearches.filter((item) => item.st !== "urn:dial-multiscreen-org:service:dial:1");
	const httpCount = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests.length : 0;
	const externalHTTP = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests.filter((item) => !item.local) : [];
	const externalDIALHTTP = externalHTTP.filter((item) => String(item.path || "").startsWith("/dial/"));
	const externalDLNAHTTP = externalHTTP.filter((item) => !String(item.path || "").startsWith("/dial/"));
	const searchLabel = search ? `最近搜索 ${search.st || "ssdp:all"} / ${search.responses || 0} 响应 / DLNA 外部 ${externalDLNASearches.length} / DIAL 外部 ${externalDIALSearches.length} / 共 ${recentCount}` : "未收到 M-SEARCH";
	const httpLabel = httpCount ? `HTTP 拉取 DLNA 外部 ${externalDLNAHTTP.length} / DIAL 外部 ${externalDIALHTTP.length} / 共 ${httpCount}` : "未收到 DLNA HTTP 拉取";
	const announce = info.lastSSDPAnnounce;
	const announceLabel = announce ? `最近公告 ${announce.targets || 0} 目标` : "";
	return [appURL, services, searchLabel, httpLabel, announceLabel, subscribers ? `${subscribers} 个事件订阅` : ""].filter(Boolean).join(" · ");
}

async function presentHostForegroundOnDisplay(display, button) {
  const targetId = hostDisplayActionTarget(display) || hostDisplayTarget(display);
  if (!targetId) {
    return;
  }
  button.disabled = true;
  const label = displayShortLabel(display);
  if (hostUI.previewStatus) {
    hostUI.previewStatus.textContent = `当前内容投到 ${label} 中`;
  }
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "scene", action: "present_display", targetId },
    });
    hostPreviewDisplayID = hostDisplayTarget(display);
    updateHostPreviewControls();
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = `当前内容已在 ${label} 全屏`;
    }
    await refreshHostInfo({ force: true });
  } catch (error) {
    if (hostUI.previewStatus) {
      hostUI.previewStatus.textContent = error.message;
    }
  } finally {
    button.disabled = false;
  }
}

function renderCastHelper(data) {
  if (!hostUI.castBookmarkletLink || !hostUI.castSourceList) {
    return;
  }
  const baseURLs = castHelperBaseURLs(data);
  const baseURL = baseURLs[0] || normalizeHostBaseURL(window.location.origin);
  const targets = baseURLs.map(castHelperTargetFromBaseURL).filter(Boolean);
  const helperStatus = castHelperBaseStatus(baseURL, Math.max(0, targets.length - 1));
  hostCastSnippet = buildCastHelperLoader(targets, data.browserHelperToken || "");
  hostCastBookmarklet = `javascript:${encodeURIComponent(`(()=>{${hostCastSnippet}})();`)}`;
  hostUI.castBookmarkletLink.href = hostCastBookmarklet;

  const sources = data.browserSources?.length ? data.browserSources : (data.browserSource?.url ? [data.browserSource] : []);
  if (!sources.length) {
    hostUI.castHelperStatus.textContent = `浏览器来源未上报 · 助手 ${helperStatus}`;
    renderStack(hostUI.castSourceList, [], () => null, "暂无浏览器来源");
    return;
  }
  const latest = sources[0];
  const candidateCount = sources.reduce((total, source) => total + (source.candidates || []).length, 0);
  const episodeCount = sources.reduce((total, source) => total + (source.episodes || []).length, 0);
  hostUI.castHelperStatus.textContent = `${sources.length} 个网页 · ${formatTime(latest.updatedAt)} · ${candidateCount} 个媒体候选${episodeCount ? ` · ${episodeCount} 个选集条目` : ""} · 助手 ${helperStatus}`;
  renderStack(hostUI.castSourceList, sources, (source) => {
    return createHostBrowserSourceItem(source, source.candidates || []);
  }, "暂无浏览器来源");
}

function createHostBrowserSourceItem(source, candidates) {
  const item = createStackItem(source.title || source.url, [
    source.url,
    candidates.length ? candidates.map((entry) => entry.title || entry.url).slice(0, 3).join(" / ") : "仅当前页",
  ]);
  const player = source.player;
  const updatedAt = new Date(source.updatedAt || 0).getTime();
  if (!source.pageId || !player?.present || !updatedAt || Date.now() - updatedAt > 25000) {
    return item;
  }

  const position = Math.max(0, Number(player.positionSeconds) || 0);
  const duration = Math.max(0, Number(player.durationSeconds) || 0);
  const transport = document.createElement("div");
  transport.className = "device-actions host-browser-player-transport";
  [
    ["video_prev_episode", "上一项", 0],
    ["video_seek", "快退 30s", Math.max(0, position - 30)],
    ["video_seek_back", "快退 10s", 0],
    ["space", String(player.status).toLowerCase() === "playing" ? "暂停" : "播放", 0],
    ["video_seek_forward", "快进 10s", 0],
    ["video_seek", "快进 30s", duration ? Math.min(duration, position + 30) : position + 30],
    ["video_next_episode", "下一项", 0],
    ["video_helper_fullscreen", "播放器全屏", 0],
  ].forEach(([action, label, value]) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = action === "space" ? "action-button primary" : "action-button";
    button.textContent = label;
    if ((action === "video_seek_back" || action === "video_seek_forward") && duration > 0) {
      button.dataset.holdSeek = "";
      button.dataset.holdSeekKind = "video";
      button.dataset.holdSeekDirection = action === "video_seek_back" ? "-1" : "1";
      button.dataset.holdSeekPosition = String(position);
      button.dataset.holdSeekDuration = String(duration);
      button.dataset.holdSeekTarget = source.pageId;
      button.setAttribute("aria-label", `${label.replace(/s$/, " 秒")}，长按预览`);
    }
    button.addEventListener("click", () => controlHostBrowserPlayer(source, action, button, value));
    transport.appendChild(button);
  });
  item.appendChild(transport);
  const commandResult = createHostBrowserCommandResult(source);
  if (commandResult) item.appendChild(commandResult);
  const episodePicker = createHostBrowserEpisodes(source);
  if (episodePicker) item.appendChild(episodePicker);
  const chapterPicker = createHostBrowserChapters(source);
  if (chapterPicker) item.appendChild(chapterPicker);

  const rate = Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
  const meta = [`${Number(rate.toFixed(2))}×`, player.captionsAvailable ? `字幕${player.captionsEnabled ? "开" : "关"}` : "", player.qualityLabel || ""].filter(Boolean).join(" · ");
  const details = document.createElement("details");
  details.className = "host-browser-player-settings";
  const summary = document.createElement("summary");
  const rule = hostPlaybackRuleForSource(source);
  const sessionHint = source.playbackRuleOverridden && rule ? "本次手动" : hostRecentAutomaticActionHint(source);
  summary.textContent = `播放设置 · ${[meta || "网页播放器", sessionHint].filter(Boolean).join(" · ")}`;
  details.appendChild(summary);

  const actions = document.createElement("div");
  actions.className = "device-actions host-browser-player-actions";
  const definitions = [
    ["video_speed_down", "速度 −"],
    ["video_speed_reset", "恢复 1×"],
    ["video_speed_up", "速度 +"],
  ];
  if (player.captionsAvailable) definitions.push(["video_captions_toggle", player.captionsEnabled ? "关闭字幕" : "开启字幕"]);
  if (player.qualityAvailable) definitions.push(["video_quality_menu", player.qualityLabel ? `清晰度 · ${player.qualityLabel}` : "清晰度"]);
  definitions.forEach(([action, label]) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "action-button";
    button.textContent = label;
    button.addEventListener("click", () => controlHostBrowserPlayer(source, action, button));
    actions.appendChild(button);
  });
  details.appendChild(actions);
  details.appendChild(createHostBrowserVolume(source));
  const ruleSession = createHostPlaybackRuleSession(source);
  if (ruleSession) details.appendChild(ruleSession);
  const automaticActions = createHostPlaybackAutomaticActions(source);
  if (automaticActions) details.appendChild(automaticActions);
  details.appendChild(createHostPlaybackRuleForm(source));
  item.appendChild(details);
  return item;
}

function createHostBrowserEpisodes(source) {
  const episodes = Array.isArray(source.episodes) ? source.episodes.filter((episode) => episode?.url) : [];
  if (!source.pageId || episodes.length < 2) return null;
  const type = String(episodes.find((episode) => episode.type)?.type || "选集");
  const heading = /分\s*P/i.test(type) ? "分 P" : /播放列表/i.test(type) ? "播放列表" : "选集";
  const currentPosition = episodes.findIndex((episode) => episode.current);
  const current = currentPosition >= 0 ? episodes[currentPosition] : null;
  const currentLabel = current?.index ? `${heading === "分 P" ? "P" : "第 "}${current.index}${heading === "分 P" ? "" : " 项"}` : (currentPosition >= 0 ? `第 ${currentPosition + 1} 项` : "可选择");
  const details = document.createElement("details");
  details.className = "host-browser-episodes";
  details.open = hostEpisodePickerOpen.has(source.pageId);
  details.addEventListener("toggle", () => {
    if (details.open) hostEpisodePickerOpen.add(source.pageId);
    else hostEpisodePickerOpen.delete(source.pageId);
  });
  const summary = document.createElement("summary");
  const name = document.createElement("span");
  name.textContent = heading;
  const meta = document.createElement("em");
  meta.textContent = `${currentLabel} · ${episodes.length} 项`;
  summary.append(name, meta);
  details.appendChild(summary);
  const list = document.createElement("div");
  list.className = "host-browser-episode-list";
  episodes.forEach((episode, index) => {
    const ordinal = episode.index || index + 1;
    const prefix = heading === "分 P" ? `P${ordinal}` : `${ordinal}.`;
    const title = String(episode.title || `${heading} ${ordinal}`);
    const label = title.toLowerCase().startsWith(prefix.toLowerCase()) ? title : `${prefix} ${title}`;
    const button = document.createElement("button");
    button.type = "button";
    button.className = `host-browser-episode${episode.current ? " current" : ""}`;
    button.disabled = Boolean(episode.current);
    button.setAttribute("aria-current", episode.current ? "true" : "false");
    button.setAttribute("aria-label", episode.current ? `当前播放 ${label}` : `切换到 ${label}`);
    const copy = document.createElement("span");
    const strong = document.createElement("strong");
    strong.textContent = label;
    const small = document.createElement("small");
    small.textContent = episode.current ? "当前播放" : type;
    copy.append(strong, small);
    const action = document.createElement("em");
    action.textContent = episode.current ? "当前" : "播放";
    button.append(copy, action);
    if (!episode.current) button.addEventListener("click", () => selectHostBrowserEpisode(source, episode, label, button));
    list.appendChild(button);
  });
  details.appendChild(list);
  return details;
}

function createHostBrowserChapters(source) {
  const chapters = Array.isArray(source.chapters) ? source.chapters.filter((chapter) => chapter?.title && Number.isFinite(Number(chapter.startSeconds)) && Number(chapter.startSeconds) >= 0) : [];
  if (!source.pageId || chapters.length < 2) return null;
  const position = Math.max(0, Number(source.player?.positionSeconds) || 0);
  const currentIndex = hostBrowserChapterIndex(chapters, position);
  const current = currentIndex >= 0 ? chapters[currentIndex] : null;
  const details = document.createElement("details");
  details.className = "host-browser-episodes host-browser-chapters";
  const key = `chapter:${source.pageId}`;
  details.open = hostEpisodePickerOpen.has(key);
  details.addEventListener("toggle", () => {
    if (details.open) hostEpisodePickerOpen.add(key);
    else hostEpisodePickerOpen.delete(key);
  });
  const summary = document.createElement("summary");
  const name = document.createElement("span");
  name.textContent = "章节";
  const meta = document.createElement("em");
  meta.textContent = current ? `${current.title} · ${currentIndex + 1}/${chapters.length}` : `${chapters.length} 章`;
  summary.append(name, meta);
  details.appendChild(summary);
  const list = document.createElement("div");
  list.className = "host-browser-episode-list";
  chapters.forEach((chapter, index) => {
    const start = Math.max(0, Number(chapter.startSeconds) || 0);
    const nextStart = Number(chapters[index + 1]?.startSeconds);
    const reportedEnd = Number(chapter.endSeconds);
    const end = Number.isFinite(nextStart) && nextStart > start
      ? nextStart
      : (Number.isFinite(reportedEnd) && reportedEnd > start ? reportedEnd : start);
    const isCurrent = index === currentIndex;
    const title = String(chapter.title);
    const range = end > start ? `${formatHostMediaTime(start)} – ${formatHostMediaTime(end)}` : formatHostMediaTime(start);
    const button = document.createElement("button");
    button.type = "button";
    button.className = `host-browser-episode${isCurrent ? " current" : ""}`;
    button.disabled = isCurrent;
    button.setAttribute("aria-current", isCurrent ? "true" : "false");
    button.setAttribute("aria-label", `${isCurrent ? "当前章节" : "跳到章节"} ${title}，${formatHostMediaTime(start)}`);
    const copy = document.createElement("span");
    const strong = document.createElement("strong");
    strong.textContent = title;
    const small = document.createElement("small");
    small.textContent = range;
    copy.append(strong, small);
    const action = document.createElement("em");
    action.textContent = isCurrent ? "当前" : "跳转";
    button.append(copy, action);
    if (!isCurrent) button.addEventListener("click", () => selectHostBrowserChapter(source, chapter, title, button));
    list.appendChild(button);
  });
  details.appendChild(list);
  return details;
}

function hostBrowserChapterIndex(chapters, position) {
  let current = -1;
  chapters.forEach((chapter, index) => {
    const start = Number(chapter.startSeconds);
    const next = Number(chapters[index + 1]?.startSeconds);
    const reportedEnd = Number(chapter.endSeconds);
    const end = Number.isFinite(next) && next > start ? next : (Number.isFinite(reportedEnd) && reportedEnd > start ? reportedEnd : Infinity);
    if (position >= start && position < end) current = index;
  });
  return current;
}

function createHostBrowserVolume(source) {
  const player = source.player || {};
  const control = document.createElement("div");
  control.className = `host-source-volume${player.muted ? " is-muted" : ""}`;
  const mute = document.createElement("button");
  mute.type = "button";
  mute.className = "action-button";
  mute.textContent = player.muted ? "已静音" : "静音";
  mute.setAttribute("aria-pressed", player.muted ? "true" : "false");
  mute.addEventListener("click", () => controlHostBrowserPlayer(source, "video_page_mute", mute));
  const label = document.createElement("label");
  const value = Math.round(Math.max(0, Math.min(1, Number(player.volume) || 0)) * 100);
  const title = document.createElement("span");
  title.textContent = "当前网页音量";
  const output = document.createElement("output");
  output.textContent = `${value}%`;
  title.appendChild(output);
  const slider = document.createElement("input");
  slider.type = "range";
  slider.min = "0";
  slider.max = "100";
  slider.step = "1";
  slider.value = String(value);
  slider.setAttribute("aria-label", "当前网页音量");
  slider.addEventListener("input", () => { output.textContent = `${slider.value}%`; });
  slider.addEventListener("change", () => controlHostBrowserPlayer(source, "video_set_volume", slider, Number(slider.value) / 100));
  label.append(title, slider);
  control.append(mute, label);
  return control;
}

function hostPlaybackSiteKey(source = {}) {
  let host = "";
  try {
    host = new URL(source.url || "").hostname.toLowerCase().replace(/^www\./, "");
  } catch {
    return "";
  }
  if (host === "bilibili.com" || host.endsWith(".bilibili.com")) return "bilibili.com";
  if (host === "youtube.com" || host.endsWith(".youtube.com") || host === "youtu.be") return "youtube.com";
  if (host === "douyin.com" || host.endsWith(".douyin.com")) return "douyin.com";
  if (host === "netflix.com" || host.endsWith(".netflix.com")) return "netflix.com";
  return host;
}

function hostPlaybackRuleForSource(source) {
  const site = hostPlaybackSiteKey(source);
  return (lastHostInfo?.playbackRules || []).find((rule) => rule.site === site) || null;
}

function hostAutomaticActionsForSource(source) {
  const site = hostPlaybackSiteKey(source);
  return site ? (lastHostInfo?.automaticActions || []).filter((action) => action.site === site) : [];
}

function hostRecentAutomaticActionHint(source) {
  const action = hostAutomaticActionsForSource(source)[0];
  const at = new Date(action?.at || 0).getTime();
  if (!at || Date.now() - at > 5 * 60 * 1000) return "";
  return action.error ? "自动设置未完成" : "刚刚自动调整";
}

function createHostPlaybackRuleSession(source) {
  const rule = hostPlaybackRuleForSource(source);
  if (!rule || !source.playbackRuleOverridden || !source.pageId) return null;
  const section = document.createElement("div");
  section.className = "host-playback-rule-session";
  section.setAttribute("aria-label", "本次播放设置");
  const copy = document.createElement("span");
  const title = document.createElement("strong");
  title.textContent = "本次播放使用手动设置";
  const detail = document.createElement("small");
  detail.textContent = "倍速和字幕不会被本站默认改回";
  copy.append(title, detail);
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  button.textContent = "恢复本站默认";
  button.addEventListener("click", () => resumeHostPlaybackRule(source, button));
  section.append(copy, button);
  return section;
}

function createHostPlaybackAutomaticActions(source) {
  const actions = hostAutomaticActionsForSource(source).slice(0, 2);
  if (!actions.length) return null;
  const section = document.createElement("section");
  section.className = "host-playback-automation";
  section.setAttribute("aria-label", "最近自动操作");
  const head = document.createElement("div");
  head.className = "host-playback-automation-head";
  const title = document.createElement("strong");
  title.textContent = "最近自动操作";
  const time = document.createElement("span");
  time.textContent = formatTime(actions[0].at);
  head.append(title, time);
  section.appendChild(head);
  actions.forEach((action) => {
    const effects = Array.isArray(action.effects) ? action.effects.filter(Boolean) : [];
    const item = document.createElement("div");
    item.className = "host-playback-automation-item";
    const status = document.createElement("span");
    status.textContent = action.undone ? "已撤销" : action.error ? (effects.length ? "部分完成" : "未执行") : "已自动完成";
    const summary = document.createElement("strong");
    summary.textContent = effects.length ? effects.join(" · ") : action.error || "没有改变当前播放";
    const detail = document.createElement("small");
    detail.textContent = [action.reason, action.error && effects.length ? action.error : ""].filter(Boolean).join(" · ");
    item.append(status, summary, detail);
    if (action.canUndo) {
      const undo = document.createElement("button");
      undo.type = "button";
      undo.className = "action-button";
      undo.textContent = "撤销这次音量调整";
      undo.addEventListener("click", () => undoHostAutomaticAction(action.id, undo));
      item.appendChild(undo);
    }
    section.appendChild(item);
  });
  return section;
}

function createHostPlaybackRuleForm(source) {
  const form = document.createElement("form");
  form.className = "host-playback-rule-form";
  const rule = hostPlaybackRuleForSource(source);
  const player = source.player || {};
  const displays = lastHostInfo?.displays || [];
  const initialRate = rule ? Number(rule.playbackRate || 0) : Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
  const rateValues = [0, .75, 1, 1.25, 1.5, 1.75, 2];
  if (!rateValues.includes(initialRate)) rateValues.push(initialRate);
  rateValues.sort((a, b) => a - b);
  const captions = rule?.captions || (player.captionsAvailable ? (player.captionsEnabled ? "on" : "off") : "keep");

  const head = document.createElement("div");
  head.className = "host-playback-rule-head";
  const summary = rule ? [rule.playbackRate ? `${Number(rule.playbackRate.toFixed(2))}×` : "", rule.captions === "on" ? "字幕开" : rule.captions === "off" ? "字幕关" : "", rule.targetDisplayId ? `E${displays.find((display) => display.id === rule.targetDisplayId)?.index || "?"}` : "", rule.autoFullscreen ? "自动全屏" : "", rule.autoAudioFocus ? "声音聚焦" : ""].filter(Boolean).join(" · ") : "未设置";
  const headTitle = document.createElement("strong");
  headTitle.textContent = "本站默认";
  const headSummary = document.createElement("span");
  headSummary.textContent = summary;
  head.append(headTitle, headSummary);
  form.appendChild(head);

  const fields = document.createElement("div");
  fields.className = "host-playback-rule-fields";
  fields.appendChild(createHostRuleSelect("倍速", "playbackRate", rateValues.map((value) => [String(value), value ? `${Number(value.toFixed(2))}×` : "不指定"]), String(initialRate)));
  fields.appendChild(createHostRuleSelect("字幕", "captions", [["keep", "不指定"], ["on", "自动开启"], ["off", "自动关闭"]], captions));
  fields.appendChild(createHostRuleSelect("播放屏幕", "targetDisplayId", [["", "不自动移屏"], ...displays.map((display) => [display.id, `E${display.index} · ${display.alias || display.name || "显示器"}`])], rule?.targetDisplayId || ""));
  const fullscreen = document.createElement("label");
  fullscreen.className = "host-playback-rule-toggle";
  fullscreen.innerHTML = `<input type="checkbox" name="autoFullscreen" ${rule?.autoFullscreen ? "checked" : ""}><span>播放时自动全屏</span>`;
  fields.appendChild(fullscreen);
  const audioFocus = document.createElement("label");
  audioFocus.className = "host-playback-rule-toggle";
  audioFocus.innerHTML = `<input type="checkbox" name="autoAudioFocus" ${rule?.autoAudioFocus ? "checked" : ""}><span>播放时压低其他应用，停止后恢复</span>`;
  fields.appendChild(audioFocus);
  form.appendChild(fields);

  const actions = document.createElement("div");
  actions.className = "host-playback-rule-actions";
  const save = document.createElement("button");
  save.type = "submit";
  save.className = "action-button primary";
  save.textContent = "保存本站默认";
  actions.appendChild(save);
  if (rule) {
    const clear = document.createElement("button");
    clear.type = "button";
    clear.className = "action-button";
    clear.textContent = "清除";
    clear.addEventListener("click", () => deleteHostPlaybackRule(rule.site, clear));
    actions.appendChild(clear);
  }
  form.appendChild(actions);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    saveHostPlaybackRule(source, form, save);
  });
  return form;
}

function createHostRuleSelect(labelText, name, options, value) {
  const label = document.createElement("label");
  const caption = document.createElement("span");
  caption.textContent = labelText;
  const select = document.createElement("select");
  select.name = name;
  options.forEach(([optionValue, optionLabel]) => {
    const option = document.createElement("option");
    option.value = optionValue;
    option.textContent = optionLabel;
    option.selected = optionValue === value;
    select.appendChild(option);
  });
  label.append(caption, select);
  return label;
}

async function saveHostPlaybackRule(source, form, button) {
  button.disabled = true;
  try {
    const values = new FormData(form);
    await hostRequest("/api/playback/rules", {
      method: "POST",
      body: {
        url: source.url,
        label: browserSourceLabel(source),
        playbackRate: Number(values.get("playbackRate") || 0),
        captions: values.get("captions") || "keep",
        targetDisplayId: values.get("targetDisplayId") || "",
        autoFullscreen: values.get("autoFullscreen") === "on",
        autoAudioFocus: values.get("autoAudioFocus") === "on",
      },
    });
    hostUI.castHelperStatus.textContent = "已保存本站播放习惯";
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

async function deleteHostPlaybackRule(site, button) {
  button.disabled = true;
  try {
    await hostRequest(`/api/playback/rules?site=${encodeURIComponent(site)}`, { method: "DELETE" });
    hostUI.castHelperStatus.textContent = "已清除本站默认";
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    button.disabled = false;
  }
}

async function resumeHostPlaybackRule(source, button) {
  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/playback/rules/session", {
      method: "POST",
      body: { pageId: source.pageId, overridden: false },
    });
    hostUI.castHelperStatus.textContent = "已恢复本站播放默认";
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

async function undoHostAutomaticAction(actionId, button) {
  button.disabled = true;
  button.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/playback/rules/automatic-action", {
      method: "POST",
      body: { id: actionId, action: "undo" },
    });
    hostUI.castHelperStatus.textContent = "已恢复其他应用音量，本次播放不再自动压低";
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    button.disabled = false;
    button.removeAttribute("aria-busy");
  }
}

function browserSourceLabel(source = {}) {
  const site = hostPlaybackSiteKey(source);
  if (site === "bilibili.com") return "Bilibili";
  if (site === "youtube.com") return "YouTube";
  if (site === "douyin.com") return "抖音";
  if (site === "netflix.com") return "Netflix";
  return site || "网页";
}

function createHostBrowserCommandResult(source = {}) {
  const result = source.commandResult;
  const at = new Date(result?.updatedAt || 0).getTime();
  if (!result || !at || Date.now() - at > 22000) return null;
  const label = ({
    play_pause: "播放状态已切换", pause: "已暂停", resume: "已播放", restart: "已从头播放",
    seek: "进度已更新", seek_back: "已快退 10 秒", seek_back_30: "已快退 30 秒",
    seek_forward: "已快进 10 秒", seek_forward_30: "已快进 30 秒",
    prev_episode: "已触发上一项", next_episode: "已触发下一项", select_episode: "已切换选集", select_chapter: "已跳转章节", fullscreen: "已触发播放器全屏",
    speed_down: "播放速度已降低", speed_reset: "播放速度已恢复", speed_up: "播放速度已提高",
    captions_toggle: "字幕状态已切换", quality_menu: "清晰度菜单已打开", mute: "静音状态已切换",
    set_volume: "网页音量已更新", volume_up: "网页音量已提高", volume_down: "网页音量已降低",
  })[result.action] || "网页动作已执行";
  const position = Number(result.positionSeconds) || 0;
  const detail = result.status === "failed"
    ? `未执行 · ${result.message || label}`
    : result.status === "fallback"
      ? `已发送网页快捷键 · ${result.message || label}`
      : `网页已确认 · ${label}${position > 0 && /seek|restart|chapter/.test(result.action) ? `，当前 ${formatHostMediaTime(position)}` : ""}`;
  const node = document.createElement("p");
  node.className = `host-browser-command-result ${result.status === "failed" ? "is-error" : result.status === "fallback" ? "is-fallback" : "is-applied"}`;
  node.setAttribute("aria-label", "最近网页执行结果");
  node.textContent = detail;
  return node;
}

async function controlHostBrowserPlayer(source, action, control, value = 0) {
  control.disabled = true;
  control.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "video", action, targetId: source.pageId, value },
    });
    hostUI.castHelperStatus.textContent = "已发送，等待网页确认";
    await new Promise((resolve) => window.setTimeout(resolve, 1100));
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    control.disabled = false;
    control.removeAttribute("aria-busy");
  }
}

async function selectHostBrowserEpisode(source, episode, label, control) {
  control.disabled = true;
  control.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "browser_episode", action: "select", targetId: source.pageId, text: episode.url },
    });
    hostUI.castHelperStatus.textContent = `正在切换到 ${label}`;
    await new Promise((resolve) => window.setTimeout(resolve, 1100));
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    control.disabled = false;
    control.removeAttribute("aria-busy");
  }
}

async function selectHostBrowserChapter(source, chapter, label, control) {
  control.disabled = true;
  control.setAttribute("aria-busy", "true");
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: { type: "browser_chapter", action: "seek", targetId: source.pageId, value: Number(chapter.startSeconds) || 0 },
    });
    hostUI.castHelperStatus.textContent = `正在跳到 ${label}`;
    await new Promise((resolve) => window.setTimeout(resolve, 1100));
    await refreshHostInfo({ force: true });
  } catch (error) {
    hostUI.castHelperStatus.textContent = error.message;
  } finally {
    control.disabled = false;
    control.removeAttribute("aria-busy");
  }
}

async function commitHostHoldSeek({ kind, targetId, value, label }) {
  const browser = kind === "video";
  const status = browser ? hostUI.castHelperStatus : hostUI.mediaSessionStatus;
  if (status) status.textContent = `正在跳到 ${label}`;
  try {
    await hostRequest("/api/host/action", {
      method: "POST",
      body: {
        type: browser ? "video" : "media_session",
        action: browser ? "video_seek" : "set_position",
        targetId,
        value,
      },
    });
    if (status) status.textContent = browser ? "已发送，等待网页确认" : `已跳到 ${label}`;
    if (browser) await new Promise((resolve) => window.setTimeout(resolve, 1100));
    await refreshHostInfo({ force: true });
  } catch (error) {
    if (status) status.textContent = error.message;
  }
}

function castHelperBaseURLs(data) {
  const urls = Array.isArray(data.urls) ? data.urls : [];
  const normalizedURLs = uniqueHostBaseURLs(urls.map(normalizeHostBaseURL).filter(Boolean));
  const current = normalizeHostBaseURL(window.location.origin);
  const primary = normalizeHostBaseURL(data.primaryURL || "");
  const candidates = [];
  const add = (value) => {
    const normalized = normalizeHostBaseURL(value);
    if (normalized && !candidates.includes(normalized)) {
      candidates.push(normalized);
    }
  };

  if (isLoopbackBaseURL(current)) {
    add(normalizedURLs.find(isLoopbackBaseURL) || current);
    add(current);
    add(primary);
    normalizedURLs.filter((url) => !isLoopbackBaseURL(url)).forEach(add);
    normalizedURLs.filter(isLoopbackBaseURL).forEach(add);
    return candidates;
  }

  const currentMatch = normalizedURLs.find((url) => url === current);
  if (currentMatch) {
    add(currentMatch);
  } else {
    add(current);
  }

  if (primary && !isLoopbackBaseURL(primary)) {
    add(primary);
  }
  normalizedURLs.filter((url) => !isLoopbackBaseURL(url)).forEach(add);
  normalizedURLs.filter(isLoopbackBaseURL).forEach(add);
  add(primary);
  return candidates;
}

function uniqueHostBaseURLs(values) {
  return values.filter((value, index) => value && values.indexOf(value) === index);
}

function isLoopbackBaseURL(value) {
  try {
    const host = new URL(value).hostname.toLowerCase();
    return host === "localhost" || host === "127.0.0.1" || host === "::1" || host === "[::1]";
  } catch {
    return false;
  }
}

function castHelperBaseStatus(value, fallbackCount) {
  const label = castHelperBaseLabel(value);
  return fallbackCount > 0 ? `${label} +${fallbackCount} 备用` : label;
}

function castHelperBaseLabel(value) {
  try {
    const url = new URL(value);
    if (isLoopbackBaseURL(value)) {
      return `${url.hostname}:${url.port || "80"} 本机`;
    }
    if (normalizeHostBaseURL(value) === normalizeHostBaseURL(window.location.origin)) {
      return `${url.host} 当前页面`;
    }
    return url.host;
  } catch {
    return "当前主机";
  }
}

function normalizeHostBaseURL(value) {
  try {
    return new URL(value, window.location.origin).origin;
  } catch {
    return window.location.origin;
  }
}

function castHelperTargetFromBaseURL(baseURL) {
  if (!baseURL) {
    return null;
  }
  const endpoint = `${baseURL}/api/cast/browser-source`;
  return {
    endpoint,
    helperURL: `${baseURL}/assets/cast-helper.js?endpoint=${encodeURIComponent(endpoint)}`,
  };
}

function buildCastHelperLoader(targets, token = "") {
  const helperTargets = (targets || []).filter((target) => target?.helperURL && target?.endpoint);
  return [
    `const targets=${JSON.stringify(helperTargets)};`,
    `window.CAATVCastHelperToken=${JSON.stringify(token)};`,
    `let index=0;`,
    `function load(){`,
    `const target=targets[index++];`,
    `if(!target){if(window.alert)window.alert("CAATV 投屏助手加载失败");return;}`,
    `window.CAATVCastHelperEndpoint=target.endpoint;`,
    `window.CAATVCastHelperEndpoints=targets.map((item)=>item.endpoint);`,
    `const script=document.createElement("script");`,
    `script.src=target.helperURL+"&ts="+Date.now();`,
    `script.async=true;`,
    `script.onerror=load;`,
    `document.documentElement.appendChild(script);`,
    `}`,
    `load();`,
  ].join("");
}

async function copyHostText(text, statusTarget, successText) {
  if (!text) {
    statusTarget.textContent = "没有可复制内容";
    return;
  }
  try {
    await navigator.clipboard.writeText(text);
    statusTarget.textContent = successText;
  } catch {
    const textarea = document.createElement("textarea");
    textarea.value = text;
    textarea.setAttribute("readonly", "");
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    const ok = document.execCommand("copy");
    textarea.remove();
    statusTarget.textContent = ok ? successText : "复制失败";
  }
}

async function refreshHostLogs() {
  if (!hostUI.logList || !hostUI.logStatus) {
    return;
  }
  if (hostUI.logRefreshButton) {
    hostUI.logRefreshButton.disabled = true;
  }
  try {
    const snapshot = await hostRequest("/api/logs?limit=80");
    const lines = snapshot.lines || [];
    hostUI.logStatus.textContent = snapshot.path || "运行日志";
    renderHostLogs(lines);
  } catch (error) {
    hostUI.logStatus.textContent = error.message === "请求失败" ? "仅本机可查看运行日志" : error.message;
    renderHostLogs([]);
  } finally {
    if (hostUI.logRefreshButton) {
      hostUI.logRefreshButton.disabled = false;
    }
  }
}

function renderHostLogs(lines) {
  if (!lines.length) {
    hostUI.logList.replaceChildren(createStackItem("暂无日志", []));
    return;
  }
  hostUI.logList.replaceChildren(...lines.map((line) => {
    const item = document.createElement("div");
    item.className = "host-log-line";
    item.textContent = line;
    return item;
  }));
}

function createDeviceItem(device) {
  const element = createStackItem(device.label || "未命名设备", [
    device.active ? "在线控制" : "已配对",
    `配对时间：${formatTime(device.pairedAt)}`,
    `最近活跃：${formatTime(device.lastSeen)}`,
  ]);
  element.classList.add("device-item");
  const status = element.querySelector(".inline-note");
  if (status) {
    status.classList.add("device-status-pill");
  }
  if (device.active) {
    element.classList.add("is-active");
    status?.classList.add("is-active");
  }

  const actions = document.createElement("div");
  actions.className = "device-actions";
  const rename = document.createElement("button");
  rename.type = "button";
  rename.className = "action-button";
  rename.textContent = "重命名";
  rename.addEventListener("click", () => renameDevice(device));
  actions.appendChild(rename);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "解绑";
  remove.addEventListener("click", () => removeDevice(device));
  actions.appendChild(remove);
  element.appendChild(actions);
  return element;
}

async function renameDevice(device) {
  const current = device.label || "";
  const next = window.prompt("设备名称", current);
  if (next === null) {
    return;
  }
  const label = next.trim();
  if (!label || label === current) {
    return;
  }
  await hostRequest("/api/devices/rename", {
    method: "POST",
    body: { id: device.id, label },
  });
  await refreshHostInfo();
}

async function removeDevice(device) {
  const label = device.label || "未命名设备";
  if (!window.confirm(`确认解绑“${label}”？该手机需要重新配对后才能控制。`)) {
    return;
  }
  await hostRequest("/api/devices/delete", {
    method: "POST",
    body: { id: device.id },
  });
  await refreshHostInfo();
}

function renderHostFiles(files) {
  const empty = files.length === 0;
  document.getElementById("hostFilesEmpty").hidden = !empty;
  document.getElementById("hostFileTools").hidden = empty;
  hostUI.fileList.hidden = empty;
  pruneHostSelectedFileIDs(files);
  if (hostUI.fileClearButton) {
    hostUI.fileClearButton.disabled = !files.length;
  }
  renderHostFileFolderOptions(files);
  renderHostFileFolderBrowser(files);
  const filtered = sortHostFiles(filterHostFiles(files), hostUI.fileSortSelect?.value || "newest");
  renderHostFileSelectionState(filtered);
  renderStack(hostUI.fileList, filtered, (file) => {
    const item = createStackItem(file.name || "未命名文件", [
      `${formatFileSize(file.size)} · ${formatTime(file.uploadedAt)}`,
      file.relativePath && file.relativePath !== file.name ? `路径：${file.relativePath}` : "",
      file.uploadedBy ? `上传：${file.uploadedBy}` : "本机暂存",
    ]);
    item.dataset.fileId = file.id || "";
    item.prepend(createHostFileSelectControl(file));
    const actions = document.createElement("div");
    actions.className = "device-actions file-card-actions";
    const download = document.createElement("a");
    download.className = "primary-button file-download-button";
    download.href = file.downloadUrl || `/api/files/download?id=${encodeURIComponent(file.id || "")}`;
    download.target = "_blank";
    download.rel = "noreferrer";
    download.textContent = "下载";
    download.addEventListener("click", async (event) => {
      event.preventDefault();
      if (download.getAttribute("aria-busy") === "true") return;
      download.setAttribute("aria-busy", "true");
      try {
        const response = await fetch(download.href, { headers: hostAuthHeaders() });
        if (!response.ok) throw new Error(await hostResponseErrorMessage(response, "下载失败，请检查连接"));
        saveHostBlobDownload(await response.blob(), file.name || "下载文件");
      } catch (error) {
        hostUI.hostMetaValue.textContent = error.message;
      } finally {
        download.removeAttribute("aria-busy");
      }
    });
    actions.appendChild(download);
    const copyLink = document.createElement("button");
    copyLink.type = "button";
    copyLink.className = "action-button";
    copyLink.textContent = "复制链接";
    copyLink.addEventListener("click", () => copyHostFileDownloadLink(file));
    actions.appendChild(copyLink);
    if (hostFileCastable(file)) {
      const cast = document.createElement("button");
      cast.type = "button";
      cast.className = "action-button action-strong";
      cast.textContent = "投屏";
      cast.addEventListener("click", () => castHostFile(file));
      actions.appendChild(cast);
      const queue = document.createElement("button");
      queue.type = "button";
      queue.className = "action-button";
      queue.textContent = "接着播";
      queue.addEventListener("click", () => queueHostFile(file, "next"));
      actions.appendChild(queue);
      const queueEnd = document.createElement("button");
      queueEnd.type = "button";
      queueEnd.className = "action-button";
      queueEnd.textContent = "队尾";
      queueEnd.addEventListener("click", () => queueHostFile(file, "end"));
      actions.appendChild(queueEnd);
      const favorite = document.createElement("button");
      favorite.type = "button";
      favorite.className = "action-button";
      favorite.textContent = hostFileIsFavorited(file) ? "已收藏" : "收藏";
      favorite.disabled = hostFileIsFavorited(file);
      favorite.addEventListener("click", () => favoriteHostFile(file));
      actions.appendChild(favorite);
    }
    const rename = document.createElement("button");
    rename.type = "button";
    rename.className = "action-button";
    rename.textContent = "重命名";
    rename.addEventListener("click", () => enterHostFileRename(item, file));
    actions.appendChild(rename);
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "action-button action-danger";
    remove.textContent = "删除";
    remove.addEventListener("click", () => deleteHostFile(file));
    actions.appendChild(remove);
    item.appendChild(actions);
    return item;
  }, files.length ? "没有匹配文件" : "暂无传输文件");
}

function pruneHostSelectedFileIDs(files) {
  const existing = new Set((files || []).map((file) => file.id).filter(Boolean));
  [...hostSelectedFileIDs].forEach((id) => {
    if (!existing.has(id)) {
      hostSelectedFileIDs.delete(id);
    }
  });
}

function renderHostFileSelectionState(visibleFiles = currentVisibleHostFiles()) {
  const selectedCount = hostSelectedFileIDs.size;
  const selectedFiles = selectedHostFiles(visibleFiles);
  const selectedCastableCount = selectedFiles.filter(hostFileCastable).length;
  const selectedFavoriteableCount = selectedFiles.filter((file) => hostFileCastable(file) && !hostFileIsFavorited(file)).length;
  const visibleSelectable = (visibleFiles || []).map((file) => file.id).filter(Boolean);
  const visibleUnselected = visibleSelectable.filter((id) => !hostSelectedFileIDs.has(id));
  if (hostUI.fileSelectVisibleButton) {
    hostUI.fileSelectVisibleButton.disabled = visibleUnselected.length === 0;
    hostUI.fileSelectVisibleButton.textContent = visibleSelectable.length > 0 && visibleUnselected.length === 0 ? "已全选" : "全选当前";
  }
  if (hostUI.fileClearSelectionButton) {
    hostUI.fileClearSelectionButton.disabled = selectedCount === 0;
  }
  if (hostUI.fileCastSelectedButton) {
    hostUI.fileCastSelectedButton.disabled = selectedCastableCount === 0;
    hostUI.fileCastSelectedButton.textContent = selectedCastableCount > 0 ? `投屏选中 ${selectedCastableCount}` : "投屏选中";
  }
  if (hostUI.fileQueueSelectedButton) {
    hostUI.fileQueueSelectedButton.disabled = selectedCastableCount === 0;
    hostUI.fileQueueSelectedButton.textContent = selectedCastableCount > 0 ? `待播选中 ${selectedCastableCount}` : "待播选中";
  }
  if (hostUI.fileFavoriteSelectedButton) {
    hostUI.fileFavoriteSelectedButton.disabled = selectedFavoriteableCount === 0;
    hostUI.fileFavoriteSelectedButton.textContent = selectedFavoriteableCount > 0 ? `收藏选中 ${selectedFavoriteableCount}` : "收藏选中";
  }
  if (hostUI.fileCopySelectedLinksButton) {
    hostUI.fileCopySelectedLinksButton.disabled = selectedCount === 0;
    hostUI.fileCopySelectedLinksButton.textContent = selectedCount > 0 ? `复制链接 ${selectedCount}` : "复制选中链接";
  }
  if (hostUI.fileMoveSelectedButton) {
    hostUI.fileMoveSelectedButton.disabled = selectedCount === 0;
    hostUI.fileMoveSelectedButton.textContent = selectedCount > 0 ? `移动选中 ${selectedCount}` : "移动选中";
  }
  if (hostUI.fileDownloadSelectedButton) {
    hostUI.fileDownloadSelectedButton.disabled = selectedCount === 0;
    hostUI.fileDownloadSelectedButton.textContent = selectedCount > 0 ? `下载选中 ${selectedCount}` : "下载选中";
  }
  if (hostUI.fileDeleteSelectedButton) {
    hostUI.fileDeleteSelectedButton.disabled = selectedCount === 0;
    hostUI.fileDeleteSelectedButton.textContent = selectedCount > 0 ? `删除选中 ${selectedCount}` : "删除选中";
  }
}

function currentVisibleHostFiles() {
  return sortHostFiles(filterHostFiles(lastHostInfo?.files || []), hostUI.fileSortSelect?.value || "newest");
}

function selectVisibleHostFiles() {
  const ids = currentVisibleHostFiles().map((file) => file.id).filter(Boolean);
  if (!ids.length) {
    hostUI.hostMetaValue.textContent = "当前没有可选择的文件";
    return;
  }
  ids.forEach((id) => hostSelectedFileIDs.add(id));
  hostUI.hostMetaValue.textContent = `已选择当前 ${ids.length} 个文件`;
  renderHostFiles(lastHostInfo?.files || []);
}

function clearHostFileSelection() {
  if (!hostSelectedFileIDs.size) {
    return;
  }
  hostSelectedFileIDs.clear();
  hostUI.hostMetaValue.textContent = "已取消选择";
  renderHostFiles(lastHostInfo?.files || []);
}

async function copySelectedHostFileLinks() {
  const files = selectedHostFiles();
  if (!files.length) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return;
  }
  const links = files.map((file) => hostFileDownloadURL(file)).join("\n");
  await copyHostText(links, hostUI.hostMetaValue, `已复制 ${files.length} 个下载链接`);
}

function selectedHostFileMoveDefault(files = selectedHostFiles()) {
  if (files.length) {
    const folders = new Set(files.map(hostFileFolderPath));
    if (folders.size === 1) {
      return [...folders][0] || "";
    }
  }
  return hostFileFolderPathFromFilter(hostUI.fileFolderFilter?.value || "all") || "";
}

function hostFileFolderFilterFromFolder(folder) {
  const path = String(folder || "").trim().replaceAll("\\", "/").split("/").filter(Boolean).join("/");
  return path ? `folder:${path}` : "root";
}

function selectedHostFiles(visibleFiles = currentVisibleHostFiles()) {
  const output = [];
  const seen = new Set();
  const pushSelected = (file) => {
    const id = file?.id;
    if (!id || seen.has(id) || !hostSelectedFileIDs.has(id)) {
      return;
    }
    seen.add(id);
    output.push(file);
  };
  (visibleFiles || []).forEach(pushSelected);
  (lastHostInfo?.files || []).forEach(pushSelected);
  return output;
}

function selectedHostCastableFiles(visibleFiles) {
  return selectedHostFiles(visibleFiles).filter(hostFileCastable);
}

function createHostFileSelectControl(file) {
  const label = document.createElement("label");
  label.className = "file-select-control";
  const input = document.createElement("input");
  input.type = "checkbox";
  input.disabled = !file.id;
  input.checked = hostSelectedFileIDs.has(file.id);
  input.setAttribute("aria-label", `选择 ${file.name || "未命名文件"}`);
  input.addEventListener("change", () => {
    if (input.checked) {
      hostSelectedFileIDs.add(file.id);
    } else {
      hostSelectedFileIDs.delete(file.id);
    }
    renderHostFiles(lastHostInfo?.files || []);
  });
  const text = document.createElement("span");
  text.textContent = "选择";
  label.append(input, text);
  return label;
}

function filterHostFiles(files) {
  const query = String(hostUI.fileSearchInput?.value || "").trim().toLowerCase();
  const type = String(hostUI.fileTypeFilter?.value || "all");
  const folder = String(hostUI.fileFolderFilter?.value || "all");
  return (files || []).filter((file) => {
    if (!hostFileMatchesType(file, type)) {
      return false;
    }
    if (!hostFileMatchesFolder(file, folder)) {
      return false;
    }
    if (!query) {
      return true;
    }
    return hostFileSearchValues(file).some((value) => String(value || "").toLowerCase().includes(query));
  });
}

function renderHostFileFolderOptions(files) {
  if (!hostUI.fileFolderFilter) {
    return;
  }
  const options = hostFileFolderFilterOptions(files);
  const current = hostUI.fileFolderFilter.value || "all";
  const selected = current === "all" || options.some((option) => option.value === current) ? current : "all";
  const optionElements = [new Option("全部目录", "all")];
  options.forEach((option) => {
    optionElements.push(new Option(option.label, option.value));
  });
  hostUI.fileFolderFilter.replaceChildren(...optionElements);
  hostUI.fileFolderFilter.value = selected;
  hostUI.fileFolderFilter.disabled = options.length === 0;
}

function renderHostFileFolderBrowser(files) {
  if (!hostUI.fileFolderTrail || !hostUI.fileFolderBrowser) {
    return;
  }
  const current = hostUI.fileFolderFilter?.value || "all";
  const folders = hostFileFolderBrowserEntries(files, current);
  hostUI.fileFolderTrail.replaceChildren(...hostFileFolderTrailItems(current).map((item) => createHostFileFolderButton(item, "file-folder-crumb", item.value === current)));
  if (!folders.length) {
    hostUI.fileFolderBrowser.replaceChildren(createHostFileFolderEmpty(current === "all" ? "暂无目录" : "没有子目录"));
    return;
  }
  hostUI.fileFolderBrowser.replaceChildren(...folders.map((item) => createHostFileFolderButton(item, "file-folder-chip", item.value === current)));
}

function createHostFileFolderButton(item, className, active = false) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = className;
  button.classList.toggle("is-active", active);
  button.disabled = active;
  const label = document.createElement("span");
  label.textContent = item.label;
  button.appendChild(label);
  if (Number.isFinite(item.count)) {
    const count = document.createElement("span");
    count.className = "file-folder-count";
    count.textContent = String(item.count);
    button.appendChild(count);
  }
  button.addEventListener("click", () => selectHostFileFolderFilter(item.value));
  return button;
}

function createHostFileFolderEmpty(text) {
  const item = document.createElement("span");
  item.className = "inline-note";
  item.textContent = text;
  return item;
}

function selectHostFileFolderFilter(value) {
  if (hostUI.fileFolderFilter) {
    hostUI.fileFolderFilter.value = value || "all";
  }
  renderHostFiles(lastHostInfo?.files || []);
}

function hostFileFolderTrailItems(filter) {
  const folder = hostFileFolderPathFromFilter(filter);
  const items = [{ label: "全部", value: "all" }];
  if (folder === null) {
    return items;
  }
  if (folder === "") {
    items.push({ label: "根目录", value: "root" });
    return items;
  }
  const segments = folder.split("/").filter(Boolean);
  segments.forEach((segment, index) => {
    const path = segments.slice(0, index + 1).join("/");
    items.push({ label: segment, value: `folder:${path}` });
  });
  return items;
}

function hostFileFolderBrowserEntries(files, filter) {
  const current = hostFileFolderPathFromFilter(filter);
  const entries = new Map();
  let rootCount = 0;
  (files || []).forEach((file) => {
    const folder = hostFileFolderPath(file);
    if (!folder) {
      rootCount += 1;
    }
    const child = hostFileFolderDirectChild(folder, current);
    if (!child) {
      return;
    }
    entries.set(child, (entries.get(child) || 0) + 1);
  });
  const output = [...entries.entries()].map(([folder, count]) => ({
    value: `folder:${folder}`,
    label: folder.split("/").pop() || folder,
    folder,
    count,
  }));
  if ((current === null || current === "") && rootCount > 0) {
    output.unshift({ value: "root", label: "根目录", folder: "", count: rootCount });
  }
  return output.sort((a, b) => {
    if (a.value === "root") {
      return -1;
    }
    if (b.value === "root") {
      return 1;
    }
    return a.folder.localeCompare(b.folder, "zh-Hans", { numeric: true, sensitivity: "base" });
  });
}

function hostFileFolderDirectChild(folder, current) {
  if (!folder) {
    return "";
  }
  const normalized = folder.split("/").filter(Boolean).join("/");
  if (current === null || current === "") {
    return normalized.split("/")[0] || "";
  }
  if (normalized === current) {
    return "";
  }
  if (!normalized.startsWith(`${current}/`)) {
    return "";
  }
  const next = normalized.slice(current.length + 1).split("/")[0];
  return next ? `${current}/${next}` : "";
}

function hostFileFolderPathFromFilter(filter) {
  if (!filter || filter === "all") {
    return null;
  }
  if (filter === "root") {
    return "";
  }
  return filter.startsWith("folder:") ? filter.slice("folder:".length) : null;
}

function hostFileFolderFilterOptions(files) {
  const counts = new Map();
  (files || []).forEach((file) => {
    const folder = hostFileFolderPath(file);
    counts.set(folder, (counts.get(folder) || 0) + 1);
  });
  return [...counts.entries()]
    .map(([folder, count]) => ({
      value: folder ? `folder:${folder}` : "root",
      folder,
      label: folder ? `${folder}（${count}）` : `根目录（${count}）`,
    }))
    .sort((a, b) => {
      if (a.value === "root") {
        return -1;
      }
      if (b.value === "root") {
        return 1;
      }
      return a.folder.localeCompare(b.folder, "zh-Hans", { numeric: true, sensitivity: "base" });
    });
}

function hostFileMatchesFolder(file, folderFilter) {
  if (!folderFilter || folderFilter === "all") {
    return true;
  }
  const folder = hostFileFolderPath(file);
  if (folderFilter === "root") {
    return folder === "";
  }
  if (!folderFilter.startsWith("folder:")) {
    return true;
  }
  const target = folderFilter.slice("folder:".length);
  return folder === target || folder.startsWith(`${target}/`);
}

function hostFileFolderPath(file) {
  const relative = String(file?.relativePath || "").trim().replaceAll("\\", "/");
  const name = String(file?.name || "").trim();
  if (!relative || relative === name) {
    return "";
  }
  const normalized = relative.split("/").filter(Boolean).join("/");
  const index = normalized.lastIndexOf("/");
  if (index <= 0) {
    return "";
  }
  return normalized.slice(0, index);
}

function sortHostFiles(files, order) {
  return [...(files || [])].sort((a, b) => compareHostFiles(a, b, order));
}

function compareHostFiles(a, b, order) {
  switch (order) {
    case "oldest":
      return compareHostFileTime(a, b) || compareHostFileName(a, b);
    case "name":
      return compareHostFileName(a, b) || compareHostFileTime(b, a);
    case "size":
      return Number(b?.size || 0) - Number(a?.size || 0) || compareHostFileName(a, b);
    case "newest":
    default:
      return compareHostFileTime(b, a) || compareHostFileName(a, b);
  }
}

function compareHostFileTime(a, b) {
  return (Date.parse(a?.uploadedAt || "") || 0) - (Date.parse(b?.uploadedAt || "") || 0);
}

function compareHostFileName(a, b) {
  return String(a?.relativePath || a?.name || a?.id || "").localeCompare(String(b?.relativePath || b?.name || b?.id || ""), "zh-Hans", { numeric: true, sensitivity: "base" });
}

function hostFileSearchValues(file) {
  return [
    file?.name,
    file?.relativePath,
    file?.uploadedBy,
    file?.contentType,
    file?.id,
  ];
}

function hostFileMediaKind(file) {
  const type = String(file?.contentType || "").toLowerCase();
  if (type.startsWith("video/")) {
    return "video";
  }
  if (type.startsWith("audio/")) {
    return "audio";
  }
  const ext = String(file?.name || "").split(".").pop()?.toLowerCase() || "";
  if (HOST_VIDEO_FILE_EXTENSIONS.has(ext)) {
    return "video";
  }
  if (HOST_AUDIO_FILE_EXTENSIONS.has(ext)) {
    return "audio";
  }
  return "other";
}

function hostFileMatchesType(file, type) {
  if (!type || type === "all") {
    return true;
  }
  const kind = hostFileMediaKind(file);
  if (type === "other") {
    return kind === "other";
  }
  return kind === type;
}

function hostFileStreamURL(file) {
  const raw = file?.streamUrl || "";
  if (!raw) {
    return "";
  }
  return new URL(raw, window.location.href).toString();
}

function hostFileCastable(file) {
  return Boolean(file?.castable && hostFileStreamURL(file));
}

function hostFileCastPayload(file) {
  const url = hostFileStreamURL(file);
  if (!url) {
    return null;
  }
  return {
    url,
    title: file.name || "本地媒体",
    source: "本地文件",
    mode: "media",
  };
}

function hostNormalizeCastURL(value) {
  const raw = String(value || "").trim();
  if (!raw) {
    return "";
  }
  try {
    return new URL(raw, window.location.href).toString();
  } catch {
    return raw;
  }
}

function hostFileIsFavorited(file) {
  const url = hostNormalizeCastURL(hostFileStreamURL(file));
  if (!url) {
    return false;
  }
  return (lastHostInfo?.castFavorites || []).some((item) => hostNormalizeCastURL(item.url) === url);
}

async function hostStartCastPayload(payload) {
  await hostRequest("/api/cast/start", {
    method: "POST",
    body: payload,
  });
}

async function hostQueueCastPayload(payload, queuePosition = "end") {
  await hostRequest("/api/cast/queue", {
    method: "POST",
    body: { ...payload, queuePosition },
  });
}

async function hostSaveCastFavoritePayload(payload) {
  await hostRequest("/api/cast/favorites/save", {
    method: "POST",
    body: payload,
  });
}

async function castHostFile(file) {
  const payload = hostFileCastPayload(file);
  if (!payload) {
    hostUI.hostMetaValue.textContent = "文件不能投屏";
    return false;
  }
  try {
    await hostStartCastPayload(payload);
    hostUI.hostMetaValue.textContent = "已投屏文件";
    await refreshHostInfo();
    return true;
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "投屏失败";
    return false;
  }
}

async function queueHostFile(file, queuePosition = "end") {
  const payload = hostFileCastPayload(file);
  if (!payload) {
    hostUI.hostMetaValue.textContent = "文件不能加入待播";
    return false;
  }
  try {
    await hostQueueCastPayload(payload, queuePosition);
    hostUI.hostMetaValue.textContent = queuePosition === "next" ? "文件会在当前内容后播放" : "文件已加到队尾";
    await refreshHostInfo();
    return true;
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "加入待播失败";
    return false;
  }
}

async function favoriteHostFile(file) {
  const payload = hostFileCastPayload(file);
  if (!payload) {
    hostUI.hostMetaValue.textContent = "文件不能收藏";
    return false;
  }
  try {
    await hostSaveCastFavoritePayload(payload);
    hostUI.hostMetaValue.textContent = "已收藏本地媒体";
    await refreshHostInfo();
    return true;
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "收藏失败";
    return false;
  }
}

async function castSelectedHostFiles() {
  if (!hostSelectedFileIDs.size) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return false;
  }
  const files = selectedHostCastableFiles();
  if (!files.length) {
    hostUI.hostMetaValue.textContent = "选中文件里没有可投屏的音视频";
    return false;
  }
  if (hostUI.fileCastSelectedButton) {
    hostUI.fileCastSelectedButton.disabled = true;
  }
  if (hostUI.fileQueueSelectedButton) {
    hostUI.fileQueueSelectedButton.disabled = true;
  }
  const [first, ...rest] = files;
  try {
    await hostStartCastPayload(hostFileCastPayload(first));
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "投屏失败";
    renderHostFileSelectionState();
    return false;
  }
  let queued = 0;
  let failed = 0;
  for (const file of rest) {
    const payload = hostFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await hostQueueCastPayload(payload);
      queued += 1;
    } catch {
      failed += 1;
    }
  }
  hostUI.hostMetaValue.textContent = rest.length
    ? (failed ? `已投屏 1 个，${queued} 个加入待播，${failed} 个失败` : `已投屏 1 个，${queued} 个加入待播`)
    : "已投屏选中文件";
  await refreshHostInfo();
  return true;
}

async function queueSelectedHostFiles() {
  if (!hostSelectedFileIDs.size) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return false;
  }
  const files = selectedHostCastableFiles();
  if (!files.length) {
    hostUI.hostMetaValue.textContent = "选中文件里没有可待播的音视频";
    return false;
  }
  if (hostUI.fileQueueSelectedButton) {
    hostUI.fileQueueSelectedButton.disabled = true;
  }
  let queued = 0;
  let failed = 0;
  for (const file of files) {
    const payload = hostFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await hostQueueCastPayload(payload);
      queued += 1;
    } catch {
      failed += 1;
    }
  }
  hostUI.hostMetaValue.textContent = queued
    ? (failed ? `已把 ${queued} 个文件加入待播，${failed} 个失败` : `已把 ${queued} 个文件加入待播`)
    : (failed ? `待播失败 ${failed} 个文件` : "没有文件加入待播");
  await refreshHostInfo();
  return queued > 0;
}

async function favoriteSelectedHostFiles() {
  if (!hostSelectedFileIDs.size) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return false;
  }
  const castable = selectedHostCastableFiles();
  if (!castable.length) {
    hostUI.hostMetaValue.textContent = "选中文件里没有可收藏的音视频";
    return false;
  }
  const files = castable.filter((file) => !hostFileIsFavorited(file));
  if (!files.length) {
    hostUI.hostMetaValue.textContent = "选中音视频已在收藏中";
    return false;
  }
  if (hostUI.fileFavoriteSelectedButton) {
    hostUI.fileFavoriteSelectedButton.disabled = true;
  }
  let saved = 0;
  let failed = 0;
  for (const file of files) {
    const payload = hostFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await hostSaveCastFavoritePayload(payload);
      saved += 1;
    } catch {
      failed += 1;
    }
  }
  hostUI.hostMetaValue.textContent = saved
    ? (failed ? `已收藏 ${saved} 个文件，${failed} 个失败` : `已收藏 ${saved} 个文件`)
    : (failed ? `收藏失败 ${failed} 个文件` : "没有文件被收藏");
  await refreshHostInfo();
  return saved > 0;
}

function enterHostFileRename(item, file) {
  if (!item || item.dataset.renaming === "1") {
    return;
  }
  const heading = item.querySelector("strong");
  if (!heading) {
    return;
  }
  const form = document.createElement("form");
  form.className = "file-rename-form";
  const input = document.createElement("input");
  input.type = "text";
  input.name = "fileName";
  input.autocomplete = "off";
  input.maxLength = 120;
  input.value = file.name || "";
  const save = document.createElement("button");
  save.type = "submit";
  save.className = "primary-button";
  save.textContent = "保存";
  const cancel = document.createElement("button");
  cancel.type = "button";
  cancel.className = "action-button";
  cancel.textContent = "取消";
  form.append(input, save, cancel);
  const restore = () => {
    item.dataset.renaming = "";
    form.replaceWith(heading);
  };
  cancel.addEventListener("click", restore);
  input.addEventListener("keydown", (event) => {
    if (event.key === "Escape") {
      event.preventDefault();
      restore();
    }
  });
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const name = input.value.trim();
    if (!name) {
      hostUI.hostMetaValue.textContent = "文件名不能为空";
      input.focus();
      return;
    }
    if (name === String(file.name || "").trim()) {
      restore();
      return;
    }
    save.disabled = true;
    cancel.disabled = true;
    input.disabled = true;
    try {
      await renameHostFile(file, name);
    } catch (error) {
      hostUI.hostMetaValue.textContent = error.message || "文件重命名失败";
      save.disabled = false;
      cancel.disabled = false;
      input.disabled = false;
      input.focus();
    }
  });
  item.dataset.renaming = "1";
  heading.replaceWith(form);
  requestAnimationFrame(() => {
    input.focus();
    input.select();
  });
}

async function renameHostFile(file, name) {
  await hostRequest("/api/files/rename", {
    method: "POST",
    body: { id: file.id, name },
  });
  await refreshHostInfo();
}

async function deleteHostFile(file) {
  if (!window.confirm(`确认删除“${file.name || "未命名文件"}”？`)) {
    return;
  }
  await hostRequest("/api/files/delete", {
    method: "POST",
    body: { id: file.id },
  });
  await refreshHostInfo();
}

async function deleteSelectedHostFiles() {
  const ids = [...hostSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return;
  }
  if (!window.confirm(`确认删除 ${ids.length} 个已上传文件？`)) {
    return;
  }
  hostUI.fileDeleteSelectedButton.disabled = true;
  try {
    const result = await hostRequest("/api/files/delete-batch", {
      method: "POST",
      body: { ids },
    });
    hostSelectedFileIDs.clear();
    hostUI.hostMetaValue.textContent = result.count ? `已删除 ${result.count} 个文件` : "没有文件被删除";
    await refreshHostInfo();
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "批量删除失败";
    renderHostFileSelectionState();
  }
}

async function downloadSelectedHostFiles() {
  const ids = [...hostSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return;
  }
  hostUI.fileDownloadSelectedButton.disabled = true;
  try {
    const response = await fetch("/api/files/download-batch", {
      method: "POST",
      headers: {
        ...hostAuthHeaders(),
        Accept: "application/zip",
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ ids }),
    });
    if (!response.ok) {
      throw new Error(await hostResponseErrorMessage(response, "打包下载失败"));
    }
    const blob = await response.blob();
    saveHostBlobDownload(blob, hostResponseFilename(response) || "caatv-files.zip");
    hostUI.hostMetaValue.textContent = `已打包 ${ids.length} 个文件`;
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "打包下载失败";
  } finally {
    renderHostFileSelectionState();
  }
}

async function moveSelectedHostFiles() {
  const ids = [...hostSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    hostUI.hostMetaValue.textContent = "请先选择文件";
    return;
  }
  const folder = window.prompt("目标目录（留空表示根目录）", selectedHostFileMoveDefault());
  if (folder === null) {
    return;
  }
  hostUI.fileMoveSelectedButton.disabled = true;
  try {
    const result = await hostRequest("/api/files/move-batch", {
      method: "POST",
      body: { ids, folder },
    });
    hostSelectedFileIDs.clear();
    if (hostUI.fileFolderFilter) {
      hostUI.fileFolderFilter.value = hostFileFolderFilterFromFolder(result.folder);
    }
    hostUI.hostMetaValue.textContent = result.count ? `已移动 ${result.count} 个文件` : "没有文件被移动";
    await refreshHostInfo();
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "移动文件失败";
    renderHostFileSelectionState();
  }
}

async function copyHostFileDownloadLink(file) {
  await copyHostText(hostFileDownloadURL(file), hostUI.hostMetaValue, "文件下载链接已复制");
}

function hostFileDownloadURL(file) {
  const raw = file?.downloadUrl || `/api/files/download?id=${encodeURIComponent(file?.id || "")}`;
  return new URL(raw, window.location.href).toString();
}

async function hostResponseErrorMessage(response, fallback) {
  const contentType = response.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    try {
      const data = await response.json();
      return data.error || fallback;
    } catch {
      return fallback;
    }
  }
  return fallback;
}

function hostResponseFilename(response) {
  const disposition = response.headers.get("content-disposition") || "";
  const encoded = disposition.match(/filename\*=UTF-8''([^;]+)/i);
  if (encoded?.[1]) {
    try {
      return decodeURIComponent(encoded[1]);
    } catch {
      return encoded[1];
    }
  }
  const quoted = disposition.match(/filename="([^"]+)"/i);
  return quoted?.[1] || "";
}

function saveHostBlobDownload(blob, filename) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "caatv-files.zip";
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

async function clearHostFiles() {
  const count = Number(lastHostInfo?.files?.length || 0);
  if (!count) {
    hostUI.hostMetaValue.textContent = "暂无可清空的文件";
    return;
  }
  if (!window.confirm(`确认删除 ${count} 个已上传文件？`)) {
    return;
  }
  hostUI.fileClearButton.disabled = true;
  try {
    const result = await hostRequest("/api/files/clear", { method: "POST" });
    hostSelectedFileIDs.clear();
    hostUI.hostMetaValue.textContent = result.count ? `已清空 ${result.count} 个文件` : "文件已清空";
    await refreshHostInfo();
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message || "文件清空失败";
    hostUI.fileClearButton.disabled = false;
  }
}

async function refreshHostPreview() {
  if (!hostUI.previewImage || !hostUI.previewStatus) {
    return;
  }
  updateHostPreviewControls();
  const url = new URL("/api/preview", window.location.href);
  if (hostPreviewDisplayID) {
    url.searchParams.set("display", hostPreviewDisplayID);
  }
  url.searchParams.set("ts", String(Date.now()));
  const display = selectedHostPreviewDisplay();
  hostUI.previewStatus.textContent = display ? `刷新 ${displayCodeLabel(display)} 中` : "预览刷新中";
  hostUI.previewImage.onload = () => {
    const refreshedAt = new Date().toLocaleTimeString("zh-CN", { hour12: false });
    hostUI.previewStatus.textContent = display ? `${displayCodeLabel(display)} · ${refreshedAt}` : refreshedAt;
  };
  hostUI.previewImage.onerror = () => {
    hostUI.previewStatus.textContent = "预览失败";
  };
  try {
    const response = await fetch(`${url.pathname}${url.search}`, { headers: hostAuthHeaders() });
    if (!response.ok) throw new Error("预览失败，请检查连接与配对状态");
    const oldURL = hostUI.previewImage.src;
    hostUI.previewImage.src = URL.createObjectURL(await response.blob());
    if (oldURL.startsWith("blob:")) URL.revokeObjectURL(oldURL);
  } catch (error) {
    hostUI.previewStatus.textContent = error.message;
  }
}

function renderHostWake(targets, adapters, deviceName) {
  renderStack(hostUI.wakeTargetList, targets, (target) => {
    const item = createStackItem(target.name || "未命名目标", [
      `${target.mac || "-"} · ${target.broadcast || "255.255.255.255"}:${target.port || 9}`,
      target.lastUsedAt ? `最近唤醒：${formatTime(target.lastUsedAt)}` : "尚未发送唤醒包",
    ]);
    const actions = document.createElement("div");
    actions.className = "device-actions";
    const wake = document.createElement("button");
    wake.type = "button";
    wake.className = "primary-button";
    wake.textContent = "发送唤醒";
    wake.addEventListener("click", () => sendHostWakeTarget(target));
    actions.appendChild(wake);
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "action-button action-danger";
    remove.textContent = "删除";
    remove.addEventListener("click", () => deleteHostWakeTarget(target));
    actions.appendChild(remove);
    item.appendChild(actions);
    return item;
  }, "暂无唤醒目标");

  renderStack(hostUI.wakeAdapterList, adapters, (adapter) => {
    const item = createStackItem(adapter.name || "本机网卡", [
      `${adapter.mac || "-"} · ${adapter.address || "-"}`,
      `广播地址：${adapter.broadcast || "255.255.255.255"}`,
    ]);
    item.classList.add("host-wake-adapter-item");
    const actions = document.createElement("div");
    actions.className = "device-actions wake-adapter-actions";
    const fill = document.createElement("button");
    fill.type = "button";
    fill.className = "action-button";
    fill.textContent = "填入";
    fill.addEventListener("click", () => fillHostWakeFromAdapter(adapter, deviceName));
    actions.appendChild(fill);

    const save = document.createElement("button");
    save.type = "button";
    save.className = "primary-button";
    save.textContent = "保存";
    save.addEventListener("click", () => saveHostWakeTargetFromAdapter(adapter, deviceName, save));
    actions.appendChild(save);

    const copy = document.createElement("button");
    copy.type = "button";
    copy.className = "action-button";
    copy.textContent = "复制";
    copy.addEventListener("click", () => copyHostWakeAdapterInfo(adapter, deviceName));
    actions.appendChild(copy);
    item.appendChild(actions);
    return item;
  }, "未读取到可用于唤醒的本机网卡");
}

function fillHostWakeFromAdapter(adapter, deviceName) {
  const payload = hostWakePayloadFromAdapter(adapter, deviceName);
  hostUI.wakeNameInput.value = payload.name;
  hostUI.wakeMacInput.value = payload.mac;
  hostUI.wakeBroadcastInput.value = payload.broadcast;
  hostUI.wakePortInput.value = String(payload.port);
}

function hostWakePayloadFromAdapter(adapter, deviceName) {
  return {
    name: `${deviceName || "CAATV"} ${adapter.name || "网卡"}`.slice(0, 36),
    mac: adapter.mac || "",
    broadcast: adapter.broadcast || "255.255.255.255",
    port: 9,
  };
}

async function saveHostWakeTargetFromAdapter(adapter, deviceName, sourceElement) {
  const payload = hostWakePayloadFromAdapter(adapter, deviceName);
  if (!payload.mac) {
    hostUI.hostMetaValue.textContent = "网卡缺少 MAC 地址";
    return;
  }
  sourceElement.disabled = true;
  try {
    await hostRequest("/api/wake/targets", {
      method: "POST",
      body: payload,
    });
    await refreshHostInfo();
  } finally {
    sourceElement.disabled = false;
  }
}

async function copyHostWakeAdapterInfo(adapter, deviceName) {
  const payload = hostWakePayloadFromAdapter(adapter, deviceName);
  const text = [
    "CAATV Wake-on-LAN",
    `Name: ${payload.name || "-"}`,
    `MAC: ${payload.mac || "-"}`,
    `Broadcast: ${payload.broadcast || "255.255.255.255"}`,
    `Port: ${payload.port || 9}`,
    lastHostInfo?.primaryURL ? `Host: ${lastHostInfo.primaryURL}` : "",
  ].filter(Boolean).join("\n");
  await copyHostText(text, hostUI.hostMetaValue, "唤醒信息已复制");
}

async function saveHostWakeTarget() {
  hostUI.wakeSaveButton.disabled = true;
  try {
    await hostRequest("/api/wake/targets", {
      method: "POST",
      body: hostWakeFormPayload(),
    });
    clearHostWakeForm();
    await refreshHostInfo();
  } finally {
    hostUI.wakeSaveButton.disabled = false;
  }
}

async function sendHostWakeTarget(target) {
  await hostRequest("/api/wake/send", {
    method: "POST",
    body: { targetId: target.id },
  });
  await refreshHostInfo();
}

async function deleteHostWakeTarget(target) {
  if (!window.confirm(`确认删除“${target.name || "未命名目标"}”？`)) {
    return;
  }
  await hostRequest("/api/wake/targets/delete", {
    method: "POST",
    body: { id: target.id },
  });
  await refreshHostInfo();
}

function hostWakeFormPayload() {
  return {
    name: hostUI.wakeNameInput.value.trim(),
    mac: hostUI.wakeMacInput.value.trim(),
    broadcast: hostUI.wakeBroadcastInput.value.trim() || "255.255.255.255",
    port: Number.parseInt(hostUI.wakePortInput.value || "9", 10),
  };
}

function clearHostWakeForm() {
  hostUI.wakeNameInput.value = "";
  hostUI.wakeMacInput.value = "";
  hostUI.wakeBroadcastInput.value = "255.255.255.255";
  hostUI.wakePortInput.value = "9";
}

function renderDiscovery(container, discovery) {
  const status = discovery?.status || "Bonjour 状态未知";
  const devices = discovery?.devices || [];
  if (!devices.length) {
    renderStack(container, [], () => null, status);
    return;
  }
  renderStack(container, devices, (device) => {
    return createStackItem(device.name || "CAATV Host", [
      device.primaryURL || `${device.hostname || device.address || "-"}:${device.port || "-"}`,
      `来源：${device.source || "Bonjour"} · 最近发现：${formatTime(device.lastSeen)}`,
    ]);
  }, status);
}

function renderURLList(urls) {
  hostUI.urlList.replaceChildren(...urls.map((item) => {
    const link = document.createElement("a");
    link.href = item;
    link.target = "_blank";
    link.rel = "noreferrer";
    link.className = "ghost-link";
    link.textContent = item;
    return link;
  }));
}

function renderStack(container, items, builder, emptyText) {
  if (!items.length) {
    container.replaceChildren(createStackItem(emptyText, []));
    return;
  }
  container.replaceChildren(...items.map(builder));
}

function createStackItem(title, lines) {
  const element = document.createElement("div");
  element.className = "stack-item";

  const heading = document.createElement("strong");
  heading.textContent = title;
  element.appendChild(heading);

  lines.forEach((line) => {
    if (!line) return;
    const span = document.createElement("span");
    span.className = "inline-note";
    span.textContent = line;
    element.appendChild(span);
  });

  return element;
}

function formatTime(value) {
  if (!value) {
    return "刚刚";
  }
  try {
    return new Date(value).toLocaleString("zh-CN", {
      hour12: false,
      month: "2-digit",
      day: "2-digit",
      hour: "2-digit",
      minute: "2-digit",
      second: "2-digit",
    });
  } catch {
    return value;
  }
}

function formatFileSize(size) {
  const value = Number(size || 0);
  if (value >= 1024 * 1024) {
    return `${(value / 1024 / 1024).toFixed(value >= 10 * 1024 * 1024 ? 0 : 1)} MB`;
  }
  if (value >= 1024) {
    return `${(value / 1024).toFixed(value >= 10 * 1024 ? 0 : 1)} KB`;
  }
  return `${value} B`;
}

function hostAuthHeaders() {
  const token = localStorage.getItem("caatv.token");
  return token ? { "X-CAATV-Token": token } : {};
}

async function hostRequest(path, { method = "GET", body } = {}) {
  const headers = { Accept: "application/json", "X-CAATV-Client": "host", ...hostAuthHeaders() };
  if (path === "/api/host/action" && document.body.classList.contains("tool-page") && new URLSearchParams(location.search).get("from") !== "desktop") path = "/api/action";
  let payload;
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }

  const response = await fetch(path, {
    method,
    headers,
    body: payload,
  });

  const contentType = response.headers.get("content-type") || "";
  const data = contentType.includes("application/json") ? await response.json() : {};
  if (!response.ok) {
    throw new Error(data.error || (response.status === 403 ? "此操作仅能在接收器电脑上执行" : response.status === 401 ? "连接已过期，请返回更多并重新配对" : "请求失败"));
  }
  return data;
}
