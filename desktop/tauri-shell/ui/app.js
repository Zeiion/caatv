const tauriApi = window.__TAURI__ || {};
const invoke = tauriApi.core?.invoke;
const localServiceURL = "http://127.0.0.1:4545";
const snapshotURL = `${localServiceURL}/api/desktop-shell`;
const routeTargets = {
  remote: { label: "网页遥控", path: "/" },
  desktop: { label: "播放管理", path: "/desktop" },
  host: { label: "Host Console", path: "/host" },
  cast: { label: "Cast 接收页", path: "/cast" },
};
const viewMeta = {
  overview: { eyebrow: "桌面控制中心", title: "总览", description: "查看本机接收状态与常用桌面操作。" },
  receiver: { eyebrow: "接收与配对", title: "让内容来到这台电脑", description: "管理接收服务、手机连接与当前投屏。" },
  settings: { eyebrow: "桌面设置", title: "后台与系统行为", description: "管理本机服务、开机启动和桌面工具。" },
};

const elements = Object.fromEntries(Array.from(document.querySelectorAll("[id]")).map((element) => [element.id, element]));
const navButtons = Array.from(document.querySelectorAll("[data-view]"));
const viewPanels = Array.from(document.querySelectorAll("[data-view-panel]"));
const routeButtons = Array.from(document.querySelectorAll("[data-open-route]"));
const viewJumpButtons = Array.from(document.querySelectorAll("[data-view-jump]"));

let activeView = "overview";
let serviceReady = false;
let serviceState = "starting";
let servicePID = "—";
let serviceManaged = false;
let restartTotal = 0;
let healthMisses = 0;
let serviceOperation = null;
let pollTimer = 0;
let toastTimer = 0;
let snapshot = null;
let runtimePlatform = "unknown";
let autostartEnabled = false;
let serviceFault = "";

document.addEventListener("DOMContentLoaded", () => {
  bindInteractions();
  setView(location.hash.replace(/^#/, "") || "overview", { updateHash: false });
  renderServiceState("starting", "正在连接本机服务");
  bootstrap();
});

function bindInteractions() {
  navButtons.forEach((button) => button.addEventListener("click", () => setView(button.dataset.view)));
  document.querySelectorAll("[data-view-link]").forEach((link) => {
    link.addEventListener("click", (event) => {
      event.preventDefault();
      setView(link.dataset.viewLink);
    });
  });
  viewJumpButtons.forEach((button) => button.addEventListener("click", () => setView(button.dataset.viewJump)));
  routeButtons.forEach((button) => button.addEventListener("click", () => openExternalRoute(button.dataset.openRoute)));

  elements.refreshButton.addEventListener("click", () => refreshNow());
  elements.trayButton.addEventListener("click", hideToTray);
  elements.hideToTrayButton.addEventListener("click", hideToTray);
  elements.fullscreenButton.addEventListener("click", toggleFullscreen);
  elements.settingsFullscreenButton.addEventListener("click", toggleFullscreen);
  elements.restartServiceButton.addEventListener("click", restartService);
  elements.autostartToggle.addEventListener("click", toggleAutostart);
  elements.pairCodeButton.addEventListener("click", () => copyText(snapshot?.pairCode || "", "配对码已复制"));
  elements.copyPairLinkButton.addEventListener("click", () => copyText(snapshot?.pairURL || "", "手机连接已复制"));
  elements.copyDiagnosticsButton.addEventListener("click", () => copyText(buildDiagnostics(), "诊断信息已复制"));
  window.addEventListener("hashchange", () => setView(location.hash.replace(/^#/, "") || "overview", { updateHash: false }));
}

function bootstrap() {
  void hydrateAutostart().catch(() => {});
  const startup = runServiceOperation(async () => {
    await ensureLocalService();
    await waitForService();
  });
  startPolling();
  return startup;
}

async function ensureLocalService() {
  if (!invoke) {
    return;
  }
  try {
    const pid = await invoke("ensure_sidecar");
    servicePID = String(pid || "—");
    serviceManaged = true;
  } catch (error) {
    if (!(await isServiceReady())) throw error;
    serviceManaged = false;
    servicePID = "外部";
  }
}

async function waitForService() {
  const deadline = performance.now() + 20000;
  let probe;
  do {
    probe = await probeService();
    if (probe.ok) return markServiceReady(probe.data);
    const exitReason = await getSidecarExitReason();
    if (exitReason) throw new Error(exitReason);
    await delay(500);
  } while (performance.now() < deadline);
  throw new Error(`本机服务启动超时。状态检查：${readableError(probe.error)}`);
}

function startPolling() {
  if (pollTimer) return;
  pollTimer = window.setInterval(refreshStatus, 5000);
}

function refreshStatus() {
  return runServiceOperation(() => checkService());
}

async function checkService(manual = false) {
  const probe = await probeService();
  if (probe.ok) {
    markServiceReady(probe.data);
    return "状态已刷新";
  }
  if (!invoke || await isServiceReady()) {
    throw new Error(`无法读取本机服务状态：${readableError(probe.error)}`);
  }
  if (!manual) {
    if (serviceState === "error") return;
    healthMisses += 1;
    if (healthMisses < 2) {
      serviceReady = false;
      renderServiceState("starting", "正在确认服务状态");
      return;
    }
  }
  await recoverService(manual ? "正在恢复本机服务" : "服务离线，正在自动恢复");
  return "本机服务已恢复";
}

function runServiceOperation(action) {
  if (serviceOperation) return serviceOperation;
  serviceOperation = Promise.resolve().then(action).catch((error) => {
    serviceReady = false;
    serviceFault = readableError(error);
    renderServiceState("error", serviceFault);
  }).finally(() => {
    serviceOperation = null;
  });
  return serviceOperation;
}

async function probeService() {
  try {
    const response = await fetch(snapshotURL, {
      cache: "no-store",
      headers: { Accept: "application/json" },
      signal: AbortSignal.timeout(2500),
    });
    if (!response.ok) throw new Error(`状态接口返回 HTTP ${response.status}`);
    const data = await response.json();
    if (typeof data?.deviceName !== "string") throw new Error("本机状态响应格式无效");
    return { ok: true, data };
  } catch (error) {
    return { ok: false, error };
  }
}

function markServiceReady(data) {
  snapshot = data;
  healthMisses = 0;
  serviceReady = true;
  serviceFault = "";
  renderSnapshot(snapshot);
  renderServiceState("ready", "本机接收已就绪");
}

async function recoverService(message) {
  if (!invoke) throw new Error("仅桌面安装版支持重启服务。");
  serviceReady = false;
  serviceFault = "";
  serviceManaged = false;
  servicePID = "—";
  restartTotal += 1;
  renderServiceState("recovering", message);
  const pid = await invoke("restart_sidecar");
  servicePID = String(pid || "—");
  serviceManaged = true;
  await waitForService();
}

function refreshNow() {
  return manualServiceAction(elements.refreshButton, () => checkService(true));
}

function restartService() {
  return manualServiceAction(elements.restartServiceButton, async () => {
    await recoverService("正在重启本机服务");
    return "本机服务已重启";
  });
}

async function manualServiceAction(button, action) {
  const buttons = [elements.refreshButton, elements.restartServiceButton];
  if (buttons.some((item) => item.disabled)) return;
  buttons.forEach((item) => { item.disabled = true; });
  button.setAttribute("aria-busy", "true");
  try {
    await serviceOperation;
    const message = await runServiceOperation(action);
    flash(message || serviceFault);
  } finally {
    buttons.forEach((item) => { item.disabled = false; });
    button.removeAttribute("aria-busy");
  }
}

function renderServiceState(state, message) {
  serviceState = state;
  const ready = state === "ready";
  const starting = state === "starting" || state === "recovering";
  const title = ready ? "服务运行中" : starting ? (state === "recovering" ? "服务恢复中" : "服务启动中") : "服务异常";
  const short = ready ? "已就绪" : starting ? (state === "recovering" ? "恢复中" : "启动中") : "需要处理";

  elements.railStatusTitle.textContent = title;
  elements.railStatusMeta.textContent = message || (ready ? "等待手机与播放器" : "请检查本机服务");
  setDotState(elements.railStatusDot, state);
  elements.headerStatus.innerHTML = `<span class="status-dot ${dotClass(state)}"></span>${short}`;
  elements.serviceStatePill.innerHTML = `<span class="status-dot ${dotClass(state)}"></span>${short}`;
  elements.heroBadge.innerHTML = `<span class="status-dot ${dotClass(state)}"></span>${ready ? "本机接收已就绪" : title}`;
  elements.servicePid.textContent = servicePID;
  elements.restartCount.textContent = String(restartTotal);
  routeButtons.forEach((button) => { button.disabled = !serviceReady; });
  const refreshLabel = state === "error" ? "重试连接并恢复服务" : "刷新状态";
  elements.refreshButton.title = refreshLabel;
  elements.refreshButton.setAttribute("aria-label", refreshLabel);
  elements.pairCodeButton.disabled = !ready || !snapshot?.pairCode;
  elements.copyPairLinkButton.disabled = !ready || !snapshot?.pairURL;
  if (!ready) elements.pairQRCode.removeAttribute("src");
  renderDiagnosticsPreview();
}

function renderSnapshot(data) {
  if (!data) return;
  const devices = Array.isArray(data.pairedDevices) ? data.pairedDevices : [];
  const activeDevices = devices.filter((device) => device.active);
  const cast = data.cast || {};
  const receiver = data.receiver || {};
  const queue = data.castQueue || {};
  const discovery = data.discovery || {};

  elements.heroDevice.textContent = data.deviceName || "CAATV Desktop";
  elements.heroAddress.textContent = displayAddress(data.primaryURL || data.urls?.[0] || localServiceURL);
  elements.heroProtocols.textContent = protocolLabel(receiver);
  elements.heroTitle.textContent = cast.active ? "内容正在这台电脑播放。" : "让这台电脑成为接收器。";
  elements.heroDescription.textContent = cast.active
    ? `${cast.source || "CAATV"} 正在使用本机接收服务；接收画面可在独立窗口中打开。`
    : "CAATV 会在后台保持接收服务，手机和同一网络中的播放器可直接发现这台电脑。";

  renderCast(cast, queue);
  renderDevices(devices, activeDevices);
  renderReceiver(receiver, discovery);
  renderEvents(Array.isArray(data.events) ? data.events : []);

  elements.queueCount.textContent = `${numberOrZero(queue.count)} / ${numberOrZero(queue.max) || 24}`;
  elements.pairCodeButton.textContent = formatPairCode(data.pairCode);
  elements.pairQRCode.src = `${localServiceURL}/api/pair/qr.png?t=${Date.now()}`;
  renderDiagnosticsPreview();
}

function renderCast(cast, queue) {
  const active = Boolean(cast.active);
  elements.castNavDot.classList.toggle("is-visible", active);
  elements.castStatePill.classList.toggle("is-active", active);
  elements.liveCastStatus.classList.toggle("is-active", active);
  elements.castStatePill.textContent = active ? stateLabel(cast.status) : "等待中";
  elements.liveCastStatus.textContent = active ? stateLabel(cast.status) : "等待中";
  elements.castSummary.textContent = active ? (cast.title || "正在接收内容") : "等待内容投到这台电脑";
  elements.castMeta.textContent = active
    ? [cast.source, cast.receiverDisplayName, cast.audioDeviceName].filter(Boolean).join(" · ") || "CAATV Cast"
    : `${numberOrZero(queue.count)} 条待播 · 接收画面独立运行`;
  elements.liveCastTitle.textContent = active ? (cast.title || "正在接收内容") : "暂无投屏";
  elements.liveCastDescription.textContent = active
    ? `${cast.source || "未知来源"} · ${stateLabel(cast.status)}${cast.backend ? ` · ${cast.backend}` : ""}`
    : "接收器会在后台等待来自 DLNA、FCast 和 CAATV 手机端的内容。";
}

function renderDevices(devices, activeDevices) {
  elements.deviceStatePill.textContent = `${activeDevices.length} 台在线`;
  elements.deviceStatePill.classList.toggle("is-active", activeDevices.length > 0);
  elements.deviceSummary.textContent = devices.length ? `${devices.length} 台设备已配对` : "还没有已配对设备";
  elements.deviceMeta.textContent = activeDevices.length
    ? `${activeDevices.map((device) => device.label || "未命名设备").slice(0, 2).join("、")} 正在连接`
    : "使用配对码连接手机遥控";
  elements.pairedCount.textContent = `${devices.length} 台已配对`;
  elements.activeDeviceCount.textContent = `${activeDevices.length} 台在线`;
  elements.pairedDeviceList.replaceChildren();
  if (!devices.length) {
    const empty = document.createElement("p");
    empty.className = "empty-row";
    empty.textContent = "暂无已配对设备";
    elements.pairedDeviceList.append(empty);
    return;
  }
  devices.slice(0, 8).forEach((device) => {
    const row = document.createElement("div");
    row.className = "device-row";
    const dot = document.createElement("span");
    dot.className = `status-dot ${device.active ? "is-ready" : ""}`;
    const copy = document.createElement("span");
    const title = document.createElement("strong");
    title.textContent = device.label || "未命名设备";
    const meta = document.createElement("small");
    meta.textContent = device.active ? "当前在线" : "已配对";
    copy.append(title, meta);
    const time = document.createElement("time");
    time.textContent = relativeTime(device.lastSeen);
    row.append(dot, copy, time);
    elements.pairedDeviceList.append(row);
  });
}

function renderReceiver(receiver, discovery) {
  const protocolCount = [receiver.dlnaAvailable, receiver.fcastAvailable].filter(Boolean).length;
  elements.protocolStatePill.textContent = protocolCount ? `${protocolCount + (receiver.dialAvailable ? 1 : 0)} 项就绪` : "待检查";
  elements.protocolStatePill.classList.toggle("is-active", protocolCount > 0);
  elements.protocolSummary.textContent = protocolCount ? "DLNA 与 FCast 后台可用" : "正在检查接收协议";
  elements.protocolMeta.textContent = receiver.mpv?.available ? "本地播放器已配置" : "网页接收仍可使用";

  setBooleanStatus(elements.dlnaDot, elements.dlnaStatus, receiver.dlnaAvailable || receiver.dialAvailable, receiver.status || "未启动");
  setBooleanStatus(elements.fcastDot, elements.fcastStatus, receiver.fcastAvailable, receiver.fcastStatus || "未启动");
  setBooleanStatus(elements.mpvDot, elements.mpvStatus, receiver.mpv?.available, receiver.mpv?.status || "未配置");
  setBooleanStatus(elements.discoveryDot, elements.discoveryStatus, discovery.available, discovery.available ? `${numberOrZero(discovery.count)} 台设备` : (discovery.status || "未启动"));
}

function renderEvents(events) {
  elements.eventList.replaceChildren();
  if (!events.length) {
    const empty = document.createElement("li");
    empty.className = "empty-row";
    empty.textContent = "暂无最近事件";
    elements.eventList.append(empty);
    return;
  }
  events.slice(0, 5).forEach((event) => {
    const item = document.createElement("li");
    const dot = document.createElement("span");
    dot.className = "status-dot is-ready";
    const message = document.createElement("span");
    message.textContent = event.message || "本机服务事件";
    const time = document.createElement("time");
    time.textContent = relativeTime(event.at);
    item.append(dot, message, time);
    elements.eventList.append(item);
  });
}

function setView(requestedView, options = {}) {
  activeView = viewMeta[requestedView] ? requestedView : "overview";
  const meta = viewMeta[activeView];
  elements.pageEyebrow.textContent = meta.eyebrow;
  elements.pageTitle.textContent = meta.title;
  elements.pageDescription.textContent = meta.description;
  navButtons.forEach((button) => {
    const active = button.dataset.view === activeView;
    button.classList.toggle("is-active", active);
    if (active) button.setAttribute("aria-current", "page");
    else button.removeAttribute("aria-current");
  });
  viewPanels.forEach((panel) => {
    const active = panel.dataset.viewPanel === activeView;
    panel.hidden = !active;
    panel.classList.toggle("is-active", active);
  });
  if (options.updateHash !== false) history.replaceState(null, "", `#${activeView}`);
  document.querySelector(".workspace")?.scrollTo({ top: 0, behavior: "smooth" });
}

async function hydrateAutostart() {
  if (!invoke) {
    elements.autostartToggle.disabled = true;
    elements.autostartDescription.textContent = "仅桌面安装版支持";
    return;
  }
  try {
    runtimePlatform = await invoke("get_runtime_platform");
    if (runtimePlatform !== "windows") {
      elements.autostartToggle.disabled = true;
      elements.autostartDescription.textContent = "当前平台暂不支持";
      return;
    }
    autostartEnabled = Boolean(await invoke("get_autostart_enabled"));
    renderAutostart();
  } catch (error) {
    elements.autostartToggle.disabled = true;
    elements.autostartDescription.textContent = readableError(error);
  }
}

async function toggleAutostart() {
  if (!invoke || elements.autostartToggle.disabled) return;
  elements.autostartToggle.disabled = true;
  elements.autostartToggle.setAttribute("aria-busy", "true");
  try {
    autostartEnabled = Boolean(await invoke("set_autostart_enabled", { enabled: !autostartEnabled }));
    renderAutostart();
    flash(autostartEnabled ? "已开启开机启动" : "已关闭开机启动");
  } catch (error) {
    flash(readableError(error));
  } finally {
    elements.autostartToggle.disabled = false;
    elements.autostartToggle.removeAttribute("aria-busy");
  }
}

function renderAutostart() {
  elements.autostartToggle.setAttribute("aria-checked", autostartEnabled ? "true" : "false");
  elements.autostartDescription.textContent = autostartEnabled ? "已开启，登录 Windows 后自动运行" : "已关闭，需要手动打开桌面端";
}

async function openExternalRoute(route) {
  const target = routeTargets[route];
  if (!target) return;
  const url = `${localServiceURL}${target.path}`;
  try {
    if (invoke) await invoke("open_external_url", { url });
    else window.open(url, "_blank", "noopener,noreferrer");
    flash(`已在系统浏览器打开 ${target.label}`);
  } catch (error) {
    flash(readableError(error));
  }
}

async function hideToTray() {
  if (!invoke) {
    flash("仅桌面安装版支持隐藏到托盘");
    return;
  }
  await invoke("hide_main_window");
}

async function toggleFullscreen() {
  try {
    if (document.fullscreenElement) await document.exitFullscreen();
    else await document.documentElement.requestFullscreen();
  } catch (error) {
    flash(readableError(error));
  }
}

async function isServiceReady() {
  try { return Boolean(await invoke("service_ready")); } catch { return false; }
}

async function getSidecarExitReason() {
  if (!invoke) return "";
  try { return String((await invoke("sidecar_exit_reason")) || ""); } catch { return ""; }
}

function buildDiagnostics() {
  const receiver = snapshot?.receiver || {};
  const cast = snapshot?.cast || {};
  return [
    "CAATV Desktop 诊断",
    `时间=${new Date().toISOString()}`,
    `平台=${runtimePlatform || snapshot?.platform || "unknown"}`,
    `服务状态=${serviceState}`,
    `服务就绪=${serviceReady}`,
    `服务管理=${serviceManaged ? "desktop" : "external-or-unknown"}`,
    `PID=${servicePID}`,
    `重启次数=${restartTotal}`,
    `启动错误=${serviceFault || "-"}`,
    `设备=${snapshot?.deviceName || "-"}`,
    `本机地址=${snapshot?.primaryURL || localServiceURL}`,
    `已配对设备=${snapshot?.pairedDevices?.length || 0}`,
    `投屏活动=${Boolean(cast.active)}`,
    `投屏状态=${cast.status || "idle"}`,
    `DLNA=${Boolean(receiver.dlnaAvailable)}`,
    `FCast=${Boolean(receiver.fcastAvailable)}`,
    `mpv=${receiver.mpv?.status || "unknown"}`,
  ].join("\n");
}

function renderDiagnosticsPreview() {
  if (elements.diagnosticsPreview) elements.diagnosticsPreview.textContent = buildDiagnostics();
}

async function copyText(text, successMessage) {
  if (!text) {
    flash("当前没有可复制的内容");
    return;
  }
  try {
    if (navigator.clipboard?.writeText) await navigator.clipboard.writeText(text);
    else copyTextFallback(text);
    flash(successMessage);
  } catch {
    try {
      copyTextFallback(text);
      flash(successMessage);
    } catch (error) {
      flash(readableError(error));
    }
  }
}

function copyTextFallback(text) {
  const input = document.createElement("textarea");
  input.value = text;
  input.setAttribute("readonly", "");
  input.style.position = "fixed";
  input.style.opacity = "0";
  document.body.append(input);
  input.select();
  const copied = document.execCommand("copy");
  input.remove();
  if (!copied) throw new Error("复制失败");
}

function flash(message) {
  window.clearTimeout(toastTimer);
  elements.toast.textContent = String(message || "");
  elements.toast.classList.add("is-visible");
  toastTimer = window.setTimeout(() => elements.toast.classList.remove("is-visible"), 2200);
}

function setBooleanStatus(dot, label, available, message) {
  setDotState(dot, available ? "ready" : "error");
  label.textContent = message;
}

function setDotState(element, state) {
  element.classList.remove("is-ready", "is-starting", "is-error");
  element.classList.add(dotClass(state));
}

function dotClass(state) {
  if (state === "ready") return "is-ready";
  if (state === "starting" || state === "recovering") return "is-starting";
  return "is-error";
}

function protocolLabel(receiver = {}) {
  const labels = [];
  if (receiver.dlnaAvailable) labels.push("DLNA");
  if (receiver.fcastAvailable) labels.push("FCast");
  return labels.length ? labels.join(" · ") : "正在检测";
}

function stateLabel(value) {
  const labels = { loading: "加载中", playing: "正在播放", paused: "已暂停", error: "播放异常", stopped: "已停止", idle: "等待中" };
  return labels[String(value || "").toLowerCase()] || value || "已连接";
}

function displayAddress(rawURL) {
  try {
    const url = new URL(rawURL);
    return `${url.hostname}${url.port ? `:${url.port}` : ""}`;
  } catch {
    return String(rawURL || "127.0.0.1:4545").replace(/^https?:\/\//, "").replace(/\/$/, "");
  }
}

function formatPairCode(value) {
  const clean = String(value || "").replace(/\s+/g, "");
  if (!clean) return "—— —— ——";
  return clean.replace(/(.{3})(?=.)/g, "$1 ");
}

function relativeTime(value) {
  const time = new Date(value).getTime();
  if (!Number.isFinite(time)) return "";
  const seconds = Math.max(0, Math.round((Date.now() - time) / 1000));
  if (seconds < 45) return "刚刚";
  if (seconds < 3600) return `${Math.floor(seconds / 60)} 分钟前`;
  if (seconds < 86400) return `${Math.floor(seconds / 3600)} 小时前`;
  return new Intl.DateTimeFormat("zh-CN", { month: "numeric", day: "numeric" }).format(new Date(time));
}

function numberOrZero(value) {
  const number = Number(value);
  return Number.isFinite(number) ? number : 0;
}

function readableError(error) {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  try { return JSON.stringify(error); } catch { return "操作失败"; }
}

function delay(ms) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}
