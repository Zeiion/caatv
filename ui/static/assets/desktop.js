const desktopUI = {};
let desktopShutdownTimer = 0;

const DESKTOP_SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "本机动作", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "30 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "取消定时关机", hint: "shutdown /a", type: "system", action: "shutdown_cancel" },
  { label: "亮度 25%", hint: "显示器亮度", type: "system", action: "brightness_set_25" },
  { label: "亮度 50%", hint: "显示器亮度", type: "system", action: "brightness_set_50" },
  { label: "亮度 75%", hint: "显示器亮度", type: "system", action: "brightness_set_75" },
  { label: "亮度 100%", hint: "显示器亮度", type: "system", action: "brightness_set_100" },
  { label: "屏幕关闭", hint: "显示器电源", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", type: "system", action: "display_on" },
];

document.addEventListener("DOMContentLoaded", () => {
  cacheDesktopUI();
  bindDesktopEvents();
  renderDesktopSystemGrid();
  refreshDesktopInfo();
  window.setInterval(refreshDesktopInfo, 4000);
});

function cacheDesktopUI() {
  desktopUI.refreshButton = document.getElementById("desktopRefreshButton");
  desktopUI.pairCodeValue = document.getElementById("desktopPairCodeValue");
  desktopUI.pairUrlValue = document.getElementById("desktopPairUrlValue");
  desktopUI.qrImage = document.getElementById("desktopQrImage");
  desktopUI.controllerValue = document.getElementById("desktopControllerValue");
  desktopUI.metaValue = document.getElementById("desktopMetaValue");
  desktopUI.urlList = document.getElementById("desktopUrlList");
  desktopUI.tvGrid = document.getElementById("desktopTvGrid");
  desktopUI.launchGrid = document.getElementById("desktopLaunchGrid");
  desktopUI.systemGrid = document.getElementById("desktopSystemGrid");
  desktopUI.shutdownStatus = document.getElementById("desktopShutdownStatus");
  desktopUI.shutdownMinutesInput = document.getElementById("desktopShutdownMinutesInput");
  desktopUI.scheduleShutdownButton = document.getElementById("desktopScheduleShutdownButton");
  desktopUI.cancelShutdownButton = document.getElementById("desktopCancelShutdownButton");
  desktopUI.eventList = document.getElementById("desktopEventList");
}

function bindDesktopEvents() {
  desktopUI.refreshButton.addEventListener("click", refreshDesktopInfo);
  desktopUI.scheduleShutdownButton.addEventListener("click", scheduleDesktopShutdown);
  desktopUI.cancelShutdownButton.addEventListener("click", cancelDesktopShutdown);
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

function renderDesktopInfo(data) {
  if (shouldEnterCastReceiver(data.cast)) {
    window.location.href = "/cast";
    return;
  }
  desktopUI.pairCodeValue.textContent = data.pairCode;
  desktopUI.pairUrlValue.href = data.pairURL;
  desktopUI.pairUrlValue.textContent = data.pairURL;
  desktopUI.qrImage.src = `${data.qrCodeURL}?pair=${encodeURIComponent(data.pairCode)}&ts=${Date.now()}`;
  desktopUI.controllerValue.textContent = data.activeController || "空闲";
  desktopUI.metaValue.textContent = `${data.deviceName} · ${data.executor} · ${data.platform}`;

  renderDesktopUrls(data.urls || []);
  renderDesktopLaunchGrid(desktopUI.tvGrid, data.tvProfiles || [], data.launchers || [], true);
  renderDesktopLaunchGrid(desktopUI.launchGrid, data.launchers || [], data.launchers || [], false);
  renderDesktopShutdown(data.scheduledShutdown);
  renderDesktopEvents(data.events || []);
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

async function scheduleDesktopShutdown() {
  const minutes = Math.round(Number.parseFloat(desktopUI.shutdownMinutesInput.value));
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
    window.alert("请输入 1 到 720 分钟");
    return;
  }
  if (!window.confirm(`确认 ${minutes} 分钟后自动关机？`)) {
    return;
  }
  await desktopRequest("/api/host/action", {
    method: "POST",
    body: { type: "system", action: `shutdown_schedule_${minutes * 60}`, confirm: true },
  });
  await refreshDesktopInfo();
}

async function cancelDesktopShutdown() {
  await desktopRequest("/api/host/action", {
    method: "POST",
    body: { type: "system", action: "shutdown_cancel" },
  });
  await refreshDesktopInfo();
}

function renderDesktopShutdown(info) {
  const shutdown = info?.active ? info : null;
  window.clearInterval(desktopShutdownTimer);
  desktopShutdownTimer = 0;

  const render = () => {
    if (!shutdown) {
      desktopUI.shutdownStatus.textContent = "未设置定时关机";
      return;
    }
    const shutdownAt = new Date(shutdown.shutdownAt);
    const remainingMs = shutdownAt.getTime() - Date.now();
    if (!Number.isFinite(remainingMs) || remainingMs <= 0) {
      desktopUI.shutdownStatus.textContent = "定时关机即将执行";
      return;
    }
    desktopUI.shutdownStatus.textContent = `已设置 ${formatTime(shutdownAt)} 关机，剩余 ${formatRemaining(remainingMs)}`;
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
  container.replaceChildren(...items.map((item) => {
    const card = document.createElement("div");
    card.className = "launch-card";

    const title = document.createElement("strong");
    title.textContent = item.name;
    card.appendChild(title);

    const description = document.createElement("span");
    description.className = "inline-note";
    description.textContent = isTV
      ? `启动 ${launcherById.get(item.launcherId)?.name || item.launcherId} 并自动补发 ${item.fullscreenKey || "F11"}`
      : item.description || item.target;
    card.appendChild(description);

    const action = document.createElement("button");
    action.type = "button";
    action.className = "dock-button";
    action.textContent = isTV ? "打开并全屏" : "直接打开";
    action.addEventListener("click", async () => {
      await desktopRequest("/api/host/action", {
        method: "POST",
        body: { type: isTV ? "tv" : "launcher", targetId: item.id },
      });
      await refreshDesktopInfo();
    });
    card.appendChild(action);

    return card;
  }));
}

function renderDesktopEvents(events) {
  if (!events.length) {
    desktopUI.eventList.replaceChildren(createDesktopStackItem("暂无事件", []));
    return;
  }
  desktopUI.eventList.replaceChildren(...events.map((event) => createDesktopStackItem(event.message, [formatTime(event.at)])));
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
