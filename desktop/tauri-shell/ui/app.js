const tauriApi = window.__TAURI__ || {};
const invoke = tauriApi.core?.invoke;

const statusText = document.getElementById("statusText");
const openWebButton = document.getElementById("openWebButton");
const openHostButton = document.getElementById("openHostButton");
const openCastButton = document.getElementById("openCastButton");
const reloadButton = document.getElementById("reloadButton");
const fullscreenButton = document.getElementById("fullscreenButton");
const trayButton = document.getElementById("trayButton");
const autostartButton = document.getElementById("autostartButton");
const autostartState = document.getElementById("autostartState");
const currentUrl = document.getElementById("currentUrl");
const openCurrentButton = document.getElementById("openCurrentButton");
const copyUrlButton = document.getElementById("copyUrlButton");
const copyDiagnosticsButton = document.getElementById("copyDiagnosticsButton");
const routeButtons = Array.from(document.querySelectorAll("[data-route]"));
const sidecarSummary = document.getElementById("sidecarSummary");
const sidecarState = document.getElementById("sidecarState");
const sidecarPid = document.getElementById("sidecarPid");
const activeRouteLabel = document.getElementById("activeRouteLabel");
const sidecarRestartCount = document.getElementById("sidecarRestartCount");
const sidecarRestartButton = document.getElementById("sidecarRestartButton");
const sidecarLog = document.getElementById("sidecarLog");
const loadingCard = document.getElementById("loadingCard");
const desktopFrame = document.getElementById("desktopFrame");

const localServiceURL = "http://127.0.0.1:4545";
const routeTargets = {
  desktop: { label: "桌面", path: "/desktop" },
  web: { label: "Web", path: "/" },
  host: { label: "Host", path: "/host" },
  cast: { label: "Cast", path: "/cast" },
};
const maxSidecarLogLines = 8;
const healthCheckIntervalMs = 5000;
const healthMissLimit = 2;
const castRouteCheckIntervalMs = 1000;
const castContentProbeType = "caatv:cast-content-probe:v1";
const castContentReadyType = "caatv:cast-content-ready:v1";

let currentRoute = "desktop";
let serviceReady = false;
let sidecarStarted = false;
let sidecarChild = null;
let sidecarManaged = false;
let sidecarStartPromise = null;
let sidecarRestartTimer = 0;
let sidecarHealthTimer = 0;
let castRouteTimer = 0;
let statusResetTimer = 0;
let sidecarHealthMisses = 0;
let sidecarHealthChecking = false;
let sidecarWaitingForDesktop = false;
let sidecarManualRestart = false;
let sidecarRestartTotal = 0;
let sidecarLastEvent = "等待启动";
let sidecarLines = [];
let autostartEnabled = false;
let autostartSupported = true;
let runtimePlatform = "";
let castAutoRouted = false;
let castReturnRoute = "desktop";
let lastCastRouteKey = "";
let castPresentationTarget = null;
let castContentProbe = null;
let castContentReadyReportInFlight = "";
let castContentProbeSerial = 0;

document.addEventListener("DOMContentLoaded", () => {
  openWebButton.addEventListener("click", () => openExternalRoute("web"));
  openHostButton.addEventListener("click", () => openExternalRoute("host"));
  openCastButton.addEventListener("click", () => openExternalRoute("cast"));
  openCurrentButton.addEventListener("click", () => openExternalRoute(currentRoute));
  copyUrlButton.addEventListener("click", copyCurrentUrl);
  copyDiagnosticsButton.addEventListener("click", copyDiagnostics);
  routeButtons.forEach((button) => {
    button.addEventListener("click", () => setFrameRoute(button.dataset.route));
  });

  reloadButton.addEventListener("click", () => {
    statusText.textContent = "正在重新连接本地服务...";
    bootstrapShell().catch(handleBootstrapError);
  });

  fullscreenButton.addEventListener("click", async () => {
    if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen();
    }
  });

  trayButton.addEventListener("click", async () => {
    if (invoke) {
      await invoke("hide_main_window");
    }
  });

  autostartButton.addEventListener("click", toggleAutostart);
  sidecarRestartButton.addEventListener("click", restartSidecar);
  desktopFrame.addEventListener("load", handleDesktopFrameLoad);
  window.addEventListener("message", handleCastContentReadyMessage);
  hydrateAutostart();
  renderNavigationState();
  renderSidecarStatus("starting");
  startSidecarHealthMonitor();
  startCastRouteMonitor();
  bootstrapShell().catch(handleBootstrapError);
});

function handleBootstrapError(error) {
  const message = readableError(error);
  statusText.textContent = message;
  setSidecarEvent(message);
  renderSidecarStatus("error");
}

async function bootstrapShell() {
  sidecarHealthMisses = 0;
  setServiceReady(false);
  statusText.textContent = "正在启动内置服务...";
  renderSidecarStatus("starting");
  await startSidecar();
  await waitForDesktop();
}

async function startSidecar() {
  if (sidecarStarted && sidecarChild) {
    return;
  }
  if (sidecarStartPromise) {
    return sidecarStartPromise;
  }

  sidecarStartPromise = spawnSidecarViaRust();
  try {
    await sidecarStartPromise;
  } finally {
    sidecarStartPromise = null;
  }
}

async function spawnSidecarViaRust() {
  if (!invoke) {
    throw new Error("Tauri API 不可用，无法启动内置服务。");
  }
  sidecarHealthMisses = 0;
  renderSidecarStatus("starting");
  const pid = await invoke("ensure_sidecar");
  sidecarStarted = true;
  sidecarManaged = true;
  sidecarChild = {
    pid,
    kill: () => invoke("stop_sidecar"),
  };
  setSidecarEvent(`pid=${pid}`);
  renderSidecarStatus("running");
}

function scheduleSidecarRestart() {
  if (sidecarRestartTimer) {
    return;
  }
  sidecarRestartTimer = window.setTimeout(async () => {
    sidecarRestartTimer = 0;
    try {
      sidecarRestartTotal += 1;
      renderSidecarStatus("starting");
      await startSidecar();
      await waitForDesktop();
    } catch (error) {
      const message = readableError(error);
      statusText.textContent = message;
      setSidecarEvent(message);
      renderSidecarStatus("error");
      scheduleSidecarRestart();
    }
  }, 1500);
}

async function waitForDesktop() {
  sidecarWaitingForDesktop = true;
  try {
    for (let attempt = 0; attempt < 40; attempt += 1) {
      if (await isDesktopReady()) {
        sidecarHealthMisses = 0;
        setServiceReady(true);
        statusText.textContent = `本地服务已就绪，${routeTargets[currentRoute].label} 视图已加载。`;
        setSidecarEvent(`${routeTargets[currentRoute].label} 视图就绪`);
        renderSidecarStatus("ready");
        loadingCard.classList.add("hidden");
        desktopFrame.classList.remove("hidden");
        loadCurrentFrame(true);
        checkCastRoute();
        return;
      }
      await delay(500);
    }
    throw new Error("本地服务启动超时。");
  } finally {
    sidecarWaitingForDesktop = false;
  }
}

async function restartSidecar() {
  window.clearTimeout(sidecarRestartTimer);
  sidecarRestartTimer = 0;
  sidecarHealthMisses = 0;
  setServiceReady(false);
  sidecarRestartTotal += 1;
  sidecarManualRestart = Boolean(sidecarChild);
  setSidecarEvent("手动重启");
  renderSidecarStatus("starting");
  loadingCard.classList.remove("hidden");
  desktopFrame.classList.add("hidden");

  try {
    if (sidecarChild?.kill) {
      await sidecarChild.kill();
    }
    sidecarManualRestart = false;
    sidecarStarted = false;
    sidecarChild = null;
    sidecarManaged = false;
    await startSidecar();
    await waitForDesktop();
  } catch (error) {
    sidecarManualRestart = false;
    const message = readableError(error);
    statusText.textContent = message;
    setSidecarEvent(message);
    renderSidecarStatus("error");
    scheduleSidecarRestart();
  }
}

function startSidecarHealthMonitor() {
  if (sidecarHealthTimer) {
    return;
  }
  sidecarHealthTimer = window.setInterval(checkSidecarHealth, healthCheckIntervalMs);
}

function startCastRouteMonitor() {
  if (castRouteTimer) {
    return;
  }
  castRouteTimer = window.setInterval(checkCastRoute, castRouteCheckIntervalMs);
}

async function checkSidecarHealth() {
  if (sidecarHealthChecking || sidecarWaitingForDesktop || sidecarStartPromise || sidecarRestartTimer) {
    return;
  }
  sidecarHealthChecking = true;
  try {
    if (await isDesktopReady()) {
      if (sidecarHealthMisses > 0) {
        setSidecarEvent("健康检查已恢复");
      }
      sidecarHealthMisses = 0;
      setServiceReady(true);
      if (!desktopFrame.classList.contains("hidden")) {
        renderSidecarStatus("ready");
      }
      return;
    }

    sidecarHealthMisses += 1;
    setSidecarEvent(`健康检查失败 ${sidecarHealthMisses}/${healthMissLimit}`);
    if (sidecarHealthMisses < healthMissLimit) {
      renderSidecarStatus();
      return;
    }

    statusText.textContent = "本地服务已离线，正在恢复...";
    setServiceReady(false);
    setSidecarEvent("正在恢复本地服务");
    loadingCard.classList.remove("hidden");
    desktopFrame.classList.add("hidden");
    renderSidecarStatus("recovering");
    await recoverSidecar();
  } finally {
    sidecarHealthChecking = false;
  }
}

async function recoverSidecar() {
  sidecarHealthMisses = 0;
  setServiceReady(false);
  if (sidecarManaged && sidecarChild?.kill) {
    sidecarManualRestart = true;
    try {
      await sidecarChild.kill();
    } finally {
      sidecarManualRestart = false;
      sidecarStarted = false;
      sidecarChild = null;
      sidecarManaged = false;
    }
  }
  sidecarRestartTotal += 1;
  scheduleSidecarRestart();
}

function recordSidecarLine(channel, text) {
  const clean = String(text || "").replace(/\s+$/g, "");
  if (!clean) {
    return;
  }
  sidecarLines.push(`${channel}: ${clean}`);
  sidecarLines = sidecarLines.slice(-maxSidecarLogLines);
  setSidecarEvent(clean);
  renderSidecarStatus();
}

function setSidecarEvent(message) {
  sidecarLastEvent = String(message || "").replace(/\s+/g, " ").trim().slice(0, 160) || "等待事件";
}

function renderSidecarStatus(state) {
  if (!sidecarState) {
    return;
  }
  const value = state || sidecarState.dataset.state || "starting";
  sidecarState.dataset.state = value;
  sidecarState.textContent = sidecarStateLabel(value);
  sidecarState.className = `service-state is-${value}`;
  sidecarSummary.textContent = sidecarLastEvent;
  sidecarPid.textContent = sidecarChild?.pid ? String(sidecarChild.pid) : "-";
  activeRouteLabel.textContent = routeTargets[currentRoute]?.label || currentRoute;
  sidecarRestartCount.textContent = String(sidecarRestartTotal);
  sidecarLog.textContent = sidecarLines.length ? sidecarLines.join("\n") : "暂无日志";
  sidecarRestartButton.disabled = value === "starting" && Boolean(sidecarStartPromise);
  sidecarRestartButton.textContent = "重启服务";
}

function setFrameRoute(route, options = {}) {
  currentRoute = routeTargets[route] ? route : "desktop";
  if (!options.autoCast) {
    castAutoRouted = false;
    if (currentRoute !== "cast") {
      castReturnRoute = currentRoute;
    }
  }
  renderNavigationState();
  if (serviceReady || options.force) {
    loadCurrentFrame(Boolean(options.force));
  }
}

function loadCurrentFrame(force = false) {
  const nextUrl = routeUrl(currentRoute);
  if (force || desktopFrame.src !== nextUrl) {
    desktopFrame.src = nextUrl;
  }
}

function routeUrl(route) {
  const target = routeTargets[route] || routeTargets.desktop;
  const query = route === "cast" ? castRouteQuery(castPresentationTarget) : "";
  return `${localServiceURL}${target.path}${query}`;
}

function castRouteQuery(target) {
  const params = new URLSearchParams({ receiver: "tauri" });
  if (target?.castId && target.presentationSeq > 0) {
    params.set("caatvCast", target.castId);
    params.set("caatvPresentationSeq", String(target.presentationSeq));
  }
  return `?${params.toString()}`;
}

function setServiceReady(value) {
  serviceReady = Boolean(value);
  renderNavigationState();
}

function renderNavigationState() {
  const target = routeTargets[currentRoute] || routeTargets.desktop;
  currentUrl.textContent = routeUrl(currentRoute);
  activeRouteLabel.textContent = target.label;
  routeButtons.forEach((button) => {
    const active = button.dataset.route === currentRoute;
    button.classList.toggle("is-active", active);
    button.setAttribute("aria-pressed", active ? "true" : "false");
  });

  for (const button of [openWebButton, openHostButton, openCastButton, openCurrentButton]) {
    button.disabled = !serviceReady;
  }
}

async function openExternalRoute(route) {
  const target = routeTargets[route] || routeTargets.desktop;
  const url = routeUrl(route);
  try {
    if (invoke) {
      await invoke("open_external_url", { url });
    } else {
      window.open(url, "_blank", "noopener,noreferrer");
    }
    flashStatus(`已在系统浏览器打开 ${target.label}`);
  } catch (error) {
    flashStatus(readableError(error));
  }
}

function castPresentationTargetFromStatus(cast) {
  const castId = String(cast?.id || "").trim();
  const presentationSeq = Number(cast?.presentationSeq || 0);
  const mode = String(cast?.mode || "").trim().toLowerCase();
  const receiverKind = String(cast?.receiverKind || "").trim().toLowerCase();
  const presentationStatus = String(cast?.presentationStatus || "").trim().toLowerCase();
  if (
    !cast?.active ||
    mode === "page" ||
    receiverKind === "browser" ||
    !["pending", "presented"].includes(presentationStatus) ||
    !castId ||
    !Number.isSafeInteger(presentationSeq) ||
    presentationSeq <= 0
  ) {
    return null;
  }
  return {
    castId,
    presentationSeq,
    awaitingContentReady: presentationStatus === "pending",
  };
}

function castPresentationKey(target) {
  return target ? JSON.stringify([target.castId, target.presentationSeq]) : "";
}

function syncCastPresentationTarget(nextTarget) {
  const previousKey = castPresentationKey(castPresentationTarget);
  const nextKey = castPresentationKey(nextTarget);
  castPresentationTarget = nextTarget;
  if (previousKey !== nextKey) {
    castContentProbe = null;
    castContentReadyReportInFlight = "";
  }
  return previousKey !== nextKey;
}

function handleDesktopFrameLoad() {
  castContentProbe = null;
  sendCastContentProbe();
}

function currentCastContentProbe() {
  const target = castPresentationTarget;
  if (!target?.awaitingContentReady) {
    return null;
  }
  const key = castPresentationKey(target);
  if (castContentProbe?.key === key) {
    return castContentProbe;
  }
  castContentProbeSerial += 1;
  const randomPart = globalThis.crypto?.randomUUID?.() || Math.random().toString(36).slice(2);
  castContentProbe = {
    key,
    probeId: `${Date.now().toString(36)}-${castContentProbeSerial}-${randomPart}`,
  };
  return castContentProbe;
}

function sendCastContentProbe() {
  if (currentRoute !== "cast" || !desktopFrame.contentWindow) {
    return;
  }
  const target = castPresentationTarget;
  const probe = currentCastContentProbe();
  if (!target || !probe) {
    return;
  }
  desktopFrame.contentWindow.postMessage({
    type: castContentProbeType,
    castId: target.castId,
    presentationSeq: target.presentationSeq,
    probeId: probe.probeId,
  }, localServiceURL);
}

function castContentReadyMessageMatchesTarget(event, target, probe, frameWindow) {
  const data = event?.data;
  return Boolean(
    target?.awaitingContentReady &&
    probe?.key === castPresentationKey(target) &&
    event?.source === frameWindow &&
    event?.origin === localServiceURL &&
    data?.type === castContentReadyType &&
    data?.heartbeat === true &&
    String(data?.castId || "").trim() === target.castId &&
    Number(data?.presentationSeq || 0) === target.presentationSeq &&
    String(data?.probeId || "") === probe.probeId
  );
}

function castContentReadyMessageMatches(event) {
  return castContentReadyMessageMatchesTarget(
    event,
    castPresentationTarget,
    castContentProbe,
    desktopFrame.contentWindow,
  );
}

async function handleCastContentReadyMessage(event) {
  if (!invoke || !castContentReadyMessageMatches(event)) {
    return;
  }
  const target = castPresentationTarget;
  const key = castPresentationKey(target);
  if (!target || castContentReadyReportInFlight === key) {
    return;
  }
  castContentReadyReportInFlight = key;
  try {
    await invoke("report_cast_content_ready", {
      report: {
        castId: target.castId,
        presentationSeq: target.presentationSeq,
      },
    });
  } catch {
    // Geometry may still be settling or the cast may have stopped. The next
    // status-confirmed probe retries; Rust independently rejects stale targets.
  } finally {
    if (castContentReadyReportInFlight === key) {
      castContentReadyReportInFlight = "";
    }
  }
}

async function checkCastRoute() {
  if (!serviceReady) {
    return;
  }
  try {
    const cast = await readCastWindowStatus();
    const nextTarget = castPresentationTargetFromStatus(cast);
    const targetChanged = syncCastPresentationTarget(nextTarget);
    const routeKey = castPresentationKey(nextTarget);
    const mediaPresentationReady = Boolean(nextTarget);
    if (targetChanged) {
      renderNavigationState();
    }
    document.body.classList.toggle("is-cast-presentation", Boolean(mediaPresentationReady));
    if (mediaPresentationReady) {
      if (currentRoute !== "cast") {
        castReturnRoute = currentRoute || "desktop";
        castAutoRouted = true;
        lastCastRouteKey = routeKey;
        setFrameRoute("cast", { force: true, autoCast: true });
        flashStatus("检测到投屏，已切换到 Cast 视图");
      } else if (targetChanged || routeKey !== lastCastRouteKey) {
        lastCastRouteKey = routeKey;
        loadCurrentFrame(true);
      }
      sendCastContentProbe();
      return;
    }

    if (cast?.active) {
      if (castAutoRouted && currentRoute === "cast") {
        const route = routeTargets[castReturnRoute] ? castReturnRoute : "desktop";
        castAutoRouted = false;
        lastCastRouteKey = "";
        setFrameRoute(route, { force: true });
      }
      return;
    }

    if (castAutoRouted && currentRoute === "cast") {
      const route = routeTargets[castReturnRoute] ? castReturnRoute : "desktop";
      castAutoRouted = false;
      lastCastRouteKey = "";
      setFrameRoute(route, { force: true });
      flashStatus("投屏已结束，已返回原视图");
    }
  } catch {
    // The health monitor handles service recovery; route switching is best effort.
  }
}

async function readCastWindowStatus() {
  if (invoke) {
    return invoke("get_cast_window_status");
  }
  const response = await fetch(`${localServiceURL}/api/cast/status`, {
    cache: "no-store",
    headers: { Accept: "application/json" },
  });
  if (!response.ok) {
    throw new Error("读取投屏状态失败");
  }
  return response.json();
}

async function copyCurrentUrl() {
  await copyText(routeUrl(currentRoute), "地址已复制");
}

async function copyDiagnostics() {
  const lines = [
    "CAATV 桌面壳诊断",
    `时间=${new Date().toISOString()}`,
    `平台=${runtimePlatform || "unknown"}`,
    `服务就绪=${serviceReady}`,
    `视图=${currentRoute}`,
    `地址=${routeUrl(currentRoute)}`,
    `PID=${sidecarChild?.pid || "-"}`,
    `状态=${sidecarState?.dataset.state || "unknown"}`,
    `重启次数=${sidecarRestartTotal}`,
    `最近事件=${sidecarLastEvent}`,
  ];
  await copyText(lines.join("\n"), "诊断信息已复制");
}

async function copyText(text, successMessage) {
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(text);
    } else {
      copyTextFallback(text);
    }
    flashStatus(successMessage);
  } catch (error) {
    try {
      copyTextFallback(text);
      flashStatus(successMessage);
    } catch {
      flashStatus(readableError(error));
    }
  }
}

function copyTextFallback(text) {
  const input = document.createElement("textarea");
  input.value = text;
  input.setAttribute("readonly", "");
  input.style.position = "fixed";
  input.style.opacity = "0";
  document.body.appendChild(input);
  input.select();
  const copied = document.execCommand("copy");
  document.body.removeChild(input);
  if (!copied) {
    throw new Error("复制失败");
  }
}

function flashStatus(message) {
  window.clearTimeout(statusResetTimer);
  statusText.textContent = message;
  setSidecarEvent(message);
  renderSidecarStatus();
  statusResetTimer = window.setTimeout(() => {
    statusText.textContent = serviceReady
      ? `本地服务已就绪，${routeTargets[currentRoute].label} 视图已加载。`
      : "正在启动内置服务...";
  }, 1800);
}

function sidecarStateLabel(value) {
  switch (value) {
    case "ready":
      return "已就绪";
    case "recovering":
      return "恢复中";
    case "running":
      return "运行中";
    case "error":
      return "异常";
    case "exited":
      return "已退出";
    default:
      return "启动中";
  }
}

async function isDesktopReady() {
  if (invoke) {
    try {
      return Boolean(await invoke("service_ready"));
    } catch {
      return false;
    }
  }

  try {
    const response = await fetch(`${localServiceURL}/api/host`, { cache: "no-store" });
    return response.ok;
  } catch {
    return false;
  }
}

async function hydrateAutostart() {
  try {
    if (!invoke) {
      throw new Error("Tauri API 不可用。");
    }
    runtimePlatform = await invoke("get_runtime_platform");
    autostartSupported = runtimePlatform === "windows";
    autostartEnabled = await invoke("get_autostart_enabled");
    renderAutostart();
  } catch (error) {
    autostartState.textContent = readableError(error);
    autostartButton.disabled = true;
  }
}

async function toggleAutostart() {
  if (!autostartSupported) {
    renderAutostart();
    return;
  }
  autostartButton.disabled = true;
  try {
    autostartEnabled = await invoke("set_autostart_enabled", { enabled: !autostartEnabled });
    renderAutostart();
  } catch (error) {
    autostartState.textContent = readableError(error);
  } finally {
    autostartButton.disabled = false;
  }
}

function renderAutostart() {
  if (!autostartSupported) {
    const label = runtimePlatform ? platformLabel(runtimePlatform) : "当前平台";
    autostartButton.textContent = "不可用";
    autostartButton.disabled = true;
    autostartState.textContent = `${label} 暂不支持开机自启开关。`;
    return;
  }
  autostartButton.textContent = autostartEnabled ? "关闭自启" : "开启自启";
  autostartButton.disabled = false;
  autostartState.textContent = autostartEnabled ? "开机自启已开启。" : "开机自启未开启。";
}

function platformLabel(value) {
  switch (value) {
    case "macos":
      return "macOS";
    case "windows":
      return "Windows";
    case "linux":
      return "Linux";
    default:
      return value || "当前平台";
  }
}

function readableError(error) {
  return typeof error === "string" ? error : (error?.message || "操作失败");
}

function delay(ms) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

if (globalThis.__CAATV_DESKTOP_TEST__) {
  globalThis.__castDesktopTest = {
    castPresentationTargetFromStatus,
    castPresentationKey,
    castRouteQuery,
    castContentReadyMessageMatchesTarget,
  };
}
