const desktopUI = {};
let desktopShutdownTimer = 0;
let desktopPreviewDisplayID = "";
let desktopLastEventKey = "";
let desktopEventsPrimed = false;
let desktopOsdTimer = 0;
let desktopOsdVolume = 50;
let desktopOsdMuted = false;
let desktopLastDisplays = [];
let desktopLastDisplayError = "";
let desktopLastCast = {};
let desktopDisplayCapabilities = {};
let desktopLastInfo = null;
let desktopDiagnosticsRunning = false;
let desktopDiagnosticsHasRun = false;
let desktopSelectedFileIDs = new Set();
const DESKTOP_VIDEO_FILE_EXTENSIONS = new Set(["mp4", "m4v", "mov", "webm", "ogv", "mkv"]);
const DESKTOP_AUDIO_FILE_EXTENSIONS = new Set(["mp3", "m4a", "aac", "wav", "flac", "ogg"]);

const DESKTOP_LAUNCH_KIND_LABELS = {
  url: "网页",
  command: "命令",
};

const DESKTOP_LAUNCH_CATEGORY_LABELS = {
  video: "视频",
  music: "音乐",
  game: "游戏",
  utility: "工具",
  browser: "浏览器",
};

const DESKTOP_SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "本机动作", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "30 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "30 分钟重启", hint: "可取消", type: "system", action: "restart_schedule_1800", confirm: "确认 30 分钟后自动重启？" },
  { label: "取消定时", hint: "shutdown /a", type: "system", action: "shutdown_cancel" },
  { label: "亮度 25%", hint: "显示器亮度", type: "system", action: "brightness_set_25" },
  { label: "亮度 50%", hint: "显示器亮度", type: "system", action: "brightness_set_50" },
  { label: "亮度 75%", hint: "显示器亮度", type: "system", action: "brightness_set_75" },
  { label: "亮度 100%", hint: "显示器亮度", type: "system", action: "brightness_set_100" },
  { label: "显示设置", hint: "Windows", type: "system", action: "display_settings" },
  { label: "扩展屏幕", hint: "显示模式", type: "system", action: "display_mode_extend" },
  { label: "复制屏幕", hint: "显示模式", type: "system", action: "display_mode_clone" },
  { label: "仅电脑屏幕", hint: "显示模式", type: "system", action: "display_mode_internal" },
  { label: "仅第二屏", hint: "显示模式", type: "system", action: "display_mode_external" },
  { label: "最大化窗口", hint: "当前应用", type: "system", action: "window_maximize" },
  { label: "屏幕关闭", hint: "显示器电源", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", type: "system", action: "display_on" },
];

document.addEventListener("DOMContentLoaded", () => {
  cacheDesktopUI();
  bindDesktopEvents();
  renderDesktopSystemGrid();
  refreshDesktopInfo();
  refreshDesktopEvents();
  refreshDesktopCastRoute();
  window.setInterval(refreshDesktopInfo, 4000);
  window.setInterval(refreshDesktopEvents, 1200);
  window.setInterval(refreshDesktopCastRoute, 900);
});

function cacheDesktopUI() {
  desktopUI.refreshButton = document.getElementById("desktopRefreshButton");
  desktopUI.pairCodeValue = document.getElementById("desktopPairCodeValue");
  desktopUI.pairUrlValue = document.getElementById("desktopPairUrlValue");
  desktopUI.qrImage = document.getElementById("desktopQrImage");
  desktopUI.controllerValue = document.getElementById("desktopControllerValue");
  desktopUI.metaValue = document.getElementById("desktopMetaValue");
  desktopUI.takeoverCard = document.getElementById("desktopTakeoverRequestCard");
  desktopUI.takeoverRequester = document.getElementById("desktopTakeoverRequester");
  desktopUI.takeoverMeta = document.getElementById("desktopTakeoverMeta");
  desktopUI.approveTakeoverButton = document.getElementById("desktopApproveTakeoverButton");
  desktopUI.rejectTakeoverButton = document.getElementById("desktopRejectTakeoverButton");
  desktopUI.urlList = document.getElementById("desktopUrlList");
  desktopUI.tvGrid = document.getElementById("desktopTvGrid");
  desktopUI.launchGrid = document.getElementById("desktopLaunchGrid");
  desktopUI.macroGrid = document.getElementById("desktopMacroGrid");
  desktopUI.fileList = document.getElementById("desktopFileList");
  desktopUI.fileSearchInput = document.getElementById("desktopFileSearchInput");
  desktopUI.fileTypeFilter = document.getElementById("desktopFileTypeFilter");
  desktopUI.fileFolderFilter = document.getElementById("desktopFileFolderFilter");
  desktopUI.fileFolderTrail = document.getElementById("desktopFileFolderTrail");
  desktopUI.fileFolderBrowser = document.getElementById("desktopFileFolderBrowser");
  desktopUI.fileSortSelect = document.getElementById("desktopFileSortSelect");
  desktopUI.fileSelectVisibleButton = document.getElementById("desktopFileSelectVisibleButton");
  desktopUI.fileClearSelectionButton = document.getElementById("desktopFileClearSelectionButton");
  desktopUI.fileCastSelectedButton = document.getElementById("desktopFileCastSelectedButton");
  desktopUI.fileQueueSelectedButton = document.getElementById("desktopFileQueueSelectedButton");
  desktopUI.fileFavoriteSelectedButton = document.getElementById("desktopFileFavoriteSelectedButton");
  desktopUI.fileCopySelectedLinksButton = document.getElementById("desktopFileCopySelectedLinksButton");
  desktopUI.fileMoveSelectedButton = document.getElementById("desktopFileMoveSelectedButton");
  desktopUI.fileDownloadSelectedButton = document.getElementById("desktopFileDownloadSelectedButton");
  desktopUI.fileDeleteSelectedButton = document.getElementById("desktopFileDeleteSelectedButton");
  desktopUI.fileClearButton = document.getElementById("desktopFileClearButton");
  desktopUI.deviceList = document.getElementById("desktopDeviceList");
  desktopUI.systemGrid = document.getElementById("desktopSystemGrid");
  desktopUI.discoveryList = document.getElementById("desktopDiscoveryList");
  desktopUI.shutdownStatus = document.getElementById("desktopShutdownStatus");
  desktopUI.shutdownMinutesInput = document.getElementById("desktopShutdownMinutesInput");
  desktopUI.scheduleShutdownButton = document.getElementById("desktopScheduleShutdownButton");
  desktopUI.scheduleRestartButton = document.getElementById("desktopScheduleRestartButton");
  desktopUI.cancelShutdownButton = document.getElementById("desktopCancelShutdownButton");
  desktopUI.previewImage = document.getElementById("desktopPreviewImage");
  desktopUI.previewStatus = document.getElementById("desktopPreviewStatus");
  desktopUI.previewTitle = document.getElementById("desktopPreviewTitle");
  desktopUI.previewRefreshButton = document.getElementById("desktopPreviewRefreshButton");
  desktopUI.displayStatus = document.getElementById("desktopDisplayStatus");
  desktopUI.displayCopyMapButton = document.getElementById("desktopDisplayCopyMapButton");
  desktopUI.displayIdentifyAllButton = document.getElementById("desktopDisplayIdentifyAllButton");
  desktopUI.displayList = document.getElementById("desktopDisplayList");
  desktopUI.wakeTargetList = document.getElementById("desktopWakeTargetList");
  desktopUI.wakeAdapterList = document.getElementById("desktopWakeAdapterList");
  desktopUI.wakeNameInput = document.getElementById("desktopWakeNameInput");
  desktopUI.wakeMacInput = document.getElementById("desktopWakeMacInput");
  desktopUI.wakeBroadcastInput = document.getElementById("desktopWakeBroadcastInput");
  desktopUI.wakePortInput = document.getElementById("desktopWakePortInput");
  desktopUI.wakeSaveButton = document.getElementById("desktopWakeSaveButton");
  desktopUI.diagnosticsStatus = document.getElementById("desktopDiagnosticsStatus");
  desktopUI.diagnosticsRunButton = document.getElementById("desktopDiagnosticsRunButton");
  desktopUI.diagnosticsCopyReportButton = document.getElementById("desktopDiagnosticsCopyReportButton");
  desktopUI.diagnosticsCopyCompatibilityButton = document.getElementById("desktopDiagnosticsCopyCompatibilityButton");
  desktopUI.configCopyBackupButton = document.getElementById("desktopConfigCopyBackupButton");
  desktopUI.configImportInput = document.getElementById("desktopConfigImportInput");
  desktopUI.configImportPasteButton = document.getElementById("desktopConfigImportPasteButton");
  desktopUI.configImportButton = document.getElementById("desktopConfigImportButton");
  desktopUI.configImportPreview = document.getElementById("desktopConfigImportPreview");
  desktopUI.diagnosticsCopyValidationButton = document.getElementById("desktopDiagnosticsCopyValidationButton");
  desktopUI.diagnosticsAnnounceButton = document.getElementById("desktopDiagnosticsAnnounceButton");
  desktopUI.diagnosticsList = document.getElementById("desktopDiagnosticsList");
  desktopUI.eventList = document.getElementById("desktopEventList");
  desktopUI.osd = document.getElementById("desktopOsd");
  desktopUI.osdTitle = document.getElementById("desktopOsdTitle");
  desktopUI.osdMeta = document.getElementById("desktopOsdMeta");
  desktopUI.osdMeter = document.getElementById("desktopOsdMeter");
  desktopUI.osdMeterFill = document.getElementById("desktopOsdMeterFill");
}

function bindDesktopEvents() {
  desktopUI.refreshButton.addEventListener("click", refreshDesktopInfo);
  desktopUI.scheduleShutdownButton.addEventListener("click", scheduleDesktopShutdown);
  desktopUI.scheduleRestartButton.addEventListener("click", scheduleDesktopRestart);
  desktopUI.cancelShutdownButton.addEventListener("click", cancelDesktopShutdown);
  desktopUI.displayCopyMapButton?.addEventListener("click", copyDesktopDisplayMap);
  desktopUI.displayIdentifyAllButton?.addEventListener("click", identifyAllDesktopDisplays);
  desktopUI.previewRefreshButton?.addEventListener("click", refreshDesktopPreview);
  desktopUI.approveTakeoverButton.addEventListener("click", () => respondDesktopTakeover(true));
  desktopUI.rejectTakeoverButton.addEventListener("click", () => respondDesktopTakeover(false));
  desktopUI.wakeSaveButton?.addEventListener("click", saveDesktopWakeTarget);
  desktopUI.fileSelectVisibleButton?.addEventListener("click", selectVisibleDesktopFiles);
  desktopUI.fileClearSelectionButton?.addEventListener("click", clearDesktopFileSelection);
  desktopUI.fileCastSelectedButton?.addEventListener("click", castSelectedDesktopFiles);
  desktopUI.fileQueueSelectedButton?.addEventListener("click", queueSelectedDesktopFiles);
  desktopUI.fileFavoriteSelectedButton?.addEventListener("click", favoriteSelectedDesktopFiles);
  desktopUI.fileCopySelectedLinksButton?.addEventListener("click", copySelectedDesktopFileLinks);
  desktopUI.fileMoveSelectedButton?.addEventListener("click", moveSelectedDesktopFiles);
  desktopUI.fileDownloadSelectedButton?.addEventListener("click", downloadSelectedDesktopFiles);
  desktopUI.fileDeleteSelectedButton?.addEventListener("click", deleteSelectedDesktopFiles);
  desktopUI.fileClearButton?.addEventListener("click", clearDesktopFiles);
  desktopUI.fileSearchInput?.addEventListener("input", () => renderDesktopFiles(desktopLastInfo?.files || []));
  desktopUI.fileTypeFilter?.addEventListener("change", () => renderDesktopFiles(desktopLastInfo?.files || []));
  desktopUI.fileFolderFilter?.addEventListener("change", () => renderDesktopFiles(desktopLastInfo?.files || []));
  desktopUI.fileSortSelect?.addEventListener("change", () => renderDesktopFiles(desktopLastInfo?.files || []));
  desktopUI.diagnosticsRunButton?.addEventListener("click", runDesktopDiagnostics);
  desktopUI.diagnosticsCopyReportButton?.addEventListener("click", copyDesktopDiagnosticsReport);
  desktopUI.diagnosticsCopyCompatibilityButton?.addEventListener("click", copyDesktopCompatibilityReport);
  desktopUI.configCopyBackupButton?.addEventListener("click", copyDesktopConfigBackup);
  desktopUI.configImportPasteButton?.addEventListener("click", pasteDesktopConfigBackupFromClipboard);
  desktopUI.configImportButton?.addEventListener("click", importDesktopConfigBackup);
  desktopUI.configImportInput?.addEventListener("input", () => {
    if (desktopUI.configImportInput.value.trim()) {
      setDesktopConfigImportPreview("待预检", "导入前会先检查可合并内容。", "pending");
    } else {
      clearDesktopConfigImportPreview();
    }
  });
  desktopUI.diagnosticsCopyValidationButton?.addEventListener("click", copyDesktopValidationChecklist);
  desktopUI.diagnosticsAnnounceButton?.addEventListener("click", announceDesktopCompatibility);
}

function renderDesktopSystemGrid() {
  desktopUI.systemGrid.replaceChildren(...DESKTOP_SYSTEM_ACTIONS.map(createDesktopActionButton));
}

function createDesktopActionButton(config) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  if (config.danger) {
    button.classList.add("action-danger");
  }

  const title = document.createElement("span");
  title.textContent = config.label;
  button.appendChild(title);

  const hint = document.createElement("small");
  hint.textContent = config.hint;
  button.appendChild(hint);

  button.addEventListener("click", async () => {
    if (config.confirm && !window.confirm(config.confirm)) {
      return;
    }
    await desktopRequest("/api/host/action", {
      method: "POST",
      body: { type: config.type, action: config.action, confirm: Boolean(config.confirm) },
    });
    await refreshDesktopInfo();
  });

  return button;
}

async function refreshDesktopInfo() {
  const data = await desktopRequest("/api/host");
  renderDesktopInfo(data);
}

async function refreshDesktopCastRoute() {
  if (window.location.pathname === "/cast") {
    return;
  }
  try {
    const response = await fetch("/api/cast/status", {
      cache: "no-store",
      headers: { Accept: "application/json" },
    });
    if (!response.ok) {
      return;
    }
    const cast = await response.json();
    if (shouldEnterCastReceiver(cast)) {
      window.location.href = "/cast";
    }
  } catch {
    // Keep the desktop page visible while the local service is recovering.
  }
}

function renderDesktopInfo(data) {
  if (shouldEnterCastReceiver(data.cast)) {
    window.location.href = "/cast";
    return;
  }
  desktopLastInfo = data;
  desktopUI.pairCodeValue.textContent = data.pairCode;
  desktopUI.pairUrlValue.href = data.pairURL;
  desktopUI.pairUrlValue.textContent = data.pairURL;
  desktopUI.qrImage.src = `${data.qrCodeURL}?pair=${encodeURIComponent(data.pairCode)}&ts=${Date.now()}`;
  desktopUI.controllerValue.textContent = data.activeController || "空闲";
  desktopUI.metaValue.textContent = `${data.deviceName} · ${data.executor} · ${data.platform}`;
  renderDesktopTakeoverRequest(data.controlTakeover);
  const primary = (data.displays || []).find((display) => display.primary) || (data.displays || [])[0];
  if (primary && !desktopPreviewDisplayID) {
    desktopPreviewDisplayID = primary.id || `display-${primary.index}`;
  }
  renderDesktopDisplays(data.displays || [], data.displayError || "", data.cast || {});

  renderDesktopUrls(data.urls || []);
  renderDesktopLaunchGrid(desktopUI.tvGrid, data.tvProfiles || [], data.launchers || [], true);
  renderDesktopLaunchGrid(desktopUI.launchGrid, data.launchers || [], data.launchers || [], false);
  renderDesktopMacroGrid(data.macros || []);
  renderDesktopFiles(data.files || []);
  renderDesktopDevices(data.pairedDevices || []);
  renderDesktopWake(data.wakeTargets || [], data.wakeAdapters || [], data.deviceName || "CAATV");
  renderDesktopDiscovery(data.discovery);
  renderDesktopShutdown(data.scheduledShutdown);
  renderDesktopEvents(data.events || []);
  handleDesktopOsdEvents(data.events || []);
  if (!desktopDiagnosticsHasRun) {
    renderDesktopDiagnostics(buildBaseDesktopDiagnostics(data), "主机状态同步中");
  }
}

function renderDesktopTakeoverRequest(takeover) {
  const active = Boolean(takeover?.active);
  desktopUI.takeoverCard.classList.toggle("hidden", !active);
  if (!active) {
    desktopUI.takeoverCard.dataset.takeoverId = "";
    return;
  }
  desktopUI.takeoverCard.dataset.takeoverId = takeover.id || "";
  desktopUI.takeoverRequester.textContent = `${takeover.requesterLabel || "未知设备"} 请求接管`;
  desktopUI.takeoverMeta.textContent = `当前主控：${takeover.currentController || "未知"} · ${formatTime(takeover.requestedAt)}`;
}

async function respondDesktopTakeover(approve) {
  const id = desktopUI.takeoverCard.dataset.takeoverId;
  if (!id) {
    return;
  }
  desktopUI.approveTakeoverButton.disabled = true;
  desktopUI.rejectTakeoverButton.disabled = true;
  try {
    await desktopRequest("/api/control/takeover/respond", {
      method: "POST",
      body: { id, approve },
    });
    await refreshDesktopInfo();
  } finally {
    desktopUI.approveTakeoverButton.disabled = false;
    desktopUI.rejectTakeoverButton.disabled = false;
  }
}

function shouldEnterCastReceiver(cast) {
  if (!cast?.active || window.location.pathname === "/cast") {
    return false;
  }
  try {
    const target = new URL(cast.url, window.location.href);
    const selfCastPath = target.origin === window.location.origin && ["/desktop", "/cast"].includes(target.pathname);
    return !selfCastPath;
  } catch {
    return true;
  }
}

async function runDesktopDiagnostics() {
  if (!desktopUI.diagnosticsRunButton || desktopDiagnosticsRunning) {
    return;
  }
  desktopDiagnosticsRunning = true;
  desktopUI.diagnosticsRunButton.disabled = true;
  desktopUI.diagnosticsStatus.textContent = "自检中";
  try {
    const report = await desktopRequest("/api/diagnostics?probe=1");
    desktopDiagnosticsHasRun = true;
    applyDesktopDiagnosticsReport(report);
    showDesktopOsd("真机自检完成", "Diagnostics");
  } catch (error) {
    desktopDiagnosticsHasRun = true;
    renderDesktopDiagnostics([
      createDesktopDiagnostic("服务 API", "error", "不可用", error.message),
      ...buildBaseDesktopDiagnostics(desktopLastInfo || {}),
    ], "自检失败");
    showDesktopOsd(error.message || "自检失败", "Diagnostics");
  } finally {
    desktopDiagnosticsRunning = false;
    desktopUI.diagnosticsRunButton.disabled = false;
  }
}

async function copyDesktopDiagnosticsReport() {
  if (!desktopUI.diagnosticsCopyReportButton) {
    return;
  }
  desktopUI.diagnosticsCopyReportButton.disabled = true;
  const previous = desktopUI.diagnosticsCopyReportButton.textContent;
  desktopUI.diagnosticsCopyReportButton.textContent = "生成中";
  desktopUI.diagnosticsStatus.textContent = "诊断报告生成中";
  try {
    const report = await desktopRequest("/api/diagnostics?probe=1");
    desktopDiagnosticsHasRun = true;
    applyDesktopDiagnosticsReport(report);
    await copyDesktopText(report.report || "", "诊断报告已复制", "Diagnostics");
    desktopUI.diagnosticsStatus.textContent = "诊断报告已复制";
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "诊断报告生成失败";
    showDesktopOsd(error.message || "诊断报告生成失败", "Diagnostics");
  } finally {
    desktopUI.diagnosticsCopyReportButton.disabled = false;
    desktopUI.diagnosticsCopyReportButton.textContent = previous;
  }
}

async function copyDesktopValidationChecklist() {
  if (!desktopUI.diagnosticsCopyValidationButton) {
    return;
  }
  desktopUI.diagnosticsCopyValidationButton.disabled = true;
  const previous = desktopUI.diagnosticsCopyValidationButton.textContent;
  desktopUI.diagnosticsCopyValidationButton.textContent = "生成中";
  desktopUI.diagnosticsStatus.textContent = "验收清单生成中";
  try {
    const report = await desktopRequest("/api/diagnostics?probe=1");
    applyDesktopDiagnosticsReport(report);
    await copyDesktopText(report.validationChecklist || buildDesktopValidationChecklist(report), "验收清单已复制", "Windows 验收");
    desktopUI.diagnosticsStatus.textContent = "验收清单已复制";
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "验收清单生成失败";
    showDesktopOsd(error.message || "验收清单生成失败", "Windows 验收");
  } finally {
    desktopUI.diagnosticsCopyValidationButton.disabled = false;
    desktopUI.diagnosticsCopyValidationButton.textContent = previous;
  }
}

async function copyDesktopConfigBackup() {
  if (!desktopUI.configCopyBackupButton) {
    return;
  }
  desktopUI.configCopyBackupButton.disabled = true;
  const previous = desktopUI.configCopyBackupButton.textContent;
  desktopUI.configCopyBackupButton.textContent = "生成中";
  if (desktopUI.diagnosticsStatus) {
    desktopUI.diagnosticsStatus.textContent = "配置备份生成中";
  }
  try {
    const backup = await desktopRequest("/api/config/backup");
    await copyDesktopText(JSON.stringify(backup, null, 2), desktopConfigBackupStatusText(backup), "配置");
    if (desktopUI.diagnosticsStatus) {
      desktopUI.diagnosticsStatus.textContent = desktopConfigBackupStatusText(backup);
    }
  } catch (error) {
    if (desktopUI.diagnosticsStatus) {
      desktopUI.diagnosticsStatus.textContent = error.message || "配置备份生成失败";
    }
    showDesktopOsd(error.message || "配置备份生成失败", "配置");
  } finally {
    desktopUI.configCopyBackupButton.disabled = false;
    desktopUI.configCopyBackupButton.textContent = previous;
  }
}

async function pasteDesktopConfigBackupFromClipboard() {
  if (!desktopUI.configImportInput || !desktopUI.configImportPasteButton) {
    return;
  }
  desktopUI.configImportPasteButton.disabled = true;
  try {
    const text = await readDesktopClipboardText();
    if (!text) {
      desktopUI.diagnosticsStatus.textContent = "剪贴板为空";
      setDesktopConfigImportPreview("剪贴板为空", "请复制 Host 配置备份后再粘贴。", "error");
      return;
    }
    desktopUI.configImportInput.value = text;
    desktopUI.diagnosticsStatus.textContent = "配置已粘贴";
    setDesktopConfigImportPreview("配置已粘贴", "点击导入会先预检可合并内容。", "pending");
    showDesktopOsd("配置已粘贴", "配置");
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "读取剪贴板失败";
    setDesktopConfigImportPreview("读取剪贴板失败", error.message || "请手动粘贴配置备份。", "error");
    showDesktopOsd(error.message || "读取剪贴板失败", "配置");
  } finally {
    desktopUI.configImportPasteButton.disabled = false;
  }
}

async function importDesktopConfigBackup() {
  if (!desktopUI.configImportInput || !desktopUI.configImportButton) {
    return;
  }
  const raw = desktopUI.configImportInput.value.trim();
  if (!raw) {
    desktopUI.diagnosticsStatus.textContent = "请先粘贴配置备份";
    setDesktopConfigImportPreview("缺少配置备份", "请先粘贴 Host 配置 JSON。", "error");
    return;
  }
  let backup;
  try {
    backup = JSON.parse(raw);
  } catch {
    desktopUI.diagnosticsStatus.textContent = "配置备份不是有效 JSON";
    setDesktopConfigImportPreview("格式错误", "粘贴内容不是有效 JSON，不能导入。", "error");
    return;
  }
  desktopUI.diagnosticsStatus.textContent = "配置预检中";
  setDesktopConfigImportPreview("配置预检中", "正在检查备份内容，不会写入当前 Host。", "pending");
  let preview;
  try {
    preview = await desktopRequest("/api/config/backup?dryRun=1", {
      method: "POST",
      body: backup,
    });
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "配置预检失败";
    setDesktopConfigImportPreview("预检失败", error.message || "配置备份不可导入。", "error");
    showDesktopOsd(error.message || "配置预检失败", "配置");
    return;
  }
  const previewText = desktopConfigImportPreviewText(preview.imported, backup);
  desktopUI.diagnosticsStatus.textContent = previewText;
  renderDesktopConfigImportPreview(preview.imported, backup, "ok");
  showDesktopOsd(previewText, "配置");
  if (!window.confirm(`${previewText}\n\n继续导入？`)) {
    return;
  }
  desktopUI.configImportButton.disabled = true;
  const previous = desktopUI.configImportButton.textContent;
  desktopUI.configImportButton.textContent = "导入中";
  desktopUI.diagnosticsStatus.textContent = "配置导入中";
  try {
    const response = await desktopRequest("/api/config/backup", {
      method: "POST",
      body: backup,
    });
    desktopUI.configImportInput.value = "";
    const status = desktopConfigImportStatusText(response.imported);
    desktopUI.diagnosticsStatus.textContent = status;
    renderDesktopConfigImportPreview(response.imported, backup, "ok", "导入完成");
    showDesktopOsd(status, "配置");
    await refreshDesktopInfo();
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "配置导入失败";
    setDesktopConfigImportPreview("导入失败", error.message || "Host 配置导入失败。", "error");
    showDesktopOsd(error.message || "配置导入失败", "配置");
  } finally {
    desktopUI.configImportButton.disabled = false;
    desktopUI.configImportButton.textContent = previous;
  }
}

function desktopConfigBackupStatusText(backup = {}) {
  const counts = backup.counts || {};
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(counts[key] || 0), 0);
  return total ? `配置备份已复制（${total} 项）` : "配置备份已复制";
}

function desktopConfigImportStatusText(imported = {}) {
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(imported[key] || 0), 0);
  return total ? `配置已导入（${total} 项）` : "配置已导入";
}

function desktopConfigImportPreviewText(imported = {}, backup = {}) {
  const source = backup.deviceName ? `来源 ${backup.deviceName}，` : "";
  const entries = desktopConfigImportCountEntries(imported);
  return `${source}将合并 ${entries.length ? entries.join("，") : "0 项"}；不会导入配对设备或 token`;
}

function desktopConfigImportCountEntries(imported = {}) {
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

function setDesktopConfigImportPreview(title, detail = "", status = "pending", entries = []) {
  if (!desktopUI.configImportPreview) {
    return;
  }
  desktopUI.configImportPreview.classList.remove("hidden", "is-ok", "is-error", "is-pending");
  desktopUI.configImportPreview.classList.add(`is-${status}`);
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
  desktopUI.configImportPreview.replaceChildren(...children);
}

function renderDesktopConfigImportPreview(imported = {}, backup = {}, status = "ok", title = "预检通过") {
  const source = backup.deviceName ? `来源：${backup.deviceName}。` : "";
  const entries = desktopConfigImportCountEntries(imported);
  const detail = `${source}${entries.length ? "将合并下列配置。" : "没有可导入内容。"}不会导入配对设备或 token。`;
  setDesktopConfigImportPreview(title, detail, status, entries);
}

function clearDesktopConfigImportPreview() {
  if (!desktopUI.configImportPreview) {
    return;
  }
  desktopUI.configImportPreview.classList.add("hidden");
  desktopUI.configImportPreview.replaceChildren();
}

async function readDesktopClipboardText() {
  if (!navigator.clipboard?.readText) {
    throw new Error("当前浏览器不能读取剪贴板，请手动粘贴");
  }
  return navigator.clipboard.readText();
}

function buildDesktopValidationChecklist(report = {}) {
  const displays = Array.isArray(report.displays) ? report.displays : [];
  const probes = new Map((report.displayProbes || []).map((probe) => [probe.targetId || desktopDisplayTarget(probe.display), probe]));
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
      const target = desktopDisplayTarget(display);
      const probe = probes.get(target);
      lines.push(`- [ ] ${desktopDisplayActionLabel(display)}：识别覆盖到正确物理屏幕`);
      lines.push(`  - [ ] 预览刷新显示该屏画面，E 编号和备注无串屏`);
      lines.push(`  - [ ] 当前应用可移动到此屏，手机端前台窗口 E 屏立即同步`);
      lines.push(`  - [ ] DDC/CI：${desktopValidationProbeSummary(probe)}`);
      lines.push(`  - [ ] 若 DDC/CI 支持，亮度、输入源、对比度、音量和开 / 休眠 / 关屏按预期工作；不支持时按钮保持禁用或有明确提示`);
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
    ...desktopCompatibilityRouteValidationLines(castCompatibility.routes),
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

function desktopCompatibilityRouteValidationLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- [ ] 投屏技术路线未返回：确认 Host 已升级并重新复制诊断报告"];
  }
  return routes.map((route) => `- [ ] ${route.label || route.id || "投屏路线"}：${route.useCase || "-"}；边界：${route.boundary || "-"}`);
}

function desktopValidationProbeSummary(probe) {
  if (!probe) {
    return "未返回探测结果";
  }
  if (probe.error) {
    return `${probe.status || "error"}，${probe.error}`;
  }
  const capabilities = probe.capabilities || {};
  const details = [
    capabilities.brightness?.supported ? desktopValidationCapabilityValue("亮度", capabilities.brightness) : "亮度不支持",
    capabilities.inputSource?.supported ? desktopValidationCapabilityValue("输入源", capabilities.inputSource) : "输入源不支持",
    capabilities.contrast?.supported ? desktopValidationCapabilityValue("对比度", capabilities.contrast) : "对比度不支持",
    capabilities.volume?.supported ? desktopValidationCapabilityValue("音量", capabilities.volume) : "音量不支持",
    capabilities.power?.supported ? "电源支持" : "电源不支持",
  ];
  return `${capabilities.supported ? "支持" : "未确认"}，${details.join("，")}${capabilities.message ? `，${capabilities.message}` : ""}`;
}

function desktopValidationCapabilityValue(label, feature) {
  const max = Number(feature?.maximum || 0);
  return max > 0 ? `${label} ${feature.current ?? "-"}/${max}` : `${label}支持`;
}

async function copyDesktopCompatibilityReport() {
  const text = desktopCompatibilityReportText(desktopLastInfo?.castCompatibility);
  await copyDesktopText(text, "兼容摘要已复制", "DLNA / DIAL");
  if (desktopUI.diagnosticsStatus) {
    desktopUI.diagnosticsStatus.textContent = text ? "兼容摘要已复制" : "没有兼容摘要";
  }
}

async function announceDesktopCompatibility() {
  if (!desktopUI.diagnosticsAnnounceButton) {
    return;
  }
  desktopUI.diagnosticsAnnounceButton.disabled = true;
  const previous = desktopUI.diagnosticsAnnounceButton.textContent;
  desktopUI.diagnosticsAnnounceButton.textContent = "重发中";
  desktopUI.diagnosticsStatus.textContent = "发现公告重发中";
  try {
    const info = await desktopRequest("/api/cast/compatibility/announce", { method: "POST" });
    desktopLastInfo = {
      ...(desktopLastInfo || {}),
      castCompatibility: info,
    };
    desktopDiagnosticsHasRun = true;
    renderDesktopDiagnostics(buildBaseDesktopDiagnostics(desktopLastInfo), `发现公告已重发 · ${formatTime(new Date().toISOString())}`);
    showDesktopOsd("发现公告已重发", "DLNA / DIAL");
  } catch (error) {
    desktopUI.diagnosticsStatus.textContent = error.message || "发现公告重发失败";
    showDesktopOsd(error.message || "发现公告重发失败", "DLNA / DIAL");
  } finally {
    desktopUI.diagnosticsAnnounceButton.disabled = false;
    desktopUI.diagnosticsAnnounceButton.textContent = previous;
  }
}

function applyDesktopDiagnosticsReport(report) {
  if (!report) {
    return;
  }
  desktopLastInfo = {
    ...(desktopLastInfo || {}),
    displays: Array.isArray(report.displays) ? report.displays : desktopLastInfo?.displays,
    displayError: report.displayError || "",
    castCompatibility: report.castCompatibility || desktopLastInfo?.castCompatibility,
    wakeAdapters: Array.isArray(report.wakeAdapters) ? report.wakeAdapters : desktopLastInfo?.wakeAdapters,
    discovery: report.discovery || desktopLastInfo?.discovery,
  };
  if (Array.isArray(report.displayProbes)) {
    report.displayProbes.forEach((probe) => {
      const target = probe.targetId || desktopDisplayTarget(probe.display);
      if (!target) {
        return;
      }
      desktopDisplayCapabilities[target] = probe.capabilities || { error: probe.error || "未返回 DDC/CI 探测结果" };
    });
    renderDesktopDisplaysFromLastState();
  }
  if (Array.isArray(report.checks) && report.checks.length) {
    renderDesktopDiagnostics(report.checks, `报告已生成 · ${formatTime(report.generatedAt || new Date().toISOString())}`);
  }
}

function buildBaseDesktopDiagnostics(data = {}) {
  const displays = data.displays || [];
  const discovery = data.discovery || {};
  const discoveryDevices = discovery.devices || [];
  const wakeAdapters = data.wakeAdapters || [];
  const castCompatibility = data.castCompatibility || {};
  const castURL = `${window.location.origin}/cast`;
  const checks = [
    createDesktopDiagnostic(
      "服务 API",
      data.deviceName ? "ok" : "checking",
      data.deviceName || "等待 Host 信息",
      data.primaryURL || window.location.origin,
    ),
    createDesktopDiagnostic(
      "执行层",
      !data.executor ? "checking" : data.executor === "noop" ? "warn" : "ok",
      `${data.executor || "-"} · ${data.platform || "-"}`,
      !data.executor ? "等待执行层信息" : data.executor === "noop" ? "演示模式，不会实际控制电脑" : "系统执行层可调用",
    ),
  ];

  if (data.displayError) {
    checks.push(createDesktopDiagnostic("显示器枚举", "error", "不可用", data.displayError));
  } else {
    checks.push(createDesktopDiagnostic(
      "显示器枚举",
      displays.length ? "ok" : "warn",
      displays.length ? `${displays.length} 个显示器` : "未读取到显示器",
      displays.length ? displays.map(desktopDisplayActionLabel).join(" / ") : "检查系统权限或执行层",
    ));
  }

  checks.push(createDesktopDiagnostic(
    "投屏入口",
    "ok",
    castURL,
    data.browserSource?.url ? "浏览器来源已上报" : "接收页可用，浏览器来源未上报",
  ));
  checks.push(...desktopCastRouteDiagnostics(castCompatibility.routes));
  checks.push(createDesktopDiagnostic(
    "DLNA / DIAL",
    castCompatibility.ssdpAvailable ? "ok" : "warn",
    castCompatibility.status || "兼容层状态未知",
    desktopCastCompatibilityDetail(castCompatibility),
  ));
  checks.push(createDesktopDiagnostic(
    "局域网发现",
    discovery.available ? "ok" : "warn",
    discovery.status || "Bonjour 状态未知",
    `${discoveryDevices.length} 台 CAATV 主机`,
  ));
  checks.push(createDesktopDiagnostic(
    "唤醒网卡",
    wakeAdapters.length ? "ok" : "warn",
    wakeAdapters.length ? `${wakeAdapters.length} 个本机网卡` : "未读取到网卡",
    wakeAdapters.slice(0, 3).map((adapter) => adapter.mac || adapter.name).filter(Boolean).join(" / ") || "Wake-on-LAN 目标仍可手动填写",
  ));
  return checks;
}

function desktopCastRouteDiagnostics(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return [createDesktopDiagnostic("投屏技术路线", "checking", "未声明", "等待 Host 回传路线摘要")];
  }
  return routes.map((route) => createDesktopDiagnostic(
    route.label || route.id || "投屏路线",
    desktopCastRouteStatus(route.status),
    desktopCastRouteStatusLabel(route.status),
    [route.useCase, route.boundary ? `边界：${route.boundary}` : ""].filter(Boolean).join(" · "),
  ));
}

function desktopCastRouteStatus(status) {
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

function desktopCastRouteStatusLabel(status) {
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

function renderDesktopDiagnostics(items, statusText) {
  if (!desktopUI.diagnosticsList) {
    return;
  }
  if (desktopUI.diagnosticsStatus && statusText) {
    desktopUI.diagnosticsStatus.textContent = statusText;
  }
  desktopUI.diagnosticsList.replaceChildren(...items.map(createDesktopDiagnosticItem));
}

function createDesktopDiagnostic(label, status, value, detail) {
  return {
    label,
    status,
    value,
    detail,
  };
}

function createDesktopDiagnosticItem(item) {
  const element = document.createElement("div");
  element.className = `diagnostic-item is-${item.status || "info"}`;

  const badge = document.createElement("span");
  badge.className = "diagnostic-badge";
  badge.textContent = desktopDiagnosticStatusLabel(item.status);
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

function desktopDiagnosticStatusLabel(status) {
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

function desktopCompatibilityReportText(info) {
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
    `Last SSDP Search: ${search ? desktopSSDPSearchReportLine(search) : "-"}`,
    `Recent SSDP Searches: ${recentSearches.length ? recentSearches.map(desktopSSDPSearchReportLine).join(" | ") : "-"}`,
    `External SSDP Searches: ${externalSearches.length ? externalSearches.map(desktopSSDPSearchReportLine).join(" | ") : "-"}`,
    `Last DLNA HTTP: ${lastHTTP ? desktopDLNAHTTPRequestReportLine(lastHTTP) : "-"}`,
    `Recent DLNA HTTP: ${recentHTTP.length ? recentHTTP.map(desktopDLNAHTTPRequestReportLine).join(" | ") : "-"}`,
    `External DLNA HTTP: ${externalHTTP.length ? externalHTTP.map(desktopDLNAHTTPRequestReportLine).join(" | ") : "-"}`,
    `Last SSDP Announce: ${announce ? `${announce.actor || "-"} at ${announce.at || "-"} (${Number(announce.targets || 0)} targets)` : "-"}`,
    `DIAL: ${info.dialAvailable ? "available" : "unavailable"}`,
    `DIAL App: ${info.dialAppURL || info.dialApplicationURL || "-"}`,
    `DLNA Description: ${info.dlnaDescriptionURL || "-"}`,
    `UUID: ${info.uuid || "-"}`,
    `Services: ${services || "-"}`,
    "Routes:",
    ...desktopCompatibilityRouteLines(info.routes),
    `Event Subscribers: ${Number(info.eventSubscribers || 0)}`,
  ].join("\n");
}

function desktopCompatibilityRouteLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- -"];
  }
  return routes.map((route) => `- ${route.label || route.id || "Route"} [${route.status || "info"}]: ${route.useCase || "-"} Boundary: ${route.boundary || "-"}`);
}

function desktopSSDPSearchReportLine(search) {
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

function desktopDLNAHTTPRequestReportLine(request) {
  return `${request.method || "-"} ${request.path || "-"} from ${request.remoteAddr || "-"} (${request.local ? "local" : "external"}, ${request.action || "-"})`;
}

function desktopCastCompatibilityDetail(info) {
  const dial = info.dialAvailable ? "DIAL 可用" : "DIAL 不可用";
  const subscribers = Number(info.eventSubscribers || 0);
  const recentCount = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches.length : 0;
  const externalSearches = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches.filter((item) => !item.local) : [];
  const externalDIALSearches = externalSearches.filter((item) => item.st === "urn:dial-multiscreen-org:service:dial:1");
  const externalDLNASearches = externalSearches.filter((item) => item.st !== "urn:dial-multiscreen-org:service:dial:1");
  const httpCount = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests.length : 0;
  const externalHTTP = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests.filter((item) => !item.local) : [];
  const externalDIALHTTP = externalHTTP.filter((item) => String(item.path || "").startsWith("/dial/"));
  const externalDLNAHTTP = externalHTTP.filter((item) => !String(item.path || "").startsWith("/dial/"));
  return `${dial} · DLNA 搜索/HTTP 外部 ${externalDLNASearches.length}/${externalDLNAHTTP.length} · DIAL 搜索/HTTP 外部 ${externalDIALSearches.length}/${externalDIALHTTP.length} · 总搜索 ${recentCount} · 总 HTTP ${httpCount} · 订阅 ${subscribers} · ${info.dialAppURL || info.dialApplicationURL || "-"}`;
}

async function scheduleDesktopShutdown() {
  await scheduleDesktopPower("shutdown", desktopUI.scheduleShutdownButton);
}

async function scheduleDesktopRestart() {
  await scheduleDesktopPower("restart", desktopUI.scheduleRestartButton);
}

async function scheduleDesktopPower(action, sourceElement) {
  const minutes = Math.round(Number.parseFloat(desktopUI.shutdownMinutesInput.value));
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
    window.alert("请输入 1 到 720 分钟");
    return;
  }
  const label = action === "restart" ? "重启" : "关机";
  if (!window.confirm(`确认 ${minutes} 分钟后自动${label}？`)) {
    return;
  }
  await desktopRequest("/api/host/action", {
    method: "POST",
    body: { type: "system", action: `${action}_schedule_${minutes * 60}`, confirm: true },
  });
  sourceElement?.classList.add("is-feedback");
  window.setTimeout(() => sourceElement?.classList.remove("is-feedback"), 360);
  await refreshDesktopInfo();
}

async function cancelDesktopShutdown() {
  await desktopRequest("/api/host/action", {
    method: "POST",
    body: { type: "system", action: "shutdown_cancel" },
  });
  await refreshDesktopInfo();
}

function refreshDesktopPreview() {
  if (!desktopUI.previewImage || !desktopUI.previewStatus) {
    return;
  }
  const url = new URL("/api/preview", window.location.href);
  if (desktopPreviewDisplayID) {
    url.searchParams.set("display", desktopPreviewDisplayID);
  }
  url.searchParams.set("ts", String(Date.now()));
  desktopUI.previewStatus.textContent = "预览刷新中";
  desktopUI.previewImage.onload = () => {
    desktopUI.previewStatus.textContent = new Date().toLocaleTimeString("zh-CN", { hour12: false });
  };
  desktopUI.previewImage.onerror = () => {
    desktopUI.previewStatus.textContent = "预览失败";
  };
  desktopUI.previewImage.src = `${url.pathname}${url.search}`;
}

function renderDesktopDisplays(displays, displayError, cast) {
  if (!desktopUI.displayList || !desktopUI.displayStatus) {
    return;
  }
  desktopLastDisplays = displays || [];
  desktopLastDisplayError = displayError || "";
  desktopLastCast = cast || {};
  if (displayError) {
    desktopUI.displayStatus.textContent = "读取失败";
    if (desktopUI.displayCopyMapButton) {
      desktopUI.displayCopyMapButton.disabled = false;
    }
    if (desktopUI.displayIdentifyAllButton) {
      desktopUI.displayIdentifyAllButton.disabled = true;
    }
    desktopUI.displayList.replaceChildren(createDesktopStackItem(`显示器信息不可用：${displayError}`, []));
    syncDesktopPreviewTitle(null);
    return;
  }
  const sorted = [...(displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (!sorted.length) {
    desktopUI.displayStatus.textContent = "未发现";
    if (desktopUI.displayCopyMapButton) {
      desktopUI.displayCopyMapButton.disabled = true;
    }
    if (desktopUI.displayIdentifyAllButton) {
      desktopUI.displayIdentifyAllButton.disabled = true;
    }
    desktopUI.displayList.replaceChildren(createDesktopStackItem("当前没有可用的显示器信息", []));
    syncDesktopPreviewTitle(null);
    return;
  }
  if (desktopUI.displayIdentifyAllButton) {
    desktopUI.displayIdentifyAllButton.disabled = false;
  }
  if (desktopUI.displayCopyMapButton) {
    desktopUI.displayCopyMapButton.disabled = false;
  }
  const primary = sorted.find((display) => display.primary) || sorted[0];
  if (!desktopPreviewDisplayID) {
    desktopPreviewDisplayID = desktopDisplayTarget(primary);
  }
  if (desktopPreviewDisplayID && !sorted.some((display) => desktopDisplayTarget(display) === desktopPreviewDisplayID)) {
    desktopPreviewDisplayID = desktopDisplayTarget(primary);
  }
  const preview = sorted.find((display) => desktopDisplayTarget(display) === desktopPreviewDisplayID) || primary;
  const receiver = sorted.find((display) => desktopDisplayTarget(display) === cast?.receiverDisplayId);
  desktopUI.displayStatus.textContent = [
    `${sorted.length} 个显示器`,
    preview ? `预览 ${desktopDisplayActionLabel(preview)}` : "",
    receiver ? `投屏 ${desktopDisplayActionLabel(receiver)}` : "",
  ].filter(Boolean).join(" · ");
  syncDesktopPreviewTitle(preview);
  desktopUI.displayList.replaceChildren(...sorted.map((display) => createDesktopDisplayCard(display, cast)));
}

const DESKTOP_DISPLAY_INPUT_ACTIONS = [
  { label: "HDMI1", value: "hdmi1" },
  { label: "HDMI2", value: "hdmi2" },
  { label: "DP1", value: "dp1" },
  { label: "DP2", value: "dp2" },
  { label: "USB-C", value: "usbc" },
];

const DESKTOP_DISPLAY_CONTRAST_LEVELS = [50, 75, 100];
const DESKTOP_DISPLAY_VOLUME_LEVELS = [0, 25, 50];

function createDesktopDisplayCard(display, cast) {
  const card = document.createElement("article");
  card.className = "display-card";
  const target = desktopDisplayTarget(display);
  const isPreview = target && target === desktopPreviewDisplayID;
  const isCastTarget = target && cast?.receiverDisplayId === target;
  card.classList.toggle("is-primary", Boolean(display.primary));
  card.classList.toggle("is-preview", Boolean(isPreview));
  card.classList.toggle("is-cast-target", Boolean(isCastTarget));

  const header = document.createElement("div");
  header.className = "display-card-head";
  const badge = document.createElement("span");
  badge.className = "display-badge";
  badge.textContent = desktopDisplayCode(display);
  header.appendChild(badge);

  const titleWrap = document.createElement("div");
  titleWrap.className = "display-title";
  const title = document.createElement("strong");
  title.textContent = desktopDisplayPreferredName(display);
  titleWrap.appendChild(title);
  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = desktopDisplayMeta(display);
  titleWrap.appendChild(meta);
  header.appendChild(titleWrap);

  if (display.primary) {
    header.appendChild(desktopMiniPill("主屏"));
  }
  if (isPreview) {
    header.appendChild(desktopMiniPill("预览"));
  }
  if (isCastTarget) {
    header.appendChild(desktopMiniPill("投屏"));
  }
  card.appendChild(header);

  const systemName = document.createElement("span");
  systemName.className = "inline-note display-device";
  systemName.textContent = desktopDisplaySystemName(display);
  card.appendChild(systemName);

  const actions = document.createElement("div");
  actions.className = "display-card-actions";
  const row = document.createElement("div");
  row.className = "display-action-row display-action-row-core";
  row.appendChild(createDesktopDisplayButton(isPreview ? "刷新预览" : "预览", () => {
    desktopPreviewDisplayID = target;
    renderDesktopDisplaysFromLastState();
    refreshDesktopPreview();
  }, !target));
  row.appendChild(createDesktopDisplayButton("识别", () => desktopDisplayHostAction(display, `display_identify_${target}`), !target));
  row.appendChild(createDesktopDisplayButton("移当前应用", () => desktopDisplayHostAction(display, `window_move_display_${target}`), !target));
  row.appendChild(createDesktopDisplayButton("检测", (event) => probeDesktopDisplayCapabilities(display, event.currentTarget), !target));
  actions.appendChild(row);

  const control = document.createElement("div");
  control.className = "display-control-group";
  const controlHead = document.createElement("div");
  controlHead.className = "display-control-head";
  const controlTitle = document.createElement("strong");
  controlTitle.textContent = "DDC/CI";
  controlHead.appendChild(controlTitle);
  const controlSummary = document.createElement("span");
  controlSummary.textContent = desktopDisplayCapabilitySummary(display);
  controlHead.appendChild(controlSummary);
  control.appendChild(controlHead);

  const brightnessRow = document.createElement("div");
  brightnessRow.className = "display-action-row display-action-row-hardware";
  brightnessRow.appendChild(createDesktopDisplayButton("检测", (event) => probeDesktopDisplayCapabilities(display, event.currentTarget), !target));
  [25, 50, 75, 100].forEach((level) => {
    const blocked = desktopDisplayDDCBlockReason(display, "brightness");
    const button = createDesktopDisplayButton(`${level}%`, () => {
      desktopDisplayDDCAction(display, "brightness", `display_brightness_${level}_${target}`, `${desktopDisplayActionLabel(display)} 亮度 ${level}%`);
    }, !target || Boolean(blocked));
    button.title = blocked || `设置 ${desktopDisplayActionLabel(display)} 亮度 ${level}%`;
    brightnessRow.appendChild(button);
  });
  control.appendChild(brightnessRow);

  const inputRow = document.createElement("div");
  inputRow.className = "display-action-row display-action-row-hardware";
  DESKTOP_DISPLAY_INPUT_ACTIONS.forEach((source) => {
    const blocked = desktopDisplayDDCBlockReason(display, "inputSource");
    const button = createDesktopDisplayButton(source.label, () => {
      desktopDisplayDDCAction(display, "inputSource", `display_input_${source.value}_${target}`, `${desktopDisplayActionLabel(display)} 输入源 ${source.label}`);
    }, !target || Boolean(blocked));
    button.title = blocked || `切换 ${desktopDisplayActionLabel(display)} 到 ${source.label}`;
    inputRow.appendChild(button);
  });
  control.appendChild(inputRow);

  const adjustmentRow = document.createElement("div");
  adjustmentRow.className = "display-action-row display-action-row-hardware";
  DESKTOP_DISPLAY_CONTRAST_LEVELS.forEach((level) => {
    const blocked = desktopDisplayDDCBlockReason(display, "contrast");
    const button = createDesktopDisplayButton(`对比${level}`, () => {
      desktopDisplayDDCAction(display, "contrast", `display_contrast_${level}_${target}`, `${desktopDisplayActionLabel(display)} 对比度 ${level}`);
    }, !target || Boolean(blocked));
    button.title = blocked || `设置 ${desktopDisplayActionLabel(display)} 对比度 ${level}`;
    adjustmentRow.appendChild(button);
  });
  DESKTOP_DISPLAY_VOLUME_LEVELS.forEach((level) => {
    const blocked = desktopDisplayDDCBlockReason(display, "volume");
    const button = createDesktopDisplayButton(`音量${level}`, () => {
      desktopDisplayDDCAction(display, "volume", `display_volume_${level}_${target}`, `${desktopDisplayActionLabel(display)} 音量 ${level}`);
    }, !target || Boolean(blocked));
    button.title = blocked || `设置 ${desktopDisplayActionLabel(display)} 音量 ${level}`;
    adjustmentRow.appendChild(button);
  });
  control.appendChild(adjustmentRow);

  const powerRow = document.createElement("div");
  powerRow.className = "display-action-row display-action-row-power";
  const powerBlocked = desktopDisplayDDCBlockReason(display, "power");
  const offButton = createDesktopDisplayButton("关闭此屏", () => {
    desktopDisplayDDCAction(display, "power", `display_power_off_${target}`, `${desktopDisplayActionLabel(display)} 关闭屏`, desktopDisplayPowerOffConfirmMessage(display));
  }, !target || Boolean(powerBlocked));
  offButton.classList.add("action-danger");
  offButton.title = powerBlocked || `关闭 ${desktopDisplayActionLabel(display)}`;
  powerRow.appendChild(offButton);
  const sleepButton = createDesktopDisplayButton("休眠此屏", () => {
    desktopDisplayDDCAction(display, "power", `display_sleep_${target}`, `${desktopDisplayActionLabel(display)} 休眠屏`, desktopDisplayPowerOffConfirmMessage(display, "休眠"));
  }, !target || Boolean(powerBlocked));
  sleepButton.classList.add("action-danger");
  sleepButton.title = powerBlocked || `休眠 ${desktopDisplayActionLabel(display)}`;
  powerRow.appendChild(sleepButton);
  const onButton = createDesktopDisplayButton("打开此屏", () => {
    desktopDisplayDDCAction(display, "power", `display_power_on_${target}`, `${desktopDisplayActionLabel(display)} 打开屏`);
  }, !target || Boolean(powerBlocked));
  onButton.title = powerBlocked || `打开 ${desktopDisplayActionLabel(display)}`;
  powerRow.appendChild(onButton);
  control.appendChild(powerRow);
  actions.appendChild(control);
  card.appendChild(actions);
  return card;
}

function createDesktopDisplayButton(label, action, disabled) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = label;
  button.disabled = Boolean(disabled);
  button.addEventListener("click", action);
  return button;
}

function desktopMiniPill(label) {
  const pill = document.createElement("span");
  pill.className = "mini-pill";
  pill.textContent = label;
  return pill;
}

function renderDesktopDisplaysFromLastState() {
  renderDesktopDisplays(desktopLastDisplays, desktopLastDisplayError, desktopLastCast);
}

function syncDesktopPreviewTitle(display) {
  if (!desktopUI.previewTitle || !desktopUI.previewRefreshButton) {
    return;
  }
  const label = display ? desktopDisplayActionLabel(display) : "主屏";
  desktopUI.previewTitle.textContent = `${label} 快照`;
  desktopUI.previewRefreshButton.textContent = `刷新 ${label}`;
}

async function desktopDisplayHostAction(display, action) {
  try {
    await desktopRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", label: desktopDisplayActionLabel(display), action },
    });
    await refreshDesktopInfo();
    showDesktopOsd("显示器动作已发送", desktopDisplayActionLabel(display));
  } catch (error) {
    showDesktopOsd(error.message || "显示器动作失败", desktopDisplayActionLabel(display));
  }
}

async function identifyAllDesktopDisplays() {
  if (!desktopUI.displayIdentifyAllButton) {
    return;
  }
  if (desktopLastDisplayError || !desktopLastDisplays.length) {
    desktopUI.displayStatus.textContent = desktopLastDisplayError || "没有可识别的 E 屏";
    return;
  }
  desktopUI.displayIdentifyAllButton.disabled = true;
  const previous = desktopUI.displayIdentifyAllButton.textContent;
  desktopUI.displayIdentifyAllButton.textContent = "识别中";
  desktopUI.displayStatus.textContent = "正在识别全部 E 屏";
  try {
    await desktopRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", action: "display_identify_all" },
    });
    desktopUI.displayStatus.textContent = "已识别全部 E 屏";
    showDesktopOsd("已识别全部 E 屏", "显示器");
  } catch (error) {
    desktopUI.displayStatus.textContent = error.message;
    showDesktopOsd(error.message, "显示器");
  } finally {
    desktopUI.displayIdentifyAllButton.disabled = false;
    desktopUI.displayIdentifyAllButton.textContent = previous;
  }
}

async function probeDesktopDisplayCapabilities(display, sourceElement) {
  const target = desktopDisplayTarget(display);
  if (!target) {
    return;
  }
  desktopDisplayCapabilities[target] = { loading: true };
  renderDesktopDisplaysFromLastState();
  try {
    const result = await desktopRequest("/api/displays/probe", {
      method: "POST",
      body: { targetId: target },
    });
    desktopDisplayCapabilities[target] = result;
    sourceElement?.classList.add("is-feedback");
    window.setTimeout(() => sourceElement?.classList.remove("is-feedback"), 360);
    showDesktopOsd(desktopDisplayCapabilityToast(result), desktopDisplayActionLabel(display));
  } catch (error) {
    desktopDisplayCapabilities[target] = { error: error.message };
    showDesktopOsd(error.message, desktopDisplayActionLabel(display));
  }
  renderDesktopDisplaysFromLastState();
}

async function desktopDisplayDDCAction(display, feature, action, label, confirmMessage = "") {
  const blocked = desktopDisplayDDCBlockReason(display, feature);
  if (blocked) {
    showDesktopOsd(blocked, desktopDisplayActionLabel(display));
    return;
  }
  const confirmed = Boolean(confirmMessage);
  if (confirmMessage && !window.confirm(confirmMessage)) {
    return;
  }
  try {
    await desktopRequest("/api/host/action", {
      method: "POST",
      body: { type: "system", label, action, confirm: confirmed },
    });
    await refreshDesktopInfo();
    showDesktopOsd(`${label} 已发送`, desktopDisplayActionLabel(display));
  } catch (error) {
    showDesktopOsd(error.message || `${label} 失败`, desktopDisplayActionLabel(display));
  }
}

function desktopDisplayTarget(display) {
  return display?.id || (display?.index ? `display-${display.index}` : "");
}

function desktopDisplayCode(display) {
  return `E${display?.index || "?"}`;
}

function desktopDisplayActionLabel(display) {
  const alias = String(display?.alias || "").trim();
  return alias ? `${desktopDisplayCode(display)} ${alias}` : desktopDisplayCode(display);
}

async function copyDesktopDisplayMap() {
  await copyDesktopText(desktopDisplayMapText(desktopLastInfo), "E 屏映射已复制", "显示器");
}

function desktopDisplayMapText(info = {}) {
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
  const activeCast = displays.find((display) => desktopDisplayTarget(display) === info.cast?.receiverDisplayId);
  lines.push(`Current Cast Display: ${activeCast ? desktopDisplayActionLabel(activeCast) : "-"}`);
  lines.push("Displays:");
  displays.forEach((display) => {
    const target = desktopDisplayTarget(display);
    const flags = [
      display.primary ? "primary" : "",
      target && target === desktopPreviewDisplayID ? "preview" : "",
      target && info.cast?.receiverDisplayId && target === info.cast.receiverDisplayId ? "current-cast" : "",
    ].filter(Boolean);
    lines.push(`- ${desktopDisplayActionLabel(display)}: ${display.width || "?"}x${display.height || "?"} @ ${display.x ?? 0},${display.y ?? 0}${flags.length ? ` [${flags.join(", ")}]` : ""}`);
    lines.push(`  System: ${display.name || display.deviceName || display.monitorId || display.id || "-"}`);
    lines.push(`  Target: ${target || "-"}`);
  });
  return lines.join("\n");
}

function desktopDisplayPreferredName(display) {
  return display?.alias || display?.name || display?.adapter || display?.deviceName || `显示器 ${desktopDisplayCode(display)}`;
}

function desktopDisplaySystemName(display) {
  return display?.alias && display?.name ? `系统：${display.name}` : (display?.deviceName || display?.monitorId || display?.id || "");
}

function desktopDisplayMeta(display) {
  const resolution = display?.width && display?.height ? `${display.width}×${display.height}` : "分辨率未知";
  const origin = Number.isFinite(display?.x) && Number.isFinite(display?.y) ? `坐标 ${display.x},${display.y}` : "坐标未知";
  return `${resolution} · ${origin}`;
}

function desktopDisplayCapabilityResult(display) {
  const target = desktopDisplayTarget(display);
  return target ? desktopDisplayCapabilities[target] : null;
}

function desktopDisplayCapabilitySummary(display) {
  const result = desktopDisplayCapabilityResult(display);
  if (!result) {
    return "未检测";
  }
  if (result.loading) {
    return "检测中";
  }
  if (result.error) {
    return "检测失败";
  }
  const details = [
    result.brightness?.supported ? desktopDisplayFeatureDetail("亮度", result.brightness) : "亮度不支持",
    result.inputSource?.supported ? desktopDisplayFeatureDetail("输入源", result.inputSource) : "输入源不支持",
    result.contrast?.supported ? desktopDisplayFeatureDetail("对比度", result.contrast) : "对比度不支持",
    result.volume?.supported ? desktopDisplayFeatureDetail("音量", result.volume) : "音量不支持",
    result.power?.supported ? "电源可控" : "电源不支持",
  ];
  return `${result.supported ? "可用" : "未确认"} · ${details.join(" · ")}`;
}

function desktopDisplayFeatureDetail(label, feature) {
  const max = Number(feature?.maximum || 0);
  return max > 0 ? `${label} ${feature.current}/${max}` : `${label}可控`;
}

function desktopDisplayDDCBlockReason(display, feature) {
  const result = desktopDisplayCapabilityResult(display);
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
  const label = desktopDisplayDDCFeatureLabel(feature);
  return `检测结果显示 ${desktopDisplayActionLabel(display)} 不支持 DDC/CI ${label}控制`;
}

function desktopDisplayDDCFeatureLabel(feature) {
  return {
    brightness: "亮度",
    contrast: "对比度",
    inputSource: "输入源",
    volume: "音量",
    power: "电源",
  }[feature] || "硬件";
}

function desktopDisplayCapabilityToast(result) {
  if (!result?.supported) {
    return result?.message || "未确认 DDC/CI 支持";
  }
  const details = [];
  if (result.brightness?.supported) {
    details.push(desktopDisplayFeatureDetail("亮度", result.brightness));
  }
  if (result.inputSource?.supported) {
    details.push(desktopDisplayFeatureDetail("输入源", result.inputSource));
  }
  if (result.contrast?.supported) {
    details.push(desktopDisplayFeatureDetail("对比度", result.contrast));
  }
  if (result.volume?.supported) {
    details.push(desktopDisplayFeatureDetail("音量", result.volume));
  }
  if (result.power?.supported) {
    details.push("电源可控");
  }
  return `DDC/CI：${details.join("，") || "可用"}`;
}

function desktopDisplayPowerOffConfirmMessage(display, verb = "关闭") {
  const notes = [];
  if (display?.primary) {
    notes.push("主屏");
  }
  if (desktopDisplayTarget(display) === desktopPreviewDisplayID) {
    notes.push("当前预览屏");
  }
  const scope = notes.length ? `这是${notes.join("、")}。` : "";
  return `确认${verb} ${desktopDisplayActionLabel(display)}？${scope}如果显示器不支持远程唤醒，可能需要手动打开。`;
}

function renderDesktopShutdown(info) {
  const shutdown = info?.active ? info : null;
  window.clearInterval(desktopShutdownTimer);
  desktopShutdownTimer = 0;

  const render = () => {
    if (!shutdown) {
      desktopUI.shutdownStatus.textContent = "未设置定时任务";
      return;
    }
    const label = shutdown.action === "restart" ? "重启" : "关机";
    const shutdownAt = new Date(shutdown.shutdownAt);
    const remainingMs = shutdownAt.getTime() - Date.now();
    if (!Number.isFinite(remainingMs) || remainingMs <= 0) {
      desktopUI.shutdownStatus.textContent = `定时${label}即将执行`;
      return;
    }
    desktopUI.shutdownStatus.textContent = `已设置 ${formatTime(shutdownAt)} ${label}，剩余 ${formatRemaining(remainingMs)}`;
  };

  render();
  if (shutdown) {
    desktopShutdownTimer = window.setInterval(render, 1000);
  }
}

function renderDesktopUrls(urls) {
  desktopUI.urlList.replaceChildren(...urls.map((item) => {
    const link = document.createElement("a");
    link.href = item;
    link.target = "_blank";
    link.rel = "noreferrer";
    link.className = "ghost-link";
    link.textContent = item;
    return link;
  }));
}

function renderDesktopLaunchGrid(container, items, launchers, isTV) {
  const launcherById = new Map(launchers.map((launcher) => [launcher.id, launcher]));
  if (!items.length) {
    container.replaceChildren(createDesktopStackItem(isTV ? "暂无 TV Mode" : "暂无启动入口", [
      isTV ? "在手机端启动器中勾选 TV Mode 后会出现在这里" : "在手机端启动器管理中新增网页或本地命令",
    ]));
    return;
  }
  container.replaceChildren(...items.map((item) => createDesktopLaunchTile(item, launcherById, isTV)));
}

function createDesktopLaunchTile(item, launcherById, isTV) {
  const linkedLauncher = isTV ? launcherById.get(item.launcherId) : item;
  const actionLabel = isTV ? "打开并全屏" : "直接打开";
  const card = document.createElement("button");
  card.type = "button";
  card.className = isTV ? "quick-card launch-tile is-tv" : "launch-card launch-tile";
  card.setAttribute("aria-label", `${actionLabel}：${item.name || "启动入口"}`);

  const head = document.createElement("span");
  head.className = "launch-card-head";
  const badge = document.createElement("span");
  badge.className = "launch-card-badge";
  badge.textContent = isTV ? "TV" : desktopLaunchKindLabel(item.kind);
  head.appendChild(badge);

  const title = document.createElement("span");
  title.className = "launch-card-title";
  const name = document.createElement("strong");
  name.textContent = item.name || "未命名入口";
  title.appendChild(name);
  const meta = document.createElement("small");
  meta.textContent = isTV
    ? desktopLaunchCategoryLabel(linkedLauncher?.category)
    : `${desktopLaunchKindLabel(item.kind)} · ${desktopLaunchCategoryLabel(item.category)}`;
  title.appendChild(meta);
  head.appendChild(title);
  card.appendChild(head);

  const target = document.createElement("span");
  target.className = "launch-card-target";
  target.textContent = desktopLaunchTargetLabel(item, linkedLauncher, isTV);
  card.appendChild(target);

  const foot = document.createElement("span");
  foot.className = "launch-card-foot";
  const lastUsed = document.createElement("span");
  lastUsed.className = "launch-card-last";
  lastUsed.textContent = desktopLaunchLastUsedLabel(isTV ? linkedLauncher?.lastUsedAt : item.lastUsedAt);
  foot.appendChild(lastUsed);
  const action = document.createElement("span");
  action.className = "launch-card-action";
  action.textContent = actionLabel;
  foot.appendChild(action);
  card.appendChild(foot);

  card.addEventListener("click", () => launchDesktopEntry(item, card, isTV));
  return card;
}

async function launchDesktopEntry(item, sourceElement, isTV) {
  sourceElement.disabled = true;
  try {
    await desktopRequest("/api/host/action", {
      method: "POST",
      body: { type: isTV ? "tv" : "launcher", targetId: item.id },
    });
    sourceElement.classList.add("is-feedback");
    window.setTimeout(() => sourceElement.classList.remove("is-feedback"), 360);
    showDesktopOsd(isTV ? `TV Mode：${item.name || "已启动"}` : `已打开：${item.name || "启动器"}`, "启动器");
    await refreshDesktopInfo();
  } catch (error) {
    showDesktopOsd(error.message, item.name || "启动失败");
  } finally {
    sourceElement.disabled = false;
  }
}

function desktopLaunchKindLabel(kind) {
  const key = String(kind || "").toLowerCase();
  return DESKTOP_LAUNCH_KIND_LABELS[key] || (kind ? String(kind) : "启动器");
}

function desktopLaunchCategoryLabel(category) {
  const key = String(category || "").toLowerCase();
  return DESKTOP_LAUNCH_CATEGORY_LABELS[key] || (category ? String(category) : "未分类");
}

function desktopLaunchTargetLabel(item, linkedLauncher, isTV) {
  if (isTV) {
    const target = linkedLauncher?.name || item.launcherId || "未绑定目标";
    const key = item.fullscreenKey ? String(item.fullscreenKey).toUpperCase() : "无全屏键";
    return `${target} · ${key}`;
  }
  if (String(item.kind || "").toLowerCase() === "url") {
    try {
      const url = new URL(item.target);
      return url.hostname.replace(/^www\./, "") || item.target;
    } catch {
      return item.target || item.description || "网页";
    }
  }
  return item.description || item.target || desktopLaunchKindLabel(item.kind);
}

function desktopLaunchLastUsedLabel(value) {
  if (!value) {
    return "未使用";
  }
  const time = new Date(value).getTime();
  if (!Number.isFinite(time)) {
    return "最近使用";
  }
  const delta = Date.now() - time;
  if (delta < 60 * 1000) {
    return "刚用过";
  }
  if (delta < 60 * 60 * 1000) {
    return `${Math.max(1, Math.round(delta / 60 / 1000))} 分钟前`;
  }
  if (delta < 24 * 60 * 60 * 1000) {
    return `${Math.max(1, Math.round(delta / 60 / 60 / 1000))} 小时前`;
  }
  if (delta < 7 * 24 * 60 * 60 * 1000) {
    return `${Math.max(1, Math.round(delta / 24 / 60 / 60 / 1000))} 天前`;
  }
  return formatTime(value);
}

function renderDesktopMacroGrid(macros) {
  if (!macros.length) {
    desktopUI.macroGrid.replaceChildren(createDesktopStackItem("暂无自定义宏", []));
    return;
  }
  desktopUI.macroGrid.replaceChildren(...macros.map((macro) => {
    const card = document.createElement("article");
    card.className = "macro-card";
    if (macro.confirm) {
      card.classList.add("needs-confirm");
    }

    const head = document.createElement("div");
    head.className = "macro-card-head";
    const icon = document.createElement("span");
    icon.className = "macro-icon";
    icon.textContent = macro.icon || "◇";
    head.appendChild(icon);

    const titleWrap = document.createElement("div");
    titleWrap.className = "display-title";
    const title = document.createElement("strong");
    title.textContent = macro.name || "未命名宏";
    titleWrap.appendChild(title);
    const description = document.createElement("span");
    description.className = "inline-note";
    description.textContent = macro.description || `${macro.steps?.length || 0} 个步骤`;
    titleWrap.appendChild(description);
    head.appendChild(titleWrap);
    card.appendChild(head);

    const action = document.createElement("button");
    action.type = "button";
    action.className = "dock-button";
    action.textContent = macro.confirm ? "确认后执行" : "执行";
    action.addEventListener("click", async () => {
      if (macro.confirm && !window.confirm(`确认执行“${macro.name || "宏命令"}”？`)) {
        return;
      }
      await desktopRequest("/api/host/action", {
        method: "POST",
        body: { type: "macro", targetId: macro.id, confirm: Boolean(macro.confirm) },
      });
      await refreshDesktopInfo();
    });
    card.appendChild(action);
    return card;
  }));
}

function renderDesktopDevices(devices) {
  if (!devices.length) {
    desktopUI.deviceList.replaceChildren(createDesktopStackItem("暂无已配对设备", []));
    return;
  }
  desktopUI.deviceList.replaceChildren(...devices.map((device) => {
    const item = createDesktopStackItem(device.label || "未命名设备", [
      device.active ? "当前主控" : "已配对",
      `配对时间：${formatTime(device.pairedAt)}`,
      `最近活跃：${formatTime(device.lastSeen)}`,
    ]);
    const status = item.querySelector(".inline-note");
    if (status) {
      status.classList.add("device-status-pill");
    }
    if (device.active) {
      item.classList.add("is-active");
      status?.classList.add("is-active");
    }
    return item;
  }));
}

function renderDesktopFiles(files) {
  pruneDesktopSelectedFileIDs(files);
  if (desktopUI.fileClearButton) {
    desktopUI.fileClearButton.disabled = !files.length;
  }
  renderDesktopFileFolderOptions(files);
  renderDesktopFileFolderBrowser(files);
  const filtered = sortDesktopFiles(filterDesktopFiles(files), desktopUI.fileSortSelect?.value || "newest");
  renderDesktopFileSelectionState(filtered);
  if (!files.length) {
    desktopUI.fileList.replaceChildren(createDesktopStackItem("暂无传输文件", []));
    return;
  }
  if (!filtered.length) {
    desktopUI.fileList.replaceChildren(createDesktopStackItem("没有匹配文件", []));
    return;
  }
  desktopUI.fileList.replaceChildren(...filtered.map((file) => {
    const item = createDesktopStackItem(file.name || "未命名文件", [
      `${formatFileSize(file.size)} · ${formatTime(file.uploadedAt)}`,
      file.relativePath && file.relativePath !== file.name ? `路径：${file.relativePath}` : "",
      file.uploadedBy ? `上传：${file.uploadedBy}` : "本机暂存",
    ]);
    item.dataset.fileId = file.id || "";
    item.prepend(createDesktopFileSelectControl(file));
    const actions = document.createElement("div");
    actions.className = "device-actions";
    const download = document.createElement("a");
    download.className = "primary-button file-download-button";
    download.href = file.downloadUrl || `/api/files/download?id=${encodeURIComponent(file.id || "")}`;
    download.target = "_blank";
    download.rel = "noreferrer";
    download.textContent = "下载";
    actions.appendChild(download);
    const copyLink = document.createElement("button");
    copyLink.type = "button";
    copyLink.className = "action-button";
    copyLink.textContent = "复制链接";
    copyLink.addEventListener("click", () => copyDesktopFileDownloadLink(file));
    actions.appendChild(copyLink);
    if (desktopFileCastable(file)) {
      const cast = document.createElement("button");
      cast.type = "button";
      cast.className = "action-button action-strong";
      cast.textContent = "投屏";
      cast.addEventListener("click", () => castDesktopFile(file));
      actions.appendChild(cast);
      const queue = document.createElement("button");
      queue.type = "button";
      queue.className = "action-button";
      queue.textContent = "待播";
      queue.addEventListener("click", () => queueDesktopFile(file));
      actions.appendChild(queue);
      const favorite = document.createElement("button");
      favorite.type = "button";
      favorite.className = "action-button";
      favorite.textContent = desktopFileIsFavorited(file) ? "已收藏" : "收藏";
      favorite.disabled = desktopFileIsFavorited(file);
      favorite.addEventListener("click", () => favoriteDesktopFile(file));
      actions.appendChild(favorite);
    }
    const rename = document.createElement("button");
    rename.type = "button";
    rename.className = "action-button";
    rename.textContent = "重命名";
    rename.addEventListener("click", () => enterDesktopFileRename(item, file));
    actions.appendChild(rename);
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "action-button action-danger";
    remove.textContent = "删除";
    remove.addEventListener("click", () => deleteDesktopFile(file));
    actions.appendChild(remove);
    item.appendChild(actions);
    return item;
  }));
}

function pruneDesktopSelectedFileIDs(files) {
  const existing = new Set((files || []).map((file) => file.id).filter(Boolean));
  [...desktopSelectedFileIDs].forEach((id) => {
    if (!existing.has(id)) {
      desktopSelectedFileIDs.delete(id);
    }
  });
}

function renderDesktopFileSelectionState(visibleFiles = currentVisibleDesktopFiles()) {
  const selectedCount = desktopSelectedFileIDs.size;
  const selectedFiles = selectedDesktopFiles(visibleFiles);
  const selectedCastableCount = selectedFiles.filter(desktopFileCastable).length;
  const selectedFavoriteableCount = selectedFiles.filter((file) => desktopFileCastable(file) && !desktopFileIsFavorited(file)).length;
  const visibleSelectable = (visibleFiles || []).map((file) => file.id).filter(Boolean);
  const visibleUnselected = visibleSelectable.filter((id) => !desktopSelectedFileIDs.has(id));
  if (desktopUI.fileSelectVisibleButton) {
    desktopUI.fileSelectVisibleButton.disabled = visibleUnselected.length === 0;
    desktopUI.fileSelectVisibleButton.textContent = visibleSelectable.length > 0 && visibleUnselected.length === 0 ? "已全选" : "全选当前";
  }
  if (desktopUI.fileClearSelectionButton) {
    desktopUI.fileClearSelectionButton.disabled = selectedCount === 0;
  }
  if (desktopUI.fileCastSelectedButton) {
    desktopUI.fileCastSelectedButton.disabled = selectedCastableCount === 0;
    desktopUI.fileCastSelectedButton.textContent = selectedCastableCount > 0 ? `投屏选中 ${selectedCastableCount}` : "投屏选中";
  }
  if (desktopUI.fileQueueSelectedButton) {
    desktopUI.fileQueueSelectedButton.disabled = selectedCastableCount === 0;
    desktopUI.fileQueueSelectedButton.textContent = selectedCastableCount > 0 ? `待播选中 ${selectedCastableCount}` : "待播选中";
  }
  if (desktopUI.fileFavoriteSelectedButton) {
    desktopUI.fileFavoriteSelectedButton.disabled = selectedFavoriteableCount === 0;
    desktopUI.fileFavoriteSelectedButton.textContent = selectedFavoriteableCount > 0 ? `收藏选中 ${selectedFavoriteableCount}` : "收藏选中";
  }
  if (desktopUI.fileCopySelectedLinksButton) {
    desktopUI.fileCopySelectedLinksButton.disabled = selectedCount === 0;
    desktopUI.fileCopySelectedLinksButton.textContent = selectedCount > 0 ? `复制链接 ${selectedCount}` : "复制选中链接";
  }
  if (desktopUI.fileMoveSelectedButton) {
    desktopUI.fileMoveSelectedButton.disabled = selectedCount === 0;
    desktopUI.fileMoveSelectedButton.textContent = selectedCount > 0 ? `移动选中 ${selectedCount}` : "移动选中";
  }
  if (desktopUI.fileDownloadSelectedButton) {
    desktopUI.fileDownloadSelectedButton.disabled = selectedCount === 0;
    desktopUI.fileDownloadSelectedButton.textContent = selectedCount > 0 ? `下载选中 ${selectedCount}` : "下载选中";
  }
  if (desktopUI.fileDeleteSelectedButton) {
    desktopUI.fileDeleteSelectedButton.disabled = selectedCount === 0;
    desktopUI.fileDeleteSelectedButton.textContent = selectedCount > 0 ? `删除选中 ${selectedCount}` : "删除选中";
  }
}

function currentVisibleDesktopFiles() {
  return sortDesktopFiles(filterDesktopFiles(desktopLastInfo?.files || []), desktopUI.fileSortSelect?.value || "newest");
}

function selectVisibleDesktopFiles() {
  const ids = currentVisibleDesktopFiles().map((file) => file.id).filter(Boolean);
  if (!ids.length) {
    showDesktopOsd("当前没有可选择的文件", "文件");
    return;
  }
  ids.forEach((id) => desktopSelectedFileIDs.add(id));
  showDesktopOsd(`已选择当前 ${ids.length} 个文件`, "文件");
  renderDesktopFiles(desktopLastInfo?.files || []);
}

function clearDesktopFileSelection() {
  if (!desktopSelectedFileIDs.size) {
    return;
  }
  desktopSelectedFileIDs.clear();
  showDesktopOsd("已取消选择", "文件");
  renderDesktopFiles(desktopLastInfo?.files || []);
}

async function copySelectedDesktopFileLinks() {
  const files = selectedDesktopFiles();
  if (!files.length) {
    showDesktopOsd("请先选择文件", "文件");
    return;
  }
  const links = files.map((file) => desktopFileDownloadURL(file)).join("\n");
  await copyDesktopText(links, `已复制 ${files.length} 个下载链接`, "文件");
}

function selectedDesktopFileMoveDefault(files = selectedDesktopFiles()) {
  if (files.length) {
    const folders = new Set(files.map(desktopFileFolderPath));
    if (folders.size === 1) {
      return [...folders][0] || "";
    }
  }
  return desktopFileFolderPathFromFilter(desktopUI.fileFolderFilter?.value || "all") || "";
}

function desktopFileFolderFilterFromFolder(folder) {
  const path = String(folder || "").trim().replaceAll("\\", "/").split("/").filter(Boolean).join("/");
  return path ? `folder:${path}` : "root";
}

function selectedDesktopFiles(visibleFiles = currentVisibleDesktopFiles()) {
  const output = [];
  const seen = new Set();
  const pushSelected = (file) => {
    const id = file?.id;
    if (!id || seen.has(id) || !desktopSelectedFileIDs.has(id)) {
      return;
    }
    seen.add(id);
    output.push(file);
  };
  (visibleFiles || []).forEach(pushSelected);
  (desktopLastInfo?.files || []).forEach(pushSelected);
  return output;
}

function selectedDesktopCastableFiles(visibleFiles) {
  return selectedDesktopFiles(visibleFiles).filter(desktopFileCastable);
}

function createDesktopFileSelectControl(file) {
  const label = document.createElement("label");
  label.className = "file-select-control";
  const input = document.createElement("input");
  input.type = "checkbox";
  input.disabled = !file.id;
  input.checked = desktopSelectedFileIDs.has(file.id);
  input.setAttribute("aria-label", `选择 ${file.name || "未命名文件"}`);
  input.addEventListener("change", () => {
    if (input.checked) {
      desktopSelectedFileIDs.add(file.id);
    } else {
      desktopSelectedFileIDs.delete(file.id);
    }
    renderDesktopFiles(desktopLastInfo?.files || []);
  });
  const text = document.createElement("span");
  text.textContent = "选择";
  label.append(input, text);
  return label;
}

function filterDesktopFiles(files) {
  const query = String(desktopUI.fileSearchInput?.value || "").trim().toLowerCase();
  const type = String(desktopUI.fileTypeFilter?.value || "all");
  const folder = String(desktopUI.fileFolderFilter?.value || "all");
  return (files || []).filter((file) => {
    if (!desktopFileMatchesType(file, type)) {
      return false;
    }
    if (!desktopFileMatchesFolder(file, folder)) {
      return false;
    }
    if (!query) {
      return true;
    }
    return desktopFileSearchValues(file).some((value) => String(value || "").toLowerCase().includes(query));
  });
}

function renderDesktopFileFolderOptions(files) {
  if (!desktopUI.fileFolderFilter) {
    return;
  }
  const options = desktopFileFolderFilterOptions(files);
  const current = desktopUI.fileFolderFilter.value || "all";
  const selected = current === "all" || options.some((option) => option.value === current) ? current : "all";
  const optionElements = [new Option("全部目录", "all")];
  options.forEach((option) => {
    optionElements.push(new Option(option.label, option.value));
  });
  desktopUI.fileFolderFilter.replaceChildren(...optionElements);
  desktopUI.fileFolderFilter.value = selected;
  desktopUI.fileFolderFilter.disabled = options.length === 0;
}

function renderDesktopFileFolderBrowser(files) {
  if (!desktopUI.fileFolderTrail || !desktopUI.fileFolderBrowser) {
    return;
  }
  const current = desktopUI.fileFolderFilter?.value || "all";
  const folders = desktopFileFolderBrowserEntries(files, current);
  desktopUI.fileFolderTrail.replaceChildren(...desktopFileFolderTrailItems(current).map((item) => createDesktopFileFolderButton(item, "file-folder-crumb", item.value === current)));
  if (!folders.length) {
    desktopUI.fileFolderBrowser.replaceChildren(createDesktopFileFolderEmpty(current === "all" ? "暂无目录" : "没有子目录"));
    return;
  }
  desktopUI.fileFolderBrowser.replaceChildren(...folders.map((item) => createDesktopFileFolderButton(item, "file-folder-chip", item.value === current)));
}

function createDesktopFileFolderButton(item, className, active = false) {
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
  button.addEventListener("click", () => selectDesktopFileFolderFilter(item.value));
  return button;
}

function createDesktopFileFolderEmpty(text) {
  const item = document.createElement("span");
  item.className = "inline-note";
  item.textContent = text;
  return item;
}

function selectDesktopFileFolderFilter(value) {
  if (desktopUI.fileFolderFilter) {
    desktopUI.fileFolderFilter.value = value || "all";
  }
  renderDesktopFiles(desktopLastInfo?.files || []);
}

function desktopFileFolderTrailItems(filter) {
  const folder = desktopFileFolderPathFromFilter(filter);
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

function desktopFileFolderBrowserEntries(files, filter) {
  const current = desktopFileFolderPathFromFilter(filter);
  const entries = new Map();
  let rootCount = 0;
  (files || []).forEach((file) => {
    const folder = desktopFileFolderPath(file);
    if (!folder) {
      rootCount += 1;
    }
    const child = desktopFileFolderDirectChild(folder, current);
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

function desktopFileFolderDirectChild(folder, current) {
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

function desktopFileFolderPathFromFilter(filter) {
  if (!filter || filter === "all") {
    return null;
  }
  if (filter === "root") {
    return "";
  }
  return filter.startsWith("folder:") ? filter.slice("folder:".length) : null;
}

function desktopFileFolderFilterOptions(files) {
  const counts = new Map();
  (files || []).forEach((file) => {
    const folder = desktopFileFolderPath(file);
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

function desktopFileMatchesFolder(file, folderFilter) {
  if (!folderFilter || folderFilter === "all") {
    return true;
  }
  const folder = desktopFileFolderPath(file);
  if (folderFilter === "root") {
    return folder === "";
  }
  if (!folderFilter.startsWith("folder:")) {
    return true;
  }
  const target = folderFilter.slice("folder:".length);
  return folder === target || folder.startsWith(`${target}/`);
}

function desktopFileFolderPath(file) {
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

function sortDesktopFiles(files, order) {
  return [...(files || [])].sort((a, b) => compareDesktopFiles(a, b, order));
}

function compareDesktopFiles(a, b, order) {
  switch (order) {
    case "oldest":
      return compareDesktopFileTime(a, b) || compareDesktopFileName(a, b);
    case "name":
      return compareDesktopFileName(a, b) || compareDesktopFileTime(b, a);
    case "size":
      return Number(b?.size || 0) - Number(a?.size || 0) || compareDesktopFileName(a, b);
    case "newest":
    default:
      return compareDesktopFileTime(b, a) || compareDesktopFileName(a, b);
  }
}

function compareDesktopFileTime(a, b) {
  return (Date.parse(a?.uploadedAt || "") || 0) - (Date.parse(b?.uploadedAt || "") || 0);
}

function compareDesktopFileName(a, b) {
  return String(a?.relativePath || a?.name || a?.id || "").localeCompare(String(b?.relativePath || b?.name || b?.id || ""), "zh-Hans", { numeric: true, sensitivity: "base" });
}

function desktopFileSearchValues(file) {
  return [
    file?.name,
    file?.relativePath,
    file?.uploadedBy,
    file?.contentType,
    file?.id,
  ];
}

function desktopFileMediaKind(file) {
  const type = String(file?.contentType || "").toLowerCase();
  if (type.startsWith("video/")) {
    return "video";
  }
  if (type.startsWith("audio/")) {
    return "audio";
  }
  const ext = String(file?.name || "").split(".").pop()?.toLowerCase() || "";
  if (DESKTOP_VIDEO_FILE_EXTENSIONS.has(ext)) {
    return "video";
  }
  if (DESKTOP_AUDIO_FILE_EXTENSIONS.has(ext)) {
    return "audio";
  }
  return "other";
}

function desktopFileMatchesType(file, type) {
  if (!type || type === "all") {
    return true;
  }
  const kind = desktopFileMediaKind(file);
  if (type === "other") {
    return kind === "other";
  }
  return kind === type;
}

function desktopFileStreamURL(file) {
  const raw = file?.streamUrl || "";
  if (!raw) {
    return "";
  }
  return new URL(raw, window.location.href).toString();
}

function desktopFileCastable(file) {
  return Boolean(file?.castable && desktopFileStreamURL(file));
}

function desktopFileCastPayload(file) {
  const url = desktopFileStreamURL(file);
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

function desktopNormalizeCastURL(value) {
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

function desktopFileIsFavorited(file) {
  const url = desktopNormalizeCastURL(desktopFileStreamURL(file));
  if (!url) {
    return false;
  }
  return (desktopLastInfo?.castFavorites || []).some((item) => desktopNormalizeCastURL(item.url) === url);
}

async function desktopStartCastPayload(payload) {
  await desktopRequest("/api/cast/start", {
    method: "POST",
    body: payload,
  });
}

async function desktopQueueCastPayload(payload) {
  await desktopRequest("/api/cast/queue", {
    method: "POST",
    body: payload,
  });
}

async function desktopSaveCastFavoritePayload(payload) {
  await desktopRequest("/api/cast/favorites/save", {
    method: "POST",
    body: payload,
  });
}

async function castDesktopFile(file) {
  const payload = desktopFileCastPayload(file);
  if (!payload) {
    showDesktopOsd("文件不能投屏", "文件");
    return false;
  }
  try {
    await desktopStartCastPayload(payload);
    showDesktopOsd("已投屏文件", file.name || "文件");
    await refreshDesktopInfo();
    return true;
  } catch (error) {
    showDesktopOsd(error.message || "投屏失败", "文件");
    return false;
  }
}

async function queueDesktopFile(file) {
  const payload = desktopFileCastPayload(file);
  if (!payload) {
    showDesktopOsd("文件不能加入待播", "文件");
    return false;
  }
  try {
    await desktopQueueCastPayload(payload);
    showDesktopOsd("文件已加入待播", file.name || "文件");
    await refreshDesktopInfo();
    return true;
  } catch (error) {
    showDesktopOsd(error.message || "加入待播失败", "文件");
    return false;
  }
}

async function favoriteDesktopFile(file) {
  const payload = desktopFileCastPayload(file);
  if (!payload) {
    showDesktopOsd("文件不能收藏", "文件");
    return false;
  }
  try {
    await desktopSaveCastFavoritePayload(payload);
    showDesktopOsd("已收藏本地媒体", file.name || "文件");
    await refreshDesktopInfo();
    return true;
  } catch (error) {
    showDesktopOsd(error.message || "收藏失败", "文件");
    return false;
  }
}

async function castSelectedDesktopFiles() {
  if (!desktopSelectedFileIDs.size) {
    showDesktopOsd("请先选择文件", "文件");
    return false;
  }
  const files = selectedDesktopCastableFiles();
  if (!files.length) {
    showDesktopOsd("选中文件里没有可投屏的音视频", "文件");
    return false;
  }
  if (desktopUI.fileCastSelectedButton) {
    desktopUI.fileCastSelectedButton.disabled = true;
  }
  if (desktopUI.fileQueueSelectedButton) {
    desktopUI.fileQueueSelectedButton.disabled = true;
  }
  const [first, ...rest] = files;
  try {
    await desktopStartCastPayload(desktopFileCastPayload(first));
  } catch (error) {
    showDesktopOsd(error.message || "投屏失败", "文件");
    renderDesktopFileSelectionState();
    return false;
  }
  let queued = 0;
  let failed = 0;
  for (const file of rest) {
    const payload = desktopFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await desktopQueueCastPayload(payload);
      queued += 1;
    } catch {
      failed += 1;
    }
  }
  showDesktopOsd(
    rest.length
      ? (failed ? `已投屏 1 个，${queued} 个加入待播，${failed} 个失败` : `已投屏 1 个，${queued} 个加入待播`)
      : "已投屏选中文件",
    "文件",
  );
  await refreshDesktopInfo();
  return true;
}

async function queueSelectedDesktopFiles() {
  if (!desktopSelectedFileIDs.size) {
    showDesktopOsd("请先选择文件", "文件");
    return false;
  }
  const files = selectedDesktopCastableFiles();
  if (!files.length) {
    showDesktopOsd("选中文件里没有可待播的音视频", "文件");
    return false;
  }
  if (desktopUI.fileQueueSelectedButton) {
    desktopUI.fileQueueSelectedButton.disabled = true;
  }
  let queued = 0;
  let failed = 0;
  for (const file of files) {
    const payload = desktopFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await desktopQueueCastPayload(payload);
      queued += 1;
    } catch {
      failed += 1;
    }
  }
  showDesktopOsd(
    queued
      ? (failed ? `已把 ${queued} 个文件加入待播，${failed} 个失败` : `已把 ${queued} 个文件加入待播`)
      : (failed ? `待播失败 ${failed} 个文件` : "没有文件加入待播"),
    "文件",
  );
  await refreshDesktopInfo();
  return queued > 0;
}

async function favoriteSelectedDesktopFiles() {
  if (!desktopSelectedFileIDs.size) {
    showDesktopOsd("请先选择文件", "文件");
    return false;
  }
  const castable = selectedDesktopCastableFiles();
  if (!castable.length) {
    showDesktopOsd("选中文件里没有可收藏的音视频", "文件");
    return false;
  }
  const files = castable.filter((file) => !desktopFileIsFavorited(file));
  if (!files.length) {
    showDesktopOsd("选中音视频已在收藏中", "文件");
    return false;
  }
  if (desktopUI.fileFavoriteSelectedButton) {
    desktopUI.fileFavoriteSelectedButton.disabled = true;
  }
  let saved = 0;
  let failed = 0;
  for (const file of files) {
    const payload = desktopFileCastPayload(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    try {
      await desktopSaveCastFavoritePayload(payload);
      saved += 1;
    } catch {
      failed += 1;
    }
  }
  showDesktopOsd(
    saved
      ? (failed ? `已收藏 ${saved} 个文件，${failed} 个失败` : `已收藏 ${saved} 个文件`)
      : (failed ? `收藏失败 ${failed} 个文件` : "没有文件被收藏"),
    "文件",
  );
  await refreshDesktopInfo();
  return saved > 0;
}

function enterDesktopFileRename(item, file) {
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
      showDesktopOsd("文件名不能为空", "文件");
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
      await renameDesktopFile(file, name);
    } catch (error) {
      showDesktopOsd(error.message || "文件重命名失败", "文件");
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

async function renameDesktopFile(file, name) {
  await desktopRequest("/api/files/rename", {
    method: "POST",
    body: { id: file.id, name },
  });
  await refreshDesktopInfo();
  showDesktopOsd("文件已重命名", name);
}

async function deleteDesktopFile(file) {
  if (!window.confirm(`确认删除“${file.name || "未命名文件"}”？`)) {
    return;
  }
  await desktopRequest("/api/files/delete", {
    method: "POST",
    body: { id: file.id },
  });
  await refreshDesktopInfo();
}

async function deleteSelectedDesktopFiles() {
  const ids = [...desktopSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showDesktopOsd("请先选择文件", "文件");
    return;
  }
  if (!window.confirm(`确认删除 ${ids.length} 个已上传文件？`)) {
    return;
  }
  desktopUI.fileDeleteSelectedButton.disabled = true;
  try {
    const result = await desktopRequest("/api/files/delete-batch", {
      method: "POST",
      body: { ids },
    });
    desktopSelectedFileIDs.clear();
    await refreshDesktopInfo();
    showDesktopOsd(result.count ? `已删除 ${result.count} 个文件` : "没有文件被删除", "文件");
  } catch (error) {
    showDesktopOsd(error.message || "批量删除失败", "文件");
    renderDesktopFileSelectionState();
  }
}

async function downloadSelectedDesktopFiles() {
  const ids = [...desktopSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showDesktopOsd("请先选择文件", "文件");
    return;
  }
  desktopUI.fileDownloadSelectedButton.disabled = true;
  try {
    const response = await fetch("/api/files/download-batch", {
      method: "POST",
      headers: {
        Accept: "application/zip",
        "Content-Type": "application/json",
      },
      body: JSON.stringify({ ids }),
    });
    if (!response.ok) {
      throw new Error(await desktopResponseErrorMessage(response, "打包下载失败"));
    }
    const blob = await response.blob();
    saveDesktopBlobDownload(blob, desktopResponseFilename(response) || "caatv-files.zip");
    showDesktopOsd(`已打包 ${ids.length} 个文件`, "文件");
  } catch (error) {
    showDesktopOsd(error.message || "打包下载失败", "文件");
  } finally {
    renderDesktopFileSelectionState();
  }
}

async function moveSelectedDesktopFiles() {
  const ids = [...desktopSelectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showDesktopOsd("请先选择文件", "文件");
    return;
  }
  const folder = window.prompt("目标目录（留空表示根目录）", selectedDesktopFileMoveDefault());
  if (folder === null) {
    return;
  }
  desktopUI.fileMoveSelectedButton.disabled = true;
  try {
    const result = await desktopRequest("/api/files/move-batch", {
      method: "POST",
      body: { ids, folder },
    });
    desktopSelectedFileIDs.clear();
    if (desktopUI.fileFolderFilter) {
      desktopUI.fileFolderFilter.value = desktopFileFolderFilterFromFolder(result.folder);
    }
    await refreshDesktopInfo();
    showDesktopOsd(result.count ? `已移动 ${result.count} 个文件` : "没有文件被移动", "文件");
  } catch (error) {
    showDesktopOsd(error.message || "移动文件失败", "文件");
    renderDesktopFileSelectionState();
  }
}

async function copyDesktopFileDownloadLink(file) {
  await copyDesktopText(desktopFileDownloadURL(file), "文件下载链接已复制", "文件");
}

function desktopFileDownloadURL(file) {
  const raw = file?.downloadUrl || `/api/files/download?id=${encodeURIComponent(file?.id || "")}`;
  return new URL(raw, window.location.href).toString();
}

async function desktopResponseErrorMessage(response, fallback) {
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

function desktopResponseFilename(response) {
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

function saveDesktopBlobDownload(blob, filename) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "caatv-files.zip";
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

async function clearDesktopFiles() {
  const count = Number(desktopLastInfo?.files?.length || 0);
  if (!count) {
    showDesktopOsd("暂无可清空的文件", "文件");
    return;
  }
  if (!window.confirm(`确认删除 ${count} 个已上传文件？`)) {
    return;
  }
  desktopUI.fileClearButton.disabled = true;
  try {
    const result = await desktopRequest("/api/files/clear", { method: "POST" });
    desktopSelectedFileIDs.clear();
    await refreshDesktopInfo();
    showDesktopOsd(result.count ? `已清空 ${result.count} 个文件` : "文件已清空", "文件");
  } catch (error) {
    showDesktopOsd(error.message || "文件清空失败", "文件");
    desktopUI.fileClearButton.disabled = false;
  }
}

function renderDesktopDiscovery(discovery) {
  const status = discovery?.status || "Bonjour 状态未知";
  const devices = discovery?.devices || [];
  if (!devices.length) {
    desktopUI.discoveryList.replaceChildren(createDesktopStackItem(status, []));
    return;
  }
  desktopUI.discoveryList.replaceChildren(...devices.map((device) => createDesktopStackItem(device.name || "CAATV Host", [
    device.primaryURL || `${device.hostname || device.address || "-"}:${device.port || "-"}`,
    `来源：${device.source || "Bonjour"} · 最近发现：${formatTime(device.lastSeen)}`,
  ])));
}

function renderDesktopWake(targets, adapters, deviceName) {
  if (!targets.length) {
    desktopUI.wakeTargetList.replaceChildren(createDesktopStackItem("暂无唤醒目标", []));
  } else {
    desktopUI.wakeTargetList.replaceChildren(...targets.map((target) => {
      const item = createDesktopStackItem(target.name || "未命名目标", [
        `${target.mac || "-"} · ${target.broadcast || "255.255.255.255"}:${target.port || 9}`,
        target.lastUsedAt ? `最近唤醒：${formatTime(target.lastUsedAt)}` : "尚未发送唤醒包",
      ]);
      const actions = document.createElement("div");
      actions.className = "device-actions";
      const wake = document.createElement("button");
      wake.type = "button";
      wake.className = "primary-button";
      wake.textContent = "发送唤醒";
      wake.addEventListener("click", () => sendDesktopWakeTarget(target));
      actions.appendChild(wake);
      const remove = document.createElement("button");
      remove.type = "button";
      remove.className = "action-button action-danger";
      remove.textContent = "删除";
      remove.addEventListener("click", () => deleteDesktopWakeTarget(target));
      actions.appendChild(remove);
      item.appendChild(actions);
      return item;
    }));
  }

  if (!adapters.length) {
    desktopUI.wakeAdapterList.replaceChildren(createDesktopStackItem("未读取到可用于唤醒的本机网卡", []));
  } else {
    desktopUI.wakeAdapterList.replaceChildren(...adapters.map((adapter) => {
      const item = createDesktopStackItem(adapter.name || "本机网卡", [
        `${adapter.mac || "-"} · ${adapter.address || "-"}`,
        `广播地址：${adapter.broadcast || "255.255.255.255"}`,
      ]);
      item.classList.add("desktop-wake-adapter-item");

      const actions = document.createElement("div");
      actions.className = "device-actions wake-adapter-actions";
      const fill = document.createElement("button");
      fill.type = "button";
      fill.className = "action-button";
      fill.textContent = "填入";
      fill.addEventListener("click", () => fillDesktopWakeFromAdapter(adapter, deviceName));
      actions.appendChild(fill);

      const save = document.createElement("button");
      save.type = "button";
      save.className = "primary-button";
      save.textContent = "保存";
      save.addEventListener("click", () => saveDesktopWakeTargetFromAdapter(adapter, deviceName, save));
      actions.appendChild(save);

      const copy = document.createElement("button");
      copy.type = "button";
      copy.className = "action-button";
      copy.textContent = "复制";
      copy.addEventListener("click", () => copyDesktopWakeAdapterInfo(adapter, deviceName));
      actions.appendChild(copy);

      item.appendChild(actions);
      return item;
    }));
  }
}

function fillDesktopWakeFromAdapter(adapter, deviceName) {
  const payload = desktopWakePayloadFromAdapter(adapter, deviceName);
  desktopUI.wakeNameInput.value = payload.name;
  desktopUI.wakeMacInput.value = payload.mac;
  desktopUI.wakeBroadcastInput.value = payload.broadcast;
  desktopUI.wakePortInput.value = String(payload.port);
  showDesktopOsd("已填入唤醒信息", payload.name);
}

function desktopWakePayloadFromAdapter(adapter, deviceName) {
  return {
    name: `${deviceName || "CAATV"} ${adapter.name || "网卡"}`.slice(0, 36),
    mac: adapter.mac || "",
    broadcast: adapter.broadcast || "255.255.255.255",
    port: 9,
  };
}

async function saveDesktopWakeTargetFromAdapter(adapter, deviceName, sourceElement) {
  const payload = desktopWakePayloadFromAdapter(adapter, deviceName);
  if (!payload.mac) {
    showDesktopOsd("网卡缺少 MAC 地址", payload.name);
    return;
  }
  sourceElement.disabled = true;
  try {
    await desktopRequest("/api/wake/targets", {
      method: "POST",
      body: payload,
    });
    showDesktopOsd("已保存唤醒目标", payload.name);
    await refreshDesktopInfo();
  } finally {
    sourceElement.disabled = false;
  }
}

async function copyDesktopWakeAdapterInfo(adapter, deviceName) {
  const payload = desktopWakePayloadFromAdapter(adapter, deviceName);
  const text = [
    "CAATV Wake-on-LAN",
    `Name: ${payload.name || "-"}`,
    `MAC: ${payload.mac || "-"}`,
    `Broadcast: ${payload.broadcast || "255.255.255.255"}`,
    `Port: ${payload.port || 9}`,
    desktopUI.pairUrlValue?.href && desktopUI.pairUrlValue.href !== "#" ? `Host: ${desktopUI.pairUrlValue.href}` : "",
  ].filter(Boolean).join("\n");
  await copyDesktopText(text, "唤醒信息已复制", payload.name);
}

async function saveDesktopWakeTarget() {
  desktopUI.wakeSaveButton.disabled = true;
  try {
    await desktopRequest("/api/wake/targets", {
      method: "POST",
      body: desktopWakeFormPayload(),
    });
    clearDesktopWakeForm();
    await refreshDesktopInfo();
  } finally {
    desktopUI.wakeSaveButton.disabled = false;
  }
}

async function sendDesktopWakeTarget(target) {
  await desktopRequest("/api/wake/send", {
    method: "POST",
    body: { targetId: target.id },
  });
  await refreshDesktopInfo();
}

async function deleteDesktopWakeTarget(target) {
  if (!window.confirm(`确认删除“${target.name || "未命名目标"}”？`)) {
    return;
  }
  await desktopRequest("/api/wake/targets/delete", {
    method: "POST",
    body: { id: target.id },
  });
  await refreshDesktopInfo();
}

function desktopWakeFormPayload() {
  return {
    name: desktopUI.wakeNameInput.value.trim(),
    mac: desktopUI.wakeMacInput.value.trim(),
    broadcast: desktopUI.wakeBroadcastInput.value.trim() || "255.255.255.255",
    port: Number.parseInt(desktopUI.wakePortInput.value || "9", 10),
  };
}

function clearDesktopWakeForm() {
  desktopUI.wakeNameInput.value = "";
  desktopUI.wakeMacInput.value = "";
  desktopUI.wakeBroadcastInput.value = "255.255.255.255";
  desktopUI.wakePortInput.value = "9";
}

async function copyDesktopText(text, successText, meta = "Desktop") {
  if (!text) {
    showDesktopOsd("没有可复制内容", meta);
    return;
  }
  try {
    await navigator.clipboard.writeText(text);
    showDesktopOsd(successText, meta);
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
    showDesktopOsd(ok ? successText : "复制失败", meta);
  }
}

function renderDesktopEvents(events) {
  if (!events.length) {
    desktopUI.eventList.replaceChildren(createDesktopStackItem("暂无事件", []));
    return;
  }
  desktopUI.eventList.replaceChildren(...events.map((event) => createDesktopStackItem(event.message, [formatTime(event.at)])));
}

async function refreshDesktopEvents() {
  try {
    const payload = await desktopRequest("/api/events");
    handleDesktopOsdEvents(payload.events || []);
  } catch {
    // keep the current OSD state; full host polling is still available
  }
}

function handleDesktopOsdEvents(events) {
  const latest = events[0];
  if (!latest) {
    return;
  }
  const key = eventKey(latest);
  if (!desktopEventsPrimed) {
    desktopEventsPrimed = true;
    desktopLastEventKey = key;
    return;
  }
  if (key && key !== desktopLastEventKey) {
    desktopLastEventKey = key;
    showDesktopOsd(latest.message, formatTime(latest.at), desktopOsdDescriptor(latest.message));
  }
}

function showDesktopOsd(message, meta, descriptor = null) {
  if (!desktopUI.osd) {
    return;
  }
  desktopUI.osdTitle.textContent = descriptor?.title || compactOsdMessage(message);
  desktopUI.osdMeta.textContent = descriptor?.meta || meta || "刚刚";
  renderDesktopOsdMeter(descriptor);
  desktopUI.osd.classList.remove("hidden");
  desktopUI.osd.classList.add("is-visible");
  window.clearTimeout(desktopOsdTimer);
  desktopOsdTimer = window.setTimeout(() => {
    desktopUI.osd.classList.remove("is-visible");
    desktopUI.osd.classList.add("hidden");
  }, 3400);
}

function renderDesktopOsdMeter(descriptor) {
  if (!desktopUI.osdMeter || !desktopUI.osdMeterFill) {
    return;
  }
  const hasMeter = Number.isFinite(descriptor?.percent);
  desktopUI.osd.classList.toggle("has-meter", hasMeter);
  desktopUI.osd.classList.toggle("is-muted", descriptor?.tone === "muted");
  desktopUI.osd.classList.toggle("is-progress", descriptor?.tone === "progress");
  desktopUI.osdMeter.classList.toggle("hidden", !hasMeter);
  if (hasMeter) {
    desktopUI.osdMeterFill.style.setProperty("--osd-meter", `${Math.max(0, Math.min(100, descriptor.percent))}%`);
  }
}

function desktopOsdDescriptor(message) {
  const text = String(message || "");
  if (text.includes("媒体控制 volume_up")) {
    desktopOsdMuted = false;
    desktopOsdVolume = Math.min(100, desktopOsdVolume + 8);
    return { title: "音量 +", meta: `${desktopOsdVolume}%`, percent: desktopOsdVolume };
  }
  if (text.includes("媒体控制 volume_down")) {
    desktopOsdMuted = false;
    desktopOsdVolume = Math.max(0, desktopOsdVolume - 8);
    return { title: "音量 -", meta: `${desktopOsdVolume}%`, percent: desktopOsdVolume };
  }
  if (text.includes("媒体控制 mute")) {
    desktopOsdMuted = !desktopOsdMuted;
    return { title: desktopOsdMuted ? "静音" : "取消静音", meta: desktopOsdMuted ? "Muted" : `${desktopOsdVolume}%`, percent: desktopOsdMuted ? 0 : desktopOsdVolume, tone: desktopOsdMuted ? "muted" : "" };
  }
  if (text.includes("媒体控制 play_pause")) {
    return { title: "播放 / 暂停", meta: "Media" };
  }
  if (text.includes("媒体控制 previous")) {
    return { title: "上一首", meta: "Media" };
  }
  if (text.includes("媒体控制 next")) {
    return { title: "下一首", meta: "Media" };
  }
  if (text.includes("video_seek_forward") || text.includes("投屏控制：seek_forward")) {
    return { title: "快进 10 秒", meta: "Seek" };
  }
  if (text.includes("video_seek_back") || text.includes("投屏控制：seek_back")) {
    return { title: "快退 10 秒", meta: "Seek" };
  }
  if (text.includes("browser_fullscreen") || text.includes("投屏控制：fullscreen")) {
    return { title: "全屏", meta: "Display" };
  }
  const brightness = text.match(/(?:brightness_set|display_brightness)_(\d+)/);
  if (brightness) {
    const value = Math.max(0, Math.min(100, Number(brightness[1])));
    return { title: `亮度 ${value}%`, meta: "显示器亮度", percent: value };
  }
  return null;
}

function compactOsdMessage(message) {
  const text = String(message || "状态已更新").replace(/^动作执行：/, "").replace(/^桌面动作执行：/, "");
  return text.length > 52 ? `${text.slice(0, 52)}...` : text;
}

function eventKey(event) {
  return `${event?.at || ""}|${event?.message || ""}`;
}

function createDesktopStackItem(title, lines) {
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

function formatRemaining(ms) {
  const totalSeconds = Math.max(0, Math.ceil(ms / 1000));
  const hours = Math.floor(totalSeconds / 3600);
  const minutes = Math.floor((totalSeconds % 3600) / 60);
  const seconds = totalSeconds % 60;
  if (hours > 0) {
    return `${hours} 小时 ${minutes} 分钟`;
  }
  if (minutes > 0) {
    return `${minutes} 分钟 ${seconds} 秒`;
  }
  return `${seconds} 秒`;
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

async function desktopRequest(path, { method = "GET", body } = {}) {
  const headers = { Accept: "application/json" };
  let payload;
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
    payload = JSON.stringify(body);
  }

  const response = await fetch(path, { method, headers, body: payload });
  const contentType = response.headers.get("content-type") || "";
  const data = contentType.includes("application/json") ? await response.json() : {};
  if (!response.ok) {
    throw new Error(data.error || "请求失败");
  }
  return data;
}
