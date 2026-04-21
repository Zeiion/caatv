const STORAGE_KEYS = {
  token: "caatv.token",
  deviceLabel: "caatv.deviceLabel",
  sensitivity: "caatv.sensitivity",
  scrollSensitivity: "caatv.scrollSensitivity",
  hand: "caatv.hand",
  tapToClick: "caatv.tapToClick",
  threeFingerDrag: "caatv.threeFingerDrag",
  naturalScroll: "caatv.naturalScroll",
  activeTab: "caatv.activeTab",
  controlMode: "caatv.controlMode",
};

const state = {
  token: localStorage.getItem(STORAGE_KEYS.token) || "",
  deviceLabel: localStorage.getItem(STORAGE_KEYS.deviceLabel) || "",
  sensitivity: Number.parseFloat(localStorage.getItem(STORAGE_KEYS.sensitivity) || "1.2"),
  scrollSensitivity: Number.parseFloat(localStorage.getItem(STORAGE_KEYS.scrollSensitivity) || "1.0"),
  leftHanded: localStorage.getItem(STORAGE_KEYS.hand) === "left",
  tapToClick: localStorage.getItem(STORAGE_KEYS.tapToClick) !== "false",
  threeFingerDrag: localStorage.getItem(STORAGE_KEYS.threeFingerDrag) !== "false",
  naturalScroll: localStorage.getItem(STORAGE_KEYS.naturalScroll) !== "false",
  activeTab: localStorage.getItem(STORAGE_KEYS.activeTab) || "keyboard",
  controlMode: localStorage.getItem(STORAGE_KEYS.controlMode) || "",
  bootstrap: null,
  ws: null,
  wsReady: false,
  reconnectTimer: 0,
  pollTimer: 0,
  toastTimer: 0,
  autoPairCode: "",
  dragLocked: false,
  pointerQueue: { dx: 0, dy: 0, scroll: 0, raf: 0 },
  okGesture: {
    active: false,
    lastX: 0,
    lastY: 0,
    startX: 0,
    startY: 0,
    dragging: false,
    holdTimer: 0,
  },
  touch: {
    mode: "idle",
    startX: 0,
    startY: 0,
    lastX: 0,
    lastY: 0,
    lastAverageX: 0,
    lastAverageY: 0,
    moved: false,
    edge: "",
    edgeTriggered: false,
    dragActive: false,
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
  { label: "15 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "30 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { label: "取消定时关机", hint: "shutdown /a", type: "system", action: "shutdown_cancel" },
  { label: "亮度 25%", hint: "显示器亮度", type: "system", action: "brightness_set_25" },
  { label: "亮度 50%", hint: "显示器亮度", type: "system", action: "brightness_set_50" },
  { label: "亮度 75%", hint: "显示器亮度", type: "system", action: "brightness_set_75" },
  { label: "亮度 100%", hint: "显示器亮度", type: "system", action: "brightness_set_100" },
  { label: "屏幕关闭", hint: "显示器电源", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", type: "system", action: "display_on" },
  { label: "睡眠", hint: "需要确认", type: "system", action: "sleep", danger: true, confirm: "确认让电脑进入睡眠？" },
  { label: "重启", hint: "需要确认", type: "system", action: "restart", danger: true, confirm: "确认立即重启电脑？" },
  { label: "关机", hint: "需要确认", type: "system", action: "shutdown", danger: true, confirm: "确认立即关闭电脑？" },
];

const PRIMARY_ACTIONS = [
  { label: "任务切换", hint: "Alt + Tab", type: "shortcut", action: "alt_tab", strong: true },
  { label: "地址栏", hint: "Ctrl + L", type: "shortcut", action: "browser_address" },
  { label: "播放 / 暂停", hint: "Media", type: "media", action: "play_pause", strong: true },
  { label: "全屏", hint: "F11", type: "shortcut", action: "browser_fullscreen" },
  { label: "显示桌面", hint: "Win + D", type: "shortcut", action: "desktop" },
  { label: "ESC", hint: "返回", type: "key", key: "esc" },
];

const QUICK_BROWSER_ACTIONS = BROWSER_ACTIONS.slice(0, 6);
const QUICK_MEDIA_ACTIONS = MEDIA_ACTIONS.slice(0, 6);
const QUICK_SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即执行", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "屏幕关闭", hint: "显示器电源", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", type: "system", action: "display_on" },
];

const SCENE_TABS = [
  { tab: "keyboard", label: "键盘", hint: "文本 / Enter" },
  { tab: "browser", label: "浏览器", hint: "地址栏 / 标签" },
  { tab: "media", label: "视频", hint: "音量 / 快进" },
  { tab: "launch", label: "启动", hint: "B 站 / YouTube" },
  { tab: "system", label: "系统", hint: "关机 / 亮度" },
  { tab: "settings", label: "设置", hint: "速度 / 手势" },
];

document.addEventListener("DOMContentLoaded", () => {
  cacheUI();
  bindStaticEvents();
  renderStaticPanels();
  applyPreferences();
  syncViewportMode();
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
  ui.pairCodeAssist = document.getElementById("pairCodeAssist");
  ui.deviceLabelInput = document.getElementById("deviceLabelInput");
  ui.pairError = document.getElementById("pairError");
  ui.deviceNameLabel = document.getElementById("deviceNameLabel");
  ui.controllerState = document.getElementById("controllerState");
  ui.executorNote = document.getElementById("executorNote");
  ui.lockBanner = document.getElementById("lockBanner");
  ui.buttonModeButton = document.getElementById("buttonModeButton");
  ui.touchModeButton = document.getElementById("touchModeButton");
  ui.modePanelButton = document.getElementById("modePanelButton");
  ui.modePanelTouch = document.getElementById("modePanelTouch");
  ui.touchpad = document.getElementById("touchpad");
  ui.dragState = document.getElementById("dragState");
  ui.sensitivityValue = document.getElementById("sensitivityValue");
  ui.leftClickButton = document.getElementById("leftClickButton");
  ui.rightClickButton = document.getElementById("rightClickButton");
  ui.doubleClickButton = document.getElementById("doubleClickButton");
  ui.dragToggleButton = document.getElementById("dragToggleButton");
  ui.backRemoteButton = document.getElementById("backRemoteButton");
  ui.homeRemoteButton = document.getElementById("homeRemoteButton");
  ui.menuRemoteButton = document.getElementById("menuRemoteButton");
  ui.dpadUp = document.getElementById("dpadUp");
  ui.dpadLeft = document.getElementById("dpadLeft");
  ui.dpadRight = document.getElementById("dpadRight");
  ui.dpadDown = document.getElementById("dpadDown");
  ui.okButton = document.getElementById("okButton");
  ui.sceneGrid = document.getElementById("sceneGrid");
  ui.quickLaunchGrid = document.getElementById("quickLaunchGrid");
  ui.quickTvGrid = document.getElementById("quickTvGrid");
  ui.primaryActionGrid = document.getElementById("primaryActionGrid");
  ui.browserQuickGrid = document.getElementById("browserQuickGrid");
  ui.mediaQuickGrid = document.getElementById("mediaQuickGrid");
  ui.systemQuickGrid = document.getElementById("systemQuickGrid");
  ui.keyboardGrid = document.getElementById("keyboardGrid");
  ui.browserGrid = document.getElementById("browserGrid");
  ui.mediaGrid = document.getElementById("mediaGrid");
  ui.systemGrid = document.getElementById("systemGrid");
  ui.launcherGrid = document.getElementById("launcherGrid");
  ui.tvGrid = document.getElementById("tvGrid");
  ui.textInput = document.getElementById("textInput");
  ui.sendTextButton = document.getElementById("sendTextButton");
  ui.sensitivityRange = document.getElementById("sensitivityRange");
  ui.sensitivityMeter = document.getElementById("sensitivityMeter");
  ui.scrollSensitivityRange = document.getElementById("scrollSensitivityRange");
  ui.scrollSensitivityValue = document.getElementById("scrollSensitivityValue");
  ui.leftHandToggle = document.getElementById("leftHandToggle");
  ui.tapToClickToggle = document.getElementById("tapToClickToggle");
  ui.threeFingerDragToggle = document.getElementById("threeFingerDragToggle");
  ui.naturalScrollToggle = document.getElementById("naturalScrollToggle");
  ui.settingsSummary = document.getElementById("settingsSummary");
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
  ui.buttonModeButton.addEventListener("click", () => setControlMode("button"));
  ui.touchModeButton.addEventListener("click", () => setControlMode("touch"));
  ui.sendTextButton.addEventListener("click", sendText);
  ui.sensitivityRange.addEventListener("input", handleSensitivityChange);
  ui.scrollSensitivityRange.addEventListener("input", handleScrollSensitivityChange);
  ui.leftHandToggle.addEventListener("change", handleHandToggle);
  ui.tapToClickToggle.addEventListener("change", handleTapToClickToggle);
  ui.threeFingerDragToggle.addEventListener("change", handleThreeFingerDragToggle);
  ui.naturalScrollToggle.addEventListener("change", handleNaturalScrollToggle);
  ui.clearPairingButton.addEventListener("click", clearPairing);
  ui.tabButtons.forEach((button) => {
    button.addEventListener("click", () => setActiveTab(button.dataset.tab));
  });
  bindRemoteButton(ui.backRemoteButton, () => executeAction({ type: "key", key: "esc" }));
  bindRemoteButton(ui.homeRemoteButton, () => executeAction({ type: "shortcut", action: "desktop" }));
  bindRemoteButton(ui.menuRemoteButton, () => sendPointer({ type: "pointer.click", button: "right" }));
  bindRemoteButton(ui.dpadUp, () => executeAction({ type: "key", key: "up" }), true);
  bindRemoteButton(ui.dpadDown, () => executeAction({ type: "key", key: "down" }), true);
  bindRemoteButton(ui.dpadLeft, () => executeAction({ type: "key", key: "left" }), true);
  bindRemoteButton(ui.dpadRight, () => executeAction({ type: "key", key: "right" }), true);
  bindOKButton();
  configureTouchpad();
  window.addEventListener("resize", syncViewportMode);
  window.addEventListener("orientationchange", syncViewportMode);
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
  renderActionGrid(ui.primaryActionGrid, PRIMARY_ACTIONS);
  renderActionGrid(ui.browserQuickGrid, QUICK_BROWSER_ACTIONS);
  renderActionGrid(ui.mediaQuickGrid, QUICK_MEDIA_ACTIONS);
  renderActionGrid(ui.systemQuickGrid, QUICK_SYSTEM_ACTIONS);
  renderSceneGrid();
  setControlMode(state.controlMode || "button", true);
  setActiveTab(state.activeTab);
}

function renderSceneGrid() {
  ui.sceneGrid.replaceChildren(...SCENE_TABS.map((item) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "rail-scene-button";
    button.dataset.tab = item.tab;

    const title = document.createElement("span");
    title.textContent = item.label;
    button.appendChild(title);

    const hint = document.createElement("small");
    hint.textContent = item.hint;
    button.appendChild(hint);

    button.addEventListener("click", () => setActiveTab(item.tab));
    return button;
  }));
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
  if (!state.controlMode && data.defaultTouchMode) {
    setControlMode(data.defaultTouchMode === "button" ? "button" : "touch", true);
  }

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
    if (data.pairCode) {
      ui.pairCodeAssist.textContent = `当前主机配对码 ${data.pairCode}，已自动填入`;
      ui.pairCodeAssist.classList.remove("hidden");
      if (!ui.pairCodeInput.value || ui.pairCodeInput.value === state.autoPairCode) {
        ui.pairCodeInput.value = data.pairCode;
        state.autoPairCode = data.pairCode;
      }
    }
  }

  renderLaunchers(data.launchers || [], data.tvProfiles || []);
  syncDragState();
}

function renderLaunchers(launchers, tvProfiles) {
  ui.launcherGrid.replaceChildren(...launchers.map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.tvGrid.replaceChildren(...tvProfiles.map((profile) => createLaunchCard(profile, "tv")));
  ui.quickLaunchGrid.replaceChildren(...launchers.slice(0, 3).map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.quickTvGrid.replaceChildren(...tvProfiles.slice(0, 3).map((profile) => createLaunchCard(profile, "tv")));
}

function createLaunchCard(item, type) {
  const card = document.createElement("div");
  card.className = type === "tv" ? "quick-card" : "launch-card";

  const title = document.createElement("strong");
  title.textContent = item.name;
  card.appendChild(title);

  const description = document.createElement("span");
  description.className = "inline-note";
  description.textContent = type === "tv" ? `目标：${item.launcherId} · ${item.fullscreenKey || "无全屏键"}` : item.description || item.target;
  card.appendChild(description);

  const button = document.createElement("button");
  button.type = "button";
  button.className = "dock-button";
  button.textContent = type === "tv" ? "打开并全屏" : "直接打开";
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

function handleSensitivityChange(event) {
  state.sensitivity = Number.parseFloat(event.target.value);
  localStorage.setItem(STORAGE_KEYS.sensitivity, String(state.sensitivity));
  applyPreferences();
}

function handleScrollSensitivityChange(event) {
  state.scrollSensitivity = Number.parseFloat(event.target.value);
  localStorage.setItem(STORAGE_KEYS.scrollSensitivity, String(state.scrollSensitivity));
  applyPreferences();
}

function handleHandToggle(event) {
  state.leftHanded = event.target.checked;
  localStorage.setItem(STORAGE_KEYS.hand, state.leftHanded ? "left" : "right");
  applyPreferences();
}

function handleTapToClickToggle(event) {
  state.tapToClick = event.target.checked;
  localStorage.setItem(STORAGE_KEYS.tapToClick, state.tapToClick ? "true" : "false");
  applyPreferences();
}

function handleThreeFingerDragToggle(event) {
  state.threeFingerDrag = event.target.checked;
  localStorage.setItem(STORAGE_KEYS.threeFingerDrag, state.threeFingerDrag ? "true" : "false");
  applyPreferences();
}

function handleNaturalScrollToggle(event) {
  state.naturalScroll = event.target.checked;
  localStorage.setItem(STORAGE_KEYS.naturalScroll, state.naturalScroll ? "true" : "false");
  applyPreferences();
}

function applyPreferences() {
  ui.sensitivityRange.value = String(state.sensitivity);
  ui.scrollSensitivityRange.value = String(state.scrollSensitivity);
  ui.sensitivityValue.textContent = `${state.sensitivity.toFixed(2)}x`;
  ui.sensitivityMeter.textContent = `当前 ${state.sensitivity.toFixed(2)}x`;
  ui.scrollSensitivityValue.textContent = `当前 ${state.scrollSensitivity.toFixed(2)}x`;
  ui.leftHandToggle.checked = state.leftHanded;
  ui.tapToClickToggle.checked = state.tapToClick;
  ui.threeFingerDragToggle.checked = state.threeFingerDrag;
  ui.naturalScrollToggle.checked = state.naturalScroll;
  document.body.classList.toggle("left-handed", state.leftHanded);
  ui.settingsSummary.textContent = `默认模式：${state.controlMode === "touch" ? "触控板" : "遥控盘"}；轻点左键 ${state.tapToClick ? "已开启" : "已关闭"}；三指拖动 ${state.threeFingerDrag ? "已开启" : "已关闭"}。`;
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
  document.querySelectorAll(".rail-scene-button").forEach((button) => {
    button.classList.toggle("is-active", button.dataset.tab === tab);
  });
}

function setControlMode(mode, silent = false) {
  state.controlMode = mode === "touch" ? "touch" : "button";
  localStorage.setItem(STORAGE_KEYS.controlMode, state.controlMode);
  ui.buttonModeButton.classList.toggle("is-active", state.controlMode === "button");
  ui.touchModeButton.classList.toggle("is-active", state.controlMode === "touch");
  ui.modePanelButton.classList.toggle("hidden", state.controlMode !== "button");
  ui.modePanelTouch.classList.toggle("hidden", state.controlMode !== "touch");
  applyPreferences();
  if (!silent) {
    showToast(state.controlMode === "touch" ? "已切到触控板模式" : "已切到遥控盘模式");
  }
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
    state.autoPairCode = pairCode;
    ui.pairCodeAssist.textContent = `已带入配对码 ${pairCode}`;
    ui.pairCodeAssist.classList.remove("hidden");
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

function syncViewportMode() {
  document.body.classList.toggle("is-landscape", window.innerWidth > window.innerHeight);
}

function configureTouchpad() {
  ui.touchpad.addEventListener("touchstart", handleTouchStart, { passive: false });
  ui.touchpad.addEventListener("touchmove", handleTouchMove, { passive: false });
  ui.touchpad.addEventListener("touchend", handleTouchEnd, { passive: false });
  ui.touchpad.addEventListener("touchcancel", handleTouchCancel, { passive: false });

  ui.touchpad.addEventListener("mousedown", handleMouseDown);
  window.addEventListener("mousemove", handleMouseMove);
  window.addEventListener("mouseup", handleMouseUp);
  ui.touchpad.addEventListener("contextmenu", (event) => {
    event.preventDefault();
    sendPointer({ type: "pointer.click", button: "right" });
  });
}

function bindRemoteButton(button, handler, repeat = false) {
  let delayTimer = 0;
  let repeatTimer = 0;

  const clearTimers = () => {
    button.classList.remove("is-pressed");
    window.clearTimeout(delayTimer);
    window.clearInterval(repeatTimer);
    delayTimer = 0;
    repeatTimer = 0;
  };

  button.addEventListener("pointerdown", (event) => {
    event.preventDefault();
    button.classList.add("is-pressed");
    handler();
    if (!repeat) {
      return;
    }
    delayTimer = window.setTimeout(() => {
      repeatTimer = window.setInterval(handler, 120);
    }, 320);
  });

  button.addEventListener("pointerup", clearTimers);
  button.addEventListener("pointercancel", clearTimers);
  button.addEventListener("pointerleave", clearTimers);
}

function bindOKButton() {
  ui.okButton.addEventListener("pointerdown", (event) => {
    event.preventDefault();
    state.okGesture.active = true;
    state.okGesture.dragging = false;
    state.okGesture.startX = event.clientX;
    state.okGesture.startY = event.clientY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    window.clearTimeout(state.okGesture.holdTimer);
    state.okGesture.holdTimer = window.setTimeout(() => {
      startOKDrag();
    }, 180);
  });

  ui.okButton.addEventListener("pointermove", (event) => {
    if (!state.okGesture.active) {
      return;
    }
    const dx = event.clientX - state.okGesture.lastX;
    const dy = event.clientY - state.okGesture.lastY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    if (!state.okGesture.dragging && (Math.abs(event.clientX - state.okGesture.startX) > 6 || Math.abs(event.clientY - state.okGesture.startY) > 6)) {
      startOKDrag();
    }
    if (state.okGesture.dragging) {
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
    }
  });

  const finish = () => {
    window.clearTimeout(state.okGesture.holdTimer);
    if (!state.okGesture.active) {
      return;
    }
    if (state.okGesture.dragging) {
      sendPointer({ type: "pointer.up", button: "left" }, true);
    } else {
      sendPointer({ type: "pointer.click", button: "left" });
    }
    state.okGesture.active = false;
    state.okGesture.dragging = false;
    ui.okButton.classList.remove("is-holding");
  };

  ui.okButton.addEventListener("pointerup", finish);
  ui.okButton.addEventListener("pointercancel", finish);
}

function startOKDrag() {
  window.clearTimeout(state.okGesture.holdTimer);
  if (state.okGesture.dragging || !state.okGesture.active) {
    return;
  }
  if (!sendPointer({ type: "pointer.down", button: "left" }, true)) {
    return;
  }
  state.okGesture.dragging = true;
  ui.okButton.classList.add("is-holding");
  vibrate([10, 18, 10]);
}

function handleTouchStart(event) {
  if (event.touches.length >= 3 && state.threeFingerDrag && !state.dragLocked) {
    const average = averagePoint(event.touches);
    state.touch.mode = "drag";
    state.touch.dragActive = sendPointer({ type: "pointer.down", button: "left" }, true);
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    state.touch.moved = false;
    syncDragState();
    event.preventDefault();
    return;
  }

  if (event.touches.length === 2) {
    const average = averagePoint(event.touches);
    state.touch.mode = "scroll";
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    state.touch.moved = false;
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
  event.preventDefault();
}

function handleTouchMove(event) {
  if (state.touch.mode === "drag" && state.touch.dragActive) {
    const average = averagePoint(event.touches);
    const dx = average.x - state.touch.lastAverageX;
    const dy = average.y - state.touch.lastAverageY;
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    if (dx !== 0 || dy !== 0) {
      state.touch.moved = true;
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
    }
    event.preventDefault();
    return;
  }

  if (event.touches.length === 2) {
    const average = averagePoint(event.touches);
    const delta = state.touch.lastAverageY - average.y;
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    if (Math.abs(delta) > 0.35) {
      state.touch.moved = true;
      queuePointerScroll(delta * 18 * state.scrollSensitivity * (state.naturalScroll ? -1 : 1));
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
  }

  maybeTriggerEdgeGesture(touch.clientX, touch.clientY);
  if (!state.touch.edgeTriggered) {
    queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
  }
  event.preventDefault();
}

function handleTouchEnd(event) {
  if (state.touch.mode === "drag" && state.touch.dragActive) {
    if (event.touches.length < 3) {
      sendPointer({ type: "pointer.up", button: "left" }, true);
      state.touch.dragActive = false;
      resetTouchGesture();
      syncDragState();
    }
    event.preventDefault();
    return;
  }

  if (state.touch.edgeTriggered) {
    resetTouchGesture();
    event.preventDefault();
    return;
  }

  if (!state.touch.moved && state.touch.mode === "scroll") {
    sendPointer({ type: "pointer.click", button: "right" });
    resetTouchGesture();
    event.preventDefault();
    return;
  }

  if (!state.touch.moved && state.touch.mode === "pointer" && !state.dragLocked && state.tapToClick) {
    triggerTap();
  }

  resetTouchGesture();
  event.preventDefault();
}

function handleTouchCancel() {
  if (state.touch.dragActive) {
    sendPointer({ type: "pointer.up", button: "left" }, true);
  }
  state.touch.dragActive = false;
  resetTouchGesture();
  syncDragState();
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
  if (!state.touch.moved && !state.dragLocked && state.tapToClick) {
    sendPointer({ type: "pointer.click", button: "left" }, true);
  }
  state.touch.mouseActive = false;
}

function resetTouchGesture() {
  state.touch.mode = "idle";
  state.touch.moved = false;
  state.touch.edge = "";
  state.touch.edgeTriggered = false;
}

function detectEdge(x, y, rect) {
  if (x - rect.left < 28) return "left";
  if (rect.right - x < 28) return "right";
  if (rect.bottom - y < 34) return "bottom";
  return "";
}

function averagePoint(touches) {
  if (!touches.length) {
    return { x: 0, y: 0 };
  }
  let totalX = 0;
  let totalY = 0;
  for (const touch of touches) {
    totalX += touch.clientX;
    totalY += touch.clientY;
  }
  return { x: totalX / touches.length, y: totalY / touches.length };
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
  if (state.touch.dragActive) {
    ui.dragState.textContent = "三指拖动中";
  } else {
    ui.dragState.textContent = state.dragLocked ? "拖拽已锁定" : "拖拽未锁定";
  }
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
