const STORAGE_KEYS = {
  token: "caatv.token",
  deviceLabel: "caatv.deviceLabel",
  sensitivity: "caatv.sensitivity",
  hand: "caatv.hand",
  activeTab: "caatv.activeTab",
};

const state = {
  token: localStorage.getItem(STORAGE_KEYS.token) || "",
  deviceLabel: localStorage.getItem(STORAGE_KEYS.deviceLabel) || "",
  sensitivity: Number.parseFloat(localStorage.getItem(STORAGE_KEYS.sensitivity) || "1.2"),
  leftHanded: localStorage.getItem(STORAGE_KEYS.hand) === "left",
  activeTab: localStorage.getItem(STORAGE_KEYS.activeTab) || "keyboard",
  bootstrap: null,
  ws: null,
  wsReady: false,
  reconnectTimer: 0,
  pollTimer: 0,
  toastTimer: 0,
  dragLocked: false,
  pointerQueue: { dx: 0, dy: 0, scroll: 0, raf: 0 },
  touch: {
    mode: "idle",
    startX: 0,
    startY: 0,
    lastX: 0,
    lastY: 0,
    lastAverageY: 0,
    moved: false,
    edge: "",
    edgeTriggered: false,
    longPressTimer: 0,
    longPressTriggered: false,
    lastTapAt: 0,
    singleTapTimer: 0,
    mouseActive: false,
  },
};

const ui = {};

const KEYBOARD_ACTIONS = [
  { label: "Enter", hint: "回车", type: "key", key: "enter" },
  { label: "Backspace", hint: "退格", type: "key", key: "backspace" },
  { label: "ESC", hint: "退出", type: "key", key: "esc" },
  { label: "Tab", hint: "切换焦点", type: "key", key: "tab" },
  { label: "Space", hint: "空格", type: "key", key: "space" },
  { label: "上", hint: "方向键", type: "key", key: "up" },
  { label: "下", hint: "方向键", type: "key", key: "down" },
  { label: "左", hint: "方向键", type: "key", key: "left" },
  { label: "右", hint: "方向键", type: "key", key: "right" },
  { label: "地址栏", hint: "Ctrl + L", type: "shortcut", action: "browser_address" },
  { label: "切任务", hint: "Alt + Tab", type: "shortcut", action: "alt_tab" },
  { label: "桌面", hint: "Win + D", type: "shortcut", action: "desktop" },
];

const BROWSER_ACTIONS = [
  { label: "后退", hint: "Alt + ←", type: "shortcut", action: "browser_back" },
  { label: "前进", hint: "Alt + →", type: "shortcut", action: "browser_forward" },
  { label: "刷新", hint: "Ctrl + R", type: "shortcut", action: "browser_refresh" },
  { label: "新标签", hint: "Ctrl + T", type: "shortcut", action: "browser_new_tab" },
  { label: "关标签", hint: "Ctrl + W", type: "shortcut", action: "browser_close_tab" },
  { label: "下一标签", hint: "Ctrl + Tab", type: "shortcut", action: "browser_next_tab" },
  { label: "上一标签", hint: "Ctrl + Shift + Tab", type: "shortcut", action: "browser_prev_tab" },
  { label: "地址栏", hint: "Ctrl + L", type: "shortcut", action: "browser_address" },
  { label: "全屏", hint: "F11", type: "shortcut", action: "browser_fullscreen" },
  { label: "放大", hint: "Ctrl + +", type: "shortcut", action: "browser_zoom_in" },
  { label: "缩小", hint: "Ctrl + -", type: "shortcut", action: "browser_zoom_out" },
  { label: "翻页", hint: "Page Up / Down", type: "shortcut", action: "browser_page_down" },
];

const MEDIA_ACTIONS = [
  { label: "播放 / 暂停", hint: "Media", type: "media", action: "play_pause", strong: true },
  { label: "上一首", hint: "Media", type: "media", action: "previous" },
  { label: "下一首", hint: "Media", type: "media", action: "next" },
  { label: "快退", hint: "←", type: "shortcut", action: "video_seek_back" },
  { label: "快进", hint: "→", type: "shortcut", action: "video_seek_forward" },
  { label: "音量 +", hint: "Media", type: "media", action: "volume_up" },
  { label: "音量 -", hint: "Media", type: "media", action: "volume_down" },
  { label: "静音", hint: "Media", type: "media", action: "mute" },
  { label: "全屏", hint: "F11", type: "shortcut", action: "browser_fullscreen" },
];

const SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即锁定", type: "system", action: "lock" },
  { label: "睡眠", hint: "需要确认", type: "system", action: "sleep", danger: true, confirm: "确认让电脑进入睡眠？" },
  { label: "重启", hint: "需要确认", type: "system", action: "restart", danger: true, confirm: "确认立即重启电脑？" },
  { label: "关机", hint: "需要确认", type: "system", action: "shutdown", danger: true, confirm: "确认立即关闭电脑？" },
];

document.addEventListener("DOMContentLoaded", () => {
  cacheUI();
  bindStaticEvents();
  renderStaticPanels();
  applyPreferences();
  hydratePairCode();
  refreshBootstrap();
  if ("serviceWorker" in navigator) {
    window.addEventListener("load", () => {
      navigator.serviceWorker.register("/sw.js").catch(() => {});
    });
  }
  state.pollTimer = window.setInterval(() => {
    if (!document.hidden) {
      refreshBootstrap(true);
    }
  }, 10000);
});

function cacheUI() {
  ui.pairScreen = document.getElementById("pairScreen");
  ui.remoteScreen = document.getElementById("remoteScreen");
  ui.connectionBadge = document.getElementById("connectionBadge");
  ui.pairForm = document.getElementById("pairForm");
  ui.pairCodeInput = document.getElementById("pairCodeInput");
  ui.deviceLabelInput = document.getElementById("deviceLabelInput");
  ui.pairError = document.getElementById("pairError");
  ui.deviceNameLabel = document.getElementById("deviceNameLabel");
  ui.controllerState = document.getElementById("controllerState");
  ui.executorNote = document.getElementById("executorNote");
  ui.lockBanner = document.getElementById("lockBanner");
  ui.touchpad = document.getElementById("touchpad");
  ui.dragState = document.getElementById("dragState");
  ui.sensitivityValue = document.getElementById("sensitivityValue");
  ui.leftClickButton = document.getElementById("leftClickButton");
  ui.rightClickButton = document.getElementById("rightClickButton");
  ui.doubleClickButton = document.getElementById("doubleClickButton");
  ui.dragToggleButton = document.getElementById("dragToggleButton");
  ui.openKeyboardButton = document.getElementById("openKeyboardButton");
  ui.keyboardGrid = document.getElementById("keyboardGrid");
  ui.browserGrid = document.getElementById("browserGrid");
  ui.mediaGrid = document.getElementById("mediaGrid");
  ui.systemGrid = document.getElementById("systemGrid");
  ui.launcherGrid = document.getElementById("launcherGrid");
  ui.tvGrid = document.getElementById("tvGrid");
  ui.textInput = document.getElementById("textInput");
  ui.sendTextButton = document.getElementById("sendTextButton");
  ui.sensitivityRange = document.getElementById("sensitivityRange");
  ui.leftHandToggle = document.getElementById("leftHandToggle");
  ui.clearPairingButton = document.getElementById("clearPairingButton");
  ui.toast = document.getElementById("toast");
  ui.tabButtons = Array.from(document.querySelectorAll(".tab-button"));
}

function bindStaticEvents() {
  ui.pairForm.addEventListener("submit", handlePairSubmit);
  ui.leftClickButton.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "left" }));
  ui.rightClickButton.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "right" }));
  ui.doubleClickButton.addEventListener("click", () => sendPointer({ type: "pointer.double_click", button: "left" }));
  ui.dragToggleButton.addEventListener("click", toggleDragLock);
  ui.openKeyboardButton.addEventListener("click", () => {
    setActiveTab("keyboard");
    ui.textInput.focus();
  });
  ui.sendTextButton.addEventListener("click", sendText);
  ui.sensitivityRange.addEventListener("input", handleSensitivityChange);
  ui.leftHandToggle.addEventListener("change", handleHandToggle);
  ui.clearPairingButton.addEventListener("click", clearPairing);
  ui.tabButtons.forEach((button) => {
    button.addEventListener("click", () => setActiveTab(button.dataset.tab));
  });
  document.getElementById("quickRail").addEventListener("click", handleRailClick);
  configureTouchpad();
  window.addEventListener("beforeunload", () => {
    if (state.dragLocked) {
      sendPointer({ type: "pointer.up", button: "left" }, true);
    }
  });
}

function renderStaticPanels() {
  renderActionGrid(ui.keyboardGrid, KEYBOARD_ACTIONS);
  renderActionGrid(ui.browserGrid, BROWSER_ACTIONS);
  renderActionGrid(ui.mediaGrid, MEDIA_ACTIONS);
  renderActionGrid(ui.systemGrid, SYSTEM_ACTIONS);
  setActiveTab(state.activeTab);
}

function renderActionGrid(container, actions) {
  container.replaceChildren(...actions.map(createActionButton));
}

function createActionButton(config) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  if (config.strong) {
    button.classList.add("action-strong");
  }
  if (config.danger) {
    button.classList.add("action-danger");
  }

  const title = document.createElement("span");
  title.textContent = config.label;
  button.appendChild(title);

  if (config.hint) {
    const hint = document.createElement("small");
    hint.textContent = config.hint;
    button.appendChild(hint);
  }

  button.addEventListener("click", () => executeAction(config));
  return button;
}

async function executeAction(config) {
  if (config.confirm && !window.confirm(config.confirm)) {
    return;
  }

  switch (config.type) {
    case "key":
      await postAction({ type: "key", key: config.key, modifiers: config.modifiers || [] });
      break;
    case "shortcut":
    case "media":
      await postAction({ type: config.type, action: config.action });
      break;
    case "system":
      await postAction({ type: "system", action: config.action, confirm: Boolean(config.confirm) });
      break;
    case "launcher":
      await postAction({ type: "launcher", targetId: config.targetId });
      break;
    case "tv":
      await postAction({ type: "tv", targetId: config.targetId });
      break;
    default:
      break;
  }
}

async function handlePairSubmit(event) {
  event.preventDefault();
  setPairError("");

  const code = ui.pairCodeInput.value.trim();
  const label = (ui.deviceLabelInput.value.trim() || guessDeviceLabel()).slice(0, 24);
  if (!code) {
    setPairError("请输入配对码。");
    return;
  }

  try {
    ui.pairForm.querySelector("button[type='submit']").disabled = true;
    const response = await request("/api/pair", {
      method: "POST",
      auth: false,
      body: { code, label },
    });
    state.token = response.token;
    state.deviceLabel = response.label;
    localStorage.setItem(STORAGE_KEYS.token, state.token);
    localStorage.setItem(STORAGE_KEYS.deviceLabel, state.deviceLabel);
    ui.deviceLabelInput.value = state.deviceLabel;
    showToast("配对成功，正在建立主控通道");
    await refreshBootstrap();
  } catch (error) {
    setPairError(error.message);
  } finally {
    ui.pairForm.querySelector("button[type='submit']").disabled = false;
  }
}

async function refreshBootstrap(silent = false) {
  try {
    const data = await request("/api/bootstrap", { method: "GET", auth: true });
    state.bootstrap = data;
    renderBootstrap(data);

    if (!data.paired && state.token) {
      resetStoredPairing();
    }

    if (data.paired && data.canControl) {
      ensureSocket();
    } else if (!data.canControl) {
      closeSocket();
    }
  } catch (error) {
    if (!silent) {
      showToast(error.message);
    }
    setConnectionState("服务不可达", "status-danger");
  }
}

function renderBootstrap(data) {
  ui.deviceNameLabel.textContent = data.deviceName || "-";
  ui.executorNote.textContent = data.noopDescription || `${data.platform} · ${data.executor}`;
  ui.deviceLabelInput.value = state.deviceLabel || guessDeviceLabel();

  if (data.paired) {
    ui.pairScreen.classList.add("hidden");
    ui.remoteScreen.classList.remove("hidden");
    ui.controllerState.textContent = data.canControl ? `已配对：${data.deviceLabel || state.deviceLabel}` : `主控被 ${data.controllerLabel || "其他设备"} 占用`;
    if (data.canControl) {
      setConnectionState(state.wsReady ? "主控已连接" : "等待主控连接", state.wsReady ? "status-ok" : "status-pending");
      ui.lockBanner.classList.add("hidden");
    } else {
      setConnectionState("主控被占用", "status-danger");
      ui.lockBanner.textContent = `当前主控设备：${data.controllerLabel || "其他设备"}。等它断开后会自动重试连接。`;
      ui.lockBanner.classList.remove("hidden");
    }
  } else {
    ui.pairScreen.classList.remove("hidden");
    ui.remoteScreen.classList.add("hidden");
    setConnectionState("等待配对", "status-pending");
    ui.lockBanner.classList.add("hidden");
    if (!ui.pairCodeInput.value) {
      ui.pairCodeInput.placeholder = data.pairCode || "6 位数字";
    }
  }

  renderLaunchers(data.launchers || [], data.tvProfiles || []);
  syncDragState();
}

function renderLaunchers(launchers, tvProfiles) {
  ui.launcherGrid.replaceChildren(...launchers.map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.tvGrid.replaceChildren(...tvProfiles.map((profile) => createLaunchCard(profile, "tv")));
}

function createLaunchCard(item, type) {
  const card = document.createElement("div");
  card.className = "launch-card";

  const title = document.createElement("strong");
  title.textContent = item.name;
  card.appendChild(title);

  const description = document.createElement("span");
  description.className = "inline-note";
  description.textContent = type === "tv" ? `目标：${item.launcherId} · ${item.fullscreenKey || "无全屏键"}` : item.description || item.target;
  card.appendChild(description);

  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  button.textContent = type === "tv" ? "进入 TV Mode" : "启动";
  button.addEventListener("click", () => executeAction({ type, targetId: item.id }));
  card.appendChild(button);

  return card;
}

async function sendText() {
  const text = ui.textInput.value;
  if (!text.trim()) {
    showToast("请输入要发送的文本");
    return;
  }
  const ok = await postAction({ type: "text", text });
  if (ok) {
    ui.textInput.value = "";
    showToast("文本已发送");
  }
}

async function postAction(payload) {
  if (!state.token) {
    showToast("当前设备尚未配对");
    return false;
  }
  try {
    await request("/api/action", { method: "POST", auth: true, body: payload });
    vibrate(10);
    return true;
  } catch (error) {
    showToast(error.message);
    refreshBootstrap(true);
    return false;
  }
}

function ensureSocket() {
  if (!state.token || !state.bootstrap?.paired || !state.bootstrap?.canControl) {
    return;
  }
  if (state.ws && (state.ws.readyState === WebSocket.OPEN || state.ws.readyState === WebSocket.CONNECTING)) {
    return;
  }

  const protocol = window.location.protocol === "https:" ? "wss" : "ws";
  const socket = new WebSocket(`${protocol}://${window.location.host}/ws?token=${encodeURIComponent(state.token)}`);
  state.ws = socket;
  setConnectionState("连接主控中", "status-pending");

  socket.addEventListener("open", () => {
    state.wsReady = true;
    setConnectionState("主控已连接", "status-ok");
    ui.controllerState.textContent = `已配对：${state.bootstrap?.deviceLabel || state.deviceLabel || "本机"}`;
    if (state.dragLocked) {
      sendPointer({ type: "pointer.down", button: "left" }, true);
    }
  });

  socket.addEventListener("message", (event) => {
    try {
      const message = JSON.parse(event.data);
      if (message.type === "error" && message.message) {
        showToast(message.message);
      }
    } catch {
      // noop
    }
  });

  socket.addEventListener("close", () => {
    state.wsReady = false;
    state.ws = null;
    if (state.dragLocked) {
      state.dragLocked = false;
      syncDragState();
    }
    if (state.bootstrap?.paired && state.bootstrap.canControl) {
      setConnectionState("主控通道断开", "status-danger");
      scheduleReconnect();
    }
  });

  socket.addEventListener("error", () => {
    state.wsReady = false;
    setConnectionState("主控通道异常", "status-danger");
  });
}

function closeSocket() {
  if (state.reconnectTimer) {
    window.clearTimeout(state.reconnectTimer);
    state.reconnectTimer = 0;
  }
  if (state.ws) {
    state.ws.close();
    state.ws = null;
  }
  state.wsReady = false;
}

function scheduleReconnect() {
  if (state.reconnectTimer) {
    window.clearTimeout(state.reconnectTimer);
  }
  state.reconnectTimer = window.setTimeout(async () => {
    await refreshBootstrap(true);
    ensureSocket();
  }, 1600);
}

function setConnectionState(label, className) {
  ui.connectionBadge.textContent = label;
  ui.connectionBadge.classList.remove("status-ok", "status-danger", "status-pending");
  ui.connectionBadge.classList.add(className);
}

function handleRailClick(event) {
  const button = event.target.closest("[data-action-type]");
  if (!button) {
    return;
  }
  executeAction({
    type: button.dataset.actionType,
    action: button.dataset.action,
  });
}

function handleSensitivityChange(event) {
  state.sensitivity = Number.parseFloat(event.target.value);
  localStorage.setItem(STORAGE_KEYS.sensitivity, String(state.sensitivity));
  ui.sensitivityValue.textContent = `${state.sensitivity.toFixed(2)}x`;
}

function handleHandToggle(event) {
  state.leftHanded = event.target.checked;
  localStorage.setItem(STORAGE_KEYS.hand, state.leftHanded ? "left" : "right");
  applyPreferences();
}

function applyPreferences() {
  ui.sensitivityRange.value = String(state.sensitivity);
  ui.sensitivityValue.textContent = `${state.sensitivity.toFixed(2)}x`;
  ui.leftHandToggle.checked = state.leftHanded;
  document.body.classList.toggle("left-handed", state.leftHanded);
}

function setActiveTab(tab) {
  state.activeTab = tab;
  localStorage.setItem(STORAGE_KEYS.activeTab, tab);
  ui.tabButtons.forEach((button) => {
    button.classList.toggle("is-active", button.dataset.tab === tab);
  });
  document.querySelectorAll(".panel").forEach((panel) => {
    panel.classList.toggle("hidden", panel.id !== `panel-${tab}`);
    panel.classList.toggle("is-active", panel.id === `panel-${tab}`);
  });
}

function clearPairing() {
  if (!window.confirm("确认清除当前设备的配对信息？")) {
    return;
  }
  closeSocket();
  resetStoredPairing();
  refreshBootstrap();
}

function resetStoredPairing() {
  state.token = "";
  state.deviceLabel = "";
  localStorage.removeItem(STORAGE_KEYS.token);
  localStorage.removeItem(STORAGE_KEYS.deviceLabel);
}

function hydratePairCode() {
  const url = new URL(window.location.href);
  const pairCode = url.searchParams.get("pairCode");
  if (pairCode) {
    ui.pairCodeInput.value = pairCode;
  }
  if (!ui.deviceLabelInput.value) {
    ui.deviceLabelInput.value = state.deviceLabel || guessDeviceLabel();
  }
}

function guessDeviceLabel() {
  const userAgent = navigator.userAgent || "";
  if (/iPhone/i.test(userAgent)) return "iPhone Remote";
  if (/iPad/i.test(userAgent)) return "iPad Remote";
  if (/Android/i.test(userAgent)) return "Android Remote";
  return "Phone Remote";
}

function setPairError(message) {
  ui.pairError.textContent = message;
  ui.pairError.classList.toggle("hidden", !message);
}

function configureTouchpad() {
  ui.touchpad.addEventListener("touchstart", handleTouchStart, { passive: false });
  ui.touchpad.addEventListener("touchmove", handleTouchMove, { passive: false });
  ui.touchpad.addEventListener("touchend", handleTouchEnd, { passive: false });
  ui.touchpad.addEventListener("touchcancel", resetTouchGesture, { passive: false });

  ui.touchpad.addEventListener("mousedown", handleMouseDown);
  window.addEventListener("mousemove", handleMouseMove);
  window.addEventListener("mouseup", handleMouseUp);
  ui.touchpad.addEventListener("contextmenu", (event) => {
    event.preventDefault();
    sendPointer({ type: "pointer.click", button: "right" });
  });
}

function handleTouchStart(event) {
  if (event.touches.length === 2) {
    clearLongPress();
    state.touch.mode = "scroll";
    state.touch.lastAverageY = averageY(event.touches);
    state.touch.moved = true;
    event.preventDefault();
    return;
  }

  const touch = event.touches[0];
  if (!touch) {
    return;
  }

  const rect = ui.touchpad.getBoundingClientRect();
  state.touch.mode = "pointer";
  state.touch.startX = touch.clientX;
  state.touch.startY = touch.clientY;
  state.touch.lastX = touch.clientX;
  state.touch.lastY = touch.clientY;
  state.touch.moved = false;
  state.touch.edge = detectEdge(touch.clientX, touch.clientY, rect);
  state.touch.edgeTriggered = false;
  state.touch.longPressTriggered = false;

  if (!state.dragLocked) {
    state.touch.longPressTimer = window.setTimeout(() => {
      if (!state.touch.moved) {
        state.touch.longPressTriggered = true;
        sendPointer({ type: "pointer.click", button: "right" });
        showToast("右键");
        vibrate([10, 20, 10]);
      }
    }, 420);
  }

  event.preventDefault();
}

function handleTouchMove(event) {
  if (event.touches.length === 2) {
    clearLongPress();
    const average = averageY(event.touches);
    const delta = state.touch.lastAverageY - average;
    state.touch.lastAverageY = average;
    if (Math.abs(delta) > 0.35) {
      queuePointerScroll(delta * 18);
    }
    event.preventDefault();
    return;
  }

  const touch = event.touches[0];
  if (!touch || state.touch.mode !== "pointer") {
    return;
  }

  const dx = touch.clientX - state.touch.lastX;
  const dy = touch.clientY - state.touch.lastY;
  state.touch.lastX = touch.clientX;
  state.touch.lastY = touch.clientY;

  if (Math.abs(touch.clientX - state.touch.startX) > 4 || Math.abs(touch.clientY - state.touch.startY) > 4) {
    state.touch.moved = true;
    clearLongPress();
  }

  maybeTriggerEdgeGesture(touch.clientX, touch.clientY);
  if (!state.touch.edgeTriggered) {
    queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
  }
  event.preventDefault();
}

function handleTouchEnd(event) {
  clearLongPress();
  if (state.touch.longPressTriggered || state.touch.edgeTriggered) {
    resetTouchGesture();
    event.preventDefault();
    return;
  }

  if (!state.touch.moved && state.touch.mode === "pointer" && !state.dragLocked) {
    triggerTap();
  }

  resetTouchGesture();
  event.preventDefault();
}

function triggerTap() {
  const now = Date.now();
  if (now - state.touch.lastTapAt < 260) {
    window.clearTimeout(state.touch.singleTapTimer);
    state.touch.singleTapTimer = 0;
    state.touch.lastTapAt = 0;
    sendPointer({ type: "pointer.double_click", button: "left" });
    return;
  }

  state.touch.lastTapAt = now;
  state.touch.singleTapTimer = window.setTimeout(() => {
    sendPointer({ type: "pointer.click", button: "left" });
  }, 220);
}

function maybeTriggerEdgeGesture(currentX, currentY) {
  if (state.touch.edgeTriggered) {
    return;
  }

  const dx = currentX - state.touch.startX;
  const dy = currentY - state.touch.startY;
  let shortcut = "";
  let label = "";

  if (state.touch.edge === "left" && dx > 72 && Math.abs(dx) > Math.abs(dy)) {
    shortcut = "browser_back";
    label = "后退";
  } else if (state.touch.edge === "right" && dx < -72 && Math.abs(dx) > Math.abs(dy)) {
    shortcut = "browser_forward";
    label = "前进";
  } else if (state.touch.edge === "bottom" && dy < -84 && Math.abs(dy) > Math.abs(dx)) {
    shortcut = "desktop";
    label = "显示桌面";
  }

  if (!shortcut) {
    return;
  }

  state.touch.edgeTriggered = true;
  postAction({ type: "shortcut", action: shortcut });
  showToast(label);
  vibrate([10, 30, 10]);
}

function handleMouseDown(event) {
  if (event.button !== 0) {
    return;
  }
  state.touch.mouseActive = true;
  state.touch.lastX = event.clientX;
  state.touch.lastY = event.clientY;
  state.touch.moved = false;
  event.preventDefault();
}

function handleMouseMove(event) {
  if (!state.touch.mouseActive) {
    return;
  }
  const dx = event.clientX - state.touch.lastX;
  const dy = event.clientY - state.touch.lastY;
  state.touch.lastX = event.clientX;
  state.touch.lastY = event.clientY;
  if (dx !== 0 || dy !== 0) {
    state.touch.moved = true;
    queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
  }
}

function handleMouseUp() {
  if (!state.touch.mouseActive) {
    return;
  }
  if (!state.touch.moved && !state.dragLocked) {
    sendPointer({ type: "pointer.click", button: "left" }, true);
  }
  state.touch.mouseActive = false;
}

function resetTouchGesture() {
  clearLongPress();
  state.touch.mode = "idle";
  state.touch.moved = false;
  state.touch.edge = "";
  state.touch.edgeTriggered = false;
  state.touch.longPressTriggered = false;
}

function clearLongPress() {
  if (state.touch.longPressTimer) {
    window.clearTimeout(state.touch.longPressTimer);
    state.touch.longPressTimer = 0;
  }
}

function detectEdge(x, y, rect) {
  if (x - rect.left < 28) return "left";
  if (rect.right - x < 28) return "right";
  if (rect.bottom - y < 34) return "bottom";
  return "";
}

function averageY(touches) {
  if (!touches.length) {
    return 0;
  }
  let total = 0;
  for (const touch of touches) {
    total += touch.clientY;
  }
  return total / touches.length;
}

function queuePointerMove(dx, dy) {
  state.pointerQueue.dx += dx;
  state.pointerQueue.dy += dy;
  schedulePointerFlush();
}

function queuePointerScroll(delta) {
  state.pointerQueue.scroll += delta;
  schedulePointerFlush();
}

function schedulePointerFlush() {
  if (state.pointerQueue.raf) {
    return;
  }
  state.pointerQueue.raf = window.requestAnimationFrame(flushPointerQueue);
}

function flushPointerQueue() {
  state.pointerQueue.raf = 0;

  const dx = state.pointerQueue.dx;
  const dy = state.pointerQueue.dy;
  const scroll = state.pointerQueue.scroll;

  state.pointerQueue.dx = 0;
  state.pointerQueue.dy = 0;
  state.pointerQueue.scroll = 0;

  if (Math.abs(dx) > 0.01 || Math.abs(dy) > 0.01) {
    sendPointer({ type: "pointer.move", dx: round2(dx), dy: round2(dy) }, true);
  }
  if (Math.abs(scroll) >= 1) {
    sendPointer({ type: "pointer.scroll", delta: Math.round(scroll) }, true);
  }
}

function round2(value) {
  return Math.round(value * 100) / 100;
}

function sendPointer(payload, quiet = false) {
  if (!state.ws || state.ws.readyState !== WebSocket.OPEN) {
    if (!quiet) {
      showToast("主控通道未连接");
    }
    return false;
  }
  state.ws.send(JSON.stringify(payload));
  if (!quiet) {
    vibrate(8);
  }
  return true;
}

function toggleDragLock() {
  const next = !state.dragLocked;
  const type = next ? "pointer.down" : "pointer.up";
  if (!sendPointer({ type, button: "left" })) {
    return;
  }
  state.dragLocked = next;
  syncDragState();
  showToast(next ? "拖拽锁定已开启" : "拖拽锁定已关闭");
}

function syncDragState() {
  ui.dragState.textContent = state.dragLocked ? "拖拽已锁定" : "拖拽未锁定";
  ui.dragToggleButton.classList.toggle("action-strong", state.dragLocked);
}

function showToast(message) {
  ui.toast.textContent = message;
  ui.toast.classList.remove("hidden");
  if (state.toastTimer) {
    window.clearTimeout(state.toastTimer);
  }
  state.toastTimer = window.setTimeout(() => {
    ui.toast.classList.add("hidden");
  }, 2200);
}

function vibrate(pattern) {
  if (navigator.vibrate) {
    try {
      navigator.vibrate(pattern);
    } catch {
      // noop
    }
  }
}

async function request(path, { method = "GET", body, auth = true } = {}) {
  const headers = { Accept: "application/json" };
  if (auth && state.token) {
    headers["X-CAATV-Token"] = state.token;
  }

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
    throw new Error(data.error || "请求失败");
  }
  return data;
}

