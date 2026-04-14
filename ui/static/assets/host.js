const hostUI = {};

document.addEventListener("DOMContentLoaded", () => {
  cacheHostUI();
  bindHostEvents();
  refreshHostInfo();
  window.setInterval(refreshHostInfo, 4000);
});

function cacheHostUI() {
  hostUI.refreshPairCodeButton = document.getElementById("refreshPairCodeButton");
  hostUI.pairCodeValue = document.getElementById("pairCodeValue");
  hostUI.pairUrlValue = document.getElementById("pairUrlValue");
  hostUI.qrImage = document.getElementById("qrImage");
  hostUI.activeControllerValue = document.getElementById("activeControllerValue");
  hostUI.hostMetaValue = document.getElementById("hostMetaValue");
  hostUI.urlList = document.getElementById("urlList");
  hostUI.pairedDeviceList = document.getElementById("pairedDeviceList");
  hostUI.launcherList = document.getElementById("launcherList");
  hostUI.tvProfileList = document.getElementById("tvProfileList");
  hostUI.eventList = document.getElementById("eventList");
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
}

async function refreshHostInfo() {
  try {
    const data = await hostRequest("/api/host");
    renderHostInfo(data);
  } catch (error) {
    hostUI.hostMetaValue.textContent = error.message;
  }
}

function renderHostInfo(data) {
  hostUI.pairCodeValue.textContent = data.pairCode;
  hostUI.pairUrlValue.href = data.pairURL;
  hostUI.pairUrlValue.textContent = data.pairURL;
  hostUI.qrImage.src = `${data.qrCodeURL}?pair=${encodeURIComponent(data.pairCode)}&ts=${Date.now()}`;
  hostUI.activeControllerValue.textContent = data.activeController || "空闲";
  hostUI.hostMetaValue.textContent = `${data.deviceName} · ${data.executor} · ${data.platform}`;

  renderURLList(data.urls || []);
  renderStack(hostUI.pairedDeviceList, data.pairedDevices || [], (device) => {
    const lines = [
      `配对时间：${formatTime(device.pairedAt)}`,
      `最近活跃：${formatTime(device.lastSeen)}`,
    ];
    return createStackItem(device.label || "未命名设备", lines);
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

  renderStack(hostUI.eventList, data.events || [], (event) => {
    return createStackItem(event.message, [formatTime(event.at)]);
  }, "暂无事件");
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

async function hostRequest(path, { method = "GET" } = {}) {
  const response = await fetch(path, {
    method,
    headers: { Accept: "application/json" },
  });

  const contentType = response.headers.get("content-type") || "";
  const data = contentType.includes("application/json") ? await response.json() : {};
  if (!response.ok) {
    throw new Error(data.error || "请求失败");
  }
  return data;
}
