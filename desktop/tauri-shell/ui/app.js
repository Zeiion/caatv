import { invoke } from "@tauri-apps/api/core";
import { Command } from "@tauri-apps/plugin-shell";

const statusText = document.getElementById("statusText");
const reloadButton = document.getElementById("reloadButton");
const fullscreenButton = document.getElementById("fullscreenButton");
const trayButton = document.getElementById("trayButton");
const autostartButton = document.getElementById("autostartButton");
const autostartState = document.getElementById("autostartState");
const sidecarSummary = document.getElementById("sidecarSummary");
const sidecarState = document.getElementById("sidecarState");
const sidecarPid = document.getElementById("sidecarPid");
const sidecarRestartCount = document.getElementById("sidecarRestartCount");
const sidecarRestartButton = document.getElementById("sidecarRestartButton");
const sidecarLog = document.getElementById("sidecarLog");
const loadingCard = document.getElementById("loadingCard");
const desktopFrame = document.getElementById("desktopFrame");

const localServiceURL = "http://127.0.0.1:4545";
const maxSidecarLogLines = 8;
const healthCheckIntervalMs = 5000;
const healthMissLimit = 2;
let sidecarStarted = false;
let sidecarChild = null;
let sidecarCommand = null;
let sidecarManaged = false;
let sidecarStartPromise = null;
let sidecarRestartTimer = 0;
let sidecarHealthTimer = 0;
let sidecarHealthMisses = 0;
let sidecarHealthChecking = false;
let sidecarWaitingForDesktop = false;
let sidecarManualRestart = false;
let sidecarRestartTotal = 0;
let sidecarLastEvent = "等待启动";
let sidecarLines = [];
let sidecarExitWaiters = [];
let autostartEnabled = false;
let autostartSupported = true;
let runtimePlatform = "";

document.addEventListener("DOMContentLoaded", () => {
  reloadButton.addEventListener("click", () => {
    statusText.textContent = "正在重新连接桌面主页…";
    bootstrapShell().catch((error) => {
      statusText.textContent = error.message;
    });
  });

  fullscreenButton.addEventListener("click", async () => {
    if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen();
    }
  });

  trayButton.addEventListener("click", async () => {
    await invoke("hide_main_window");
  });

  autostartButton.addEventListener("click", toggleAutostart);
  sidecarRestartButton.addEventListener("click", restartSidecar);
  hydrateAutostart();
  renderSidecarStatus("starting");
  startSidecarHealthMonitor();

  bootstrapShell().catch((error) => {
    statusText.textContent = error.message;
    setSidecarEvent(error.message);
    renderSidecarStatus("error");
  });
});

async function bootstrapShell() {
  sidecarHealthMisses = 0;
  statusText.textContent = "正在检查本地服务…";
  renderSidecarStatus("starting");
  if (await isDesktopReady()) {
    adoptExistingService();
    await waitForDesktop();
    return;
  }
  statusText.textContent = "正在启动本地 Go sidecar…";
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

  sidecarStartPromise = spawnSidecar();
  try {
    await sidecarStartPromise;
  } finally {
    sidecarStartPromise = null;
  }
}

async function spawnSidecar() {
  sidecarHealthMisses = 0;
  renderSidecarStatus("starting");
  const command = Command.sidecar("binaries/caatv-server", [
    "--addr",
    "127.0.0.1:4545",
    "--name",
    "CAATV Desktop",
  ]);

  command.stdout.on("data", (line) => {
    const text = String(line).trimEnd();
    console.log(`[caatv-sidecar] ${text}`);
    recordSidecarLine("out", text);
  });
  command.stderr.on("data", (line) => {
    const text = String(line).trimEnd();
    console.error(`[caatv-sidecar] ${text}`);
    recordSidecarLine("err", text);
  });
  command.on("error", (error) => {
    sidecarStarted = false;
    sidecarChild = null;
    sidecarCommand = null;
    sidecarManaged = false;
    resolveSidecarExitWaiters();
    console.error("[caatv-sidecar] error", error);
    setSidecarEvent(readableError(error));
    renderSidecarStatus("error");
    if (!sidecarManualRestart) {
      statusText.textContent = "本地服务异常，正在尝试重启…";
      scheduleSidecarRestart();
    }
  });
  command.on("close", (event) => {
    sidecarStarted = false;
    sidecarChild = null;
    sidecarCommand = null;
    sidecarManaged = false;
    resolveSidecarExitWaiters();
    console.warn(`[caatv-sidecar] exited code=${event.code} signal=${event.signal}`);
    setSidecarEvent(`退出 code=${event.code ?? "-"} signal=${event.signal ?? "-"}`);
    renderSidecarStatus(sidecarManualRestart ? "starting" : "exited");
    if (sidecarManualRestart) {
      sidecarManualRestart = false;
      return;
    }
    statusText.textContent = "本地服务已退出，正在尝试重启…";
    scheduleSidecarRestart();
  });

  sidecarCommand = command;
  sidecarChild = await command.spawn();
  sidecarStarted = true;
  sidecarManaged = true;
  console.log(`[caatv-sidecar] pid=${sidecarChild.pid}`);
  setSidecarEvent(`pid=${sidecarChild.pid}`);
  renderSidecarStatus("running");
}

function scheduleSidecarRestart() {
  if (sidecarRestartTimer) {
    return;
  }
  sidecarRestartTimer = window.setTimeout(async () => {
    sidecarRestartTimer = 0;
    try {
      if (await isDesktopReady()) {
        adoptExistingService();
      } else {
        sidecarRestartTotal += 1;
        renderSidecarStatus("starting");
        await startSidecar();
      }
      await waitForDesktop();
    } catch (error) {
      statusText.textContent = error.message;
      setSidecarEvent(error.message);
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
        statusText.textContent = "本地服务已就绪，桌面主页加载完成。";
        setSidecarEvent(sidecarManaged ? "桌面主页可用" : "复用已运行的本地服务");
        renderSidecarStatus(sidecarManaged ? "ready" : "external");
        loadingCard.classList.add("hidden");
        desktopFrame.classList.remove("hidden");
        desktopFrame.src = `${localServiceURL}/desktop`;
        return;
      }
      await new Promise((resolve) => window.setTimeout(resolve, 500));
    }
    throw new Error("本地服务启动超时，请检查 sidecar 是否编译成功。");
  } finally {
    sidecarWaitingForDesktop = false;
  }
}

async function restartSidecar() {
  window.clearTimeout(sidecarRestartTimer);
  sidecarRestartTimer = 0;
  sidecarHealthMisses = 0;
  if (!sidecarChild && await isDesktopReady()) {
    setSidecarEvent("重新连接已运行服务");
    await waitForDesktop();
    return;
  }
  sidecarRestartTotal += 1;
  sidecarManualRestart = Boolean(sidecarChild);
  setSidecarEvent("手动重启");
  renderSidecarStatus("starting");
  loadingCard.classList.remove("hidden");
  desktopFrame.classList.add("hidden");

  try {
    if (sidecarChild?.kill) {
      const exited = waitForSidecarExit(1500);
      await sidecarChild.kill();
      await exited;
    }
    sidecarManualRestart = false;
    sidecarStarted = false;
    sidecarChild = null;
    sidecarCommand = null;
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

async function checkSidecarHealth() {
  if (sidecarHealthChecking || sidecarWaitingForDesktop || sidecarStartPromise || sidecarRestartTimer) {
    return;
  }
  sidecarHealthChecking = true;
  try {
    if (await isDesktopReady()) {
      if (sidecarHealthMisses > 0) {
        setSidecarEvent("健康检查恢复");
      }
      sidecarHealthMisses = 0;
      if (!desktopFrame.classList.contains("hidden")) {
        renderSidecarStatus(sidecarManaged ? "ready" : "external");
      }
      return;
    }

    sidecarHealthMisses += 1;
    setSidecarEvent(`健康检查失败 ${sidecarHealthMisses}/${healthMissLimit}`);
    if (sidecarHealthMisses < healthMissLimit) {
      renderSidecarStatus();
      return;
    }

    statusText.textContent = "本地服务掉线，正在恢复…";
    setSidecarEvent("健康检查失败，正在恢复本地服务");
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
  if (sidecarManaged && sidecarChild?.kill) {
    sidecarManualRestart = true;
    const exited = waitForSidecarExit(1500);
    try {
      await sidecarChild.kill();
      await exited;
    } finally {
      sidecarManualRestart = false;
      sidecarStarted = false;
      sidecarChild = null;
      sidecarCommand = null;
      sidecarManaged = false;
    }
  }
  sidecarRestartTotal += 1;
  scheduleSidecarRestart();
}

function adoptExistingService() {
  sidecarStarted = false;
  sidecarChild = null;
  sidecarCommand = null;
  sidecarManaged = false;
  setSidecarEvent("复用已运行的本地服务");
  renderSidecarStatus("external");
}

function waitForSidecarExit(timeout) {
  return new Promise((resolve) => {
    const timer = window.setTimeout(() => {
      sidecarExitWaiters = sidecarExitWaiters.filter((item) => item !== done);
      resolve();
    }, timeout);
    function done() {
      window.clearTimeout(timer);
      resolve();
    }
    sidecarExitWaiters.push(done);
  });
}

function resolveSidecarExitWaiters() {
  const waiters = sidecarExitWaiters;
  sidecarExitWaiters = [];
  waiters.forEach((resolve) => resolve());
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
  sidecarRestartCount.textContent = String(sidecarRestartTotal);
  sidecarLog.textContent = sidecarLines.length ? sidecarLines.join("\n") : "暂无日志";
  sidecarRestartButton.disabled = value === "starting" && sidecarStartPromise;
  sidecarRestartButton.textContent = sidecarManaged || !["ready", "external"].includes(value) ? "重启服务" : "重连主页";
}

function sidecarStateLabel(value) {
  switch (value) {
    case "external":
      return "复用中";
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
  try {
    const response = await fetch(`${localServiceURL}/api/host`);
    return response.ok;
  } catch {
    return false;
  }
}

async function hydrateAutostart() {
  try {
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
    autostartState.textContent = `${label} 暂不支持开机自启开关`;
    return;
  }
  autostartButton.textContent = autostartEnabled ? "关闭自启" : "开启自启";
  autostartButton.disabled = false;
  autostartState.textContent = autostartEnabled ? "开机自启已开启" : "开机自启未开启";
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
