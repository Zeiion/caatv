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
  activeSubcategories: "caatv.activeSubcategories",
  controlMode: "caatv.controlMode",
};

function readStoredSubcategories() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.activeSubcategories) || "{}");
    return value && typeof value === "object" ? value : {};
  } catch {
    return {};
  }
}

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
  activeSubcategories: readStoredSubcategories(),
  controlMode: localStorage.getItem(STORAGE_KEYS.controlMode) || "",
  bootstrap: null,
  launchers: [],
  tvProfiles: [],
  cast: null,
  ws: null,
  wsReady: false,
  reconnectTimer: 0,
  pollTimer: 0,
  toastTimer: 0,
  shutdownStatusTimer: 0,
  smartBatch: 0,
  confirmResolve: null,
  confirmHoldTimer: 0,
  confirmProgressTimer: 0,
  confirmHoldStartedAt: 0,
  autoPairCode: "",
  autoTrustPairing: false,
  dragLocked: false,
  pointerQueue: { dx: 0, dy: 0, scroll: 0, raf: 0 },
  okGesture: {
    active: false,
    lastX: 0,
    lastY: 0,
    startX: 0,
    startY: 0,
    dragging: false,
    longPress: false,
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
  { label: "Enter", hint: "回车", icon: "↵", type: "key", key: "enter" },
  { label: "Backspace", hint: "退格", icon: "⌫", type: "key", key: "backspace" },
  { label: "ESC", hint: "退出", icon: "Esc", type: "key", key: "esc" },
  { label: "Tab", hint: "切换焦点", icon: "⇥", type: "key", key: "tab" },
  { label: "Space", hint: "空格", icon: "␣", type: "key", key: "space" },
  { label: "上", hint: "方向键", icon: "↑", type: "key", key: "up" },
  { label: "下", hint: "方向键", icon: "↓", type: "key", key: "down" },
  { label: "左", hint: "方向键", icon: "←", type: "key", key: "left" },
  { label: "右", hint: "方向键", icon: "→", type: "key", key: "right" },
  { label: "地址栏", hint: "Ctrl + L", icon: "⌘L", type: "shortcut", action: "browser_address" },
  { label: "切任务", hint: "Alt + Tab", icon: "▣", type: "shortcut", action: "alt_tab" },
  { label: "桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
];

const BROWSER_ACTIONS = [
  { label: "后退", hint: "Alt + ←", icon: "←", type: "shortcut", action: "browser_back" },
  { label: "前进", hint: "Alt + →", icon: "→", type: "shortcut", action: "browser_forward" },
  { label: "刷新", hint: "Ctrl + R", icon: "↻", type: "shortcut", action: "browser_refresh" },
  { label: "新标签", hint: "Ctrl + T", icon: "+", type: "shortcut", action: "browser_new_tab" },
  { label: "关标签", hint: "Ctrl + W", icon: "×", type: "shortcut", action: "browser_close_tab" },
  { label: "下一标签", hint: "Ctrl + Tab", icon: "⇥", type: "shortcut", action: "browser_next_tab" },
  { label: "上一标签", hint: "Ctrl + Shift + Tab", icon: "⇤", type: "shortcut", action: "browser_prev_tab" },
  { label: "地址栏", hint: "Ctrl + L", icon: "◎", type: "shortcut", action: "browser_address" },
  { label: "全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen" },
  { label: "放大", hint: "Ctrl + +", icon: "+", type: "shortcut", action: "browser_zoom_in" },
  { label: "缩小", hint: "Ctrl + -", icon: "−", type: "shortcut", action: "browser_zoom_out" },
  { label: "下翻页", hint: "Page Down", icon: "↓", type: "shortcut", action: "browser_page_down" },
  { label: "上翻页", hint: "Page Up", icon: "↑", type: "shortcut", action: "browser_page_up" },
];

const MEDIA_ACTIONS = [
  { label: "播放 / 暂停", hint: "Media", icon: "▶", type: "media", action: "play_pause", strong: true },
  { label: "上一首", hint: "Media", icon: "⏮", type: "media", action: "previous" },
  { label: "下一首", hint: "Media", icon: "⏭", type: "media", action: "next" },
  { label: "快退", hint: "←", icon: "−10", type: "shortcut", action: "video_seek_back" },
  { label: "快进", hint: "→", icon: "+10", type: "shortcut", action: "video_seek_forward" },
  { label: "音量 +", hint: "Media", icon: "＋", type: "media", action: "volume_up" },
  { label: "音量 -", hint: "Media", icon: "−", type: "media", action: "volume_down" },
  { label: "静音", hint: "Media", icon: "⌁", type: "media", action: "mute" },
  { label: "全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen" },
];

const SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即锁定", icon: "⌘", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", icon: "15", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "30 分钟关机", hint: "可取消", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", icon: "60", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "取消定时关机", hint: "shutdown /a", icon: "×", type: "system", action: "shutdown_cancel" },
  { label: "亮度 25%", hint: "显示器亮度", icon: "25", type: "system", action: "brightness_set_25" },
  { label: "亮度 50%", hint: "显示器亮度", icon: "50", type: "system", action: "brightness_set_50" },
  { label: "亮度 75%", hint: "显示器亮度", icon: "75", type: "system", action: "brightness_set_75" },
  { label: "亮度 100%", hint: "显示器亮度", icon: "100", type: "system", action: "brightness_set_100" },
  { label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", icon: "▣", type: "system", action: "display_on" },
  { label: "睡眠", hint: "需要确认", icon: "⏻", type: "system", action: "sleep", danger: true, confirm: "确认让电脑进入睡眠？" },
  { label: "重启", hint: "需要确认", icon: "↻", type: "system", action: "restart", danger: true, confirm: "确认立即重启电脑？" },
  { label: "关机", hint: "需要确认", icon: "⏻", type: "system", action: "shutdown", danger: true, confirm: "确认立即关闭电脑？" },
];

const PRIMARY_ACTIONS = [
  { label: "播放 / 暂停", hint: "Media", icon: "▶", type: "media", action: "play_pause", strong: true },
  { label: "音量 -", hint: "Media", icon: "−", type: "media", action: "volume_down" },
  { label: "音量 +", hint: "Media", icon: "＋", type: "media", action: "volume_up" },
  { label: "静音", hint: "Media", icon: "⌁", type: "media", action: "mute" },
  { label: "全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen" },
  { label: "ESC", hint: "返回", icon: "Esc", type: "key", key: "esc" },
];

const QUICK_BROWSER_ACTIONS = BROWSER_ACTIONS.slice(0, 6);
const QUICK_MEDIA_ACTIONS = MEDIA_ACTIONS.slice(0, 6);
const QUICK_SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即执行", icon: "⌘", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", icon: "15", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", icon: "60", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", icon: "▣", type: "system", action: "display_on" },
];

const ROUTINES = [
  {
    id: "cinema",
    label: "观影启动",
    hint: "全屏 + 播放",
    icon: "▶",
    strong: true,
    steps: [
      { type: "shortcut", action: "browser_fullscreen" },
      { type: "media", action: "play_pause", delay: 180 },
    ],
  },
  {
    id: "sleep_30",
    label: "睡前 30",
    hint: "低亮度 + 定时",
    icon: "30",
    confirm: "确认切到低亮度，并在 30 分钟后自动关机？",
    steps: [
      { type: "system", action: "brightness_set_25" },
      { type: "system", action: "shutdown_schedule_1800", confirm: true, delay: 160 },
    ],
  },
  {
    id: "away",
    label: "离开屏幕",
    hint: "关闭显示器",
    icon: "▭",
    steps: [
      { type: "system", action: "display_off" },
    ],
  },
  {
    id: "desktop",
    label: "回到桌面",
    hint: "Win + D",
    icon: "⌂",
    steps: [
      { type: "shortcut", action: "desktop" },
    ],
  },
];

const THUMB_FLOWS = [
  { label: "观影", hint: "全屏播放", icon: "▶", routineId: "cinema", strong: true },
  {
    label: "找片",
    hint: "地址栏 + 键盘",
    icon: "◎",
    tab: "keyboard",
    action: { label: "输入网址", type: "shortcut", action: "browser_address" },
  },
  { label: "投屏", hint: "链接到大屏", icon: "▣", tab: "cast" },
  { label: "触控", hint: "滑动鼠标", icon: "◌", mode: "touch" },
  { label: "睡前", hint: "30 分钟", icon: "30", routineId: "sleep_30" },
];

const SCENE_TABS = [
  { tab: "keyboard", label: "键盘", hint: "文本 / Enter", icon: "⌨" },
  { tab: "browser", label: "浏览器", hint: "地址栏 / 标签", icon: "◎" },
  { tab: "media", label: "视频", hint: "音量 / 快进", icon: "▶" },
  { tab: "cast", label: "投屏", hint: "链接 / 播控", icon: "▣" },
  { tab: "launch", label: "启动", hint: "B 站 / YouTube", icon: "▦" },
  { tab: "system", label: "系统", hint: "关机 / 亮度", icon: "⚙" },
  { tab: "settings", label: "设置", hint: "速度 / 手势", icon: "◌" },
];

const SMART_ACTIONS = {
  keyboard: [
    { label: "输入网址", hint: "聚焦地址栏", icon: "◎", type: "shortcut", action: "browser_address", strong: true },
    { label: "发送回车", hint: "确认输入", icon: "↵", type: "key", key: "enter" },
    { label: "撤回焦点", hint: "ESC", icon: "Esc", type: "key", key: "esc" },
    { label: "切任务", hint: "Alt + Tab", icon: "▣", type: "shortcut", action: "alt_tab" },
  ],
  browser: [
    { label: "输入网址", hint: "Ctrl + L", icon: "◎", type: "shortcut", action: "browser_address", strong: true },
    { label: "新标签", hint: "Ctrl + T", icon: "+", type: "shortcut", action: "browser_new_tab" },
    { label: "关当前页", hint: "Ctrl + W", icon: "×", type: "shortcut", action: "browser_close_tab" },
    { label: "全屏浏览", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen" },
    { label: "下翻页", hint: "Page Down", icon: "↓", type: "shortcut", action: "browser_page_down" },
  ],
  media: [
    { label: "继续播放", hint: "Media", icon: "▶", type: "media", action: "play_pause", strong: true },
    { label: "快进 10 秒", hint: "→", icon: "+10", type: "shortcut", action: "video_seek_forward" },
    { label: "快退 10 秒", hint: "←", icon: "−10", type: "shortcut", action: "video_seek_back" },
    { label: "静音", hint: "Media", icon: "⌁", type: "media", action: "mute" },
    { label: "睡前关机", hint: "30 分钟", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  ],
  cast: [
    { label: "播放 / 暂停", hint: "投屏控制", icon: "▶", type: "cast-control", action: "play_pause", strong: true },
    { label: "快退 10 秒", hint: "投屏控制", icon: "−10", type: "cast-control", action: "seek_back" },
    { label: "快进 10 秒", hint: "投屏控制", icon: "+10", type: "cast-control", action: "seek_forward" },
    { label: "投屏全屏", hint: "接收页", icon: "⛶", type: "cast-control", action: "fullscreen" },
  ],
  launch: [
    { label: "进入全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen", strong: true },
    { label: "切回桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
    { label: "打开地址栏", hint: "Ctrl + L", icon: "◎", type: "shortcut", action: "browser_address" },
    { label: "播放 / 暂停", hint: "Media", icon: "▶", type: "media", action: "play_pause" },
  ],
  system: [
    { label: "睡前关机", hint: "30 分钟", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？", strong: true },
    { label: "取消定时", hint: "shutdown /a", icon: "×", type: "system", action: "shutdown_cancel" },
    { label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
    { label: "锁屏", hint: "立即执行", icon: "⌘", type: "system", action: "lock" },
  ],
  settings: [
    { label: "测试播放键", hint: "Media", icon: "▶", type: "media", action: "play_pause" },
    { label: "测试后退", hint: "Alt + ←", icon: "←", type: "shortcut", action: "browser_back" },
    { label: "显示桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
  ],
};

const ACTION_GROUPS = {
  keyboard: [
    { id: "all", label: "全部", hint: "文本 + 原键盘按钮", type: "all", actions: KEYBOARD_ACTIONS },
    { id: "text", label: "文本", hint: "发送一段文字", type: "text" },
    { id: "keys", label: "基础键", hint: "Enter / ESC / 方向", actions: KEYBOARD_ACTIONS.slice(0, 9) },
    { id: "shortcuts", label: "快捷键", hint: "地址栏 / 切任务 / 桌面", actions: KEYBOARD_ACTIONS.slice(9) },
  ],
  browser: [
    { id: "nav", label: "导航", hint: "后退 / 前进 / 刷新", actions: BROWSER_ACTIONS.slice(0, 3) },
    { id: "tabs", label: "标签", hint: "新建 / 关闭 / 切换", actions: BROWSER_ACTIONS.slice(3, 8) },
    { id: "page", label: "页面", hint: "全屏 / 缩放 / 翻页", actions: BROWSER_ACTIONS.slice(8) },
  ],
  media: [
    { id: "playback", label: "播放", hint: "播放暂停 / 上下首", actions: MEDIA_ACTIONS.slice(0, 3) },
    { id: "seek", label: "进度", hint: "快进 / 快退 / 全屏", actions: [MEDIA_ACTIONS[3], MEDIA_ACTIONS[4], MEDIA_ACTIONS[8]] },
    { id: "volume", label: "音量", hint: "音量与静音", actions: MEDIA_ACTIONS.slice(5, 8) },
  ],
  cast: [
    { id: "start", label: "发起", hint: "粘贴视频 / 网页链接", type: "cast-start" },
    { id: "control", label: "播控", hint: "播放 / 进度 / 全屏", type: "cast-control" },
  ],
  launch: [
    { id: "tv", label: "TV Mode", hint: "打开并尝试全屏", type: "tv" },
    { id: "launcher", label: "启动器", hint: "直接打开目标", type: "launcher" },
  ],
  system: [
    { id: "timer", label: "定时", hint: "睡前关机与取消", type: "timer", actions: SYSTEM_ACTIONS.slice(1, 5) },
    { id: "display", label: "显示器", hint: "亮度 / 开关屏", actions: SYSTEM_ACTIONS.slice(5, 11) },
    { id: "power", label: "电源", hint: "锁屏 / 睡眠 / 重启 / 关机", actions: [SYSTEM_ACTIONS[0], ...SYSTEM_ACTIONS.slice(11)] },
  ],
  settings: [
    { id: "pointer", label: "指针", hint: "移动与滚动速度", type: "settings-pointer" },
    { id: "gesture", label: "手势", hint: "点击 / 三指 / 左手", type: "settings-gesture" },
    { id: "pairing", label: "配对", hint: "控制模式与清除", type: "settings-pairing" },
  ],
};

document.addEventListener("DOMContentLoaded", () => {
  cacheUI();
  bindStaticEvents();
  installInteractionGuards();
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
  ui.pairButton = document.getElementById("pairButton");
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
  ui.remoteHint = document.getElementById("remoteHint");
  ui.gestureHint = document.getElementById("gestureHint");
  ui.touchpadCursor = document.getElementById("touchpadCursor");
  ui.sceneGrid = document.getElementById("sceneGrid");
  ui.quickLaunchGrid = document.getElementById("quickLaunchGrid");
  ui.quickTvGrid = document.getElementById("quickTvGrid");
  ui.thumbFlowGrid = document.getElementById("thumbFlowGrid");
  ui.primaryActionGrid = document.getElementById("primaryActionGrid");
  ui.browserQuickGrid = document.getElementById("browserQuickGrid");
  ui.mediaQuickGrid = document.getElementById("mediaQuickGrid");
  ui.systemQuickGrid = document.getElementById("systemQuickGrid");
  ui.smartActionGrid = document.getElementById("smartActionGrid");
  ui.routineGrid = document.getElementById("routineGrid");
  ui.smartNextButton = document.getElementById("smartNextButton");
  ui.commandDrawer = document.getElementById("commandDrawer");
  ui.commandDrawerTitle = document.getElementById("commandDrawerTitle");
  ui.commandDrawerHint = document.getElementById("commandDrawerHint");
  ui.commandDrawerClose = document.getElementById("commandDrawerClose");
  ui.subCategoryBar = document.getElementById("subCategoryBar");
  ui.textComposer = document.getElementById("textComposer");
  ui.keyboardGrid = document.getElementById("keyboardGrid");
  ui.browserGrid = document.getElementById("browserGrid");
  ui.mediaGrid = document.getElementById("mediaGrid");
  ui.castStartCard = document.getElementById("castStartCard");
  ui.castControlCard = document.getElementById("castControlCard");
  ui.castUrlInput = document.getElementById("castUrlInput");
  ui.castTitleInput = document.getElementById("castTitleInput");
  ui.castStartButton = document.getElementById("castStartButton");
  ui.castStatusTitle = document.getElementById("castStatusTitle");
  ui.castStatusMeta = document.getElementById("castStatusMeta");
  ui.castControlGrid = document.getElementById("castControlGrid");
  ui.castStopButton = document.getElementById("castStopButton");
  ui.systemGrid = document.getElementById("systemGrid");
  ui.shutdownScheduler = document.getElementById("shutdownScheduler");
  ui.shutdownMinutesInput = document.getElementById("shutdownMinutesInput");
  ui.scheduleShutdownButton = document.getElementById("scheduleShutdownButton");
  ui.cancelShutdownButton = document.getElementById("cancelShutdownButton");
  ui.shutdownStatus = document.getElementById("shutdownStatus");
  ui.shutdownStatusMini = document.getElementById("shutdownStatusMini");
  ui.shutdownPresetButtons = Array.from(document.querySelectorAll("[data-shutdown-minutes]"));
  ui.customSleepButton = document.getElementById("customSleepButton");
  ui.launcherGrid = document.getElementById("launcherGrid");
  ui.tvGrid = document.getElementById("tvGrid");
  ui.launchTvColumn = document.getElementById("launchTvColumn");
  ui.launchLauncherColumn = document.getElementById("launchLauncherColumn");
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
  ui.settingsPointerCard = document.getElementById("settingsPointerCard");
  ui.settingsGestureCard = document.getElementById("settingsGestureCard");
  ui.settingsPairingCard = document.getElementById("settingsPairingCard");
  ui.clearPairingButton = document.getElementById("clearPairingButton");
  ui.toast = document.getElementById("toast");
  ui.confirmSheet = document.getElementById("confirmSheet");
  ui.confirmTitle = document.getElementById("confirmTitle");
  ui.confirmMessage = document.getElementById("confirmMessage");
  ui.confirmCancel = document.getElementById("confirmCancel");
  ui.confirmHoldButton = document.getElementById("confirmHoldButton");
  ui.confirmHoldFill = document.getElementById("confirmHoldFill");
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
  ui.castStartButton.addEventListener("click", startRemoteCast);
  ui.castStopButton.addEventListener("click", stopRemoteCast);
  ui.sensitivityRange.addEventListener("input", handleSensitivityChange);
  ui.scrollSensitivityRange.addEventListener("input", handleScrollSensitivityChange);
  ui.leftHandToggle.addEventListener("change", handleHandToggle);
  ui.tapToClickToggle.addEventListener("change", handleTapToClickToggle);
  ui.threeFingerDragToggle.addEventListener("change", handleThreeFingerDragToggle);
  ui.naturalScrollToggle.addEventListener("change", handleNaturalScrollToggle);
  ui.scheduleShutdownButton.addEventListener("click", scheduleCustomShutdown);
  ui.cancelShutdownButton.addEventListener("click", cancelScheduledShutdown);
  ui.shutdownPresetButtons.forEach((button) => {
    button.addEventListener("click", () => schedulePresetShutdown(button));
  });
  ui.customSleepButton.addEventListener("click", openCustomShutdown);
  ui.clearPairingButton.addEventListener("click", clearPairing);
  ui.smartNextButton.addEventListener("click", cycleSmartActions);
  ui.commandDrawerClose.addEventListener("click", closeCommandDrawer);
  ui.commandDrawer.addEventListener("pointerup", (event) => {
    if (event.target?.dataset?.commandClose !== undefined) {
      closeCommandDrawer();
    }
  });
  bindConfirmSheet();
  ui.tabButtons.forEach((button) => {
    button.addEventListener("click", () => setActiveTab(button.dataset.tab, { openDrawer: true }));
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
  renderActionGrid(ui.primaryActionGrid, PRIMARY_ACTIONS);
  renderActionGrid(ui.browserQuickGrid, QUICK_BROWSER_ACTIONS);
  renderActionGrid(ui.mediaQuickGrid, QUICK_MEDIA_ACTIONS);
  renderActionGrid(ui.systemQuickGrid, QUICK_SYSTEM_ACTIONS);
  renderSceneGrid();
  renderThumbFlows();
  renderRoutineGrid();
  renderSmartActions();
  setControlMode(state.controlMode || "button", true);
  setActiveTab(state.activeTab, { silent: true });
}

function renderSceneGrid() {
  ui.sceneGrid.replaceChildren(...SCENE_TABS.map((item) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "rail-scene-button";
    button.dataset.tab = item.tab;

    const icon = document.createElement("span");
    icon.className = "scene-icon";
    icon.setAttribute("aria-hidden", "true");
    icon.textContent = item.icon;
    button.appendChild(icon);

    const title = document.createElement("span");
    title.textContent = item.label;
    button.appendChild(title);

    const hint = document.createElement("small");
    hint.textContent = item.hint;
    button.appendChild(hint);

    button.addEventListener("click", () => setActiveTab(item.tab, { openDrawer: true }));
    return button;
  }));
}

function renderThumbFlows() {
  ui.thumbFlowGrid.replaceChildren(...THUMB_FLOWS.map(createThumbFlowButton));
}

function createThumbFlowButton(flow) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "thumb-flow-button";
  if (flow.strong) {
    button.classList.add("action-strong");
  }

  const icon = document.createElement("span");
  icon.className = "action-icon";
  icon.setAttribute("aria-hidden", "true");
  icon.textContent = flow.icon;
  button.appendChild(icon);

  const title = document.createElement("span");
  title.className = "action-title";
  title.textContent = flow.label;
  button.appendChild(title);

  const hint = document.createElement("small");
  hint.textContent = flow.hint;
  button.appendChild(hint);

  button.addEventListener("click", () => executeThumbFlow(flow, button));
  return button;
}

function renderActionGrid(container, actions) {
  if (!container) {
    return;
  }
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

  if (config.icon) {
    button.classList.add("has-icon");
    const icon = document.createElement("span");
    icon.className = "action-icon";
    icon.setAttribute("aria-hidden", "true");
    icon.textContent = config.icon;
    button.appendChild(icon);
  }

  const title = document.createElement("span");
  title.className = "action-title";
  title.textContent = config.label;
  button.appendChild(title);

  if (config.hint) {
    const hint = document.createElement("small");
    hint.textContent = config.hint;
    button.appendChild(hint);
  }

  button.addEventListener("click", () => executeAction(config, button));
  return button;
}

function getGroupsForTab(tab) {
  return ACTION_GROUPS[tab] || ACTION_GROUPS.keyboard;
}

function getActiveGroup(tab) {
  const groups = getGroupsForTab(tab);
  const saved = state.activeSubcategories[tab];
  return groups.find((group) => group.id === saved) || groups[0];
}

function setActiveSubcategory(tab, groupId, keepDrawerOpen = false) {
  const group = getGroupsForTab(tab).find((item) => item.id === groupId);
  if (!group) {
    return;
  }
  state.activeSubcategories = { ...state.activeSubcategories, [tab]: groupId };
  localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
  renderCommandPanel();
  if (keepDrawerOpen) {
    openCommandDrawer();
  }
}

function renderSubCategoryBar(tab) {
  const groups = getGroupsForTab(tab);
  const activeGroup = getActiveGroup(tab);
  ui.subCategoryBar.replaceChildren(...groups.map((group) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "sub-category-button";
    button.classList.toggle("is-active", group.id === activeGroup.id);
    button.dataset.group = group.id;

    const title = document.createElement("span");
    title.textContent = group.label;
    button.appendChild(title);

    const hint = document.createElement("small");
    hint.textContent = group.hint;
    button.appendChild(hint);

    button.addEventListener("click", () => setActiveSubcategory(tab, group.id, true));
    return button;
  }));
}

function renderCommandPanel() {
  const tab = state.activeTab || "keyboard";
  const group = getActiveGroup(tab);
  const scene = SCENE_TABS.find((item) => item.tab === tab) || SCENE_TABS[0];
  ui.commandDrawerTitle.textContent = scene.label;
  ui.commandDrawerHint.textContent = group.hint || scene.hint;
  renderSubCategoryBar(tab);
  renderKeyboardPanel(tab, group);
  renderBrowserPanel(tab, group);
  renderMediaPanel(tab, group);
  renderCastPanel(tab, group);
  renderLaunchPanel(tab, group);
  renderSystemPanel(tab, group);
  renderSettingsPanel(tab, group);
}

function renderKeyboardPanel(tab, group) {
  if (tab !== "keyboard") {
    return;
  }
  ui.textComposer.classList.toggle("hidden", group.type !== "text" && group.type !== "all");
  renderActionGrid(ui.keyboardGrid, group.actions || []);
}

function renderBrowserPanel(tab, group) {
  if (tab !== "browser") {
    return;
  }
  renderActionGrid(ui.browserGrid, group.actions || []);
}

function renderMediaPanel(tab, group) {
  if (tab !== "media") {
    return;
  }
  renderActionGrid(ui.mediaGrid, group.actions || []);
}

function renderCastPanel(tab, group) {
  if (tab !== "cast") {
    return;
  }
  ui.castStartCard.classList.toggle("hidden", group.type !== "cast-start");
  ui.castControlCard.classList.toggle("hidden", group.type !== "cast-control");
  renderRemoteCast(state.cast);
}

function renderLaunchPanel(tab, group) {
  const isLaunch = tab === "launch";
  ui.launchTvColumn?.classList.toggle("hidden", !(isLaunch && group.type === "tv"));
  ui.launchLauncherColumn?.classList.toggle("hidden", !(isLaunch && group.type === "launcher"));
  if (!isLaunch) {
    return;
  }
  renderLaunchers(state.launchers, state.tvProfiles, false);
}

function renderSystemPanel(tab, group) {
  if (tab !== "system") {
    return;
  }
  ui.shutdownScheduler.classList.toggle("hidden", group.type !== "timer");
  renderActionGrid(ui.systemGrid, group.actions || []);
}

function renderSettingsPanel(tab, group) {
  const isSettings = tab === "settings";
  ui.settingsPointerCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-pointer"));
  ui.settingsGestureCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-gesture"));
  ui.settingsPairingCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-pairing"));
}

function renderRoutineGrid() {
  ui.routineGrid.replaceChildren(...ROUTINES.map(createRoutineButton));
}

function createRoutineButton(routine) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "routine-button";
  if (routine.strong) {
    button.classList.add("action-strong");
  }

  const icon = document.createElement("span");
  icon.className = "action-icon";
  icon.setAttribute("aria-hidden", "true");
  icon.textContent = routine.icon;
  button.appendChild(icon);

  const title = document.createElement("span");
  title.className = "action-title";
  title.textContent = routine.label;
  button.appendChild(title);

  const hint = document.createElement("small");
  hint.textContent = routine.hint;
  button.appendChild(hint);

  button.addEventListener("click", () => executeRoutine(routine, button));
  return button;
}

function renderSmartActions() {
  const actions = SMART_ACTIONS[state.activeTab] || SMART_ACTIONS.keyboard;
  const pageSize = 3;
  const pages = Math.max(1, Math.ceil(actions.length / pageSize));
  const start = (state.smartBatch % pages) * pageSize;
  const visible = actions.slice(start, start + pageSize);
  ui.smartActionGrid.replaceChildren(...visible.map(createActionButton));
}

function cycleSmartActions() {
  state.smartBatch += 1;
  renderSmartActions();
  flashElement(ui.smartNextButton);
}

async function executeThumbFlow(flow, sourceElement) {
  if (flow.mode) {
    setControlMode(flow.mode, true);
  }
  if (flow.tab) {
    setActiveTab(flow.tab);
  }
  if (flow.action) {
    return executeAction(flow.action, sourceElement);
  }
  if (flow.routineId) {
    const routine = ROUTINES.find((item) => item.id === flow.routineId);
    if (routine) {
      return executeRoutine(routine, sourceElement);
    }
  }
  flashElement(sourceElement);
  showToast(flow.label);
  return true;
}

async function executeAction(config, sourceElement) {
  if (config.type === "cast-control") {
    const ok = await controlRemoteCast(config.action);
    if (ok) {
      flashElement(sourceElement);
      announceAction(config);
    }
    return ok;
  }

  if (config.confirm) {
    const confirmed = await confirmWithHold(config.label || "确认执行", config.confirm);
    if (!confirmed) {
      return false;
    }
  }

  const ok = await postAction(actionPayload(config));
  if (ok) {
    flashElement(sourceElement);
    announceAction(config);
    if (config.type === "system") {
      refreshBootstrap(true);
    }
  }
  return ok;
}

async function executeRoutine(routine, sourceElement) {
  if (routine.confirm) {
    const confirmed = await confirmWithHold(routine.label, routine.confirm);
    if (!confirmed) {
      return false;
    }
  }

  for (const step of routine.steps) {
    const ok = await postAction(actionPayload(step));
    if (!ok) {
      return false;
    }
    if (step.delay) {
      await wait(step.delay);
    }
  }

  flashElement(sourceElement);
  showToast(`${routine.label}已执行`);
  if (routine.steps.some((step) => step.type === "system")) {
    refreshBootstrap(true);
  }
  return true;
}

function actionPayload(config) {
  switch (config.type) {
    case "key":
      return { type: "key", key: config.key, modifiers: config.modifiers || [] };
    case "shortcut":
    case "media":
      return { type: config.type, action: config.action };
    case "system":
      return { type: "system", action: config.action, confirm: Boolean(config.confirm) };
    case "launcher":
      return { type: "launcher", targetId: config.targetId };
    case "tv":
      return { type: "tv", targetId: config.targetId };
    default:
      return { type: config.type, action: config.action };
  }
}

function wait(ms) {
  return new Promise((resolve) => window.setTimeout(resolve, ms));
}

function bindConfirmSheet() {
  ui.confirmCancel.addEventListener("click", () => resolveConfirm(false));
  ui.confirmSheet.addEventListener("pointerup", (event) => {
    if (event.target?.dataset?.confirmCancel !== undefined) {
      resolveConfirm(false);
    }
  });
  ui.confirmHoldButton.addEventListener("pointerdown", startConfirmHold);
  ui.confirmHoldButton.addEventListener("pointerup", cancelConfirmHold);
  ui.confirmHoldButton.addEventListener("pointerleave", cancelConfirmHold);
  ui.confirmHoldButton.addEventListener("pointercancel", cancelConfirmHold);
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && state.confirmResolve) {
      resolveConfirm(false);
    } else if (event.key === "Escape" && !ui.commandDrawer.classList.contains("hidden")) {
      closeCommandDrawer();
    }
  });
}

function confirmWithHold(title, message) {
  return new Promise((resolve) => {
    cancelConfirmHold();
    state.confirmResolve = resolve;
    ui.confirmTitle.textContent = title;
    ui.confirmMessage.textContent = message;
    ui.confirmHoldFill.style.transform = "scaleX(0)";
    ui.confirmSheet.classList.remove("hidden");
    ui.confirmCancel.focus({ preventScroll: true });
  });
}

function startConfirmHold(event) {
  if (!state.confirmResolve) {
    return;
  }
  event.preventDefault();
  const holdMs = 1000;
  state.confirmHoldStartedAt = performance.now();
  ui.confirmHoldButton.classList.add("is-holding");
  ui.confirmHoldButton.setPointerCapture?.(event.pointerId);
  const tick = () => {
    const progress = Math.min(1, (performance.now() - state.confirmHoldStartedAt) / holdMs);
    ui.confirmHoldFill.style.transform = `scaleX(${progress})`;
  };
  tick();
  state.confirmProgressTimer = window.setInterval(tick, 50);
  state.confirmHoldTimer = window.setTimeout(() => {
    resolveConfirm(true);
  }, holdMs);
}

function cancelConfirmHold() {
  window.clearTimeout(state.confirmHoldTimer);
  window.clearInterval(state.confirmProgressTimer);
  state.confirmHoldTimer = 0;
  state.confirmProgressTimer = 0;
  ui.confirmHoldButton?.classList.remove("is-holding");
  if (ui.confirmHoldFill) {
    ui.confirmHoldFill.style.transform = "scaleX(0)";
  }
}

function resolveConfirm(confirmed) {
  if (!state.confirmResolve) {
    cancelConfirmHold();
    return;
  }
  const resolve = state.confirmResolve;
  state.confirmResolve = null;
  cancelConfirmHold();
  ui.confirmSheet.classList.add("hidden");
  if (confirmed) {
    vibrate([12, 24, 12]);
  }
  resolve(confirmed);
}

async function handlePairSubmit(event) {
  event.preventDefault();
  setPairError("");

  const code = ui.pairCodeInput.value.trim();
  const label = (ui.deviceLabelInput.value.trim() || guessDeviceLabel()).slice(0, 24);
  if (state.bootstrap?.requiresPairCode !== false && !code) {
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

    if (!data.paired && data.trustedLAN && data.requiresPairCode === false) {
      await pairTrustedLANDevice(silent);
      return;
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

async function pairTrustedLANDevice(silent = false) {
  if (state.autoTrustPairing) {
    return;
  }
  state.autoTrustPairing = true;
  try {
    const label = (ui.deviceLabelInput.value.trim() || state.deviceLabel || guessDeviceLabel()).slice(0, 24);
    const response = await request("/api/pair", {
      method: "POST",
      auth: false,
      body: { code: "", label },
    });
    state.token = response.token;
    state.deviceLabel = response.label;
    localStorage.setItem(STORAGE_KEYS.token, state.token);
    localStorage.setItem(STORAGE_KEYS.deviceLabel, state.deviceLabel);
    ui.deviceLabelInput.value = state.deviceLabel;
    if (!silent) {
      showToast("可信局域网已连接");
    }
    await refreshBootstrap(true);
  } catch (error) {
    if (!silent) {
      setPairError(error.message);
    }
  } finally {
    state.autoTrustPairing = false;
  }
}

function renderBootstrap(data) {
  state.cast = data.cast || null;
  ui.deviceNameLabel.textContent = data.deviceName || "-";
  ui.executorNote.textContent = data.noopDescription || `${data.platform} · ${data.executor}`;
  ui.deviceLabelInput.value = state.deviceLabel || guessDeviceLabel();
  if (!state.controlMode && data.defaultTouchMode) {
    setControlMode(data.defaultTouchMode === "button" ? "button" : "touch", true);
  }

  if (data.paired) {
    ui.pairScreen.classList.add("hidden");
    ui.remoteScreen.classList.remove("hidden");
    document.body.classList.add("is-remote-active");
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
    document.body.classList.remove("is-remote-active");
    setConnectionState(data.requiresPairCode === false ? "可信局域网连接中" : "等待配对", "status-pending");
    ui.lockBanner.classList.add("hidden");
    if (data.trustedLAN && data.requiresPairCode === false) {
      ui.pairCodeAssist.textContent = "可信局域网已开启，当前设备会免验证码连接。";
      ui.pairCodeAssist.classList.remove("hidden");
      ui.pairCodeInput.value = "";
      ui.pairCodeInput.disabled = true;
      ui.pairButton.textContent = "免验证码连接";
    } else if (data.pairCode) {
      ui.pairCodeInput.disabled = false;
      ui.pairButton.textContent = "确认配对";
      ui.pairCodeAssist.textContent = `当前主机配对码 ${data.pairCode}，已自动填入`;
      ui.pairCodeAssist.classList.remove("hidden");
      if (!ui.pairCodeInput.value || ui.pairCodeInput.value === state.autoPairCode) {
        ui.pairCodeInput.value = data.pairCode;
        state.autoPairCode = data.pairCode;
      }
    }
  }

  renderLaunchers(data.launchers || [], data.tvProfiles || []);
  renderRemoteCast(state.cast);
  renderScheduledShutdown(data.scheduledShutdown);
  syncDragState();
}

function renderLaunchers(launchers, tvProfiles, syncPanel = true) {
  state.launchers = launchers;
  state.tvProfiles = tvProfiles;
  ui.launcherGrid.replaceChildren(...launchers.map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.tvGrid.replaceChildren(...tvProfiles.map((profile) => createLaunchCard(profile, "tv")));
  ui.quickLaunchGrid.replaceChildren(...launchers.slice(0, 3).map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.quickTvGrid.replaceChildren(...tvProfiles.slice(0, 3).map((profile) => createLaunchCard(profile, "tv")));
  if (syncPanel && state.activeTab === "launch") {
    renderCommandPanel();
  }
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
  button.addEventListener("click", () => executeAction({ type, targetId: item.id, label: item.name }, button));
  card.appendChild(button);

  return card;
}

function renderRemoteCast(status) {
  if (!ui.castStatusTitle || !ui.castControlGrid) {
    return;
  }
  const active = Boolean(status?.active);
  ui.castStatusTitle.textContent = active ? (status.title || "未命名投屏") : "未投屏";
  ui.castStatusMeta.textContent = active
    ? `${status.source || "CAATV Cast"} · ${status.status || "loading"}`
    : "等待链接";
  ui.castControlCard.classList.toggle("hidden", state.activeTab !== "cast" || getActiveGroup("cast").type !== "cast-control");
  renderActionGrid(ui.castControlGrid, SMART_ACTIONS.cast);
}

async function startRemoteCast() {
  const castURL = ui.castUrlInput.value.trim();
  const title = ui.castTitleInput.value.trim();
  if (!castURL) {
    showToast("请输入投屏链接");
    return;
  }
  try {
    const status = await request("/api/cast/start", {
      method: "POST",
      auth: true,
      body: { url: castURL, title, source: "手机遥控器" },
    });
    state.cast = status;
    renderRemoteCast(status);
    ui.castUrlInput.value = "";
    ui.castTitleInput.value = "";
    setActiveSubcategory("cast", "control", true);
    showToast("已发送到桌面端投屏");
  } catch (error) {
    showToast(error.message);
  }
}

async function controlRemoteCast(action) {
  if (!state.cast?.active) {
    showToast("当前没有投屏内容");
    return false;
  }
  try {
    state.cast = await request("/api/cast/control", {
      method: "POST",
      auth: true,
      body: { action },
    });
    renderRemoteCast(state.cast);
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

async function stopRemoteCast() {
  if (!state.cast?.active) {
    showToast("当前没有投屏内容");
    return;
  }
  try {
    state.cast = await request("/api/cast/stop", { method: "POST", auth: true });
    renderRemoteCast(state.cast);
    showToast("已停止投屏");
  } catch (error) {
    showToast(error.message);
  }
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

async function scheduleCustomShutdown() {
  const minutes = Math.round(Number.parseFloat(ui.shutdownMinutesInput.value));
  await scheduleShutdownMinutes(minutes, ui.scheduleShutdownButton);
}

async function schedulePresetShutdown(button) {
  const minutes = Number.parseInt(button.dataset.shutdownMinutes || "", 10);
  await scheduleShutdownMinutes(minutes, button);
}

function openCustomShutdown() {
  setActiveTab("system", { openDrawer: true });
  setActiveSubcategory("system", "timer", true);
}

async function scheduleShutdownMinutes(minutes, sourceElement) {
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
    showToast("请输入 1 到 720 分钟");
    return;
  }
  const confirmed = await confirmWithHold("定时关机", `确认 ${minutes} 分钟后自动关机？`);
  if (!confirmed) {
    return;
  }
  const ok = await postAction({
    type: "system",
    action: `shutdown_schedule_${minutes * 60}`,
    confirm: true,
  });
  if (ok) {
    flashElement(sourceElement);
    showToast(`已设置 ${minutes} 分钟后关机`);
    refreshBootstrap(true);
  }
}

async function cancelScheduledShutdown() {
  const ok = await postAction({ type: "system", action: "shutdown_cancel" });
  if (ok) {
    showToast("已取消定时关机");
    refreshBootstrap(true);
  }
}

function renderScheduledShutdown(info) {
  const shutdown = info?.active ? info : null;
  window.clearInterval(state.shutdownStatusTimer);
  state.shutdownStatusTimer = 0;
  const statusTargets = [ui.shutdownStatus, ui.shutdownStatusMini].filter(Boolean);
  const setStatusText = (text) => {
    statusTargets.forEach((target) => {
      target.textContent = text;
    });
  };

  const render = () => {
    if (!shutdown) {
      setStatusText("未设置定时关机");
      ui.cancelShutdownButton.disabled = false;
      return;
    }
    const shutdownAt = new Date(shutdown.shutdownAt);
    const remainingMs = shutdownAt.getTime() - Date.now();
    if (!Number.isFinite(remainingMs) || remainingMs <= 0) {
      setStatusText("定时关机即将执行");
      return;
    }
    setStatusText(`已设置 ${formatDateTime(shutdownAt)} 关机，剩余 ${formatRemaining(remainingMs)}`);
  };

  render();
  if (shutdown) {
    state.shutdownStatusTimer = window.setInterval(render, 1000);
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

function formatDateTime(value) {
  return value.toLocaleString("zh-CN", {
    hour12: false,
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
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

function setActiveTab(tab, options = {}) {
  const normalizedTab = ACTION_GROUPS[tab] ? tab : "keyboard";
  state.activeTab = normalizedTab;
  localStorage.setItem(STORAGE_KEYS.activeTab, normalizedTab);
  state.smartBatch = 0;
  ui.tabButtons.forEach((button) => {
    button.classList.toggle("is-active", button.dataset.tab === normalizedTab);
  });
  document.querySelectorAll(".panel").forEach((panel) => {
    panel.classList.toggle("hidden", panel.id !== `panel-${normalizedTab}`);
    panel.classList.toggle("is-active", panel.id === `panel-${normalizedTab}`);
  });
  document.querySelectorAll(".rail-scene-button").forEach((button) => {
    button.classList.toggle("is-active", button.dataset.tab === normalizedTab);
  });
  renderCommandPanel();
  renderSmartActions();
  if (options.openDrawer) {
    openCommandDrawer();
  }
  if (!options.silent) {
    const scene = SCENE_TABS.find((item) => item.tab === normalizedTab);
    if (scene) {
      showToast(`已切到${scene.label}`);
    }
  }
}

function openCommandDrawer() {
  ui.commandDrawer.classList.remove("hidden");
  ui.commandDrawer.setAttribute("aria-hidden", "false");
  document.body.classList.add("command-drawer-open");
}

function closeCommandDrawer() {
  ui.commandDrawer.classList.add("hidden");
  ui.commandDrawer.setAttribute("aria-hidden", "true");
  document.body.classList.remove("command-drawer-open");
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

async function clearPairing() {
  const confirmed = await confirmWithHold("清除本机配对", "清除后需要重新扫码或输入配对码才能控制这台电脑。");
  if (!confirmed) {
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

function installInteractionGuards() {
  installHistoryGuard();

  const touchOptions = { passive: false };
  document.addEventListener("touchstart", blockBrowserGesture, touchOptions);
  document.addEventListener("touchmove", blockBrowserGesture, touchOptions);
  document.addEventListener("gesturestart", preventRemoteGesture, touchOptions);
  document.addEventListener("gesturechange", preventRemoteGesture, touchOptions);
  document.addEventListener("gestureend", preventRemoteGesture, touchOptions);
  document.addEventListener("selectstart", preventRemoteSelection);
  document.addEventListener("dragstart", preventRemoteSelection);
}

function installHistoryGuard() {
  if (!window.history?.pushState) {
    return;
  }

  const pushGuard = () => {
    window.history.pushState({ caatvHistoryGuard: true }, "", window.location.href);
  };

  try {
    pushGuard();
  } catch {
    return;
  }

  window.addEventListener("popstate", () => {
    if (!isRemoteActive()) {
      return;
    }
    try {
      pushGuard();
      showToast("浏览器返回已拦截");
    } catch {
      // noop
    }
  });
}

function blockBrowserGesture(event) {
  if (!isRemoteActive() || isEditableTarget(event.target)) {
    return;
  }

  const firstTouch = event.touches?.[0];
  if (!firstTouch) {
    return;
  }

  const nearHorizontalEdge = firstTouch.clientX <= 24 || window.innerWidth - firstTouch.clientX <= 24;
  if (nearHorizontalEdge || event.touches.length >= 3) {
    event.preventDefault();
  }
}

function preventRemoteGesture(event) {
  if (isRemoteActive() && !isEditableTarget(event.target)) {
    event.preventDefault();
  }
}

function preventRemoteSelection(event) {
  if (isRemoteActive() && !isEditableTarget(event.target)) {
    event.preventDefault();
  }
}

function isRemoteActive() {
  return Boolean(ui.remoteScreen && !ui.remoteScreen.classList.contains("hidden"));
}

function isEditableTarget(target) {
  return Boolean(target?.closest?.("input, textarea, select, [contenteditable='true']"));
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
    flashElement(button);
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
    state.okGesture.longPress = false;
    state.okGesture.startX = event.clientX;
    state.okGesture.startY = event.clientY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    ui.okButton.setPointerCapture?.(event.pointerId);
    ui.okButton.classList.add("is-confirming");
    setRemoteHint("按住中：松手确认；移动手指才会开始拖动鼠标。");
    window.clearTimeout(state.okGesture.holdTimer);
    state.okGesture.holdTimer = window.setTimeout(() => {
      state.okGesture.longPress = true;
      ui.okButton.classList.add("is-confirming");
      setRemoteHint("已进入长按确认态，松手发送 OK。继续拖动才会按住鼠标左键。");
      vibrate([8, 18, 8]);
    }, 420);
  });

  ui.okButton.addEventListener("pointermove", (event) => {
    if (!state.okGesture.active) {
      return;
    }
    const dx = event.clientX - state.okGesture.lastX;
    const dy = event.clientY - state.okGesture.lastY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    if (!state.okGesture.dragging && (Math.abs(event.clientX - state.okGesture.startX) > 10 || Math.abs(event.clientY - state.okGesture.startY) > 10)) {
      startOKDrag();
    }
    if (state.okGesture.dragging) {
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
    }
  });

  const finish = (shouldConfirm = true) => {
    window.clearTimeout(state.okGesture.holdTimer);
    if (!state.okGesture.active) {
      return;
    }
    if (state.okGesture.dragging) {
      sendPointer({ type: "pointer.up", button: "left" }, true);
      setRemoteHint("拖动完成。OK 已松开鼠标左键。");
    } else if (shouldConfirm) {
      sendPointer({ type: "pointer.click", button: "left" });
      if (state.okGesture.longPress) {
        setRemoteHint("OK 长按确认已发送。");
      } else {
        setRemoteHint("OK 确认已发送。");
      }
    } else {
      setRemoteHint("OK 已取消，没有发送确认。");
    }
    state.okGesture.active = false;
    state.okGesture.dragging = false;
    state.okGesture.longPress = false;
    ui.okButton.classList.remove("is-holding", "is-confirming");
  };

  ui.okButton.addEventListener("pointerup", () => finish(true));
  ui.okButton.addEventListener("pointercancel", () => finish(false));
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
  ui.okButton.classList.remove("is-confirming");
  ui.okButton.classList.add("is-holding");
  setRemoteHint("正在拖动鼠标：松手释放左键。");
  vibrate([10, 18, 10]);
}

function setRemoteHint(message) {
  if (ui.remoteHint) {
    ui.remoteHint.textContent = message;
  }
}

function handleTouchStart(event) {
  if (event.touches.length >= 3) {
    if (state.threeFingerDrag && !state.dragLocked) {
      const average = averagePoint(event.touches);
      state.touch.mode = "drag";
      state.touch.dragActive = sendPointer({ type: "pointer.down", button: "left" }, true);
      state.touch.lastAverageX = average.x;
      state.touch.lastAverageY = average.y;
      state.touch.moved = false;
      setTouchpadMode("drag", "三指拖动中：正在按住鼠标左键。");
      updateTouchpadCursor(average.x, average.y);
      syncDragState();
    } else {
      state.touch.mode = "idle";
      setTouchpadMode("idle", "三指系统手势已拦截。");
    }
    event.preventDefault();
    return;
  }

  if (event.touches.length === 2) {
    const average = averagePoint(event.touches);
    state.touch.mode = "scroll";
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    state.touch.moved = false;
    setTouchpadMode("scroll", "双指滚动：上下滑动滚动页面。轻点双指是右键。");
    updateTouchpadCursor(average.x, average.y);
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
  setTouchpadMode("pointer", edgeHint(state.touch.edge));
  updateTouchpadCursor(touch.clientX, touch.clientY);
  event.preventDefault();
}

function handleTouchMove(event) {
  if (event.touches.length >= 3 && state.touch.mode !== "drag") {
    event.preventDefault();
    return;
  }

  if (state.touch.mode === "drag" && state.touch.dragActive) {
    const average = averagePoint(event.touches);
    const dx = average.x - state.touch.lastAverageX;
    const dy = average.y - state.touch.lastAverageY;
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    if (dx !== 0 || dy !== 0) {
      state.touch.moved = true;
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
      updateTouchpadCursor(average.x, average.y);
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
      updateTouchpadCursor(average.x, average.y);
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
  updateTouchpadCursor(touch.clientX, touch.clientY);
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
      resetTouchpadVisual();
      syncDragState();
    }
    event.preventDefault();
    return;
  }

  if (state.touch.edgeTriggered) {
    resetTouchGesture();
    resetTouchpadVisual();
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
  resetTouchpadVisual();
  event.preventDefault();
}

function handleTouchCancel() {
  if (state.touch.dragActive) {
    sendPointer({ type: "pointer.up", button: "left" }, true);
  }
  state.touch.dragActive = false;
  resetTouchGesture();
  resetTouchpadVisual();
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
  ui.touchpad.classList.add("edge-fired");
  setGestureHint(`已触发：${label}`);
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
  setTouchpadMode("pointer", "鼠标调试：拖动移动远端指针。");
  updateTouchpadCursor(event.clientX, event.clientY);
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
    updateTouchpadCursor(event.clientX, event.clientY);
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
  resetTouchpadVisual();
}

function setTouchpadMode(mode, hint) {
  ui.touchpad.classList.toggle("is-touching", mode === "pointer");
  ui.touchpad.classList.toggle("is-scrolling", mode === "scroll");
  ui.touchpad.classList.toggle("is-dragging", mode === "drag");
  ui.touchpad.classList.toggle("edge-left-active", mode === "pointer" && state.touch.edge === "left");
  ui.touchpad.classList.toggle("edge-right-active", mode === "pointer" && state.touch.edge === "right");
  ui.touchpad.classList.toggle("edge-bottom-active", mode === "pointer" && state.touch.edge === "bottom");
  ui.touchpad.classList.remove("edge-fired");
  setGestureHint(hint);
}

function setGestureHint(message) {
  if (ui.gestureHint) {
    ui.gestureHint.textContent = message || "单指移动鼠标；双指滚动；三指拖动。";
  }
}

function updateTouchpadCursor(clientX, clientY) {
  if (!ui.touchpadCursor) {
    return;
  }
  const rect = ui.touchpad.getBoundingClientRect();
  ui.touchpadCursor.style.left = `${clientX - rect.left}px`;
  ui.touchpadCursor.style.top = `${clientY - rect.top}px`;
  ui.touchpadCursor.classList.remove("hidden");
}

function resetTouchpadVisual() {
  ui.touchpad.classList.remove(
    "is-touching",
    "is-scrolling",
    "is-dragging",
    "edge-left-active",
    "edge-right-active",
    "edge-bottom-active",
    "edge-fired",
  );
  ui.touchpadCursor?.classList.add("hidden");
  setGestureHint("");
}

function edgeHint(edge) {
  switch (edge) {
    case "left":
      return "从左边缘向内滑：浏览器后退。";
    case "right":
      return "从右边缘向内滑：浏览器前进。";
    case "bottom":
      return "从底部上滑：显示桌面。";
    default:
      return "单指移动鼠标；轻点左键；双指滚动；三指拖动。";
  }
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
  try {
    state.ws.send(JSON.stringify(payload));
  } catch {
    state.wsReady = false;
    setConnectionState("主控通道异常", "status-danger");
    scheduleReconnect();
    if (!quiet) {
      showToast("主控通道异常，正在重连");
    }
    return false;
  }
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

function flashElement(element) {
  if (!element) {
    return;
  }
  element.classList.remove("is-feedback");
  void element.offsetWidth;
  element.classList.add("is-feedback");
  window.setTimeout(() => {
    element.classList.remove("is-feedback");
  }, 380);
}

function announceAction(config) {
  if (config.type === "launcher") {
    showToast(`已打开：${config.label || "启动器"}`);
  } else if (config.type === "tv") {
    showToast(`TV Mode：${config.label || "已启动"}`);
  } else if (config.type === "system" && config.confirm) {
    showToast("高风险动作已确认发送");
  } else {
    showToast(`${config.label || "动作"}已发送`);
  }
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
