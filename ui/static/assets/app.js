const STORAGE_KEYS = {
  token: "caatv.token",
  deviceLabel: "caatv.deviceLabel",
  sensitivity: "caatv.sensitivity",
  scrollSensitivity: "caatv.scrollSensitivity",
  hand: "caatv.hand",
  tapToClick: "caatv.tapToClick",
  threeFingerDrag: "caatv.threeFingerDrag",
  naturalScroll: "caatv.naturalScroll",
  largeText: "caatv.largeText",
  highContrast: "caatv.highContrast",
  simpleRemote: "caatv.simpleRemote",
  hapticFeedback: "caatv.hapticFeedback",
  keepScreenAwake: "caatv.keepScreenAwake",
  activeTab: "caatv.activeTab",
  activeSubcategories: "caatv.activeSubcategories",
  controlMode: "caatv.controlMode",
  hostHistory: "caatv.hostHistory",
  textSnippets: "caatv.textSnippets",
  thumbFlows: "caatv.thumbFlows",
  primaryActions: "caatv.primaryActions",
  commandHistory: "caatv.commandHistory",
  localProfiles: "caatv.localProfiles",
  activeLocalProfile: "caatv.activeLocalProfile",
  sleepPresets: "caatv.sleepPresets",
  castQueue: "caatv.castQueue",
  castReceiverDisplay: "caatv.castReceiverDisplay",
};

const AUTH_COOKIE_NAME = "caatv_token";
const MAX_HOST_HISTORY = 12;
const MAX_TEXT_SNIPPETS = 12;
const MAX_THUMB_FLOWS = 6;
const MAX_PRIMARY_ACTIONS = 9;
const MAX_COMMAND_HISTORY = 10;
const MAX_LOCAL_PROFILES = 8;
const MAX_SLEEP_PRESETS = 8;
const MAX_CAST_QUEUE = 12;
const MAX_CAST_HISTORY = 24;
const MAX_CAST_FAVORITES = 48;
const MAX_CAST_PROBE_CANDIDATES = 12;
const MAX_UPLOAD_BYTES = 128 * 1024 * 1024;
const MAX_UPLOAD_BATCH_COUNT = 12;
const WS_HEARTBEAT_MS = 25 * 1000;
const WS_PONG_TIMEOUT_MS = 10 * 1000;
const CAST_STATUS_POLL_MS = 3 * 1000;
const VIDEO_FILE_EXTENSIONS = new Set(["mp4", "m4v", "mov", "webm", "ogv", "mkv"]);
const AUDIO_FILE_EXTENSIONS = new Set(["mp3", "m4a", "aac", "wav", "flac", "ogg"]);
const CASTABLE_FILE_EXTENSIONS = new Set([...VIDEO_FILE_EXTENSIONS, ...AUDIO_FILE_EXTENSIONS]);
const DEFAULT_THUMB_FLOW_IDS = ["cinema", "find", "cast", "touch", "air", "sleep30"];
const DEFAULT_PRIMARY_ACTION_IDS = ["previous", "play_pause", "next", "seek_back", "fullscreen", "seek_forward", "volume_down", "mute", "volume_up"];
const DEFAULT_SLEEP_PRESETS = [
  { id: "sleep-shutdown-15", label: "15", minutes: 15, mode: "shutdown" },
  { id: "sleep-shutdown-30", label: "30", minutes: 30, mode: "shutdown" },
  { id: "sleep-shutdown-45", label: "45", minutes: 45, mode: "shutdown" },
  { id: "sleep-shutdown-60", label: "60", minutes: 60, mode: "shutdown" },
  { id: "sleep-shutdown-90", label: "90", minutes: 90, mode: "shutdown" },
  { id: "sleep-bedtime-30", label: "临睡", minutes: 30, mode: "bedtime", keepVolume: false },
  { id: "sleep-screen", label: "关屏", minutes: 0, mode: "screen" },
];
const TOUCH_POINTER_ACTIVATION_PX = 7;
const TOUCH_POINTER_TRAVEL_PX = 11;
const TOUCH_TAP_MAX_MS = 360;
const TOUCH_DOUBLE_TAP_MS = 360;
const TOUCH_DOUBLE_TAP_SLOP_PX = 34;
const TOUCH_DOUBLE_TAP_HOLD_MS = 230;
const TOUCH_TWO_FINGER_SWIPE_PX = 68;
const TOUCH_TWO_FINGER_VERTICAL_PX = 86;
const TOUCH_TWO_FINGER_AXIS_RATIO = 1.35;
const TOUCH_EDGE_HOLD_MS = 520;
const CONFIRM_HOLD_POINTER_SLOP_PX = 18;
const CONFIRM_HOLD_BOUNDARY_SLOP_PX = 6;
const AIR_MOUSE_DEADZONE = 0.08;
const AIR_MOUSE_SCALE = 7.2;
const AIR_MOUSE_MAX_STEP = 42;
const ACTION_REPEAT_DELAY_MS = 340;
const ACTION_REPEAT_INTERVAL_MS = 170;
const TOUCH_REPEAT_INTENT_DELAY_MS = 520;
const REMOTE_REPEAT_DELAY_MS = 320;
const REMOTE_REPEAT_INTERVAL_MS = 120;
const ACTION_REPEAT_KEYS = new Set(["up", "down", "left", "right"]);
const ACTION_REPEAT_MEDIA = new Set(["volume_up", "volume_down"]);
const ACTION_REPEAT_SHORTCUTS = new Set([
  "video_seek_back",
  "video_seek_forward",
  "browser_page_down",
  "browser_page_up",
  "browser_zoom_in",
  "browser_zoom_out",
]);
const ACTION_REPEAT_CAST = new Set(["seek_back", "seek_forward", "volume_down", "volume_up"]);
const ACTION_BUTTON_INTERACTION_CANCELS = new WeakMap();
const ACTION_GRID_SIGNATURES = new WeakMap();
const MACRO_DEFAULT_DELAY_MS = 160;
const MACRO_MAX_DELAY_MS = 3000;
const MACRO_CATEGORY_OPTIONS = [
  { id: "custom", label: "常用" },
  { id: "video", label: "视频" },
  { id: "browser", label: "浏览器" },
  { id: "system", label: "系统" },
  { id: "launch", label: "启动" },
  { id: "text", label: "输入" },
];
const MACRO_CATEGORY_LABELS = Object.fromEntries(MACRO_CATEGORY_OPTIONS.map((item) => [item.id, item.label]));

function readStoredSubcategories() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.activeSubcategories) || "{}");
    return value && typeof value === "object" ? value : {};
  } catch {
    return {};
  }
}

function readStoredHosts() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.hostHistory) || "[]");
    return Array.isArray(value) ? normalizeHostHistory(value) : [];
  } catch {
    return [];
  }
}

function readStoredTextSnippets() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.textSnippets) || "[]");
    return Array.isArray(value) ? normalizeTextSnippets(value) : [];
  } catch {
    return [];
  }
}

function readStoredThumbFlowIDs() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.thumbFlows) || "[]");
    return Array.isArray(value) ? value.map((id) => String(id || "")).filter(Boolean).slice(0, MAX_THUMB_FLOWS) : [];
  } catch {
    return [];
  }
}

function readStoredPrimaryActionIDs() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.primaryActions) || "[]");
    return Array.isArray(value) ? value.map((id) => String(id || "")).filter(Boolean).slice(0, MAX_PRIMARY_ACTIONS) : [];
  } catch {
    return [];
  }
}

function readStoredCommandHistory() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.commandHistory) || "[]");
    return Array.isArray(value) ? normalizeCommandHistory(value) : [];
  } catch {
    return [];
  }
}

function readStoredSleepPresets() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.sleepPresets) || "[]");
    return Array.isArray(value) && value.length ? normalizeSleepPresets(value) : normalizeSleepPresets(DEFAULT_SLEEP_PRESETS);
  } catch {
    return normalizeSleepPresets(DEFAULT_SLEEP_PRESETS);
  }
}

function readStoredLocalProfiles() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.localProfiles) || "[]");
    return Array.isArray(value) ? normalizeLocalProfiles(value) : [];
  } catch {
    return [];
  }
}

function readStoredCastQueue() {
  try {
    const value = JSON.parse(localStorage.getItem(STORAGE_KEYS.castQueue) || "[]");
    return Array.isArray(value) ? normalizeCastQueue(value) : [];
  } catch {
    return [];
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
  largeText: localStorage.getItem(STORAGE_KEYS.largeText) === "true",
  highContrast: localStorage.getItem(STORAGE_KEYS.highContrast) === "true",
  simpleRemote: localStorage.getItem(STORAGE_KEYS.simpleRemote) === "true",
  hapticFeedback: localStorage.getItem(STORAGE_KEYS.hapticFeedback) !== "false",
  keepScreenAwake: localStorage.getItem(STORAGE_KEYS.keepScreenAwake) === "true",
  activeTab: localStorage.getItem(STORAGE_KEYS.activeTab) || "keyboard",
  activeSubcategories: readStoredSubcategories(),
  controlMode: localStorage.getItem(STORAGE_KEYS.controlMode) || "",
  bootstrap: null,
  launchers: [],
  tvProfiles: [],
  launcherEditingId: "",
  macros: [],
  macroDraftSteps: [],
  macroEditingId: "",
  macroFilterCategory: "all",
  wakeTargets: [],
  wakeAdapters: [],
  files: [],
  fileSearchQuery: "",
  fileTypeFilter: "all",
  fileFolderFilter: "all",
  fileSortOrder: "newest",
  selectedFileIDs: new Set(),
  displays: [],
  displayCapabilities: {},
  displayError: "",
  previewDisplayID: "",
  foregroundWindow: null,
  foregroundError: "",
  sceneSuggestion: null,
  cast: null,
  castStatusUnavailable: false,
  castStatusRequestSeq: 0,
  bootstrapRequestSeq: 0,
  castProbeDraft: null,
  castProbeCandidates: [],
  castReceiverDisplayID: localStorage.getItem(STORAGE_KEYS.castReceiverDisplay) || "",
  castHistory: [],
  castFavorites: [],
  browserSource: null,
  castCompatibility: null,
  discovery: null,
  hostHistory: readStoredHosts(),
  textSnippets: readStoredTextSnippets(),
  thumbFlowIDs: readStoredThumbFlowIDs(),
  primaryActionIDs: readStoredPrimaryActionIDs(),
  commandHistory: readStoredCommandHistory(),
  sleepPresets: readStoredSleepPresets(),
  localProfiles: readStoredLocalProfiles(),
  activeLocalProfileId: localStorage.getItem(STORAGE_KEYS.activeLocalProfile) || "",
  castQueue: readStoredCastQueue(),
  castQueueMax: MAX_CAST_QUEUE,
  pendingSharedFiles: null,
  pendingSharedCast: null,
  commandSearchQuery: "",
  commandSearchResults: [],
  commandSearchReturnFocus: null,
  commandSearchInertRecords: [],
  hostDiscoveryRefreshing: false,
  ws: null,
  wsReady: false,
  wsHeartbeatTimer: 0,
  wsPongTimer: 0,
  reconnectTimer: 0,
  pollTimer: 0,
  castPollTimer: 0,
  toastTimer: 0,
  shutdownStatusTimer: 0,
  smartBatch: 0,
  takeoverRequesting: false,
  confirmResolve: null,
  confirmHoldTimer: 0,
  confirmProgressTimer: 0,
  confirmHoldStartedAt: 0,
  confirmReturnFocus: null,
  confirmPointerId: null,
  confirmPointerStartX: 0,
  confirmPointerStartY: 0,
  confirmPointerCaptured: false,
  autoPairCode: "",
  autoTrustPairing: false,
  dragLocked: false,
  activeInteractionCancels: new Set(),
  pointerQueue: { dx: 0, dy: 0, scroll: 0, raf: 0 },
  okGesture: {
    active: false,
    pointerId: null,
    lastX: 0,
    lastY: 0,
    startX: 0,
    startY: 0,
    dragging: false,
    longPress: false,
    pointerType: "",
    moved: false,
    holdTimer: 0,
  },
  touch: {
    mode: "idle",
    startX: 0,
    startY: 0,
    startAt: 0,
    lastX: 0,
    lastY: 0,
    travelDistance: 0,
    movementStarted: false,
    startAverageX: 0,
    startAverageY: 0,
    lastAverageX: 0,
    lastAverageY: 0,
    moved: false,
    edge: "",
    edgeTriggered: false,
    edgePendingAction: "",
    edgeHoldFired: false,
    edgeHoldTimer: 0,
    dragActive: false,
    dragSource: "",
    doubleTapHoldCandidate: false,
    doubleTapHoldTimer: 0,
    twoFingerSwipeTriggered: false,
    twoFingerVerticalTriggered: false,
    twoFingerTapEligible: false,
    lastTapAt: 0,
    lastTapX: 0,
    lastTapY: 0,
    singleTapTimer: 0,
    mouseActive: false,
  },
  airMouse: {
    enabled: false,
    hasPermission: false,
    hasSample: false,
    baseGamma: 0,
    baseBeta: 0,
    lastGamma: 0,
    lastBeta: 0,
    sampleCount: 0,
    lastStatusAt: 0,
    listenerInstalled: false,
  },
  voice: {
    recognition: null,
    supported: false,
    requested: false,
    listening: false,
    lastTranscript: "",
    lastStatus: "",
  },
  screenWake: {
    lock: null,
    requesting: false,
    error: "",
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

const VIDEO_SITE_ACTIONS = [
  { label: "弹幕", hint: "D", icon: "D", type: "shortcut", action: "video_danmaku_toggle" },
  { label: "网页全屏", hint: "W", icon: "W", type: "shortcut", action: "video_web_fullscreen" },
  { label: "播放器全屏", hint: "F", icon: "F", type: "shortcut", action: "video_player_fullscreen", strong: true },
  { label: "上一集", hint: "[", icon: "[", type: "shortcut", action: "video_prev_episode" },
  { label: "下一集", hint: "]", icon: "]", type: "shortcut", action: "video_next_episode" },
];

const SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即锁定", icon: "⌘", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", icon: "15", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "30 分钟关机", hint: "可取消", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", icon: "60", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "30 分钟重启", hint: "可取消", icon: "↻", type: "system", action: "restart_schedule_1800", confirm: "确认 30 分钟后自动重启？" },
  { label: "取消定时", hint: "shutdown /a", icon: "×", type: "system", action: "shutdown_cancel" },
  { label: "亮度 25%", hint: "显示器亮度", icon: "25", type: "system", action: "brightness_set_25" },
  { label: "亮度 50%", hint: "显示器亮度", icon: "50", type: "system", action: "brightness_set_50" },
  { label: "亮度 75%", hint: "显示器亮度", icon: "75", type: "system", action: "brightness_set_75" },
  { label: "亮度 100%", hint: "显示器亮度", icon: "100", type: "system", action: "brightness_set_100" },
  { label: "显示设置", hint: "Windows", icon: "⚙", type: "system", action: "display_settings" },
  { label: "识别全部 E 屏", hint: "显示编号", icon: "E", type: "system", action: "display_identify_all" },
  { label: "扩展屏幕", hint: "Win + P", icon: "↔", type: "system", action: "display_mode_extend" },
  { label: "复制屏幕", hint: "Win + P", icon: "⧉", type: "system", action: "display_mode_clone" },
  { label: "仅电脑屏幕", hint: "Win + P", icon: "1", type: "system", action: "display_mode_internal" },
  { label: "仅第二屏", hint: "Win + P", icon: "2", type: "system", action: "display_mode_external" },
  { label: "最大化窗口", hint: "当前应用", icon: "▣", type: "system", action: "window_maximize" },
  { label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
  { label: "唤醒屏幕", hint: "显示器电源", icon: "▣", type: "system", action: "display_on" },
  { label: "睡眠", hint: "需要确认", icon: "⏻", type: "system", action: "sleep", danger: true, confirm: "确认让电脑进入睡眠？" },
  { label: "重启", hint: "需要确认", icon: "↻", type: "system", action: "restart", danger: true, confirm: "确认立即重启电脑？" },
  { label: "关机", hint: "需要确认", icon: "⏻", type: "system", action: "shutdown", danger: true, confirm: "确认立即关闭电脑？" },
];

const PRIMARY_ACTION_TEMPLATES = [
  { id: "previous", label: "上一首", hint: "Media", icon: "⏮", type: "media", action: "previous" },
  { id: "play_pause", label: "播放 / 暂停", hint: "Media", icon: "▶", type: "media", action: "play_pause", strong: true, size: "hero" },
  { id: "next", label: "下一首", hint: "Media", icon: "⏭", type: "media", action: "next" },
  { id: "seek_back", label: "快退 10 秒", hint: "←", icon: "−10", type: "shortcut", action: "video_seek_back" },
  { id: "fullscreen", label: "全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen" },
  { id: "seek_forward", label: "快进 10 秒", hint: "→", icon: "+10", type: "shortcut", action: "video_seek_forward" },
  { id: "volume_down", label: "音量 -", hint: "Media", icon: "−", type: "media", action: "volume_down" },
  { id: "mute", label: "静音", hint: "Media", icon: "⌁", type: "media", action: "mute" },
  { id: "volume_up", label: "音量 +", hint: "Media", icon: "＋", type: "media", action: "volume_up" },
  { id: "cast_next", label: "投屏下一条", hint: "待播队列", icon: "→", type: "cast-next" },
  { id: "esc", label: "返回 / ESC", hint: "退出", icon: "Esc", type: "key", key: "esc" },
  { id: "desktop", label: "桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
  { id: "address", label: "地址栏", hint: "Ctrl + L", icon: "◎", type: "shortcut", action: "browser_address" },
  { id: "browser_back", label: "后退", hint: "Alt + ←", icon: "←", type: "shortcut", action: "browser_back" },
  { id: "browser_forward", label: "前进", hint: "Alt + →", icon: "→", type: "shortcut", action: "browser_forward" },
  { id: "refresh", label: "刷新", hint: "Ctrl + R", icon: "↻", type: "shortcut", action: "browser_refresh" },
  { id: "alt_tab", label: "切任务", hint: "Alt + Tab", icon: "▣", type: "shortcut", action: "alt_tab" },
  { id: "enter", label: "Enter", hint: "回车", icon: "↵", type: "key", key: "enter" },
  { id: "space", label: "Space", hint: "空格", icon: "␣", type: "key", key: "space" },
  { id: "sleep30", label: "30 分钟关机", hint: "可取消", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" },
  { id: "cancel_timer", label: "取消定时", hint: "shutdown /a", icon: "×", type: "system", action: "shutdown_cancel" },
  { id: "display_off", label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
  { id: "display_on", label: "唤醒屏幕", hint: "显示器电源", icon: "▣", type: "system", action: "display_on" },
  { id: "lock", label: "锁屏", hint: "立即锁定", icon: "⌘", type: "system", action: "lock" },
];

const PRIMARY_ACTION_BY_ID = Object.fromEntries(PRIMARY_ACTION_TEMPLATES.map((action) => [action.id, action]));
const PRIMARY_DYNAMIC_ACTION_PREFIXES = new Set([
  "launcher",
  "tv",
  "macro",
  "route",
  "cast-favorite",
  "cast-history",
  "display-identify",
  "display-map-copy",
  "display-preview",
  "display-move",
  "display-move-next",
  "display-cast-target",
  "display-ddc",
  "display-brightness-25",
  "display-brightness-50",
  "display-brightness-75",
  "display-brightness-100",
  "display-power-off",
  "display-power-on",
]);

const LAUNCH_KIND_LABELS = {
  url: "网页",
  command: "应用",
};

const LAUNCH_CATEGORY_LABELS = {
  video: "视频",
  utility: "工具",
  media: "媒体",
  browser: "浏览器",
  system: "系统",
  custom: "自定",
};

const QUICK_BROWSER_ACTIONS = BROWSER_ACTIONS.slice(0, 6);
const QUICK_MEDIA_ACTIONS = MEDIA_ACTIONS.slice(0, 6);
const QUICK_SYSTEM_ACTIONS = [
  { label: "锁屏", hint: "立即执行", icon: "⌘", type: "system", action: "lock" },
  { label: "15 分钟关机", hint: "可取消", icon: "15", type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" },
  { label: "60 分钟关机", hint: "可取消", icon: "60", type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" },
  { label: "30 分钟重启", hint: "可取消", icon: "↻", type: "system", action: "restart_schedule_1800", confirm: "确认 30 分钟后自动重启？" },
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
    id: "bedtime",
    label: "临睡模式",
    hint: "降音量 + 熄屏",
    icon: "☾",
    confirm: "确认调暗屏幕、降低音量、30 分钟后关机并关闭显示器？",
    steps: [
      { type: "system", action: "brightness_set_25" },
      { type: "media", action: "volume_down", delay: 120 },
      { type: "media", action: "volume_down", delay: 120 },
      { type: "system", action: "shutdown_schedule_1800", confirm: true, delay: 160 },
      { type: "system", action: "display_off", delay: 180 },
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

const THUMB_FLOW_TEMPLATES = [
  { id: "cinema", label: "观影", hint: "全屏播放", icon: "▶", routineId: "cinema", strong: true },
  {
    id: "find",
    label: "找片",
    hint: "地址栏 + 键盘",
    icon: "◎",
    tab: "keyboard",
    action: { label: "输入网址", type: "shortcut", action: "browser_address" },
  },
  { id: "cast", label: "投屏", hint: "链接到大屏", icon: "▣", tab: "cast" },
  { id: "cast-next", label: "下一条", hint: "待播队列", icon: "→", action: { label: "投屏下一条", type: "cast-next" } },
  { id: "touch", label: "触控", hint: "滑动鼠标", icon: "◌", mode: "touch" },
  { id: "air", label: "空鼠", hint: "挥动指针", icon: "⌁", mode: "air" },
  { id: "sleep30", label: "睡前", hint: "30 分钟", icon: "30", routineId: "sleep_30" },
  { id: "bedtime", label: "临睡", hint: "降音量 + 熄屏", icon: "☾", routineId: "bedtime" },
  { id: "media", label: "视频", hint: "播放 / 音量", icon: "▶", tab: "media" },
  { id: "browser", label: "浏览器", hint: "标签 / 翻页", icon: "◎", tab: "browser" },
  { id: "files", label: "文件", hint: "上传 / 下载", icon: "⇪", tab: "files" },
  { id: "launch", label: "启动", hint: "TV Mode", icon: "▦", tab: "launch" },
  { id: "custom", label: "自定", hint: "宏按钮", icon: "◇", tab: "custom" },
  { id: "system", label: "系统", hint: "显示 / 电源", icon: "⚙", tab: "system" },
  { id: "desktop", label: "桌面", hint: "Win + D", icon: "⌂", action: { label: "回桌面", type: "shortcut", action: "desktop" } },
  { id: "away", label: "离开", hint: "关闭显示器", icon: "▭", routineId: "away" },
];

const THUMB_FLOW_BY_ID = Object.fromEntries(THUMB_FLOW_TEMPLATES.map((flow) => [flow.id, flow]));
const THUMB_FLOW_ACTION_PREFIX = "action:";

const SCENE_TABS = [
  { tab: "keyboard", label: "键盘", hint: "文本 / Enter", icon: "⌨" },
  { tab: "browser", label: "浏览器", hint: "地址栏 / 标签", icon: "◎" },
  { tab: "media", label: "视频", hint: "音量 / 快进", icon: "▶" },
  { tab: "cast", label: "投屏", hint: "链接 / 播控", icon: "▣" },
  { tab: "files", label: "文件", hint: "上传 / 下载", icon: "⇪" },
  { tab: "launch", label: "启动", hint: "B 站 / YouTube", icon: "▦" },
  { tab: "custom", label: "自定", hint: "宏 / 组合键", icon: "◇" },
  { tab: "system", label: "系统", hint: "关机 / 亮度", icon: "⚙" },
  { tab: "settings", label: "设置", hint: "迁移 / 手势", icon: "◌" },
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
    { label: "音量 -", hint: "系统音量", icon: "−", type: "cast-control", action: "volume_down" },
    { label: "静音", hint: "系统音量", icon: "⌁", type: "cast-control", action: "mute" },
    { label: "音量 +", hint: "系统音量", icon: "＋", type: "cast-control", action: "volume_up" },
    { label: "上一集", hint: "网页剧集", icon: "[", type: "cast-control", action: "prev_episode" },
    { label: "下一集", hint: "网页剧集", icon: "]", type: "cast-control", action: "next_episode" },
    { label: "清晰度", hint: "网页菜单", icon: "清", type: "cast-control", action: "quality_menu" },
    { label: "倍速 -", hint: "播放速度", icon: "−×", type: "cast-control", action: "speed_down" },
    { label: "1x", hint: "倍速复位", icon: "1×", type: "cast-control", action: "speed_reset" },
    { label: "倍速 +", hint: "播放速度", icon: "+×", type: "cast-control", action: "speed_up" },
    { label: "上一条", hint: "已播历史", icon: "←", type: "cast-control", action: "previous" },
    { label: "下一条", hint: "待播队列", icon: "→", type: "cast-next" },
    { label: "浏览器打开", hint: "网页降级", icon: "↗", type: "cast-control", action: "open_external" },
    { label: "投屏全屏", hint: "接收页", icon: "⛶", type: "cast-control", action: "fullscreen" },
  ],
  launch: [
    { label: "进入全屏", hint: "F11", icon: "⛶", type: "shortcut", action: "browser_fullscreen", strong: true },
    { label: "切回桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
    { label: "打开地址栏", hint: "Ctrl + L", icon: "◎", type: "shortcut", action: "browser_address" },
    { label: "播放 / 暂停", hint: "Media", icon: "▶", type: "media", action: "play_pause" },
  ],
  custom: [
    { label: "新建按钮", hint: "保存连续动作", icon: "＋", type: "custom-edit", strong: true },
    { label: "观影模式", hint: "全屏 + 播放", icon: "▶", type: "macro", targetId: "macro-cinema" },
    { label: "找片模式", hint: "地址栏", icon: "◎", type: "macro", targetId: "macro-find-video" },
  ],
  system: [
    { label: "睡前关机", hint: "30 分钟", icon: "30", type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？", strong: true },
    { label: "取消定时", hint: "shutdown /a", icon: "×", type: "system", action: "shutdown_cancel" },
    { label: "定时重启", hint: "30 分钟", icon: "↻", type: "system", action: "restart_schedule_1800", confirm: "确认 30 分钟后自动重启？" },
    { label: "屏幕关闭", hint: "显示器电源", icon: "▭", type: "system", action: "display_off" },
    { label: "锁屏", hint: "立即执行", icon: "⌘", type: "system", action: "lock" },
  ],
  settings: [
    { label: "测试播放键", hint: "Media", icon: "▶", type: "media", action: "play_pause" },
    { label: "测试后退", hint: "Alt + ←", icon: "←", type: "shortcut", action: "browser_back" },
    { label: "显示桌面", hint: "Win + D", icon: "⌂", type: "shortcut", action: "desktop" },
  ],
};

// Cast control actions reused by the macro action library.
const CAST_ACTION_GROUPS = { cast: SMART_ACTIONS.cast };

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
    { id: "all", label: "全部", hint: "播放 / 进度 / 网站", actions: [...MEDIA_ACTIONS, ...VIDEO_SITE_ACTIONS] },
    { id: "playback", label: "播放", hint: "播放暂停 / 上下首", actions: MEDIA_ACTIONS.slice(0, 3) },
    { id: "seek", label: "进度", hint: "快进 / 快退 / 全屏", actions: [MEDIA_ACTIONS[3], MEDIA_ACTIONS[4], MEDIA_ACTIONS[8]] },
    { id: "volume", label: "音量", hint: "音量与静音", actions: MEDIA_ACTIONS.slice(5, 8) },
    { id: "site", label: "网站", hint: "弹幕 / 网页全屏 / 上下集", actions: VIDEO_SITE_ACTIONS },
  ],
  cast: [
    { id: "all", label: "全部", hint: "发起 + 播控", type: "cast-all" },
    { id: "start", label: "发起", hint: "粘贴视频 / 网页链接", type: "cast-start" },
    { id: "control", label: "播控", hint: "播放 / 进度 / 全屏", type: "cast-control" },
    { id: "compatibility", label: "兼容", hint: "DLNA / DIAL / SSDP", type: "cast-compat" },
  ],
  files: [
    { id: "all", label: "传输", hint: "上传到电脑 / 下载到手机", type: "files-all" },
  ],
  launch: [
    { id: "all", label: "全部", hint: "TV Mode + 直接打开", type: "launch-all" },
    { id: "tv", label: "TV Mode", hint: "打开并尝试全屏", type: "tv" },
    { id: "launcher", label: "启动器", hint: "直接打开目标", type: "launcher" },
  ],
  custom: [
    { id: "all", label: "全部", hint: "运行已保存的按钮", type: "custom-all" },
    { id: "compose", label: "编辑", hint: "组合多个动作", type: "custom-edit" },
  ],
  system: [
    { id: "all", label: "全部", hint: "定时 / 显示 / 电源", type: "system-all", actions: SYSTEM_ACTIONS },
    { id: "timer", label: "定时", hint: "关机 / 重启 / 取消", type: "timer", actions: SYSTEM_ACTIONS.slice(1, 6) },
    { id: "display", label: "显示器", hint: "识别 / 移屏 / 模式", type: "display", actions: SYSTEM_ACTIONS.slice(6, 19) },
    { id: "wake", label: "唤醒", hint: "Wake-on-LAN", type: "wake", actions: [] },
    { id: "power", label: "电源", hint: "锁屏 / 睡眠 / 重启 / 关机", actions: [SYSTEM_ACTIONS[0], ...SYSTEM_ACTIONS.slice(19)] },
  ],
  settings: [
    { id: "hosts", label: "主机", hint: "历史 / 发现", type: "settings-hosts" },
    { id: "transfer", label: "迁移", hint: "Host 备份", type: "settings-transfer" },
    { id: "profiles", label: "成员", hint: "本机配置档", type: "settings-profiles" },
    { id: "dock", label: "场景", hint: "快捷场景动作", type: "settings-dock" },
    { id: "quick", label: "快捷", hint: "视频遥控条", type: "settings-quick" },
    { id: "voice", label: "语音", hint: "短指令", type: "settings-voice" },
    { id: "accessibility", label: "辅助", hint: "防息屏 / 大字", type: "settings-accessibility" },
    { id: "pointer", label: "指针", hint: "移动与滚动速度", type: "settings-pointer" },
    { id: "gesture", label: "手势", hint: "点击 / 三指 / 左手", type: "settings-gesture" },
    { id: "pairing", label: "配对", hint: "控制模式与清除", type: "settings-pairing" },
  ],
};

document.addEventListener("DOMContentLoaded", () => {
  importTransferredHosts();
  cacheUI();
  bindStaticEvents();
  installInteractionGuards();
  syncAuthCookie();
  hydratePairCode();
  applyRouteFromURL();
  renderStaticPanels();
  applyPreferences();
  void syncScreenWakeLock({ silent: true });
  syncViewportMode();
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
  state.castPollTimer = window.setInterval(() => {
    if (!document.hidden && castStatusNeedsPolling()) {
      refreshCastStatus(true);
    }
  }, CAST_STATUS_POLL_MS);
});

function applyRouteFromURL() {
  const url = new URL(window.location.href);
  const sharedCast = extractSharedCastPayload(url);
  const panel = url.searchParams.get("panel");
  if (panel && ACTION_GROUPS[panel]) {
    state.activeTab = panel;
    localStorage.setItem(STORAGE_KEYS.activeTab, panel);
  }

  const mode = url.searchParams.get("mode");
  if (mode === "touch" || mode === "button" || mode === "air") {
    state.controlMode = mode;
    localStorage.setItem(STORAGE_KEYS.controlMode, mode);
  }

  const groupId = url.searchParams.get("group");
  if (groupId && getGroupsForTab(state.activeTab).some((group) => group.id === groupId)) {
    state.activeSubcategories = { ...state.activeSubcategories, [state.activeTab]: groupId };
    localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
  }

  if (sharedCast.url) {
    state.activeTab = "cast";
    state.activeSubcategories = { ...state.activeSubcategories, cast: "start" };
    localStorage.setItem(STORAGE_KEYS.activeTab, "cast");
    localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
    ui.castUrlInput.value = sharedCast.url;
    ui.castTitleInput.value = sharedCast.title;
    // Queue the shared link so it auto-casts once the device is paired and in
    // control. Until then the input stays pre-filled as a manual fallback.
    state.pendingSharedCast = { url: sharedCast.url, title: sharedCast.title };
    removeSharedCastParams(url);
    showToast("已填入分享链接，正在自动投屏…");
  }

  const sharedFile = String(url.searchParams.get("sharedFile") || "").trim();
  const sharedFiles = String(url.searchParams.get("sharedFiles") || "")
    .split(",")
    .map((value) => value.trim())
    .filter(Boolean);
  const shareError = String(url.searchParams.get("shareError") || "").trim();
  if (sharedFile || sharedFiles.length || shareError) {
    state.activeTab = "files";
    state.activeSubcategories = { ...state.activeSubcategories, files: "all" };
    localStorage.setItem(STORAGE_KEYS.activeTab, "files");
    localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
    const ids = sharedFiles.length ? sharedFiles : [sharedFile].filter(Boolean);
    if (ids.length) {
      state.pendingSharedFiles = {
        ids,
        cast: url.searchParams.get("castSharedFile") === "1",
      };
      showToast(ids.length > 1 ? `已接收 ${ids.length} 个分享文件` : "已接收分享文件");
    } else {
      showToast(shareError);
    }
    removeSharedFileParams(url);
  }
}

function syncRemoteRouteURL() {
  if (!window.history?.replaceState || !["/", "/remote"].includes(window.location.pathname)) {
    return;
  }

  const url = new URL(window.location.href);
  const tab = state.activeTab || "keyboard";
  const group = getActiveGroup(tab);
  const firstGroup = getGroupsForTab(tab)[0];
  url.searchParams.set("panel", tab);
  url.searchParams.set("mode", state.controlMode || "button");
  if (group && firstGroup && group.id !== firstGroup.id) {
    url.searchParams.set("group", group.id);
  } else {
    url.searchParams.delete("group");
  }

  const next = `${url.pathname}${url.search}${url.hash}`;
  const current = `${window.location.pathname}${window.location.search}${window.location.hash}`;
  if (next !== current) {
    window.history.replaceState({ caatvRoute: true }, "", next);
  }
}

function currentRemoteRouteURL() {
  const url = new URL("/remote", window.location.origin);
  const tab = ACTION_GROUPS[state.activeTab] ? state.activeTab : "keyboard";
  const group = getActiveGroup(tab);
  const firstGroup = getGroupsForTab(tab)[0];
  url.searchParams.set("panel", tab);
  url.searchParams.set("mode", state.controlMode || "button");
  if (group && firstGroup && group.id !== firstGroup.id) {
    url.searchParams.set("group", group.id);
  }
  return url.toString();
}

function currentRemoteRouteHint() {
  const tab = ACTION_GROUPS[state.activeTab] ? state.activeTab : "keyboard";
  const scene = SCENE_TABS.find((item) => item.tab === tab);
  const group = getActiveGroup(tab);
  return [
    scene?.label || "遥控",
    group?.label,
    controlModeLabel(state.controlMode || "button"),
  ].filter(Boolean).join(" · ");
}

function currentRouteActionTarget() {
  const tab = ACTION_GROUPS[state.activeTab] ? state.activeTab : "keyboard";
  const group = getActiveGroup(tab);
  return routeActionTarget(tab, group?.id || "", state.controlMode || "button");
}

function routeActionTarget(tab, groupId, mode) {
  return [tab, normalizeControlMode(mode), groupId]
    .map((value) => encodeURIComponent(String(value || "")))
    .join("|");
}

function parseRouteActionTarget(target) {
  const parts = String(target || "").split("|").map((part) => {
    try {
      return decodeURIComponent(part);
    } catch {
      return "";
    }
  });
  const tab = ACTION_GROUPS[parts[0]] ? parts[0] : "keyboard";
  const mode = normalizeControlMode(parts[1] || "button");
  const groups = getGroupsForTab(tab);
  const groupId = groups.some((group) => group.id === parts[2]) ? parts[2] : groups[0]?.id || "";
  return { tab, mode, groupId };
}

function routeActionMeta(target) {
  const route = parseRouteActionTarget(target);
  const scene = SCENE_TABS.find((item) => item.tab === route.tab);
  const group = getGroupsForTab(route.tab).find((item) => item.id === route.groupId);
  return {
    ...route,
    scene,
    group,
    label: group ? `${scene?.label || "遥控"}：${group.label}` : (scene?.label || "遥控入口"),
    hint: [group?.hint, controlModeLabel(route.mode)].filter(Boolean).join(" · "),
    icon: scene?.icon || "⌕",
  };
}

function extractSharedCastPayload(url) {
  const params = url.searchParams;
  const directURL = firstNonEmptyParam(params, ["cast", "castUrl", "url"]);
  const text = firstNonEmptyParam(params, ["text", "share", "body"]);
  const title = firstNonEmptyParam(params, ["title", "name"]);
  const candidate = directURL || findURLInText(text);
  if (!candidate) {
    return { url: "", title: "" };
  }
  return {
    url: candidate,
    title: title || sharedTitleFromText(text, candidate),
  };
}

function firstNonEmptyParam(params, names) {
  for (const name of names) {
    const value = String(params.get(name) || "").trim();
    if (value) {
      return value;
    }
  }
  return "";
}

function findURLInText(text) {
  const value = String(text || "").trim();
  if (!value) {
    return "";
  }
  return value.match(/https?:\/\/[^\s"'<>]+/i)?.[0] || "";
}

function sharedTitleFromText(text, sharedURL) {
  const value = String(text || "").replace(sharedURL, "").trim();
  return value.length > 80 ? value.slice(0, 80) : value;
}

function removeSharedCastParams(url) {
  ["cast", "castUrl", "url", "text", "share", "body", "title", "name"].forEach((name) => {
    url.searchParams.delete(name);
  });
  window.history.replaceState({ caatvRoute: true }, "", `${url.pathname}${url.search}${url.hash}`);
}

function removeSharedFileParams(url) {
  ["sharedFile", "sharedFiles", "castSharedFile", "shareError"].forEach((name) => {
    url.searchParams.delete(name);
  });
  window.history.replaceState({ caatvRoute: true }, "", `${url.pathname}${url.search}${url.hash}`);
}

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
  ui.pairHostsCard = document.getElementById("pairHostsCard");
  ui.pairHostList = document.getElementById("pairHostList");
  ui.pairHostDiscoveryStatus = document.getElementById("pairHostDiscoveryStatus");
  ui.pairRefreshHostDiscoveryButton = document.getElementById("pairRefreshHostDiscoveryButton");
  ui.deviceNameLabel = document.getElementById("deviceNameLabel");
  ui.controllerState = document.getElementById("controllerState");
  ui.executorNote = document.getElementById("executorNote");
  ui.lockBanner = document.getElementById("lockBanner");
  ui.sceneSuggestionCard = document.getElementById("sceneSuggestionCard");
  ui.sceneSuggestionBadge = document.getElementById("sceneSuggestionBadge");
  ui.sceneSuggestionTitle = document.getElementById("sceneSuggestionTitle");
  ui.sceneSuggestionHint = document.getElementById("sceneSuggestionHint");
  ui.sceneSuggestionButton = document.getElementById("sceneSuggestionButton");
  ui.buttonModeButton = document.getElementById("buttonModeButton");
  ui.touchModeButton = document.getElementById("touchModeButton");
  ui.airModeButton = document.getElementById("airModeButton");
  ui.modePanelButton = document.getElementById("modePanelButton");
  ui.modePanelTouch = document.getElementById("modePanelTouch");
  ui.modePanelAir = document.getElementById("modePanelAir");
  ui.simpleRemotePanel = document.getElementById("simpleRemotePanel");
  ui.simpleBackButton = document.getElementById("simpleBackButton");
  ui.simplePlayButton = document.getElementById("simplePlayButton");
  ui.simpleFullscreenButton = document.getElementById("simpleFullscreenButton");
  ui.simpleVolumeDownButton = document.getElementById("simpleVolumeDownButton");
  ui.simpleMuteButton = document.getElementById("simpleMuteButton");
  ui.simpleVolumeUpButton = document.getElementById("simpleVolumeUpButton");
  ui.touchpad = document.getElementById("touchpad");
  ui.dragState = document.getElementById("dragState");
  ui.sensitivityValue = document.getElementById("sensitivityValue");
  ui.airMouseState = document.getElementById("airMouseState");
  ui.airMouseValue = document.getElementById("airMouseValue");
  ui.airMouseHint = document.getElementById("airMouseHint");
  ui.airMousePad = document.getElementById("airMousePad");
  ui.airMouseStartButton = document.getElementById("airMouseStartButton");
  ui.airMouseCalibrateButton = document.getElementById("airMouseCalibrateButton");
  ui.airMouseStopButton = document.getElementById("airMouseStopButton");
  ui.airMouseLeftClickButton = document.getElementById("airMouseLeftClickButton");
  ui.airMouseRightClickButton = document.getElementById("airMouseRightClickButton");
  ui.airMouseDoubleClickButton = document.getElementById("airMouseDoubleClickButton");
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
  ui.mobileEntryPanel = document.getElementById("mobileEntryPanel");
  ui.mobileEntryGrid = document.getElementById("mobileEntryGrid");
  ui.mobileEntryMoreButton = document.getElementById("mobileEntryMoreButton");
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
  ui.commandRouteDockButton = document.getElementById("commandRouteDockButton");
  ui.commandRouteQuickButton = document.getElementById("commandRouteQuickButton");
  ui.quickCommandButton = document.getElementById("quickCommandButton");
  ui.commandSearchInput = document.getElementById("commandSearchInput");
  ui.commandSearchRecentHead = document.getElementById("commandSearchRecentHead");
  ui.commandSearchRecentLabel = document.getElementById("commandSearchRecentLabel");
  ui.commandSearchClearButton = document.getElementById("commandSearchClearButton");
  ui.commandSearchResults = document.getElementById("commandSearchResults");
  ui.commandSearchPanel = document.getElementById("commandSearchPanel");
  ui.commandSearchCloseButton = document.getElementById("commandSearchCloseButton");
  ui.bottomNav = document.getElementById("bottomNav");
  ui.bottomNavButtons = Array.from(document.querySelectorAll(".bottom-nav-button"));
  ui.subTabBar = document.getElementById("subTabBar");
  ui.headerSearchButton = document.getElementById("headerSearchButton");
  ui.headerAdvancedButton = document.getElementById("headerAdvancedButton");
  ui.subCategoryBar = document.getElementById("subCategoryBar");
  ui.mobileMoreButton = document.getElementById("mobileMoreButton");
  ui.mobileTabSheet = document.getElementById("mobileTabSheet");
  ui.mobileTabGrid = document.getElementById("mobileTabGrid");
  ui.mobileTabCloseButton = document.getElementById("mobileTabCloseButton");
  ui.textComposer = document.getElementById("textComposer");
  ui.keyboardGrid = document.getElementById("keyboardGrid");
  ui.readClipboardButton = document.getElementById("readClipboardButton");
  ui.openAddressButton = document.getElementById("openAddressButton");
  ui.saveSnippetButton = document.getElementById("saveSnippetButton");
  ui.snippetPanel = document.getElementById("snippetPanel");
  ui.snippetList = document.getElementById("snippetList");
  ui.snippetCount = document.getElementById("snippetCount");
  ui.browserGrid = document.getElementById("browserGrid");
  ui.mediaGrid = document.getElementById("mediaGrid");
  ui.castStartCard = document.getElementById("castStartCard");
  ui.castControlCard = document.getElementById("castControlCard");
  ui.castUrlInput = document.getElementById("castUrlInput");
  ui.castPasteButton = document.getElementById("castPasteButton");
  ui.castProbeButton = document.getElementById("castProbeButton");
  ui.castProbeStatus = document.getElementById("castProbeStatus");
  ui.castProbeCandidates = document.getElementById("castProbeCandidates");
  ui.castScopeCompatibilityButton = document.getElementById("castScopeCompatibilityButton");
  ui.castTitleInput = document.getElementById("castTitleInput");
  ui.castStartButton = document.getElementById("castStartButton");
  ui.castQueueAddButton = document.getElementById("castQueueAddButton");
  ui.castFavoriteSaveButton = document.getElementById("castFavoriteSaveButton");
  ui.castStartDisplayPanel = document.getElementById("castStartDisplayPanel");
  ui.castStartDisplayStatus = document.getElementById("castStartDisplayStatus");
  ui.castStartDisplayList = document.getElementById("castStartDisplayList");
  ui.castCompatibilityCard = document.getElementById("castCompatibilityCard");
  ui.castDiagnosticsDetails = document.getElementById("castDiagnosticsDetails");
  ui.castCompatibilityStatus = document.getElementById("castCompatibilityStatus");
  ui.castCompatibilityGrid = document.getElementById("castCompatibilityGrid");
  ui.castCompatibilityAnnounceButton = document.getElementById("castCompatibilityAnnounceButton");
  ui.castCompatibilityRefreshButton = document.getElementById("castCompatibilityRefreshButton");
  ui.castCompatibilityCopyButton = document.getElementById("castCompatibilityCopyButton");
  ui.castDiagnosticsCopyButton = document.getElementById("castDiagnosticsCopyButton");
  ui.castValidationCopyButton = document.getElementById("castValidationCopyButton");
  ui.castBrowserSourceCard = document.getElementById("castBrowserSourceCard");
  ui.castBrowserSourceTitle = document.getElementById("castBrowserSourceTitle");
  ui.castBrowserSourceMeta = document.getElementById("castBrowserSourceMeta");
  ui.castBrowserSourceList = document.getElementById("castBrowserSourceList");
  ui.castQueueCard = document.getElementById("castQueueCard");
  ui.castQueueCount = document.getElementById("castQueueCount");
  ui.castQueueClearButton = document.getElementById("castQueueClearButton");
  ui.castQueueList = document.getElementById("castQueueList");
  ui.castHistoryCard = document.getElementById("castHistoryCard");
  ui.castHistoryCount = document.getElementById("castHistoryCount");
  ui.castHistoryClearButton = document.getElementById("castHistoryClearButton");
  ui.castHistoryList = document.getElementById("castHistoryList");
  ui.castFavoritesCard = document.getElementById("castFavoritesCard");
  ui.castFavoritesCount = document.getElementById("castFavoritesCount");
  ui.castFavoritesClearButton = document.getElementById("castFavoritesClearButton");
  ui.castFavoritesList = document.getElementById("castFavoritesList");
  ui.castStatusAnnouncement = document.getElementById("castStatusAnnouncement");
  ui.bottomNavCastStatus = document.getElementById("bottomNavCastStatus");
  ui.castStatusTitle = document.getElementById("castStatusTitle");
  ui.castStatusMeta = document.getElementById("castStatusMeta");
  ui.castAdvancedControlGrid = document.getElementById("castAdvancedControlGrid");
  ui.castAdvancedControls = document.getElementById("castAdvancedControls");
  ui.castProgressPanel = document.getElementById("castProgressPanel");
  ui.castProgressRange = document.getElementById("castProgressRange");
  ui.castProgressCurrent = document.getElementById("castProgressCurrent");
  ui.castProgressDuration = document.getElementById("castProgressDuration");
  ui.castErrorText = document.getElementById("castErrorText");
  ui.castPageControlGuide = document.getElementById("castPageControlGuide");
  ui.castTouchpadButton = document.getElementById("castTouchpadButton");
  ui.castControlGrid = document.getElementById("castControlGrid");
  ui.castDisplayPanel = document.getElementById("castDisplayPanel");
  ui.castDisplayStatus = document.getElementById("castDisplayStatus");
  ui.castDisplayList = document.getElementById("castDisplayList");
  ui.castStopButton = document.getElementById("castStopButton");
  ui.fileTransferCard = document.getElementById("fileTransferCard");
  ui.fileInput = document.getElementById("fileInput");
  ui.fileFolderInput = document.getElementById("fileFolderInput");
  ui.fileFolderPickButton = document.getElementById("fileFolderPickButton");
  ui.fileUploadButton = document.getElementById("fileUploadButton");
  ui.fileUploadCastButton = document.getElementById("fileUploadCastButton");
  ui.fileUploadCommitActions = document.getElementById("fileUploadCommitActions");
  ui.fileSelectionSummary = document.getElementById("fileSelectionSummary");
  ui.fileManageDetails = document.getElementById("fileManageDetails");
  ui.fileManageTitle = document.getElementById("fileManageTitle");
  ui.fileManageSelection = document.getElementById("fileManageSelection");
  ui.fileBulkSelectionStatus = document.getElementById("fileBulkSelectionStatus");
  ui.fileBulkActions = document.getElementById("fileBulkActions");
  ui.fileLibraryTools = document.getElementById("fileLibraryTools");
  ui.fileSearchInput = document.getElementById("fileSearchInput");
  ui.fileTypeFilter = document.getElementById("fileTypeFilter");
  ui.fileFolderFilter = document.getElementById("fileFolderFilter");
  ui.fileFolderTrail = document.getElementById("fileFolderTrail");
  ui.fileFolderBrowser = document.getElementById("fileFolderBrowser");
  ui.fileSortSelect = document.getElementById("fileSortSelect");
  ui.fileList = document.getElementById("fileList");
  ui.fileStatus = document.getElementById("fileStatus");
  ui.fileSelectVisibleButton = document.getElementById("fileSelectVisibleButton");
  ui.fileClearSelectionButton = document.getElementById("fileClearSelectionButton");
  ui.fileCastSelectedButton = document.getElementById("fileCastSelectedButton");
  ui.fileQueueSelectedButton = document.getElementById("fileQueueSelectedButton");
  ui.fileFavoriteSelectedButton = document.getElementById("fileFavoriteSelectedButton");
  ui.fileCopySelectedLinksButton = document.getElementById("fileCopySelectedLinksButton");
  ui.fileMoveSelectedButton = document.getElementById("fileMoveSelectedButton");
  ui.fileDownloadSelectedButton = document.getElementById("fileDownloadSelectedButton");
  ui.fileDeleteSelectedButton = document.getElementById("fileDeleteSelectedButton");
  ui.fileClearButton = document.getElementById("fileClearButton");
  ui.systemGrid = document.getElementById("systemGrid");
  ui.shutdownScheduler = document.getElementById("shutdownScheduler");
  ui.displayManagerCard = document.getElementById("displayManagerCard");
  ui.displayList = document.getElementById("displayList");
  ui.displayStatus = document.getElementById("displayStatus");
  ui.displayCopyMapButton = document.getElementById("displayCopyMapButton");
  ui.displayIdentifyAllButton = document.getElementById("displayIdentifyAllButton");
  ui.foregroundWindowCard = document.getElementById("foregroundWindowCard");
  ui.foregroundWindowTitle = document.getElementById("foregroundWindowTitle");
  ui.foregroundWindowMeta = document.getElementById("foregroundWindowMeta");
  ui.foregroundMoveNextButton = document.getElementById("foregroundMoveNextButton");
  ui.foregroundMovePreviewButton = document.getElementById("foregroundMovePreviewButton");
  ui.foregroundRefreshButton = document.getElementById("foregroundRefreshButton");
  ui.displayTopology = document.getElementById("displayTopology");
  ui.displayMapLegend = document.getElementById("displayMapLegend");
  ui.previewImage = document.getElementById("previewImage");
  ui.previewStatus = document.getElementById("previewStatus");
  ui.previewIdentifyButton = document.getElementById("previewIdentifyButton");
  ui.previewRefreshButton = document.getElementById("previewRefreshButton");
  ui.wakeManagerCard = document.getElementById("wakeManagerCard");
  ui.wakeTargetList = document.getElementById("wakeTargetList");
  ui.wakeAdapterList = document.getElementById("wakeAdapterList");
  ui.wakeNameInput = document.getElementById("wakeNameInput");
  ui.wakeMacInput = document.getElementById("wakeMacInput");
  ui.wakeBroadcastInput = document.getElementById("wakeBroadcastInput");
  ui.wakePortInput = document.getElementById("wakePortInput");
  ui.wakeSaveButton = document.getElementById("wakeSaveButton");
  ui.shutdownMinutesInput = document.getElementById("shutdownMinutesInput");
  ui.scheduleShutdownButton = document.getElementById("scheduleShutdownButton");
  ui.scheduleRestartButton = document.getElementById("scheduleRestartButton");
  ui.cancelShutdownButton = document.getElementById("cancelShutdownButton");
  ui.shutdownStatus = document.getElementById("shutdownStatus");
  ui.shutdownStatusMini = document.getElementById("shutdownStatusMini");
  ui.sleepPresetGrid = document.getElementById("sleepPresetGrid");
  ui.sleepPresetNameInput = document.getElementById("sleepPresetNameInput");
  ui.sleepPresetMinutesInput = document.getElementById("sleepPresetMinutesInput");
  ui.sleepPresetModeSelect = document.getElementById("sleepPresetModeSelect");
  ui.sleepPresetKeepVolumeToggle = document.getElementById("sleepPresetKeepVolumeToggle");
  ui.sleepPresetSaveButton = document.getElementById("sleepPresetSaveButton");
  ui.customSleepButton = document.getElementById("customSleepButton");
  ui.launcherGrid = document.getElementById("launcherGrid");
  ui.tvGrid = document.getElementById("tvGrid");
  ui.launcherRecentCard = document.getElementById("launcherRecentCard");
  ui.launcherRecentStatus = document.getElementById("launcherRecentStatus");
  ui.launcherRecentGrid = document.getElementById("launcherRecentGrid");
  ui.launchTvColumn = document.getElementById("launchTvColumn");
  ui.launchLauncherColumn = document.getElementById("launchLauncherColumn");
  ui.launcherNewButton = document.getElementById("launcherNewButton");
  ui.launcherAdminDetails = document.getElementById("launcherAdminDetails");
  ui.launcherAdminSummaryMeta = document.getElementById("launcherAdminSummaryMeta");
  ui.launcherEditorCard = document.getElementById("launcherEditorCard");
  ui.launcherEditorTitle = document.getElementById("launcherEditorTitle");
  ui.launcherNameInput = document.getElementById("launcherNameInput");
  ui.launcherKindSelect = document.getElementById("launcherKindSelect");
  ui.launcherTargetInput = document.getElementById("launcherTargetInput");
  ui.launcherCategoryInput = document.getElementById("launcherCategoryInput");
  ui.launcherFullscreenToggle = document.getElementById("launcherFullscreenToggle");
  ui.launcherDescriptionInput = document.getElementById("launcherDescriptionInput");
  ui.launcherSaveButton = document.getElementById("launcherSaveButton");
  ui.launcherResetButton = document.getElementById("launcherResetButton");
  ui.launcherManageCard = document.getElementById("launcherManageCard");
  ui.launcherManageCount = document.getElementById("launcherManageCount");
  ui.launcherManageList = document.getElementById("launcherManageList");
  ui.macroEditorCard = document.getElementById("macroEditorCard");
  ui.macroEditorTitle = document.getElementById("macroEditorTitle");
  ui.macroResetButton = document.getElementById("macroResetButton");
  ui.macroNameInput = document.getElementById("macroNameInput");
  ui.macroIconInput = document.getElementById("macroIconInput");
  ui.macroDescriptionInput = document.getElementById("macroDescriptionInput");
  ui.macroCategorySelect = document.getElementById("macroCategorySelect");
  ui.macroStepSelect = document.getElementById("macroStepSelect");
  ui.macroAddStepButton = document.getElementById("macroAddStepButton");
  ui.macroTextStepInput = document.getElementById("macroTextStepInput");
  ui.macroAddTextStepButton = document.getElementById("macroAddTextStepButton");
  ui.macroStepPreview = document.getElementById("macroStepPreview");
  ui.macroSaveButton = document.getElementById("macroSaveButton");
  ui.macroListCard = document.getElementById("macroListCard");
  ui.macroNewButton = document.getElementById("macroNewButton");
  ui.macroGroupFilter = document.getElementById("macroGroupFilter");
  ui.macroGrid = document.getElementById("macroGrid");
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
  ui.settingsProfilesCard = document.getElementById("settingsProfilesCard");
  ui.settingsTransferCard = document.getElementById("settingsTransferCard");
  ui.localProfileStatus = document.getElementById("localProfileStatus");
  ui.localProfileNameInput = document.getElementById("localProfileNameInput");
  ui.localProfileSaveButton = document.getElementById("localProfileSaveButton");
  ui.localProfileExportButton = document.getElementById("localProfileExportButton");
  ui.localProfileImportPasteButton = document.getElementById("localProfileImportPasteButton");
  ui.localProfileImportInput = document.getElementById("localProfileImportInput");
  ui.localProfileImportButton = document.getElementById("localProfileImportButton");
  ui.localProfileImportClearButton = document.getElementById("localProfileImportClearButton");
  ui.hostConfigTransferDetails = document.getElementById("hostConfigTransferDetails");
  ui.hostConfigExportButton = document.getElementById("hostConfigExportButton");
  ui.hostConfigImportPasteButton = document.getElementById("hostConfigImportPasteButton");
  ui.hostConfigImportInput = document.getElementById("hostConfigImportInput");
  ui.hostConfigImportButton = document.getElementById("hostConfigImportButton");
  ui.hostConfigImportClearButton = document.getElementById("hostConfigImportClearButton");
  ui.hostConfigImportPreview = document.getElementById("hostConfigImportPreview");
  ui.localProfileList = document.getElementById("localProfileList");
  ui.settingsDockCard = document.getElementById("settingsDockCard");
  ui.thumbFlowSettingsList = document.getElementById("thumbFlowSettingsList");
  ui.resetThumbFlowsButton = document.getElementById("resetThumbFlowsButton");
  ui.settingsQuickCard = document.getElementById("settingsQuickCard");
  ui.primaryActionSettingsList = document.getElementById("primaryActionSettingsList");
  ui.resetPrimaryActionsButton = document.getElementById("resetPrimaryActionsButton");
  ui.settingsVoiceCard = document.getElementById("settingsVoiceCard");
  ui.voiceSupportState = document.getElementById("voiceSupportState");
  ui.voiceListenState = document.getElementById("voiceListenState");
  ui.voiceTranscript = document.getElementById("voiceTranscript");
  ui.voiceStartButton = document.getElementById("voiceStartButton");
  ui.voiceStopButton = document.getElementById("voiceStopButton");
  ui.settingsAccessibilityCard = document.getElementById("settingsAccessibilityCard");
  ui.largeTextToggle = document.getElementById("largeTextToggle");
  ui.highContrastToggle = document.getElementById("highContrastToggle");
  ui.simpleRemoteToggle = document.getElementById("simpleRemoteToggle");
  ui.hapticFeedbackToggle = document.getElementById("hapticFeedbackToggle");
  ui.screenWakeToggle = document.getElementById("screenWakeToggle");
  ui.screenWakeState = document.getElementById("screenWakeState");
  ui.settingsGestureCard = document.getElementById("settingsGestureCard");
  ui.settingsPairingCard = document.getElementById("settingsPairingCard");
  ui.settingsHostsCard = document.getElementById("settingsHostsCard");
  ui.hostList = document.getElementById("hostList");
  ui.hostDiscoveryStatus = document.getElementById("hostDiscoveryStatus");
  ui.refreshHostDiscoveryButton = document.getElementById("refreshHostDiscoveryButton");
  ui.currentRouteCopyButton = document.getElementById("currentRouteCopyButton");
  ui.currentRouteShareButton = document.getElementById("currentRouteShareButton");
  ui.currentRouteDockButton = document.getElementById("currentRouteDockButton");
  ui.currentRouteQuickButton = document.getElementById("currentRouteQuickButton");
  ui.clearPairingButton = document.getElementById("clearPairingButton");
  ui.toast = document.getElementById("toast");
  ui.confirmSheet = document.getElementById("confirmSheet");
  ui.confirmTitle = document.getElementById("confirmTitle");
  ui.confirmMessage = document.getElementById("confirmMessage");
  ui.confirmCancel = document.getElementById("confirmCancel");
  ui.confirmHoldButton = document.getElementById("confirmHoldButton");
  ui.confirmHoldFill = document.getElementById("confirmHoldFill");
  ui.tabButtons = Array.from(document.querySelectorAll(".tab-button[data-tab]"));
}

function bindStaticEvents() {
  ui.pairForm.addEventListener("submit", handlePairSubmit);
  ui.leftClickButton.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "left" }));
  ui.rightClickButton.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "right" }));
  ui.doubleClickButton.addEventListener("click", () => sendPointer({ type: "pointer.double_click", button: "left" }));
  ui.dragToggleButton.addEventListener("click", toggleDragLock);
  ui.buttonModeButton.addEventListener("click", () => setControlMode("button"));
  ui.touchModeButton.addEventListener("click", () => setControlMode("touch"));
  ui.airModeButton.addEventListener("click", () => setControlMode("air"));
  ui.airMouseStartButton?.addEventListener("click", enableAirMouse);
  ui.airMouseCalibrateButton?.addEventListener("click", calibrateAirMouse);
  ui.airMouseStopButton?.addEventListener("click", () => disableAirMouse(false));
  ui.airMouseLeftClickButton?.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "left" }));
  ui.airMouseRightClickButton?.addEventListener("click", () => sendPointer({ type: "pointer.click", button: "right" }));
  ui.airMouseDoubleClickButton?.addEventListener("click", () => sendPointer({ type: "pointer.double_click", button: "left" }));
  ui.simpleBackButton?.addEventListener("click", () => executeAction({ label: "返回", type: "key", key: "esc" }, ui.simpleBackButton));
  ui.simplePlayButton?.addEventListener("click", () => executeAction({ label: "播放 / 暂停", type: "media", action: "play_pause" }, ui.simplePlayButton));
  ui.simpleFullscreenButton?.addEventListener("click", () => executeAction({ label: "全屏", type: "shortcut", action: "browser_fullscreen" }, ui.simpleFullscreenButton));
  bindActionButton(ui.simpleVolumeDownButton, { label: "音量 -", type: "media", action: "volume_down" });
  ui.simpleMuteButton?.addEventListener("click", () => executeAction({ label: "静音", type: "media", action: "mute" }, ui.simpleMuteButton));
  bindActionButton(ui.simpleVolumeUpButton, { label: "音量 +", type: "media", action: "volume_up" });
  ui.sendTextButton.addEventListener("click", sendText);
  ui.readClipboardButton?.addEventListener("click", loadClipboardIntoComposer);
  ui.openAddressButton?.addEventListener("click", openComposerTextInAddressBar);
  ui.saveSnippetButton?.addEventListener("click", saveTextSnippetFromComposer);
  ui.castStartButton.addEventListener("click", startRemoteCast);
  ui.castPasteButton?.addEventListener("click", pasteCastLink);
  ui.castProbeButton?.addEventListener("click", probeCastLink);
  ui.castUrlInput?.addEventListener("input", () => resetCastProbeDraft());
  ui.castQueueAddButton?.addEventListener("click", queueRemoteCast);
  ui.castFavoriteSaveButton?.addEventListener("click", saveCastFavoriteFromInputs);
  ui.castScopeCompatibilityButton?.addEventListener("click", jumpToCastCompatibility);
  ui.castQueueClearButton?.addEventListener("click", clearCastQueue);
  ui.castHistoryClearButton?.addEventListener("click", clearCastHistory);
  ui.castFavoritesClearButton?.addEventListener("click", clearCastFavorites);
  ui.castCompatibilityAnnounceButton?.addEventListener("click", announceCastCompatibility);
  ui.castCompatibilityRefreshButton?.addEventListener("click", refreshCastCompatibility);
  ui.castCompatibilityCopyButton?.addEventListener("click", copyCastCompatibilityReport);
  ui.castDiagnosticsCopyButton?.addEventListener("click", copyDiagnosticsReport);
  ui.castValidationCopyButton?.addEventListener("click", copyValidationChecklist);
  ui.castStopButton.addEventListener("click", stopRemoteCast);
  ui.castTouchpadButton?.addEventListener("click", () => setControlMode("touch"));
  ui.castProgressRange.addEventListener("input", renderPendingCastSeek);
  ui.castProgressRange.addEventListener("change", seekRemoteCastFromRange);
  ui.fileInput?.addEventListener("change", () => {
    if (ui.fileFolderInput) {
      ui.fileFolderInput.value = "";
    }
    renderFileSelectionSummary();
  });
  ui.fileFolderInput?.addEventListener("change", () => {
    if (ui.fileInput) {
      ui.fileInput.value = "";
    }
    renderFileSelectionSummary();
  });
  ui.fileFolderPickButton?.addEventListener("click", () => ui.fileFolderInput?.click());
  ui.fileUploadButton?.addEventListener("click", () => uploadSharedFiles());
  ui.fileUploadCastButton?.addEventListener("click", () => uploadSharedFiles({ castAfterUpload: true }));
  ui.fileSelectVisibleButton?.addEventListener("click", () => selectVisibleSharedFiles());
  ui.fileClearSelectionButton?.addEventListener("click", () => clearSharedFileSelection());
  ui.fileCastSelectedButton?.addEventListener("click", () => castSelectedSharedFiles());
  ui.fileQueueSelectedButton?.addEventListener("click", () => queueSelectedSharedFiles());
  ui.fileFavoriteSelectedButton?.addEventListener("click", () => favoriteSelectedSharedFiles());
  ui.fileCopySelectedLinksButton?.addEventListener("click", () => copySelectedSharedFileLinks());
  ui.fileMoveSelectedButton?.addEventListener("click", () => moveSelectedSharedFiles());
  ui.fileDownloadSelectedButton?.addEventListener("click", () => downloadSelectedSharedFiles());
  ui.fileDeleteSelectedButton?.addEventListener("click", () => deleteSelectedSharedFiles());
  ui.fileClearButton?.addEventListener("click", () => clearSharedFiles());
  ui.fileSearchInput?.addEventListener("input", () => {
    state.fileSearchQuery = ui.fileSearchInput.value.trim();
    renderSharedFiles();
  });
  ui.fileTypeFilter?.addEventListener("change", () => {
    state.fileTypeFilter = ui.fileTypeFilter.value || "all";
    renderSharedFiles();
  });
  ui.fileFolderFilter?.addEventListener("change", () => {
    state.fileFolderFilter = ui.fileFolderFilter.value || "all";
    renderSharedFiles();
  });
  ui.fileSortSelect?.addEventListener("change", () => {
    state.fileSortOrder = ui.fileSortSelect.value || "newest";
    renderSharedFiles();
  });
  ui.sensitivityRange.addEventListener("input", handleSensitivityChange);
  ui.scrollSensitivityRange.addEventListener("input", handleScrollSensitivityChange);
  ui.leftHandToggle.addEventListener("change", handleHandToggle);
  ui.tapToClickToggle.addEventListener("change", handleTapToClickToggle);
  ui.threeFingerDragToggle.addEventListener("change", handleThreeFingerDragToggle);
  ui.naturalScrollToggle.addEventListener("change", handleNaturalScrollToggle);
  ui.largeTextToggle?.addEventListener("change", handleLargeTextToggle);
  ui.highContrastToggle?.addEventListener("change", handleHighContrastToggle);
  ui.simpleRemoteToggle?.addEventListener("change", handleSimpleRemoteToggle);
  ui.hapticFeedbackToggle?.addEventListener("change", handleHapticFeedbackToggle);
  ui.screenWakeToggle?.addEventListener("change", handleScreenWakeToggle);
  ui.scheduleShutdownButton.addEventListener("click", scheduleCustomShutdown);
  ui.scheduleRestartButton.addEventListener("click", scheduleCustomRestart);
  ui.cancelShutdownButton.addEventListener("click", cancelScheduledShutdown);
  ui.displayCopyMapButton?.addEventListener("click", () => copyDisplayMap(ui.displayCopyMapButton));
  ui.displayIdentifyAllButton?.addEventListener("click", () => identifyAllDisplays(ui.displayIdentifyAllButton));
  ui.previewIdentifyButton?.addEventListener("click", () => identifyPreviewDisplay(ui.previewIdentifyButton));
  ui.previewRefreshButton?.addEventListener("click", () => refreshScreenPreview(null, ui.previewRefreshButton));
  ui.foregroundMoveNextButton?.addEventListener("click", () => moveForegroundWindowToNextDisplay(ui.foregroundMoveNextButton));
  ui.foregroundMovePreviewButton?.addEventListener("click", () => moveForegroundWindowToPreview(ui.foregroundMovePreviewButton));
  ui.foregroundRefreshButton?.addEventListener("click", async () => {
    await refreshBootstrap(true);
    showToast("当前应用已刷新");
  });
  ui.wakeSaveButton?.addEventListener("click", saveWakeTarget);
  ui.localProfileSaveButton?.addEventListener("click", saveLocalProfile);
  ui.localProfileNameInput?.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      saveLocalProfile();
    }
  });
  ui.localProfileExportButton?.addEventListener("click", () => copyLocalProfileBackup(ui.localProfileExportButton));
  ui.localProfileImportPasteButton?.addEventListener("click", () => pasteLocalProfileBackupFromClipboard(ui.localProfileImportPasteButton));
  ui.localProfileImportButton?.addEventListener("click", () => importLocalProfileBackup(ui.localProfileImportButton));
  ui.localProfileImportClearButton?.addEventListener("click", () => {
    if (ui.localProfileImportInput) {
      ui.localProfileImportInput.value = "";
    }
    flashElement(ui.localProfileImportClearButton);
  });
  ui.hostConfigExportButton?.addEventListener("click", () => copyHostConfigBackup(ui.hostConfigExportButton));
  ui.hostConfigImportPasteButton?.addEventListener("click", () => pasteHostConfigBackupToSettings(ui.hostConfigImportPasteButton));
  ui.hostConfigImportButton?.addEventListener("click", () => importHostConfigBackupFromSettings(ui.hostConfigImportButton));
  ui.hostConfigImportClearButton?.addEventListener("click", () => {
    if (ui.hostConfigImportInput) {
      ui.hostConfigImportInput.value = "";
    }
    clearMobileHostConfigImportPreview();
    flashElement(ui.hostConfigImportClearButton);
  });
  ui.hostConfigImportInput?.addEventListener("input", () => {
    if (ui.hostConfigImportInput.value.trim()) {
      setMobileHostConfigImportPreview("待预检", "导入前会先检查可合并内容。", "pending");
    } else {
      clearMobileHostConfigImportPreview();
    }
  });
  ui.sleepPresetSaveButton?.addEventListener("click", saveSleepPreset);
  ui.sleepPresetModeSelect?.addEventListener("change", syncSleepPresetEditor);
  ui.customSleepButton.addEventListener("click", openCustomShutdown);
  ui.currentRouteCopyButton?.addEventListener("click", () => copyCurrentRemoteRoute(ui.currentRouteCopyButton));
  ui.currentRouteShareButton?.addEventListener("click", () => shareCurrentRemoteRoute(ui.currentRouteShareButton));
  ui.currentRouteDockButton?.addEventListener("click", () => pinCurrentRouteToThumbFlow(ui.currentRouteDockButton));
  ui.currentRouteQuickButton?.addEventListener("click", () => pinCurrentRouteToPrimary(ui.currentRouteQuickButton));
  ui.clearPairingButton.addEventListener("click", clearPairing);
  ui.resetThumbFlowsButton?.addEventListener("click", resetThumbFlows);
  ui.resetPrimaryActionsButton?.addEventListener("click", resetPrimaryActions);
  ui.voiceStartButton?.addEventListener("click", startVoiceControl);
  ui.voiceStopButton?.addEventListener("click", () => stopVoiceControl(false));
  ui.sceneSuggestionButton?.addEventListener("click", applySceneSuggestion);
  ui.refreshHostDiscoveryButton?.addEventListener("click", () => refreshHostDiscovery(ui.refreshHostDiscoveryButton));
  ui.pairRefreshHostDiscoveryButton?.addEventListener("click", () => refreshHostDiscovery(ui.pairRefreshHostDiscoveryButton));
  ui.smartNextButton?.addEventListener("click", cycleSmartActions);
  ui.commandDrawerClose?.addEventListener("click", closeCommandDrawer);
  ui.commandRouteDockButton?.addEventListener("click", () => pinCurrentRouteToThumbFlow(ui.commandRouteDockButton));
  ui.commandRouteQuickButton?.addEventListener("click", () => pinCurrentRouteToPrimary(ui.commandRouteQuickButton));
  ui.quickCommandButton?.addEventListener("click", openQuickCommandSearch);
  ui.mobileEntryMoreButton?.addEventListener("click", openMobileTabSheet);
  ui.mobileMoreButton?.addEventListener("click", openMobileTabSheet);
  ui.mobileTabCloseButton?.addEventListener("click", closeMobileTabSheet);
  ui.commandSearchInput?.addEventListener("input", handleCommandSearchInput);
  ui.commandSearchInput?.addEventListener("keydown", handleCommandSearchKeydown);
  ui.commandSearchPanel?.addEventListener("keydown", handleCommandSearchDialogKeydown);
  ui.commandSearchClearButton?.addEventListener("click", clearCommandHistory);
  ui.macroNewButton.addEventListener("click", () => {
    startNewMacro();
    setActiveSubcategory("custom", "compose", true);
  });
  ui.launcherResetButton?.addEventListener("click", resetLauncherDraft);
  ui.launcherSaveButton?.addEventListener("click", saveLauncherDraft);
  ui.launcherNewButton?.addEventListener("click", () => startNewLauncher({ open: true, focus: true }));
  ui.launcherKindSelect?.addEventListener("change", handleLauncherKindChange);
  ui.macroResetButton.addEventListener("click", resetMacroDraft);
  ui.macroAddStepButton.addEventListener("click", addMacroDraftStep);
  ui.macroAddTextStepButton?.addEventListener("click", addMacroTextStep);
  ui.macroTextStepInput?.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      addMacroTextStep();
    }
  });
  ui.macroSaveButton.addEventListener("click", saveMacroDraft);
  ui.commandDrawer.addEventListener("pointerup", (event) => {
    if (event.target?.dataset?.commandClose !== undefined) {
      closeCommandDrawer();
    }
  });
  ui.mobileTabSheet?.addEventListener("pointerup", (event) => {
    if (event.target?.dataset?.mobileTabClose !== undefined) {
      closeMobileTabSheet();
    }
  });
  bindConfirmSheet();
  ui.bottomNavButtons.forEach((button) => {
    button.addEventListener("click", () => setPrimaryTab(button.dataset.primary));
  });
  ui.headerSearchButton?.addEventListener("click", openQuickCommandSearch);
  ui.headerAdvancedButton?.addEventListener("click", () => setPrimaryTab("advanced"));
  ui.commandSearchCloseButton?.addEventListener("click", closeQuickCommandSearch);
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
  document.addEventListener("visibilitychange", handleVisibilityChange);
  window.addEventListener("pagehide", () => {
    cancelPointerInteractions({ releaseLocked: true });
  });
  window.addEventListener("beforeunload", () => {
    cancelPointerInteractions({ releaseLocked: true });
    disableAirMouse(true);
    stopVoiceControl(true);
    void releaseScreenWakeLock();
  });
}

function renderStaticPanels() {
  // Read the incoming panel deep-link BEFORE setControlMode runs, because
  // setControlMode -> syncRemoteRouteURL rewrites the URL from the current
  // (still-default) activeTab and would otherwise poison this read.
  const urlPanel = new URL(window.location.href).searchParams.get("panel");
  const startSub = state.pendingSharedCast
    ? "cast"
    : (state.pendingSharedFiles
      ? "files"
      : (urlPanel && ACTION_GROUPS[urlPanel] ? urlPanel : "control"));
  renderPrimaryActions();
  renderThumbFlows();
  renderSleepPresets();
  renderTextSnippets();
  renderCastQueue();
  renderCastFavorites();
  renderCastHistory();
  renderCastStartDisplayPicker();
  renderFileSelectionSummary();
  startNewLauncher();
  setControlMode(state.controlMode || "button", true);
  setPrimaryTab(primaryTabForPanel(startSub), { sub: startSub, silent: true });
}

function renderSceneGrid() {
  if (!ui.sceneGrid) {
    return;
  }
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

function renderMobileEntryPanel() {
  if (!ui.mobileEntryGrid) {
    return;
  }
  ui.mobileEntryGrid.replaceChildren(...mobileEntryItems().map(createMobileEntryButton));
}

function mobileEntryItems() {
  const items = [];
  const seen = new Set();
  const add = (item) => {
    if (!item?.id || seen.has(item.id)) {
      return;
    }
    seen.add(item.id);
    items.push(item);
  };

  const sortedTVProfiles = sortTVProfilesByLauncherUsage(state.tvProfiles || []);
  const recentTarget = recentLaunchTargets(state.launchers || [], sortedTVProfiles)[0];
  if (recentTarget?.item) {
    add(mobileLaunchEntry(recentTarget.item, recentTarget.type, true));
  } else if (sortedTVProfiles[0]) {
    add(mobileLaunchEntry(sortedTVProfiles[0], "tv", true));
  } else if (state.launchers?.[0]) {
    add(mobileLaunchEntry(state.launchers[0], "launcher", true));
  } else {
    add({
      id: "tab:launch",
      label: "启动",
      hint: "TV Mode",
      icon: "▦",
      tab: "launch",
      strong: true,
    });
  }

  add({ id: "tab:cast", label: "投屏", hint: state.cast?.active ? "正在播放" : "链接 / 文件", icon: "▣", tab: "cast" });
  add({ id: "tab:files", label: "文件", hint: "上传 / 投屏", icon: "⇪", tab: "files" });
  add(mobileControlModeEntry());
  add({ id: "search", label: "找功能", hint: "动作 / 面板", icon: "⌕", run: openQuickCommandSearch });
  add({ id: "more", label: "更多", hint: "分类 / Host", icon: "＋", run: openMobileTabSheet });
  return items.slice(0, 6);
}

function mobileLaunchEntry(item, type, strong = false) {
  const linkedLauncher = type === "tv" ? launcherByID(item.launcherId) : item;
  return {
    id: `${type}:${item.id}`,
    label: item.name || (type === "tv" ? "TV Mode" : "启动"),
    hint: type === "tv" ? "TV Mode" : launchCategoryLabel(linkedLauncher?.category || item.category),
    icon: type === "tv" ? "TV" : "▦",
    action: { type, targetId: item.id, label: item.name || (type === "tv" ? "TV Mode" : "启动") },
    strong,
  };
}

function mobileControlModeEntry() {
  const touchActive = state.controlMode === "touch";
  return {
    id: "mode:touch",
    label: touchActive ? "遥控盘" : "触控板",
    hint: touchActive ? "方向键" : "滑动鼠标",
    icon: touchActive ? "◎" : "◌",
    mode: touchActive ? "button" : "touch",
  };
}

function createMobileEntryButton(item) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "mobile-entry-button";
  if (item.strong) {
    button.classList.add("action-strong");
  }
  button.classList.toggle("is-active", item.tab === state.activeTab || (item.mode && state.controlMode === item.mode));

  const icon = document.createElement("span");
  icon.className = "mobile-entry-icon";
  icon.setAttribute("aria-hidden", "true");
  icon.textContent = item.icon;
  button.appendChild(icon);

  const title = document.createElement("strong");
  title.textContent = item.label;
  button.appendChild(title);

  const hint = document.createElement("small");
  hint.textContent = item.hint || "";
  button.appendChild(hint);

  button.addEventListener("click", () => {
    Promise.resolve(runMobileEntry(item, button)).catch((error) => {
      showToast(error?.message || "入口执行失败");
    });
  });
  return button;
}

async function runMobileEntry(item, sourceElement) {
  if (item.run) {
    item.run(sourceElement);
    return true;
  }
  if (item.mode) {
    setControlMode(item.mode);
    renderMobileEntryPanel();
    flashElement(sourceElement);
    return true;
  }
  if (item.tab) {
    setActiveTab(item.tab, { openDrawer: true });
    return true;
  }
  if (item.action) {
    return executeAction(item.action, sourceElement);
  }
  return false;
}

function renderMobileTabSheet() {
  if (!ui.mobileTabGrid) {
    return;
  }
  ui.mobileTabGrid.replaceChildren(...SCENE_TABS.map(createMobileTabButton));
  syncMobileMoreState();
}

function createMobileTabButton(scene) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "mobile-tab-entry";
  button.classList.toggle("is-active", scene.tab === state.activeTab);

  const icon = document.createElement("span");
  icon.className = "mobile-entry-icon";
  icon.setAttribute("aria-hidden", "true");
  icon.textContent = scene.icon;
  button.appendChild(icon);

  const body = document.createElement("span");
  body.className = "mobile-tab-entry-body";
  const title = document.createElement("strong");
  title.textContent = scene.label;
  body.appendChild(title);
  const hint = document.createElement("small");
  hint.textContent = scene.hint;
  body.appendChild(hint);
  button.appendChild(body);

  button.addEventListener("click", () => {
    closeMobileTabSheet();
    setActiveTab(scene.tab, { openDrawer: true });
  });
  return button;
}

function openMobileTabSheet() {
  if (!ui.mobileTabSheet) {
    return;
  }
  renderMobileTabSheet();
  ui.mobileTabSheet.classList.remove("hidden");
  ui.mobileTabSheet.setAttribute("aria-hidden", "false");
  document.body.classList.add("mobile-tab-sheet-open");
  syncMobileMoreState(true);
}

function closeMobileTabSheet() {
  if (!ui.mobileTabSheet) {
    return;
  }
  ui.mobileTabSheet.classList.add("hidden");
  ui.mobileTabSheet.setAttribute("aria-hidden", "true");
  document.body.classList.remove("mobile-tab-sheet-open");
  syncMobileMoreState(false);
}

function syncMobileMoreState(forceExpanded = null) {
  if (!ui.mobileMoreButton) {
    return;
  }
  const expanded = forceExpanded ?? (ui.mobileTabSheet ? !ui.mobileTabSheet.classList.contains("hidden") : false);
  ui.mobileMoreButton.setAttribute("aria-expanded", String(expanded));
  ui.mobileMoreButton.classList.toggle("is-active", isMobileOverflowTab(state.activeTab) || expanded);
}

function isMobileOverflowTab(tab) {
  return ["browser", "custom", "system", "settings"].includes(tab);
}

function renderThumbFlows() {
  const flows = getThumbFlows();
  ui.thumbFlowGrid.replaceChildren(...flows.map(createThumbFlowButton));
}

function createThumbFlowButton(flow) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "thumb-flow-button";
  if (flow.strong) {
    button.classList.add("action-strong");
  }
  if (flow.danger) {
    button.classList.add("action-danger");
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

  if (flow.disabled) {
    button.disabled = true;
    button.setAttribute("aria-disabled", "true");
    return button;
  }

  button.addEventListener("click", () => executeThumbFlow(flow, button));
  return button;
}

function getThumbFlows() {
  state.thumbFlowIDs = normalizeThumbFlowIDs(state.thumbFlowIDs);
  return state.thumbFlowIDs.map((id) => resolveThumbFlowTemplate(id, { placeholder: true })).filter(Boolean);
}

function normalizeThumbFlowIDs(ids) {
  const output = [];
  const seen = new Set();
  const candidates = Array.isArray(ids) && ids.length ? ids : DEFAULT_THUMB_FLOW_IDS;
  for (const id of candidates) {
    const value = String(id || "");
    if (!seen.has(value) && isThumbFlowIDAvailable(value)) {
      output.push(value);
      seen.add(value);
    }
    if (output.length >= MAX_THUMB_FLOWS) {
      break;
    }
  }
  for (const id of DEFAULT_THUMB_FLOW_IDS) {
    if (output.length >= MAX_THUMB_FLOWS) {
      break;
    }
    if (!seen.has(id)) {
      output.push(id);
      seen.add(id);
    }
  }
  return output.slice(0, MAX_THUMB_FLOWS);
}

function isThumbFlowIDAvailable(id) {
  if (THUMB_FLOW_BY_ID[id]) {
    return true;
  }
  const primaryID = parseThumbFlowActionID(id);
  return Boolean(primaryID && isPrimaryActionIDAvailable(primaryID));
}

function parseThumbFlowActionID(id) {
  const value = String(id || "");
  return value.startsWith(THUMB_FLOW_ACTION_PREFIX) ? value.slice(THUMB_FLOW_ACTION_PREFIX.length) : "";
}

function thumbFlowActionID(actionID) {
  return `${THUMB_FLOW_ACTION_PREFIX}${actionID}`;
}

function resolveThumbFlowTemplate(id, options = {}) {
  const value = String(id || "");
  if (THUMB_FLOW_BY_ID[value]) {
    return decorateThumbFlowTemplate({ ...THUMB_FLOW_BY_ID[value] });
  }
  const primaryID = parseThumbFlowActionID(value);
  if (!primaryID) {
    return null;
  }
  const action = resolvePrimaryActionTemplate(primaryID, options);
  if (!action) {
    return null;
  }
  return thumbFlowFromPrimaryAction(action, value);
}

function decorateThumbFlowTemplate(flow) {
  if (flow?.action?.type !== "cast-next") {
    return flow;
  }
  const disabled = state.castQueue.length === 0;
  return {
    ...flow,
    hint: disabled ? "队列为空" : `待播 ${state.castQueue.length} 条`,
    disabled,
  };
}

function thumbFlowFromPrimaryAction(action, id = "") {
  return {
    id: id || thumbFlowActionID(action.id),
    label: action.label,
    hint: action.hint || primaryActionTypeHint(action),
    icon: action.icon || "◆",
    strong: Boolean(action.strong),
    danger: Boolean(action.danger),
    disabled: Boolean(action.disabled),
    action,
  };
}

function primaryActionTypeHint(action) {
  if (action.type === "route") return "遥控入口";
  if (action.type === "cast-next") return "待播队列";
  if (action.type === "launcher") return "启动器";
  if (action.type === "tv") return "TV Mode";
  if (action.type === "macro") return "宏命令";
  if (action.type === "cast-favorite") return "投屏收藏";
  if (action.type === "cast-history") return "最近投屏";
  if (String(action.id || "").includes("display")) return "E 显示器";
  return "快捷动作";
}

function getPrimaryActions() {
  state.primaryActionIDs = normalizePrimaryActionIDs(state.primaryActionIDs);
  return state.primaryActionIDs.map((id) => resolvePrimaryActionTemplate(id, { placeholder: true })).filter(Boolean);
}

function renderPrimaryActions() {
  renderActionGrid(ui.primaryActionGrid, getPrimaryActions());
}

function renderPrimaryActionSurfaces() {
  renderPrimaryActions();
  renderThumbFlows();
  if (state.activeTab === "settings" && getActiveGroup("settings").type === "settings-quick") {
    renderPrimaryActionSettings();
  }
  if (state.activeTab === "settings" && getActiveGroup("settings").type === "settings-dock") {
    renderThumbFlowSettings();
  }
}

function normalizePrimaryActionIDs(ids) {
  const output = [];
  const seen = new Set();
  const candidates = Array.isArray(ids) && ids.length ? ids : DEFAULT_PRIMARY_ACTION_IDS;
  for (const id of candidates) {
    const value = String(id || "");
    if (!seen.has(value) && isPrimaryActionIDAvailable(value)) {
      output.push(value);
      seen.add(value);
    }
    if (output.length >= MAX_PRIMARY_ACTIONS) {
      break;
    }
  }
  for (const id of DEFAULT_PRIMARY_ACTION_IDS) {
    if (output.length >= MAX_PRIMARY_ACTIONS) {
      break;
    }
    if (!seen.has(id)) {
      output.push(id);
      seen.add(id);
    }
  }
  return output.slice(0, MAX_PRIMARY_ACTIONS);
}

function isPrimaryActionIDAvailable(id) {
  if (PRIMARY_ACTION_BY_ID[id]) {
    return true;
  }
  return Boolean(parsePrimaryDynamicActionID(id));
}

function parsePrimaryDynamicActionID(id) {
  const match = String(id || "").match(/^([a-z-]+):(.+)$/);
  if (!match || !PRIMARY_DYNAMIC_ACTION_PREFIXES.has(match[1])) {
    return null;
  }
  return { type: match[1], targetId: match[2] };
}

function dynamicPrimaryActionID(type, targetId) {
  return `${type}:${targetId}`;
}

function resolvePrimaryActionTemplate(id, options = {}) {
  const value = String(id || "");
  if (PRIMARY_ACTION_BY_ID[value]) {
    return decoratePrimaryActionTemplate({ ...PRIMARY_ACTION_BY_ID[value] });
  }
  const parsed = parsePrimaryDynamicActionID(value);
  if (!parsed) {
    return null;
  }
  const action = resolvePrimaryDynamicAction(parsed.type, parsed.targetId);
  if (action) {
    return action;
  }
  if (!options.placeholder) {
    return null;
  }
  return {
    id: value,
    label: primaryDynamicTypeLabel(parsed.type),
    hint: "等待同步或已删除",
    icon: "?",
    disabled: true,
  };
}

function decoratePrimaryActionTemplate(action) {
  if (action?.type !== "cast-next") {
    return action;
  }
  const disabled = state.castQueue.length === 0;
  return {
    ...action,
    hint: disabled ? "队列为空" : `待播 ${state.castQueue.length} 条`,
    disabled,
  };
}

function resolvePrimaryDynamicAction(type, targetId) {
  if (type.startsWith("display-brightness-")) {
    const level = Number(type.replace("display-brightness-", ""));
    return primaryDisplayBrightnessAction(displayByTarget(targetId), level);
  }
  switch (type) {
    case "route":
      return primaryRouteAction(targetId);
    case "launcher": {
      const launcher = launcherByID(targetId);
      return launcher ? primaryLauncherAction(launcher) : null;
    }
    case "tv": {
      const profile = state.tvProfiles.find((item) => item.id === targetId);
      return profile ? primaryTVAction(profile) : null;
    }
    case "macro": {
      const macro = state.macros.find((item) => item.id === targetId);
      return macro ? primaryMacroAction(macro) : null;
    }
    case "cast-favorite": {
      const item = state.castFavorites.find((entry) => entry.id === targetId);
      return item ? primaryCastFavoriteAction(item) : null;
    }
    case "cast-history": {
      const item = state.castHistory.find((entry) => entry.id === targetId);
      return item ? primaryCastHistoryAction(item) : null;
    }
    case "display-identify":
      return primaryDisplayIdentifyAction(displayByTarget(targetId));
    case "display-map-copy":
      return primaryDisplayMapCopyAction();
    case "display-preview":
      return primaryDisplayPreviewAction(displayByTarget(targetId));
    case "display-move":
      return primaryDisplayMoveAction(displayByTarget(targetId));
    case "display-move-next":
      return primaryDisplayMoveNextAction();
    case "display-cast-target":
      return primaryDisplayCastTargetAction(displayByTarget(targetId));
    case "display-ddc":
      return primaryDisplayDDCProbeAction(displayByTarget(targetId));
    case "display-power-off":
      return primaryDisplayPowerAction(displayByTarget(targetId), "off");
    case "display-power-sleep":
      return primaryDisplayPowerAction(displayByTarget(targetId), "sleep");
    case "display-power-on":
      return primaryDisplayPowerAction(displayByTarget(targetId), "on");
    default:
      return null;
  }
}

function primaryRouteAction(targetId) {
  const meta = routeActionMeta(targetId);
  return {
    id: dynamicPrimaryActionID("route", targetId),
    label: meta.label,
    hint: meta.hint || "遥控入口",
    icon: meta.icon,
    type: "route",
    targetId,
  };
}

function primaryLauncherAction(launcher) {
  return {
    id: dynamicPrimaryActionID("launcher", launcher.id),
    label: launcher.name || "启动入口",
    hint: `${launchKindLabel(launcher.kind)} · ${launchCategoryLabel(launcher.category)}`,
    icon: launcher.kind === "command" ? "⌘" : "↗",
    type: "launcher",
    targetId: launcher.id,
  };
}

function primaryTVAction(profile) {
  const launcher = launcherByID(profile.launcherId);
  return {
    id: dynamicPrimaryActionID("tv", profile.id),
    label: profile.name || "TV Mode",
    hint: launchTargetLabel(profile, "tv", launcher),
    icon: "TV",
    type: "tv",
    targetId: profile.id,
    strong: true,
  };
}

function primaryMacroAction(macro) {
  const category = MACRO_CATEGORY_LABELS[macro.category] || macro.category || "宏命令";
  const steps = Array.isArray(macro.steps) ? `${macro.steps.length} 步` : "自定义";
  return {
    id: dynamicPrimaryActionID("macro", macro.id),
    label: macro.name || "宏命令",
    hint: macro.description || `${category} · ${steps}`,
    icon: macro.icon || "◆",
    type: "macro",
    targetId: macro.id,
    confirm: Boolean(macro.confirm),
    lastUsedAt: macro.lastUsedAt || "",
  };
}

function primaryCastFavoriteAction(item) {
  return {
    id: dynamicPrimaryActionID("cast-favorite", item.id),
    label: castSavedItemTitle(item),
    hint: castSavedItemHint(item, "投屏收藏"),
    icon: "★",
    type: "cast-favorite",
    targetId: item.id,
  };
}

function primaryCastHistoryAction(item) {
  return {
    id: dynamicPrimaryActionID("cast-history", item.id),
    label: castSavedItemTitle(item),
    hint: castSavedItemHint(item, "最近投屏"),
    icon: "↺",
    type: "cast-history",
    targetId: item.id,
  };
}

function primaryDisplayIdentifyAction(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  return {
    id: dynamicPrimaryActionID("display-identify", target),
    label: `识别 ${displayActionLabel(display)}`,
    hint: displayPreferredName(display),
    icon: "E",
    type: "system",
    action: `display_identify_${target}`,
  };
}

function primaryDisplayMapCopyAction() {
  const disabled = Boolean(!state.displayError && sortedActiveDisplays().length === 0);
  return {
    id: dynamicPrimaryActionID("display-map-copy", "current"),
    label: "复制 E 屏映射",
    hint: disabled ? "暂无显示器信息" : "编号 / 坐标 / 投屏",
    icon: "cp",
    type: "display-map-copy",
    disabled,
  };
}

function primaryDisplayPreviewAction(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  return {
    id: dynamicPrimaryActionID("display-preview", target),
    label: `预览 ${displayActionLabel(display)}`,
    hint: displayPreferredName(display),
    icon: "▣",
    type: "display-preview",
    targetId: target,
  };
}

function primaryDisplayMoveAction(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  return {
    id: dynamicPrimaryActionID("display-move", target),
    label: `移应用 ${displayActionLabel(display)}`,
    hint: "当前前台窗口",
    icon: "⇥",
    type: "display-move",
    targetId: target,
  };
}

function primaryDisplayMoveNextAction() {
  const next = nextForegroundDisplay();
  const disabled = Boolean(state.displayError || !next || !castDisplayTarget(next));
  return {
    id: dynamicPrimaryActionID("display-move-next", "current"),
    label: "应用下一屏",
    hint: disabled ? "需要至少两个 E 屏" : `到 ${displayActionLabel(next)}`,
    icon: "⇥",
    type: "display-move-next",
    disabled,
  };
}

function primaryDisplayCastTargetAction(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  const active = target === defaultCastReceiverDisplayID();
  return {
    id: dynamicPrimaryActionID("display-cast-target", target),
    label: active ? `投屏默认 ${displayActionLabel(display)}` : `投屏到 ${displayActionLabel(display)}`,
    hint: active ? "当前默认接收屏" : "设为默认接收屏",
    icon: "▣",
    type: "cast-target",
    targetId: target,
    strong: active,
  };
}

function primaryDisplayDDCProbeAction(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  return {
    id: dynamicPrimaryActionID("display-ddc", target),
    label: `检测 ${displayActionLabel(display)}`,
    hint: "DDC/CI 亮度 / 输入源 / 电源",
    icon: "✓",
    type: "display-ddc",
    targetId: target,
  };
}

function primaryDisplayPowerAction(display, mode) {
  const target = castDisplayTarget(display);
  if (!target) {
    return null;
  }
  const off = mode === "off";
  const sleep = mode === "sleep";
  const blocked = displayDDCBlockReason(display, "power");
  const action = sleep ? `display_sleep_${target}` : `display_power_${off ? "off" : "on"}_${target}`;
  return {
    id: dynamicPrimaryActionID(sleep ? "display-power-sleep" : (off ? "display-power-off" : "display-power-on"), target),
    label: `${sleep ? "休眠" : (off ? "关闭" : "打开")} ${displayActionLabel(display)}`,
    hint: blocked || "DDC/CI 电源",
    icon: sleep ? "◌" : (off ? "▭" : "▣"),
    type: "system",
    action,
    danger: off || sleep,
    confirm: off || sleep ? displayPowerOffConfirmMessage(display, sleep ? "休眠" : "关闭") : "",
    disabled: Boolean(blocked),
  };
}

function primaryDisplayBrightnessAction(display, level) {
  const target = castDisplayTarget(display);
  if (!target || ![25, 50, 75, 100].includes(level)) {
    return null;
  }
  const blocked = displayDDCBlockReason(display, "brightness");
  return {
    id: dynamicPrimaryActionID(`display-brightness-${level}`, target),
    label: `${displayActionLabel(display)} 亮度 ${level}%`,
    hint: blocked || "DDC/CI 亮度",
    icon: String(level),
    type: "system",
    action: `display_brightness_${level}_${target}`,
    disabled: Boolean(blocked),
  };
}

function primaryDynamicTypeLabel(type) {
  if (type.startsWith("display-brightness-")) {
    return "显示器亮度";
  }
  switch (type) {
    case "route":
      return "遥控入口";
    case "launcher":
      return "启动入口";
    case "tv":
      return "TV Mode";
    case "macro":
      return "宏命令";
    case "cast-favorite":
      return "投屏收藏";
    case "cast-history":
      return "最近投屏";
    case "display-identify":
      return "识别显示器";
    case "display-map-copy":
      return "显示器映射";
    case "display-preview":
      return "预览显示器";
    case "display-move":
      return "移应用到显示器";
    case "display-move-next":
      return "应用下一屏";
    case "display-cast-target":
      return "投屏目标";
    case "display-ddc":
      return "检测 DDC/CI";
    case "display-power-off":
      return "关闭显示器";
    case "display-power-sleep":
      return "休眠显示器";
    case "display-power-on":
      return "打开显示器";
    default:
      return "动态入口";
  }
}

function persistPrimaryActions() {
  state.primaryActionIDs = normalizePrimaryActionIDs(state.primaryActionIDs);
  localStorage.setItem(STORAGE_KEYS.primaryActions, JSON.stringify(state.primaryActionIDs));
}

function persistThumbFlows() {
  state.thumbFlowIDs = normalizeThumbFlowIDs(state.thumbFlowIDs);
  localStorage.setItem(STORAGE_KEYS.thumbFlows, JSON.stringify(state.thumbFlowIDs));
}

function pinPrimaryActionID(actionID, label, sourceElement) {
  const id = String(actionID || "");
  if (!id || !isPrimaryActionIDAvailable(id)) {
    showToast("这个动作暂时不能固定");
    return false;
  }
  state.primaryActionIDs = normalizePrimaryActionIDs([id, ...state.primaryActionIDs.filter((item) => item !== id)]);
  clearActiveLocalProfile();
  persistPrimaryActions();
  renderPrimaryActionSurfaces();
  flashElement(sourceElement);
  showToast(`${label || "动作"}已放到快捷条`);
  return true;
}

function pinThumbFlowID(flowID, label, sourceElement) {
  const id = String(flowID || "");
  if (!id || !isThumbFlowIDAvailable(id)) {
    showToast("这个入口暂时不能固定");
    return false;
  }
  state.thumbFlowIDs = normalizeThumbFlowIDs([id, ...state.thumbFlowIDs.filter((item) => item !== id)]);
  clearActiveLocalProfile();
  persistThumbFlows();
  renderThumbFlows();
  if (state.activeTab === "settings" && getActiveGroup("settings").type === "settings-dock") {
    renderThumbFlowSettings();
  }
  flashElement(sourceElement);
  showToast(`${label || "入口"}已放到快捷场景`);
  return true;
}

function pinActionToThumbFlow(actionID, label, sourceElement) {
  return pinThumbFlowID(thumbFlowActionID(actionID), label, sourceElement);
}

function pinCurrentRouteToThumbFlow(sourceElement) {
  const actionID = dynamicPrimaryActionID("route", currentRouteActionTarget());
  return pinActionToThumbFlow(actionID, currentRemoteRouteHint(), sourceElement);
}

function pinCurrentRouteToPrimary(sourceElement) {
  const actionID = dynamicPrimaryActionID("route", currentRouteActionTarget());
  return pinPrimaryActionID(actionID, currentRemoteRouteHint(), sourceElement);
}

function createPinShortcutButton(target, handler) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  if (target === "dock") {
    button.textContent = "场景";
    button.title = "固定到快捷场景";
    button.ariaLabel = "固定到快捷场景";
  } else {
    button.textContent = "快捷";
    button.title = "固定到快捷操作条";
    button.ariaLabel = "固定到主屏快捷操作条";
  }
  button.addEventListener("click", () => {
    Promise.resolve(handler(button)).catch((error) => {
      showToast(error?.message || "固定失败");
    });
  });
  return button;
}

function appendActionPinButtons(container, actionID, label) {
  container.appendChild(createPinShortcutButton("dock", (button) => pinActionToThumbFlow(actionID, label, button)));
  container.appendChild(createPinShortcutButton("quick", (button) => pinPrimaryActionID(actionID, label, button)));
}

function renderActionGrid(container, actions) {
  if (!container) {
    return;
  }
  const signature = JSON.stringify(actions);
  if (ACTION_GRID_SIGNATURES.get(container) === signature && container.childElementCount === actions.length) {
    return;
  }
  container.querySelectorAll("button.is-repeatable").forEach((button) => {
    ACTION_BUTTON_INTERACTION_CANCELS.get(button)?.();
  });
  container.replaceChildren(...actions.map(createActionButton));
  ACTION_GRID_SIGNATURES.set(container, signature);
}

function createActionButton(config) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button";
  button.dataset.actionType = String(config.type || "");
  button.dataset.action = String(config.action || "");
  if (config.strong) {
    button.classList.add("action-strong");
  }
  if (config.danger) {
    button.classList.add("action-danger");
  }
  if (config.size === "hero") {
    button.classList.add("action-hero");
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

  if (config.disabled) {
    button.disabled = true;
    button.setAttribute("aria-disabled", "true");
    return button;
  }

  bindActionButton(button, config);
  return button;
}

function bindActionButton(button, config) {
  if (!button) {
    return;
  }
  if (!isRepeatableAction(config)) {
    button.addEventListener("click", () => executeAction(config, button));
    return;
  }

  button.classList.add("is-repeatable");
  let delayTimer = 0;
  let repeatTimer = 0;
  let ignoreClickUntil = 0;
  let running = false;
  let activePointerID = null;
  let touchPointerID = null;
  let touchStartX = 0;
  let touchStartY = 0;
  let touchMoved = false;
  let touchActivated = false;

  const run = () => {
    if (running) {
      return;
    }
    running = true;
    Promise.resolve(executeAction(config, button)).finally(() => {
      running = false;
    });
  };

  const clearTimers = () => {
    button.classList.remove("is-pressed");
    window.clearTimeout(delayTimer);
    window.clearInterval(repeatTimer);
    delayTimer = 0;
    repeatTimer = 0;
  };

  const resetTouchPointer = () => {
    touchPointerID = null;
    touchMoved = false;
    touchActivated = false;
  };

  const cancelInteraction = (event) => {
    if (event && activePointerID !== null && event.pointerId !== activePointerID) {
      return;
    }
    ignoreClickUntil = Date.now() + 520;
    clearTimers();
    resetTouchPointer();
    activePointerID = null;
    state.activeInteractionCancels.delete(cancelInteraction);
  };
  ACTION_BUTTON_INTERACTION_CANCELS.set(button, cancelInteraction);

  button.addEventListener("pointerdown", (event) => {
    if (event.button !== undefined && event.button !== 0) {
      return;
    }
    if (activePointerID !== null) {
      event.preventDefault();
      return;
    }
    activePointerID = event.pointerId;
    ignoreClickUntil = Date.now() + 520;
    if (event.pointerType === "touch") {
      touchPointerID = event.pointerId;
      touchStartX = event.clientX;
      touchStartY = event.clientY;
      touchMoved = false;
      touchActivated = false;
      button.classList.add("is-pressed");
      state.activeInteractionCancels.add(cancelInteraction);
      delayTimer = window.setTimeout(() => {
        if (touchMoved || touchPointerID !== event.pointerId) {
          return;
        }
        touchActivated = true;
        run();
        repeatTimer = window.setInterval(run, ACTION_REPEAT_INTERVAL_MS);
      }, TOUCH_REPEAT_INTENT_DELAY_MS);
      return;
    }
    event.preventDefault();
    button.setPointerCapture?.(event.pointerId);
    button.classList.add("is-pressed");
    state.activeInteractionCancels.add(cancelInteraction);
    run();
    delayTimer = window.setTimeout(() => {
      run();
      repeatTimer = window.setInterval(run, ACTION_REPEAT_INTERVAL_MS);
    }, ACTION_REPEAT_DELAY_MS);
  });

  button.addEventListener("pointermove", (event) => {
    if (event.pointerId !== touchPointerID || touchMoved) {
      return;
    }
    if (Math.hypot(event.clientX - touchStartX, event.clientY - touchStartY) >= TOUCH_POINTER_ACTIVATION_PX) {
      touchMoved = true;
      cancelInteraction();
    }
  });
  button.addEventListener("pointerup", (event) => {
    if (event.pointerId !== activePointerID) {
      return;
    }
    event.preventDefault();
    ignoreClickUntil = Date.now() + 320;
    if (event.pointerId === touchPointerID) {
      const shouldRun = !touchMoved && !touchActivated;
      cancelInteraction(event);
      if (shouldRun) {
        run();
      }
      return;
    }
    cancelInteraction(event);
  });
  button.addEventListener("pointercancel", cancelInteraction);
  button.addEventListener("lostpointercapture", cancelInteraction);
  button.addEventListener("pointerleave", (event) => {
    if (event.pointerId === touchPointerID) {
      touchMoved = true;
    }
    cancelInteraction(event);
  });
  button.addEventListener("click", (event) => {
    if (Date.now() < ignoreClickUntil) {
      event.preventDefault();
      return;
    }
    run();
  });
}

function isRepeatableAction(config) {
  if (!config || config.confirm || config.danger) {
    return false;
  }
  if (config.type === "key") {
    return ACTION_REPEAT_KEYS.has(config.key);
  }
  if (config.type === "media") {
    return ACTION_REPEAT_MEDIA.has(config.action);
  }
  if (config.type === "shortcut") {
    return ACTION_REPEAT_SHORTCUTS.has(config.action);
  }
  if (config.type === "cast-control") {
    return ACTION_REPEAT_CAST.has(config.action);
  }
  return false;
}

function getGroupsForTab(tab) {
  return ACTION_GROUPS[tab] || ACTION_GROUPS.keyboard;
}

function getActiveGroup(tab) {
  const groups = getGroupsForTab(tab);
  const saved = state.activeSubcategories[tab];
  return groups.find((group) => group.id === saved) || (tab === "cast" ? groups.find((group) => group.id === "start") : null) || groups[0];
}

function setActiveSubcategory(tab, groupId, keepDrawerOpen = false) {
  const group = getGroupsForTab(tab).find((item) => item.id === groupId);
  if (!group) {
    return;
  }
  state.activeSubcategories = { ...state.activeSubcategories, [tab]: groupId };
  localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
  renderCommandPanel();
  syncRemoteRouteURL();
  if (keepDrawerOpen) {
    openCommandDrawer();
  }
}

function renderSubCategoryBar(tab) {
  const groups = getGroupsForTab(tab);
  if (groups.length <= 1) {
    ui.subCategoryBar.replaceChildren();
    ui.subCategoryBar.classList.add("hidden");
    return;
  }
  ui.subCategoryBar.classList.remove("hidden");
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
  if (state.activeTab === "control") {
    return;
  }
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
  renderFilesPanel(tab, group);
  renderLaunchPanel(tab, group);
  renderCustomPanel(tab, group);
  renderSystemPanel(tab, group);
  renderSettingsPanel(tab, group);
  renderCommandSearchResults();
}

function openQuickCommandSearch() {
  if (!ui.commandSearchPanel) {
    return;
  }
  const wasHidden = ui.commandSearchPanel.classList.contains("hidden");
  if (wasHidden) {
    state.commandSearchReturnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    setCommandSearchBackgroundInert(true);
  }
  ui.commandSearchPanel.classList.remove("hidden");
  ui.commandSearchPanel.setAttribute("aria-hidden", "false");
  document.body.classList.add("command-search-open");
  renderCommandSearchResults();
  window.requestAnimationFrame(() => {
    ui.commandSearchInput?.focus({ preventScroll: true });
    ui.commandSearchInput?.select();
  });
}

function closeQuickCommandSearch() {
  if (!ui.commandSearchPanel) {
    return;
  }
  const wasOpen = !ui.commandSearchPanel.classList.contains("hidden");
  ui.commandSearchPanel.classList.add("hidden");
  ui.commandSearchPanel.setAttribute("aria-hidden", "true");
  document.body.classList.remove("command-search-open");
  setCommandSearchBackgroundInert(false);
  const returnFocus = state.commandSearchReturnFocus;
  state.commandSearchReturnFocus = null;
  if (wasOpen && returnFocus?.isConnected && !returnFocus.disabled) {
    returnFocus.focus({ preventScroll: true });
  }
}

function setCommandSearchBackgroundInert(inert) {
  if (!ui.commandSearchPanel?.parentElement) {
    return;
  }
  if (inert) {
    if (state.commandSearchInertRecords.length) {
      return;
    }
    state.commandSearchInertRecords = Array.from(ui.commandSearchPanel.parentElement.children)
      .filter((element) => element !== ui.commandSearchPanel)
      .map((element) => ({ element, inertAttribute: element.getAttribute("inert") }));
    state.commandSearchInertRecords.forEach(({ element }) => element.setAttribute("inert", ""));
    return;
  }
  state.commandSearchInertRecords.forEach(({ element, inertAttribute }) => {
    if (!element?.isConnected) {
      return;
    }
    if (inertAttribute === null) {
      element.removeAttribute("inert");
    } else {
      element.setAttribute("inert", inertAttribute);
    }
  });
  state.commandSearchInertRecords = [];
}

function commandSearchFocusableElements() {
  if (!ui.commandSearchPanel) {
    return [];
  }
  const selector = [
    "button:not([disabled])",
    "a[href]",
    "input:not([disabled])",
    "select:not([disabled])",
    "textarea:not([disabled])",
    "[tabindex]:not([tabindex='-1'])",
  ].join(",");
  return Array.from(ui.commandSearchPanel.querySelectorAll(selector)).filter((element) => {
    const style = window.getComputedStyle(element);
    return !element.closest(".hidden") && style.display !== "none" && style.visibility !== "hidden" && element.getClientRects().length > 0;
  });
}

function handleCommandSearchDialogKeydown(event) {
  if (event.key === "Escape") {
    event.preventDefault();
    event.stopPropagation();
    closeQuickCommandSearch();
    return;
  }
  if (event.key !== "Tab") {
    return;
  }
  const focusable = commandSearchFocusableElements();
  if (!focusable.length) {
    event.preventDefault();
    return;
  }
  const currentIndex = focusable.indexOf(document.activeElement);
  const nextIndex = event.shiftKey
    ? (currentIndex <= 0 ? focusable.length - 1 : currentIndex - 1)
    : (currentIndex < 0 || currentIndex === focusable.length - 1 ? 0 : currentIndex + 1);
  event.preventDefault();
  focusable[nextIndex].focus({ preventScroll: true });
}

function handleCommandSearchInput(event) {
  state.commandSearchQuery = event.target.value || "";
  renderCommandSearchResults();
}

function handleCommandSearchKeydown(event) {
  if (event.key === "Enter") {
    const first = state.commandSearchResults[0];
    if (!first) {
      return;
    }
    event.preventDefault();
    executeCommandSearchResult(first, null);
  }
}

function clearCommandSearch() {
  state.commandSearchQuery = "";
  if (ui.commandSearchInput) {
    ui.commandSearchInput.value = "";
  }
  renderCommandSearchResults();
}

function renderCommandSearchResults() {
  if (!ui.commandSearchInput || !ui.commandSearchResults) {
    return;
  }
  const query = ui.commandSearchInput.value || state.commandSearchQuery || "";
  state.commandSearchQuery = query;
  const normalized = normalizeCommandSearchText(query);
  if (!normalized) {
    const recent = commandHistoryItems();
    state.commandSearchResults = recent;
    ui.commandSearchRecentHead?.classList.toggle("hidden", !recent.length);
    if (ui.commandSearchRecentLabel) {
      ui.commandSearchRecentLabel.textContent = "最近指令";
    }
    ui.commandSearchClearButton?.classList.toggle("hidden", !recent.length);
    ui.commandSearchResults.classList.toggle("hidden", !recent.length);
    ui.commandSearchResults.replaceChildren(...recent.map(createCommandSearchResultButton));
    return;
  }

  const results = findCommandSearchResults(query).slice(0, 16);
  state.commandSearchResults = results;
  ui.commandSearchRecentHead?.classList.toggle("hidden", !results.length);
  if (ui.commandSearchRecentLabel) {
    ui.commandSearchRecentLabel.textContent = "搜索结果";
  }
  ui.commandSearchClearButton?.classList.add("hidden");
  ui.commandSearchResults.classList.remove("hidden");
  if (!results.length) {
    ui.commandSearchRecentHead?.classList.add("hidden");
    const empty = document.createElement("div");
    empty.className = "command-search-empty";
    empty.textContent = "没有匹配的功能";
    ui.commandSearchResults.replaceChildren(empty);
    return;
  }
  ui.commandSearchResults.replaceChildren(...results.map(createCommandSearchResultButton));
}

function createCommandSearchResultButton(item, index) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "command-result-button";
  button.classList.toggle("is-primary", index === 0);
  button.setAttribute("role", "option");
  button.setAttribute("aria-selected", String(index === 0));

  const icon = document.createElement("span");
  icon.className = "command-result-icon";
  icon.setAttribute("aria-hidden", "true");
  icon.textContent = item.icon || "⌕";
  button.appendChild(icon);

  const main = document.createElement("span");
  main.className = "command-result-main";
  const title = document.createElement("strong");
  title.textContent = item.label;
  main.appendChild(title);
  const hint = document.createElement("span");
  hint.textContent = item.hint || item.category || "快速指令";
  main.appendChild(hint);
  button.appendChild(main);

  const kind = document.createElement("span");
  kind.className = "command-result-kind";
  kind.textContent = item.category || "";
  button.appendChild(kind);

  button.addEventListener("click", () => executeCommandSearchResult(item, button));
  return button;
}

async function executeCommandSearchResult(item, sourceElement) {
  if (!item?.run) {
    return false;
  }
  if (sourceElement) {
    sourceElement.disabled = true;
  }
  try {
    const ok = await item.run(sourceElement || ui.commandSearchInput);
    if (ok !== false) {
      rememberCommandHistory(item);
      clearCommandSearch();
      closeQuickCommandSearch();
    }
    return ok !== false;
  } finally {
    if (sourceElement) {
      sourceElement.disabled = false;
    }
  }
}

function commandHistoryItems() {
  const itemsByID = new Map(buildCommandSearchItems().map((item) => [item.id, item]));
  return state.commandHistory
    .map((entry) => itemsByID.get(entry.id))
    .filter(Boolean)
    .slice(0, MAX_COMMAND_HISTORY);
}

function rememberCommandHistory(item) {
  if (!item?.id) {
    return;
  }
  const entry = {
    id: item.id,
    label: item.label || "",
    hint: item.hint || "",
    icon: item.icon || "",
    category: item.category || "",
    usedAt: new Date().toISOString(),
  };
  state.commandHistory = normalizeCommandHistory([entry, ...state.commandHistory.filter((existing) => existing.id !== item.id)]);
  persistCommandHistory();
}

function clearCommandHistory() {
  state.commandHistory = [];
  persistCommandHistory();
  renderCommandSearchResults();
  showToast("最近指令已清空");
}

function persistCommandHistory() {
  localStorage.setItem(STORAGE_KEYS.commandHistory, JSON.stringify(state.commandHistory));
}

function normalizeCommandHistory(entries) {
  const output = [];
  const seen = new Set();
  for (const entry of entries || []) {
    const id = String(entry?.id || "").trim();
    if (!id || seen.has(id)) {
      continue;
    }
    seen.add(id);
    output.push({
      id,
      label: String(entry?.label || "").slice(0, 80),
      hint: String(entry?.hint || "").slice(0, 120),
      icon: String(entry?.icon || "").slice(0, 8),
      category: String(entry?.category || "").slice(0, 32),
      usedAt: normalizeTime(entry?.usedAt) || new Date().toISOString(),
    });
    if (output.length >= MAX_COMMAND_HISTORY) {
      break;
    }
  }
  return output;
}

function findCommandSearchResults(query) {
  return buildCommandSearchItems()
    .map((item, index) => ({ item, index, score: scoreCommandSearchItem(item, query) }))
    .filter((entry) => entry.score >= 0)
    .sort((a, b) => a.score - b.score || a.index - b.index)
    .map((entry) => entry.item);
}

function wakeTargetSearchTitle(target) {
  return target?.name || target?.mac || "未命名目标";
}

function wakeTargetSearchHint(target) {
  return `${target?.mac || "-"} · ${target?.broadcast || defaultWakeBroadcast()}:${target?.port || 9}`;
}

function wakeTargetSearchKeywords(target, extra = []) {
  return [
    "Wake-on-LAN",
    "WOL",
    "唤醒",
    "开机",
    target?.name,
    target?.mac,
    target?.broadcast,
    target?.port,
    ...extra,
  ];
}

function wakeAdapterSearchTitle(adapter) {
  return adapter?.name || adapter?.mac || "本机网卡";
}

function wakeAdapterSearchHint(adapter) {
  return `${adapter?.mac || "-"} · ${adapter?.broadcast || defaultWakeBroadcast()}`;
}

function wakeAdapterSearchKeywords(adapter, extra = []) {
  return [
    "Wake-on-LAN",
    "WOL",
    "唤醒",
    "开机",
    "网卡",
    adapter?.name,
    adapter?.mac,
    adapter?.address,
    adapter?.broadcast,
    ...extra,
  ];
}

function fileSearchTitle(file) {
  return file?.name || file?.id || "未命名文件";
}

function fileSearchHint(file) {
  return [
    formatFileSize(file?.size || 0),
    formatFileTime(file?.uploadedAt),
    file?.uploadedBy || "",
  ].filter(Boolean).join(" · ");
}

function fileSearchKeywords(file, extra = []) {
  return [
    "文件",
    "传输",
    fileCastable(file) ? "可投屏" : "",
    file?.name,
    file?.relativePath,
    file?.contentType,
    file?.uploadedBy,
    file?.id,
    ...extra,
  ];
}

function localProfileSearchTitle(profile) {
  return profile?.name || "未命名配置";
}

function localProfileSearchHint(profile) {
  return describeLocalProfile(profile);
}

function localProfileSearchKeywords(profile, extra = []) {
  const settings = profile?.settings || {};
  return [
    "成员",
    "配置档",
    "个人",
    "设置",
    "手势",
    "灵敏度",
    profile?.name,
    describeLocalProfile(profile),
    settings.controlMode,
    settings.leftHanded ? "左手" : "右手",
    settings.simpleRemote ? "极简" : "",
    settings.largeText ? "大字" : "",
    settings.highContrast ? "高对比" : "",
    settings.keepScreenAwake ? "常亮" : "",
    ...extra,
  ];
}

function buildCommandSearchItems() {
  const items = [];
  const seen = new Set();
  const add = (item) => {
    const id = item.id || `${item.category}:${item.label}:${item.hint}`;
    if (seen.has(id)) {
      return;
    }
    seen.add(id);
    items.push(item);
  };

  SCENE_TABS.forEach((scene) => {
    add({
      id: `tab:${scene.tab}`,
      label: `打开${scene.label}`,
      hint: scene.hint,
      icon: scene.icon,
      category: "面板",
      keywords: [scene.label, scene.hint, scene.tab],
      run: () => {
        setActiveTab(scene.tab, { openDrawer: true });
        return true;
      },
    });
    getGroupsForTab(scene.tab).forEach((group) => {
      add({
        id: `group:${scene.tab}:${group.id}`,
        label: `${scene.label}：${group.label}`,
        hint: group.hint,
        icon: scene.icon,
        category: "分组",
        keywords: [scene.label, group.label, group.hint, scene.tab, group.id],
        run: () => {
          setActiveTab(scene.tab, { openDrawer: true, silent: true });
          setActiveSubcategory(scene.tab, group.id, true);
          return true;
        },
      });
    });
  });

  [
    { label: "切到遥控盘", hint: "方向键 + OK", icon: "◎", mode: "button" },
    { label: "切到触控板", hint: "滑动鼠标", icon: "◌", mode: "touch" },
    { label: "切到空鼠", hint: "动作传感器", icon: "⌁", mode: "air" },
  ].forEach((mode) => add({
    id: `mode:${mode.mode}`,
    label: mode.label,
    hint: mode.hint,
    icon: mode.icon,
    category: "控制模式",
    keywords: [mode.label, mode.hint, mode.mode],
    run: () => {
      setControlMode(mode.mode);
      return true;
    },
  }));

  [
    {
      id: "route:copy-current",
      label: "复制当前遥控入口",
      hint: currentRemoteRouteHint(),
      icon: "cp",
      keywords: ["复制", "当前", "遥控", "入口", "链接", "深链接", "面板", "分组", "panel", "mode", "group"],
      run: (source) => copyCurrentRemoteRoute(source),
    },
    {
      id: "route:share-current",
      label: "分享当前遥控入口",
      hint: currentRemoteRouteHint(),
      icon: "↗",
      keywords: ["分享", "当前", "遥控", "入口", "链接", "深链接", "面板", "分组", "panel", "mode", "group"],
      run: (source) => shareCurrentRemoteRoute(source),
    },
    {
      id: "route:pin-dock-current",
      label: "当前入口放到快捷场景",
      hint: currentRemoteRouteHint(),
      icon: "＋",
      keywords: ["固定", "当前", "遥控", "入口", "首屏", "Flow Dock", "dock", "面板", "分组"],
      run: (source) => pinCurrentRouteToThumbFlow(source),
    },
    {
      id: "route:pin-quick-current",
      label: "当前入口放到快捷",
      hint: currentRemoteRouteHint(),
      icon: "＋",
      keywords: ["固定", "当前", "遥控", "入口", "快捷", "快捷操作条", "主屏", "3x3", "面板", "分组"],
      run: (source) => pinCurrentRouteToPrimary(source),
    },
  ].forEach((item) => add({
    ...item,
    category: "遥控入口",
  }));

  ROUTINES.forEach((routine) => add({
    id: `routine:${routine.id}`,
    label: routine.label,
    hint: routine.hint,
    icon: routine.icon,
    category: "场景",
    keywords: [routine.label, routine.hint, routine.id],
    run: (source) => executeRoutine(routine, source),
  }));

  add({
    id: "display:foreground:next",
    label: "当前应用下一屏",
    hint: "前台窗口",
    icon: "↔",
    category: "显示器",
    keywords: ["当前应用", "前台窗口", "下一屏", "显示器", "移屏", "E屏"],
    run: (source) => moveForegroundWindowToNextDisplay(source),
  });

  add({
    id: "display:identify:all",
    label: "识别全部 E 屏",
    hint: "同时标出 E1 / E2",
    icon: "E",
    category: "显示器",
    keywords: ["识别全部", "所有显示器", "E屏", "E1", "E2", "显示器", "编号"],
    run: (source) => identifyAllDisplays(source),
  });
  add({
    id: "display:map:copy",
    label: "复制 E 屏映射",
    hint: "编号 / 坐标 / 当前应用",
    icon: "cp",
    category: "显示器",
    keywords: ["复制", "显示器", "映射", "E屏", "E1", "E2", "编号", "坐标", "当前应用", "投屏目标"],
    run: (source) => copyDisplayMap(source),
  });

  state.sleepPresets.forEach((preset) => add({
    id: `sleep:${preset.id}`,
    label: preset.label || sleepPresetTitle(preset),
    hint: sleepPresetHint(preset),
    icon: preset.mode === "screen" ? "▭" : (preset.mode === "bedtime" ? "☾" : String(preset.minutes || "睡")),
    category: "睡前方案",
    keywords: [preset.label, preset.mode, preset.minutes, sleepPresetHint(preset), "睡前", "临睡", "定时", "关屏"],
    run: (source) => runSleepPreset(preset, source),
  }));

  state.wakeTargets.forEach((target) => {
    add({
      id: `wake:send:${target.id}`,
      label: `唤醒 ${wakeTargetSearchTitle(target)}`,
      hint: wakeTargetSearchHint(target),
      icon: "W",
      category: "Wake-on-LAN",
      keywords: wakeTargetSearchKeywords(target),
      run: (source) => sendWakeTarget(target, source),
    });
  });

  state.wakeAdapters.forEach((adapter, index) => {
    const identity = adapter.mac || adapter.name || String(index);
    add({
      id: `wake-adapter:save:${identity}`,
      label: `保存本机唤醒 ${wakeAdapterSearchTitle(adapter)}`,
      hint: wakeAdapterSearchHint(adapter),
      icon: "W",
      category: "Wake-on-LAN",
      keywords: wakeAdapterSearchKeywords(adapter, ["保存", "目标"]),
      run: (source) => saveWakeTargetFromAdapter(adapter, source),
    });
    add({
      id: `wake-adapter:copy:${identity}`,
      label: `复制唤醒信息 ${wakeAdapterSearchTitle(adapter)}`,
      hint: wakeAdapterSearchHint(adapter),
      icon: "W",
      category: "Wake-on-LAN",
      keywords: wakeAdapterSearchKeywords(adapter, ["复制", "信息"]),
      run: (source) => copyWakeAdapterInfo(adapter, source),
    });
  });

  addActionSearchItems(add, "键盘", KEYBOARD_ACTIONS);
  addActionSearchItems(add, "浏览器", BROWSER_ACTIONS);
  addActionSearchItems(add, "视频", [...MEDIA_ACTIONS, ...VIDEO_SITE_ACTIONS]);
  addActionSearchItems(add, "系统", SYSTEM_ACTIONS);
  addActionSearchItems(add, "投屏", castActionsForStatus(state.cast));
  addActionSearchItems(add, "常用", [...SMART_ACTIONS.keyboard, ...SMART_ACTIONS.launch, ...SMART_ACTIONS.system]);

  [
    {
      id: "cast-compat:jump",
      label: "查看投屏兼容状态",
      hint: "DLNA / DIAL / SSDP",
      icon: "DL",
      keywords: ["投屏", "兼容", "DLNA", "DIAL", "SSDP", "电视搜不到", "发现", "排障"],
      run: () => {
        setActiveTab("cast", { openDrawer: true, silent: true });
        setActiveSubcategory("cast", "compatibility", true);
        jumpToCastCompatibility();
        return true;
      },
    },
    {
      id: "cast-compat:refresh",
      label: "刷新投屏兼容状态",
      hint: "重新读取 DLNA / DIAL 状态",
      icon: "↻",
      keywords: ["投屏", "兼容", "刷新", "DLNA", "DIAL", "SSDP", "排障"],
      run: () => refreshCastCompatibility(),
    },
    {
      id: "cast-compat:announce",
      label: "重发电视发现公告",
      hint: "SSDP alive",
      icon: "↗",
      keywords: ["投屏", "兼容", "重发", "发现", "公告", "SSDP", "alive", "电视搜不到", "DLNA", "DIAL"],
      run: () => announceCastCompatibility(),
    },
    {
      id: "cast-compat:copy",
      label: "复制投屏兼容摘要",
      hint: "SSDP / DLNA / DIAL",
      icon: "cp",
      keywords: ["投屏", "兼容", "复制", "摘要", "报告", "SSDP", "DLNA", "DIAL", "排障"],
      run: () => copyCastCompatibilityReport(),
    },
    {
      id: "cast-compat:diagnostics",
      label: "复制现场诊断报告",
      hint: "显示器 / DDC / 投屏 / WOL",
      icon: "rp",
      keywords: ["诊断", "报告", "现场", "排障", "投屏", "显示器", "DDC", "WOL", "DLNA", "DIAL"],
      run: () => copyDiagnosticsReport(),
    },
    {
      id: "cast-compat:validation",
      label: "复制 Windows 验收清单",
      hint: "桌面壳 / E 屏 / DDC / 投屏",
      icon: "ck",
      keywords: ["验收", "清单", "Windows", "真机", "桌面壳", "Tauri", "显示器", "E屏", "DDC", "投屏", "WOL"],
      run: () => copyValidationChecklist(),
    },
  ].forEach((item) => add({
    ...item,
    category: "投屏排障",
  }));

  add({
    id: "host-config:open-transfer",
    label: "打开 Host 备份 / 迁移",
    hint: "设置页迁移分组",
    icon: "in",
    category: "主机配置",
    keywords: ["Host", "主机", "配置", "备份", "迁移", "导入", "导出", "设置", "预检"],
    run: () => openHostConfigTransferFromCommand({ focusImport: true }),
  });
  add({
    id: "host-config:backup",
    label: "复制 Host 配置备份",
    hint: "启动器 / 宏 / WOL / 收藏",
    icon: "cp",
    category: "主机配置",
    keywords: ["Host", "主机", "配置", "备份", "导出", "复制", "启动器", "宏命令", "WOL", "投屏收藏", "显示器备注"],
    run: () => copyHostConfigBackup(),
  });
  add({
    id: "host-config:import",
    label: "导入 Host 配置备份",
    hint: "从剪贴板预检合并",
    icon: "in",
    category: "主机配置",
    keywords: ["Host", "主机", "配置", "备份", "导入", "粘贴", "恢复", "迁移", "启动器", "宏命令", "WOL", "投屏收藏", "显示器备注"],
    run: (source) => importHostConfigBackupFromClipboard(source),
  });

  normalizeCastProbeCandidates(state.castProbeCandidates).forEach((item) => {
    const title = castCommandCandidateTitle(item);
    add({
      id: `cast-probe:play:${item.url}`,
      label: `投屏解析候选 ${title}`,
      hint: castCommandCandidateHint(item, "链接解析"),
      icon: "▶",
      category: "链接解析",
      keywords: castCommandCandidateKeywords(item, ["解析", "候选", "投屏"]),
      run: () => startCastPayload(castProbeCandidatePayload(item), { toastMessage: "已投屏候选源" }),
    });
    add({
      id: `cast-probe:queue:${item.url}`,
      label: `解析候选加入待播 ${title}`,
      hint: castCommandCandidateHint(item, "链接解析"),
      icon: "＋",
      category: "链接解析",
      keywords: castCommandCandidateKeywords(item, ["解析", "候选", "待播", "队列"]),
      run: () => queueCastPayload(castProbeCandidatePayload(item), "已加入候选源"),
    });
    add({
      id: `cast-probe:favorite:${item.url}`,
      label: `收藏解析候选 ${title}`,
      hint: castCommandCandidateHint(item, "链接解析"),
      icon: "★",
      category: "链接解析",
      keywords: castCommandCandidateKeywords(item, ["解析", "候选", "收藏"]),
      run: () => saveCastFavoritePayload(castProbeCandidatePayload(item), "已收藏候选源"),
    });
  });

  const browserSourceURL = normalizeCastInputURL(state.browserSource?.url);
  if (browserSourceURL) {
    browserCastSourceItems(state.browserSource, browserSourceURL).forEach((item) => {
      const title = castCommandCandidateTitle(item);
      add({
        id: `cast-browser:play:${item.url}`,
        label: `投屏浏览器 ${title}`,
        hint: castCommandCandidateHint(item, state.browserSource?.source || "桌面浏览器"),
        icon: item.mode === "page" ? "↗" : "▶",
        category: "桌面浏览器",
        keywords: castCommandCandidateKeywords(item, ["浏览器", "候选", "投屏", state.browserSource?.title, state.browserSource?.source]),
        run: () => startCastPayload(browserCastPayload(item, state.browserSource), { toastMessage: "已投屏浏览器候选" }),
      });
      add({
        id: `cast-browser:queue:${item.url}`,
        label: `浏览器候选加入待播 ${title}`,
        hint: castCommandCandidateHint(item, state.browserSource?.source || "桌面浏览器"),
        icon: "＋",
        category: "桌面浏览器",
        keywords: castCommandCandidateKeywords(item, ["浏览器", "候选", "待播", "队列", state.browserSource?.title, state.browserSource?.source]),
        run: () => queueCastPayload(browserCastPayload(item, state.browserSource), "已加入浏览器候选"),
      });
      add({
        id: `cast-browser:favorite:${item.url}`,
        label: `收藏浏览器候选 ${title}`,
        hint: castCommandCandidateHint(item, state.browserSource?.source || "桌面浏览器"),
        icon: "★",
        category: "桌面浏览器",
        keywords: castCommandCandidateKeywords(item, ["浏览器", "候选", "收藏", state.browserSource?.title, state.browserSource?.source]),
        run: () => saveCastFavoritePayload(browserCastPayload(item, state.browserSource), "已收藏浏览器候选"),
      });
    });
  }

  state.castFavorites.forEach((item) => {
    const title = castSavedItemTitle(item);
    add({
      id: `cast-favorite:play:${item.id || item.url}`,
      label: `投屏收藏 ${title}`,
      hint: castSavedItemHint(item, "投屏收藏"),
      icon: "★",
      category: "投屏收藏",
      keywords: castSavedItemKeywords(item, ["收藏", "常用", "投屏"]),
      run: () => startCastPayload(castFavoritePayload(item), { toastMessage: "已投屏收藏内容" }),
    });
    add({
      id: `cast-favorite:queue:${item.id || item.url}`,
      label: `收藏加入待播 ${title}`,
      hint: castSavedItemHint(item, "投屏收藏"),
      icon: "＋",
      category: "投屏收藏",
      keywords: castSavedItemKeywords(item, ["收藏", "待播", "队列"]),
      run: () => queueCastPayload(castFavoritePayload(item), "已加入收藏投屏"),
    });
  });

  state.castHistory.forEach((item) => {
    const title = castSavedItemTitle(item);
    add({
      id: `cast-history:play:${item.id || item.url}`,
      label: `重投 ${title}`,
      hint: castSavedItemHint(item, "最近投屏"),
      icon: "↺",
      category: "最近投屏",
      keywords: castSavedItemKeywords(item, ["最近", "重投", "投屏"]),
      run: () => startCastPayload(castHistoryPayload(item), { toastMessage: "已重投最近内容" }),
    });
    add({
      id: `cast-history:queue:${item.id || item.url}`,
      label: `最近加入待播 ${title}`,
      hint: castSavedItemHint(item, "最近投屏"),
      icon: "＋",
      category: "最近投屏",
      keywords: castSavedItemKeywords(item, ["最近", "待播", "队列"]),
      run: () => queueCastPayload(castHistoryPayload(item), "已加入最近投屏"),
    });
    add({
      id: `cast-history:favorite:${item.id || item.url}`,
      label: `收藏最近 ${title}`,
      hint: castSavedItemHint(item, "最近投屏"),
      icon: "★",
      category: "最近投屏",
      keywords: castSavedItemKeywords(item, ["最近", "收藏", "常用"]),
      run: () => saveCastFavoritePayload(castHistoryPayload(item), "已收藏最近投屏"),
    });
  });

  state.castQueue.forEach((item, index) => {
    const title = castSavedItemTitle(item);
    add({
      id: `cast-queue:play:${item.id || item.url}`,
      label: `播放待播 ${title}`,
      hint: castSavedItemHint(item, index === 0 ? "下一条" : `第 ${index + 1} 条`),
      icon: "▶",
      category: "待播队列",
      keywords: castSavedItemKeywords(item, ["待播", "队列", index === 0 ? "下一条" : `第 ${index + 1} 条`]),
      run: () => playQueuedCast(item),
    });
  });

  state.files.forEach((file) => {
    const title = fileSearchTitle(file);
    if (fileCastable(file)) {
      add({
        id: `file:cast:${file.id}`,
        label: `投屏文件 ${title}`,
        hint: fileSearchHint(file),
        icon: fileIcon(file),
        category: "文件",
        keywords: fileSearchKeywords(file, ["投屏", "本地媒体", "视频", "音频"]),
        run: () => castSharedFile(file, { toastMessage: "已投屏文件" }),
      });
      add({
        id: `file:queue:${file.id}`,
        label: `文件加入待播 ${title}`,
        hint: fileSearchHint(file),
        icon: "＋",
        category: "文件",
        keywords: fileSearchKeywords(file, ["待播", "队列", "本地媒体", "视频", "音频"]),
        run: () => queueSharedFile(file, { toastMessage: "已把文件加入待播" }),
      });
      add({
        id: `file:favorite:${file.id}`,
        label: `${fileIsFavorited(file) ? "已收藏" : "收藏"}文件 ${title}`,
        hint: fileSearchHint(file),
        icon: "★",
        category: "文件",
        keywords: fileSearchKeywords(file, ["收藏", "常用", "本地媒体", "媒体库", "视频", "音频"]),
        run: () => favoriteSharedFile(file, { toastMessage: "已收藏本地媒体" }),
      });
    }
    add({
      id: `file:rename:${file.id}`,
      label: `重命名文件 ${title}`,
      hint: fileSearchHint(file),
      icon: "rn",
      category: "文件",
      keywords: fileSearchKeywords(file, ["重命名", "改名", "文件", "传输"]),
      run: () => openSharedFileRename(file),
    });
    add({
      id: `file:download:${file.id}`,
      label: `下载文件 ${title}`,
      hint: fileSearchHint(file),
      icon: "⇩",
      category: "文件",
      keywords: fileSearchKeywords(file, ["下载", "文件", "传输"]),
      run: (source) => downloadSharedFile(file, source),
    });
    add({
      id: `file:copy-link:${file.id}`,
      label: `复制文件下载链接 ${title}`,
      hint: fileSearchHint(file),
      icon: "⧉",
      category: "文件",
      keywords: fileSearchKeywords(file, ["复制", "链接", "下载链接", "文件", "传输"]),
      run: (source) => copySharedFileDownloadLink(file, source),
    });
  });
  if (state.files.length) {
    add({
      id: "file:clear",
      label: "清空上传文件",
      hint: `${state.files.length} 个文件`,
      icon: "×",
      category: "文件",
      keywords: ["清空", "删除全部", "文件", "传输", "上传文件"],
      run: () => clearSharedFiles(),
    });
  }

  add({
    id: "profile:save-current",
    label: "保存当前成员配置",
    hint: "手势 / Dock / 睡前方案",
    icon: "人",
    category: "成员配置",
    keywords: ["成员", "配置档", "保存", "当前", "手势", "Dock", "睡前方案", "个人设置"],
    run: () => openLocalProfileSettingsFromCommand(),
  });
  add({
    id: "profile:export-backup",
    label: "复制成员配置备份",
    hint: "换手机 / 迁移",
    icon: "cp",
    category: "成员配置",
    keywords: ["成员", "配置档", "备份", "导出", "复制", "迁移", "换手机", "个人设置"],
    run: (source) => copyLocalProfileBackup(source),
  });
  add({
    id: "profile:import-backup",
    label: "导入成员配置备份",
    hint: "粘贴 CAATV 配置",
    icon: "⇪",
    category: "成员配置",
    keywords: ["成员", "配置档", "备份", "导入", "粘贴", "迁移", "换手机", "个人设置"],
    run: () => openLocalProfileSettingsFromCommand({ focusImport: true }),
  });

  state.localProfiles.forEach((profile) => {
    const title = localProfileSearchTitle(profile);
    add({
      id: `profile:apply:${profile.id}`,
      label: `启用成员 ${title}`,
      hint: localProfileSearchHint(profile),
      icon: profile.id === state.activeLocalProfileId ? "✓" : "人",
      category: "成员配置",
      keywords: localProfileSearchKeywords(profile, ["启用", "切换", "应用"]),
      run: () => {
        applyLocalProfile(profile);
        return true;
      },
    });
  });

  add({
    id: "launcher:new",
    label: "新增启动入口",
    hint: "网页 / 本地命令 / TV Mode",
    icon: "＋",
    category: "启动器",
    keywords: ["启动器", "启动入口", "新增", "保存", "网页", "本地命令", "TV Mode", "快捷启动"],
    run: () => openLauncherEditorFromCommand(),
  });

  state.tvProfiles.forEach((profile) => {
    const launcher = launcherByID(profile.launcherId);
    add({
      id: `tv:${profile.id}`,
      label: `启动 ${profile.name || "TV Mode"}`,
      hint: launchTargetLabel(profile, "tv", launcher),
      icon: "▦",
      category: "TV Mode",
      keywords: [profile.name, profile.description, launcher?.name, launcher?.target, "tv mode", "全屏"],
      run: (source) => executeAction({ type: "tv", targetId: profile.id, label: profile.name || "TV Mode" }, source),
    });
  });

  state.launchers.forEach((launcher) => add({
    id: `launcher:${launcher.id}`,
    label: `打开 ${launcher.name || "启动器"}`,
    hint: launchTargetLabel(launcher, "launcher", launcher),
    icon: launcher.kind === "command" ? "⌘" : "↗",
    category: "启动器",
    keywords: [launcher.name, launcher.target, launcher.category, launcher.kind, launcher.description],
    run: (source) => executeAction({ type: "launcher", targetId: launcher.id, label: launcher.name || "启动器" }, source),
  }));

  state.textSnippets.forEach((snippet) => {
    add({
      id: `snippet:send:${snippet.id}`,
      label: `发送 ${snippet.label || snippetLabel(snippet.text)}`,
      hint: snippet.text,
      icon: "txt",
      category: "文本片段",
      keywords: [snippet.label, snippet.text, "文本", "片段", "输入"],
      run: (source) => executeAction({ type: "text", text: snippet.text, label: snippet.label || "文本片段" }, source),
    });
    add({
      id: `snippet:address:${snippet.id}`,
      label: `地址栏打开 ${snippet.label || snippetLabel(snippet.text)}`,
      hint: snippet.text,
      icon: "◎",
      category: "文本片段",
      keywords: [snippet.label, snippet.text, "地址栏", "打开", "搜索"],
      run: () => sendTextSnippet(snippet, true),
    });
  });

  state.macros.forEach((macro) => add({
    id: `macro:${macro.id}`,
    label: macro.name || "自定义按钮",
    hint: macro.description || `${macro.steps?.length || 0} 个步骤`,
    icon: macro.icon || "◇",
    category: macro.builtin ? "内置按钮" : `自定 · ${macroCategoryLabel(macro.category)}`,
    keywords: [macro.name, macro.description, macro.icon, macro.id, macro.category, macroCategoryLabel(macro.category)],
    run: (source) => executeMacro(macro, source),
  }));

  state.displays.forEach((display) => {
    buildDisplayCommandSearchItems(display).forEach(add);
  });

  return items;
}

function openLauncherEditorFromCommand() {
  setActiveTab("launch", { openDrawer: true, silent: true });
  setActiveSubcategory("launch", "all", true);
  startNewLauncher({ open: true, focus: true });
  return true;
}

function openLocalProfileSettingsFromCommand(options = {}) {
  setActiveTab("settings", { openDrawer: true, silent: true });
  setActiveSubcategory("settings", "profiles", true);
  window.requestAnimationFrame(() => {
    ui.settingsProfilesCard?.scrollIntoView({ behavior: "smooth", block: "start" });
    if (options.focusImport) {
      ui.localProfileImportInput?.focus({ preventScroll: true });
    } else {
      ui.localProfileNameInput?.focus({ preventScroll: true });
    }
  });
  return true;
}

function openHostConfigTransferFromCommand(options = {}) {
  setActiveTab("settings", { openDrawer: true, silent: true });
  setActiveSubcategory("settings", "transfer", true);
  window.requestAnimationFrame(() => {
    if (ui.hostConfigTransferDetails) {
      ui.hostConfigTransferDetails.open = true;
    }
    ui.settingsTransferCard?.scrollIntoView({ behavior: "smooth", block: "start" });
    if (options.focusImport) {
      ui.hostConfigImportInput?.focus({ preventScroll: true });
    }
  });
  return true;
}

function addActionSearchItems(add, category, actions) {
  actions.forEach((action) => {
    if (!action?.type || action.type === "macro") {
      return;
    }
    const identity = action.action || action.key || action.targetId || action.label;
    add({
      id: `action:${action.type}:${identity}`,
      label: action.label,
      hint: action.hint,
      icon: action.icon,
      category,
      keywords: [action.label, action.hint, action.action, action.key, action.type],
      run: (source) => executeAction(action, source),
    });
  });
}

function buildDisplayCommandSearchItems(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return [];
  }
  const code = displayCode(display);
  const label = displayActionLabel(display);
  const name = displayPreferredName(display);
  const keywords = [code, label, name, display.alias, displayMeta(display), display.deviceName, display.monitorId, display.adapter];
  const systemItem = (id, title, hint, action, icon = code) => ({
    id: `display:${id}:${target}`,
    label: `${label} ${title}`,
    hint,
    icon,
    category: "显示器",
    keywords: [...keywords, title, hint, action],
    run: (source) => executeAction({ type: "system", label: `${label} ${title}`, action }, source),
  });
  const ddcItem = (id, title, hint, action, feature, icon = code) => ({
    id: `display:${id}:${target}`,
    label: `${label} ${title}`,
    hint,
    icon,
    category: "显示器",
    keywords: [...keywords, title, hint, action, "DDC/CI"],
    run: (source) => executeDisplayDDCAction(display, feature, `${label} ${title}`, action, source, displayActionOptions(action, display)),
  });
  const items = [
    systemItem("identify", "识别", name, `display_identify_${target}`),
    {
      id: `display:move:${target}`,
      label: `${label} 移当前应用`,
      hint: "当前窗口",
      icon: code,
      category: "显示器",
      keywords: [...keywords, "移当前应用", "当前窗口", `window_move_display_${target}`],
      run: (source) => moveForegroundWindowToDisplay(display, source, `${label} 移当前应用`),
    },
    {
      id: `display:ddc:${target}`,
      label: `${label} 检测 DDC`,
      hint: "亮度 / 输入源 / 电源兼容",
      icon: "✓",
      category: "显示器",
      keywords: [...keywords, "DDC", "DDC/CI", "检测", "自检", "亮度", "输入源", "对比度", "音量", "电源"],
      run: (source) => {
        probeDisplayCapabilities(display, source);
        return true;
      },
    },
    {
      id: `display:preview:${target}`,
      label: `${label} 刷新预览`,
      hint: name,
      icon: "▣",
      category: "显示器",
      keywords: [...keywords, "预览", "截图", "刷新"],
      run: (source) => {
        setActiveTab("system", { openDrawer: true, silent: true });
        setActiveSubcategory("system", "display", true);
        refreshScreenPreview(display, source);
        return true;
      },
    },
    {
      id: `display:cast:${target}`,
      label: `${label} 设为投屏目标`,
      hint: name,
      icon: "▣",
      category: "显示器",
      keywords: [...keywords, "投屏", "接收显示器", "默认"],
      run: (source) => {
        rememberCastReceiverDisplay(target);
        flashElement(source);
        showToast(`后续投屏默认到 ${label}`);
        return true;
      },
    },
  ];
  [25, 50, 75, 100].forEach((level) => {
    items.push(ddcItem(`brightness-${level}`, `亮度 ${level}%`, "DDC/CI", `display_brightness_${level}_${target}`, "brightness", String(level)));
  });
  DISPLAY_CONTRAST_LEVELS.forEach((level) => {
    items.push(ddcItem(`contrast-${level}`, `对比度 ${level}`, "DDC/CI", `display_contrast_${level}_${target}`, "contrast", "C"));
  });
  DISPLAY_VOLUME_LEVELS.forEach((level) => {
    items.push(ddcItem(`volume-${level}`, `音量 ${level}`, "DDC/CI", `display_volume_${level}_${target}`, "volume", "V"));
  });
  DISPLAY_INPUT_ACTIONS.forEach((source) => {
    items.push(ddcItem(`input-${source.value}`, `切到 ${source.label}`, "DDC/CI 输入源", `display_input_${source.value}_${target}`, "inputSource", "IN"));
  });
  items.push(ddcItem("power-off", "关闭屏", "DDC/CI", `display_power_off_${target}`, "power", "▭"));
  items.push(ddcItem("power-sleep", "休眠屏", "DDC/CI", `display_sleep_${target}`, "power", "◌"));
  items.push(ddcItem("power-on", "打开屏", "DDC/CI", `display_power_on_${target}`, "power", "▣"));
  return items;
}

function scoreCommandSearchItem(item, query) {
  const normalizedQuery = normalizeCommandSearchText(query);
  const terms = String(query || "")
    .trim()
    .split(/\s+/)
    .map(normalizeCommandSearchText)
    .filter(Boolean);
  if (!normalizedQuery || !terms.length) {
    return -1;
  }
  const label = normalizeCommandSearchText(item.label);
  const category = normalizeCommandSearchText(item.category);
  const hint = normalizeCommandSearchText(item.hint);
  const haystack = normalizeCommandSearchText([item.label, item.hint, item.category, ...(item.keywords || [])].join(" "));
  if (!terms.every((term) => haystack.includes(term))) {
    return -1;
  }
  if (label === normalizedQuery) {
    return 0;
  }
  if (label.startsWith(normalizedQuery)) {
    return 1;
  }
  if (label.includes(normalizedQuery)) {
    return 2;
  }
  if (category.includes(normalizedQuery)) {
    return 3;
  }
  if (hint.includes(normalizedQuery)) {
    return 4;
  }
  return 6;
}

function normalizeCommandSearchText(value) {
  return String(value || "")
    .toLowerCase()
    .replace(/[\s，。！？、,.!?;；:："'“”‘’()\[\]{}<>《》·/_-]+/g, "");
}

function renderKeyboardPanel(tab, group) {
  if (tab !== "keyboard") {
    return;
  }
  const showTextTools = group.type === "text" || group.type === "all";
  ui.textComposer.classList.toggle("hidden", !showTextTools);
  ui.snippetPanel.classList.toggle("hidden", !showTextTools);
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
  ui.castStartCard.classList.toggle("hidden", group.type !== "cast-start" && group.type !== "cast-all");
  renderCastProbeCandidates();
  ui.castQueueCard?.classList.remove("hidden");
  ui.castFavoritesCard?.classList.remove("hidden");
  ui.castHistoryCard?.classList.remove("hidden");
  renderBrowserCastSource();
  renderCastQueue();
  renderCastFavorites();
  renderCastHistory();
  ui.castControlCard.classList.toggle("hidden", group.type !== "cast-control" && group.type !== "cast-all");
  if (group.type === "cast-compat" && ui.castDiagnosticsDetails) {
    ui.castDiagnosticsDetails.open = true;
  }
  renderRemoteCast(state.cast);
}

function renderFilesPanel(tab, group) {
  const isFiles = tab === "files";
  ui.fileTransferCard?.classList.toggle("hidden", !isFiles);
  if (!isFiles) {
    return;
  }
  renderFileSelectionSummary();
  renderSharedFiles();
}

function renderLaunchPanel(tab, group) {
  const isLaunch = tab === "launch";
  const showAll = group.type === "launch-all";
  ui.launchTvColumn?.classList.toggle("hidden", !(isLaunch && (showAll || group.type === "tv")));
  ui.launchLauncherColumn?.classList.toggle("hidden", !(isLaunch && (showAll || group.type === "launcher")));
  if (!isLaunch) {
    return;
  }
  renderLaunchers(state.launchers, state.tvProfiles, false);
}

function renderCustomPanel(tab, group) {
  const isCustom = tab === "custom";
  const isEditor = group.type === "custom-edit";
  ui.macroEditorCard?.classList.toggle("hidden", !(isCustom && isEditor));
  ui.macroListCard?.classList.toggle("hidden", !isCustom);
  if (!isCustom) {
    return;
  }
  renderMacroActionSelect();
  renderMacroDraft();
  renderMacros(state.macros);
}

function renderSystemPanel(tab, group) {
  if (tab !== "system") {
    return;
  }
  ui.shutdownScheduler.classList.toggle("hidden", group.type !== "timer" && group.type !== "system-all");
  ui.displayManagerCard.classList.toggle("hidden", group.type !== "display" && group.type !== "system-all");
  ui.wakeManagerCard?.classList.toggle("hidden", group.type !== "wake" && group.type !== "system-all");
  renderDisplayList(state.displays, state.displayError);
  renderCastStartDisplayPicker();
  renderWakeManager();
  renderActionGrid(ui.systemGrid, group.actions || []);
}

function renderSettingsPanel(tab, group) {
  const isSettings = tab === "settings";
  ui.settingsHostsCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-hosts"));
  ui.settingsProfilesCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-profiles"));
  ui.settingsTransferCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-transfer"));
  ui.settingsDockCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-dock"));
  ui.settingsQuickCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-quick"));
  ui.settingsVoiceCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-voice"));
  ui.settingsAccessibilityCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-accessibility"));
  ui.settingsPointerCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-pointer"));
  ui.settingsGestureCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-gesture"));
  ui.settingsPairingCard?.classList.toggle("hidden", !(isSettings && group.type === "settings-pairing"));
  if (isSettings && group.type === "settings-hosts") {
    renderHostLists();
  }
  if (isSettings && group.type === "settings-profiles") {
    renderLocalProfiles();
  }
  if (isSettings && group.type === "settings-dock") {
    renderThumbFlowSettings();
  }
  if (isSettings && group.type === "settings-quick") {
    renderPrimaryActionSettings();
  }
  if (isSettings && group.type === "settings-voice") {
    syncVoiceUI();
  }
  if (isSettings && group.type === "settings-accessibility") {
    syncAccessibilityUI();
  }
}

function renderThumbFlowSettings() {
  if (!ui.thumbFlowSettingsList) {
    return;
  }
  state.thumbFlowIDs = normalizeThumbFlowIDs(state.thumbFlowIDs);
  const candidateGroups = thumbFlowCandidateGroups();
  const candidateIDs = new Set(candidateGroups.flatMap((group) => group.items.map((item) => item.id)));
  ui.thumbFlowSettingsList.replaceChildren(...state.thumbFlowIDs.map((id, index) => {
    const row = document.createElement("label");
    row.className = "thumb-flow-setting-row";

    const slot = document.createElement("span");
    slot.textContent = `位置 ${index + 1}`;

    const select = document.createElement("select");
    const selectedFlow = resolveThumbFlowTemplate(id, { placeholder: true });
    if (selectedFlow && !candidateIDs.has(id)) {
      const option = document.createElement("option");
      option.value = id;
      option.textContent = `${selectedFlow.label} · ${selectedFlow.hint}`;
      select.appendChild(option);
    }
    candidateGroups.forEach((group) => {
      const optgroup = document.createElement("optgroup");
      optgroup.label = group.label;
      group.items.forEach((flow) => {
        const option = document.createElement("option");
        option.value = flow.id;
        option.textContent = `${flow.label} · ${flow.hint}`;
        optgroup.appendChild(option);
      });
      select.appendChild(optgroup);
    });
    select.value = id;
    select.addEventListener("change", () => {
      state.thumbFlowIDs[index] = select.value;
      clearActiveLocalProfile();
      persistThumbFlows();
      renderThumbFlows();
      renderThumbFlowSettings();
      showToast("Flow Dock 已更新");
    });

    row.append(slot, select);
    return row;
  }));
}

function thumbFlowCandidateGroups() {
  const seen = new Set();
  const group = (label, items) => {
    const unique = [];
    for (const item of items) {
      if (!item?.id || seen.has(item.id)) {
        continue;
      }
      seen.add(item.id);
      unique.push(item);
    }
    return unique.length ? { label, items: unique } : null;
  };
  const fromActions = (actions) => actions.filter(Boolean).map((action) => thumbFlowFromPrimaryAction(action));
  return [
    group("固定入口", THUMB_FLOW_TEMPLATES.map((flow) => ({ ...flow }))),
    group("当前入口", [thumbFlowFromPrimaryAction(primaryRouteAction(currentRouteActionTarget()))]),
    group("最近推荐", fromActions(recentPrimaryActionCandidates())),
    group("E 显示器", fromActions(primaryDisplayCandidateActions())),
    group("TV Mode", fromActions(sortTVProfilesByLauncherUsage(state.tvProfiles || []).map(primaryTVAction))),
    group("启动器", fromActions(launcherShortcutItems(state.launchers || []).map(primaryLauncherAction))),
    group("宏命令", fromActions(primaryMacroCandidates())),
    group("投屏收藏", fromActions(primaryCastFavoriteCandidates())),
    group("最近投屏", fromActions(primaryCastHistoryCandidates())),
  ].filter(Boolean);
}

function resetThumbFlows() {
  state.thumbFlowIDs = [...DEFAULT_THUMB_FLOW_IDS];
  clearActiveLocalProfile();
  persistThumbFlows();
  renderThumbFlows();
  renderThumbFlowSettings();
  showToast("Flow Dock 已恢复默认");
}

function renderPrimaryActionSettings() {
  if (!ui.primaryActionSettingsList) {
    return;
  }
  state.primaryActionIDs = normalizePrimaryActionIDs(state.primaryActionIDs);
  const candidateGroups = primaryActionCandidateGroups();
  const candidateIDs = new Set(candidateGroups.flatMap((group) => group.items.map((item) => item.id)));
  ui.primaryActionSettingsList.replaceChildren(...state.primaryActionIDs.map((id, index) => {
    const row = document.createElement("label");
    row.className = "primary-action-setting-row";

    const slot = document.createElement("span");
    slot.textContent = `按钮 ${index + 1}`;

    const select = document.createElement("select");
    const selectedAction = resolvePrimaryActionTemplate(id, { placeholder: true });
    if (selectedAction && !candidateIDs.has(id)) {
      const option = document.createElement("option");
      option.value = id;
      option.textContent = `${selectedAction.label} · ${selectedAction.hint}`;
      select.appendChild(option);
    }
    candidateGroups.forEach((group) => {
      const optgroup = document.createElement("optgroup");
      optgroup.label = group.label;
      group.items.forEach((action) => {
        const option = document.createElement("option");
        option.value = action.id;
        option.textContent = `${action.label} · ${action.hint}`;
        optgroup.appendChild(option);
      });
      select.appendChild(optgroup);
    });
    select.value = id;
    select.addEventListener("change", () => {
      state.primaryActionIDs[index] = select.value;
      clearActiveLocalProfile();
      persistPrimaryActions();
      renderPrimaryActions();
      renderPrimaryActionSettings();
      showToast("快捷操作条已更新");
    });

    row.append(slot, select);
    return row;
  }));
}

function primaryActionCandidateGroups() {
  const seen = new Set();
  const group = (label, items) => {
    const unique = [];
    for (const item of items) {
      if (!item?.id || seen.has(item.id)) {
        continue;
      }
      seen.add(item.id);
      unique.push(item);
    }
    return unique.length ? { label, items: unique } : null;
  };
  return [
    group("固定模板", PRIMARY_ACTION_TEMPLATES.map((action) => ({ ...action }))),
    group("当前入口", [primaryRouteAction(currentRouteActionTarget())]),
    group("最近推荐", recentPrimaryActionCandidates()),
    group("E 显示器", primaryDisplayCandidateActions()),
    group("TV Mode", sortTVProfilesByLauncherUsage(state.tvProfiles || []).map(primaryTVAction)),
    group("启动器", launcherShortcutItems(state.launchers || []).map(primaryLauncherAction)),
    group("宏命令", primaryMacroCandidates()),
    group("投屏收藏", primaryCastFavoriteCandidates()),
    group("最近投屏", primaryCastHistoryCandidates()),
  ].filter(Boolean);
}

function recentPrimaryActionCandidates() {
  const launchItems = recentLaunchTargets(state.launchers || [], sortTVProfilesByLauncherUsage(state.tvProfiles || []))
    .map((entry) => entry.type === "tv" ? primaryTVAction(entry.item) : primaryLauncherAction(entry.item));
  return [
    ...launchItems,
    ...primaryDisplayRecommendedCandidates(),
    ...primaryMacroCandidates().filter((macro) => macro.lastUsedAt).slice(0, 3),
    ...primaryCastFavoriteCandidates().slice(0, 3),
    ...primaryCastHistoryCandidates().slice(0, 3),
  ].slice(0, 10);
}

function primaryDisplayCandidates() {
  return sortedActiveDisplays().flatMap((display) => {
    const brightness = [25, 50, 75, 100].map((level) => primaryDisplayBrightnessAction(display, level));
    return [
      primaryDisplayIdentifyAction(display),
      primaryDisplayPreviewAction(display),
      primaryDisplayMoveAction(display),
      primaryDisplayCastTargetAction(display),
      primaryDisplayDDCProbeAction(display),
      ...brightness,
      primaryDisplayPowerAction(display, "off"),
      primaryDisplayPowerAction(display, "sleep"),
      primaryDisplayPowerAction(display, "on"),
    ].filter(Boolean);
  });
}

function primaryDisplayCandidateActions() {
  return [
    primaryDisplayMapCopyAction(),
    primaryDisplayMoveNextAction(),
    ...primaryDisplayCandidates(),
  ].filter(Boolean);
}

function primaryDisplayRecommendedCandidates() {
  const displays = sortedActiveDisplays();
  if (!displays.length) {
    return [];
  }
  const selected = selectedPreviewDisplay();
  const foreground = foregroundDisplay();
  const castTarget = displayByTarget(defaultCastReceiverDisplayID());
  const seen = new Set();
  const output = [];
  const push = (action) => {
    if (!action?.id || seen.has(action.id)) {
      return;
    }
    seen.add(action.id);
    output.push(action);
  };
  push(primaryDisplayMapCopyAction());
  if (foreground) {
    push(primaryDisplayMoveNextAction());
    push(primaryDisplayIdentifyAction(foreground));
    push(primaryDisplayPreviewAction(foreground));
  }
  if (selected) {
    push(primaryDisplayPreviewAction(selected));
    push(primaryDisplayMoveAction(selected));
    push(primaryDisplayCastTargetAction(selected));
    push(primaryDisplayDDCProbeAction(selected));
    push(primaryDisplayBrightnessAction(selected, 25));
    push(primaryDisplayBrightnessAction(selected, 50));
    push(primaryDisplayBrightnessAction(selected, 100));
  }
  if (castTarget) {
    push(primaryDisplayIdentifyAction(castTarget));
  }
  displays.slice(0, 2).forEach((display) => push(primaryDisplayIdentifyAction(display)));
  return output;
}

function primaryMacroCandidates() {
  return [...(state.macros || [])]
    .sort(compareDynamicActionRecency)
    .map(primaryMacroAction);
}

function primaryCastFavoriteCandidates() {
  return [...(state.castFavorites || [])]
    .sort((a, b) => (Date.parse(b.lastUsedAt || b.savedAt || "") || 0) - (Date.parse(a.lastUsedAt || a.savedAt || "") || 0))
    .map(primaryCastFavoriteAction);
}

function primaryCastHistoryCandidates() {
  return [...(state.castHistory || [])]
    .sort((a, b) => (Date.parse(b.lastCastAt || "") || 0) - (Date.parse(a.lastCastAt || "") || 0))
    .map(primaryCastHistoryAction);
}

function compareDynamicActionRecency(a, b) {
  const aTime = Date.parse(a.lastUsedAt || "") || 0;
  const bTime = Date.parse(b.lastUsedAt || "") || 0;
  if (aTime !== bTime) {
    return bTime - aTime;
  }
  return String(a.name || "").localeCompare(String(b.name || ""), "zh-CN");
}

function resetPrimaryActions() {
  state.primaryActionIDs = [...DEFAULT_PRIMARY_ACTION_IDS];
  clearActiveLocalProfile();
  persistPrimaryActions();
  renderPrimaryActions();
  renderPrimaryActionSettings();
  showToast("快捷操作条已恢复默认");
}

function renderLocalProfiles() {
  if (!ui.localProfileList || !ui.localProfileStatus) {
    return;
  }
  state.localProfiles = normalizeLocalProfiles(state.localProfiles);
  let active = state.localProfiles.find((profile) => profile.id === state.activeLocalProfileId);
  if (state.activeLocalProfileId && !active) {
    state.activeLocalProfileId = "";
    localStorage.removeItem(STORAGE_KEYS.activeLocalProfile);
    active = null;
  }
  ui.localProfileStatus.textContent = active ? `当前：${active.name}` : `${state.localProfiles.length} 个`;
  if (!state.localProfiles.length) {
    ui.localProfileList.replaceChildren(createDisplayEmpty("暂无成员配置"));
    return;
  }
  ui.localProfileList.replaceChildren(...state.localProfiles.map(createLocalProfileItem));
}

function createLocalProfileItem(profile) {
  const item = document.createElement("article");
  item.className = "local-profile-item";
  const active = profile.id === state.activeLocalProfileId;
  item.classList.toggle("is-active", active);

  const body = document.createElement("div");
  body.className = "local-profile-body";
  const title = document.createElement("div");
  title.className = "local-profile-title";
  const name = document.createElement("strong");
  name.textContent = profile.name || "未命名配置";
  title.appendChild(name);
  if (active) {
    const badge = document.createElement("span");
    badge.className = "mini-pill";
    badge.textContent = "当前";
    title.appendChild(badge);
  }
  body.appendChild(title);
  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = describeLocalProfile(profile);
  body.appendChild(meta);
  item.appendChild(body);

  const actions = document.createElement("div");
  actions.className = "local-profile-actions";

  const apply = document.createElement("button");
  apply.type = "button";
  apply.className = "primary-button";
  apply.textContent = "启用";
  apply.disabled = active;
  apply.addEventListener("click", () => applyLocalProfile(profile));
  actions.appendChild(apply);

  const overwrite = document.createElement("button");
  overwrite.type = "button";
  overwrite.className = "action-button";
  overwrite.textContent = "覆盖";
  overwrite.addEventListener("click", () => overwriteLocalProfile(profile));
  actions.appendChild(overwrite);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "删除";
  remove.addEventListener("click", () => deleteLocalProfile(profile));
  actions.appendChild(remove);

  item.appendChild(actions);
  return item;
}

function describeLocalProfile(profile) {
  const settings = profile?.settings || {};
  const hand = settings.leftHanded ? "左手" : "右手";
  const mode = controlModeLabel(settings.controlMode || "button");
  const speed = Number(settings.sensitivity || 1.2).toFixed(2);
  const flags = [];
  if (settings.simpleRemote) flags.push("极简");
  if (settings.largeText) flags.push("大字");
  if (settings.highContrast) flags.push("高对比");
  if (settings.keepScreenAwake) flags.push("常亮");
  return `${mode} · ${hand} · 指针 ${speed}x${flags.length ? ` · ${flags.join(" / ")}` : ""}`;
}

function saveLocalProfile() {
  if (!ui.localProfileNameInput) {
    return;
  }
  if (state.localProfiles.length >= MAX_LOCAL_PROFILES) {
    showToast(`最多保存 ${MAX_LOCAL_PROFILES} 个成员配置`);
    return;
  }
  const name = ui.localProfileNameInput.value.trim() || `成员 ${state.localProfiles.length + 1}`;
  const profile = createLocalProfile(name);
  state.localProfiles = normalizeLocalProfiles([profile, ...state.localProfiles]);
  state.activeLocalProfileId = profile.id;
  ui.localProfileNameInput.value = "";
  persistLocalProfiles();
  renderLocalProfiles();
  showToast("成员配置已保存");
}

function overwriteLocalProfile(profile) {
  const next = createLocalProfile(profile.name || "成员配置", profile.id);
  state.localProfiles = normalizeLocalProfiles(state.localProfiles.map((item) => item.id === profile.id ? next : item));
  state.activeLocalProfileId = profile.id;
  persistLocalProfiles();
  renderLocalProfiles();
  showToast("成员配置已覆盖");
}

async function deleteLocalProfile(profile) {
  const confirmed = await confirmWithHold("删除成员配置", `确认删除“${profile.name || "未命名配置"}”？`);
  if (!confirmed) {
    return;
  }
  state.localProfiles = state.localProfiles.filter((item) => item.id !== profile.id);
  if (state.activeLocalProfileId === profile.id) {
    state.activeLocalProfileId = "";
  }
  persistLocalProfiles();
  renderLocalProfiles();
  showToast("成员配置已删除");
}

function localProfileBackupPayload() {
  const active = state.localProfiles.find((profile) => profile.id === state.activeLocalProfileId);
  return {
    schema: "caatv.local-config.v1",
    version: 1,
    exportedAt: new Date().toISOString(),
    deviceLabel: state.deviceLabel || "",
    activeProfileId: state.activeLocalProfileId || "",
    current: {
      name: active ? `${active.name} 当前设置` : "当前设置",
      settings: currentLocalProfileSettings(),
    },
    profiles: normalizeLocalProfiles(state.localProfiles),
  };
}

async function copyLocalProfileBackup(sourceElement) {
  try {
    await writeTextToClipboard(JSON.stringify(localProfileBackupPayload(), null, 2));
    flashElement(sourceElement);
    showToast("成员配置备份已复制");
    return true;
  } catch {
    showToast("复制备份失败");
    return false;
  }
}

async function pasteLocalProfileBackupFromClipboard(sourceElement) {
  const text = await readClipboardText();
  if (!text) {
    showToast("剪贴板为空或不可读取");
    return false;
  }
  if (ui.localProfileImportInput) {
    ui.localProfileImportInput.value = text;
    ui.localProfileImportInput.focus({ preventScroll: true });
  }
  flashElement(sourceElement);
  showToast("已读取剪贴板");
  return true;
}

function importLocalProfileBackup(sourceElement) {
  const text = ui.localProfileImportInput?.value.trim() || "";
  if (!text) {
    showToast("请先粘贴配置备份");
    return false;
  }
  let payload = null;
  try {
    payload = JSON.parse(text);
  } catch {
    showToast("配置备份格式不正确");
    return false;
  }
  const imported = importedLocalProfilesFromPayload(payload);
  if (!imported.length) {
    showToast("没有可导入的成员配置");
    return false;
  }
  const slots = Math.max(0, MAX_LOCAL_PROFILES - state.localProfiles.length);
  if (!slots) {
    showToast(`最多保存 ${MAX_LOCAL_PROFILES} 个成员配置`);
    return false;
  }
  const accepted = imported.slice(0, slots);
  state.localProfiles = normalizeLocalProfiles([...accepted, ...state.localProfiles]);
  if (ui.localProfileImportInput) {
    ui.localProfileImportInput.value = "";
  }
  persistLocalProfiles();
  renderLocalProfiles();
  flashElement(sourceElement);
  const dropped = imported.length - accepted.length;
  showToast(dropped > 0 ? `已导入 ${accepted.length} 个，${dropped} 个超出上限` : `已导入 ${accepted.length} 个成员配置`);
  return true;
}

function importedLocalProfilesFromPayload(payload) {
  const candidates = [];
  if (Array.isArray(payload)) {
    candidates.push(...payload);
  } else if (payload && typeof payload === "object") {
    if (payload.current?.settings) {
      candidates.push({
        id: "",
        name: payload.current.name || "导入当前设置",
        settings: payload.current.settings,
      });
    } else if (payload.settings) {
      candidates.push(payload);
    }
    if (Array.isArray(payload.profiles)) {
      candidates.push(...payload.profiles);
    }
  }
  const existingNames = new Set(state.localProfiles.map((profile) => profile.name));
  const seenSettings = new Set();
  const output = [];
  for (const candidate of candidates) {
    if (!candidate?.settings) {
      continue;
    }
    const settings = normalizeLocalProfileSettings(candidate.settings);
    const signature = localProfileSettingsSignature(settings);
    if (seenSettings.has(signature)) {
      continue;
    }
    seenSettings.add(signature);
    const name = uniqueImportedProfileName(candidate.name || "导入配置", existingNames, output);
    output.push({
      id: newLocalID("profile"),
      name,
      updatedAt: new Date().toISOString(),
      settings,
    });
  }
  return normalizeLocalProfiles(output);
}

function localProfileSettingsSignature(settings) {
  return JSON.stringify(normalizeLocalProfileSettings(settings || {}));
}

function uniqueImportedProfileName(name, existingNames, pendingProfiles) {
  const used = new Set([...existingNames, ...pendingProfiles.map((profile) => profile.name)]);
  const base = trimText(name, 20) || "导入配置";
  if (!used.has(base)) {
    return base;
  }
  for (let index = 2; index < 100; index += 1) {
    const next = trimText(`${base} ${index}`, 24);
    if (!used.has(next)) {
      return next;
    }
  }
  return trimText(`${base} ${Date.now().toString(36).slice(-4)}`, 24);
}

function createLocalProfile(name, id = "") {
  return {
    id: id || `profile-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 7)}`,
    name: trimText(name, 24) || "成员配置",
    updatedAt: new Date().toISOString(),
    settings: currentLocalProfileSettings(),
  };
}

function trimText(value, maxLength) {
  return String(value || "").trim().slice(0, maxLength);
}

function currentLocalProfileSettings() {
  return {
    sensitivity: clamp(Number(state.sensitivity) || 1.2, 0.6, 2.4),
    scrollSensitivity: clamp(Number(state.scrollSensitivity) || 1, 0.6, 2.4),
    leftHanded: Boolean(state.leftHanded),
    tapToClick: Boolean(state.tapToClick),
    threeFingerDrag: Boolean(state.threeFingerDrag),
    naturalScroll: Boolean(state.naturalScroll),
    largeText: Boolean(state.largeText),
    highContrast: Boolean(state.highContrast),
    simpleRemote: Boolean(state.simpleRemote),
    hapticFeedback: Boolean(state.hapticFeedback),
    keepScreenAwake: Boolean(state.keepScreenAwake),
    controlMode: normalizeControlMode(state.controlMode),
    thumbFlowIDs: normalizeThumbFlowIDs(state.thumbFlowIDs),
    primaryActionIDs: normalizePrimaryActionIDs(state.primaryActionIDs),
    sleepPresets: normalizeSleepPresets(state.sleepPresets),
  };
}

function normalizeLocalProfiles(profiles) {
  const output = [];
  const seen = new Set();
  for (const profile of Array.isArray(profiles) ? profiles : []) {
    const id = String(profile?.id || "").trim();
    if (!id || seen.has(id)) {
      continue;
    }
    seen.add(id);
    const settings = normalizeLocalProfileSettings(profile.settings || {});
    output.push({
      id,
      name: trimText(profile.name || "成员配置", 24),
      updatedAt: String(profile.updatedAt || ""),
      settings,
    });
    if (output.length >= MAX_LOCAL_PROFILES) {
      break;
    }
  }
  return output;
}

function normalizeLocalProfileSettings(settings) {
  const numberOrDefault = (value, fallback, min, max) => {
    const parsed = Number(value);
    return Number.isFinite(parsed) ? clamp(parsed, min, max) : fallback;
  };
  return {
    sensitivity: numberOrDefault(settings.sensitivity, 1.2, 0.6, 2.4),
    scrollSensitivity: numberOrDefault(settings.scrollSensitivity, 1, 0.6, 2.4),
    leftHanded: Boolean(settings.leftHanded),
    tapToClick: settings.tapToClick !== false,
    threeFingerDrag: settings.threeFingerDrag !== false,
    naturalScroll: settings.naturalScroll !== false,
    largeText: Boolean(settings.largeText),
    highContrast: Boolean(settings.highContrast),
    simpleRemote: Boolean(settings.simpleRemote),
    hapticFeedback: settings.hapticFeedback !== false,
    keepScreenAwake: Boolean(settings.keepScreenAwake),
    controlMode: normalizeControlMode(settings.controlMode),
    thumbFlowIDs: normalizeThumbFlowIDs(settings.thumbFlowIDs),
    primaryActionIDs: normalizePrimaryActionIDs(settings.primaryActionIDs),
    sleepPresets: normalizeSleepPresets(settings.sleepPresets || state.sleepPresets),
  };
}

function applyLocalProfile(profile) {
  const settings = normalizeLocalProfileSettings(profile.settings || {});
  state.activeLocalProfileId = profile.id;
  applyLocalProfileSettings(settings);
  persistLocalProfiles();
  renderLocalProfiles();
  showToast(`已启用 ${profile.name || "成员配置"}`);
}

function clearActiveLocalProfile() {
  if (!state.activeLocalProfileId) {
    return;
  }
  state.activeLocalProfileId = "";
  localStorage.removeItem(STORAGE_KEYS.activeLocalProfile);
  renderLocalProfiles();
}

function applyLocalProfileSettings(settings) {
  state.sensitivity = settings.sensitivity;
  state.scrollSensitivity = settings.scrollSensitivity;
  state.leftHanded = settings.leftHanded;
  state.tapToClick = settings.tapToClick;
  state.threeFingerDrag = settings.threeFingerDrag;
  state.naturalScroll = settings.naturalScroll;
  state.largeText = settings.largeText;
  state.highContrast = settings.highContrast;
  state.simpleRemote = settings.simpleRemote;
  state.hapticFeedback = settings.hapticFeedback;
  state.keepScreenAwake = settings.keepScreenAwake;
  state.thumbFlowIDs = [...settings.thumbFlowIDs];
  state.primaryActionIDs = [...settings.primaryActionIDs];
  state.sleepPresets = normalizeSleepPresets(settings.sleepPresets);
  persistLocalPreferenceSettings();
  persistThumbFlows();
  persistPrimaryActions();
  persistSleepPresets();
  renderThumbFlows();
  renderPrimaryActions();
  renderSleepPresets();
  renderThumbFlowSettings();
  renderPrimaryActionSettings();
  setControlMode(settings.controlMode, true);
  applyPreferences();
  void syncScreenWakeLock({ silent: true });
  renderCommandPanel();
}

function persistLocalPreferenceSettings() {
  localStorage.setItem(STORAGE_KEYS.sensitivity, String(state.sensitivity));
  localStorage.setItem(STORAGE_KEYS.scrollSensitivity, String(state.scrollSensitivity));
  localStorage.setItem(STORAGE_KEYS.hand, state.leftHanded ? "left" : "right");
  localStorage.setItem(STORAGE_KEYS.tapToClick, state.tapToClick ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.threeFingerDrag, state.threeFingerDrag ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.naturalScroll, state.naturalScroll ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.largeText, state.largeText ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.highContrast, state.highContrast ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.simpleRemote, state.simpleRemote ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.hapticFeedback, state.hapticFeedback ? "true" : "false");
  localStorage.setItem(STORAGE_KEYS.keepScreenAwake, state.keepScreenAwake ? "true" : "false");
}

function persistLocalProfiles() {
  state.localProfiles = normalizeLocalProfiles(state.localProfiles);
  localStorage.setItem(STORAGE_KEYS.localProfiles, JSON.stringify(state.localProfiles));
  if (state.activeLocalProfileId) {
    localStorage.setItem(STORAGE_KEYS.activeLocalProfile, state.activeLocalProfileId);
  } else {
    localStorage.removeItem(STORAGE_KEYS.activeLocalProfile);
  }
}

function renderRoutineGrid() {
  if (!ui.routineGrid) {
    return;
  }
  ui.routineGrid.replaceChildren(...ROUTINES.map(createRoutineButton));
}

function renderSleepPresets() {
  if (!ui.sleepPresetGrid) {
    return;
  }
  state.sleepPresets = normalizeSleepPresets(state.sleepPresets);
  ui.sleepPresetGrid.replaceChildren(...state.sleepPresets.map(createSleepPresetTile));
  syncSleepPresetEditor();
}

function createSleepPresetTile(preset) {
  const item = document.createElement("article");
  item.className = "sleep-preset-item";

  const run = document.createElement("button");
  run.type = "button";
  run.className = "sleep-preset-button";
  const title = document.createElement("strong");
  title.textContent = preset.label || sleepPresetTitle(preset);
  const hint = document.createElement("span");
  hint.textContent = sleepPresetHint(preset);
  run.append(title, hint);
  run.addEventListener("click", () => runSleepPreset(preset, run));
  item.appendChild(run);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "sleep-preset-remove";
  remove.textContent = "×";
  remove.ariaLabel = `删除${preset.label || "睡前方案"}`;
  remove.addEventListener("click", () => deleteSleepPreset(preset));
  item.appendChild(remove);

  return item;
}

function sleepPresetTitle(preset) {
  if (preset.mode === "screen") {
    return "关屏";
  }
  return preset.minutes > 0 ? String(preset.minutes) : "睡前";
}

function sleepPresetHint(preset) {
  if (preset.mode === "screen") {
    return "只关屏幕";
  }
  if (preset.mode === "bedtime") {
    return preset.keepVolume ? `${preset.minutes} 分钟 · 保留音量` : `${preset.minutes} 分钟 · 临睡`;
  }
  return `${preset.minutes} 分钟关机`;
}

function normalizeSleepPresets(items) {
  const output = [];
  const seen = new Set();
  for (const item of Array.isArray(items) ? items : []) {
    const preset = normalizeSleepPreset(item);
    if (!preset || seen.has(preset.id)) {
      continue;
    }
    seen.add(preset.id);
    output.push(preset);
    if (output.length >= MAX_SLEEP_PRESETS) {
      break;
    }
  }
  return output.length ? output : DEFAULT_SLEEP_PRESETS.slice(0, MAX_SLEEP_PRESETS).map(normalizeSleepPreset).filter(Boolean);
}

function normalizeSleepPreset(item) {
  const mode = ["shutdown", "bedtime", "screen"].includes(item?.mode) ? item.mode : "shutdown";
  const minutes = mode === "screen" ? 0 : Math.round(clamp(Number(item?.minutes) || 30, 1, 720));
  const id = String(item?.id || newLocalID("sleep")).trim();
  if (!id) {
    return null;
  }
  const label = trimText(item?.label || sleepPresetTitle({ mode, minutes }), 18) || sleepPresetTitle({ mode, minutes });
  return {
    id,
    label,
    minutes,
    mode,
    keepVolume: Boolean(item?.keepVolume),
    createdAt: String(item?.createdAt || new Date().toISOString()),
  };
}

function persistSleepPresets() {
  state.sleepPresets = normalizeSleepPresets(state.sleepPresets);
  localStorage.setItem(STORAGE_KEYS.sleepPresets, JSON.stringify(state.sleepPresets));
}

function syncSleepPresetEditor() {
  if (!ui.sleepPresetModeSelect || !ui.sleepPresetMinutesInput || !ui.sleepPresetKeepVolumeToggle) {
    return;
  }
  const screenOnly = ui.sleepPresetModeSelect.value === "screen";
  ui.sleepPresetMinutesInput.disabled = screenOnly;
  ui.sleepPresetKeepVolumeToggle.disabled = ui.sleepPresetModeSelect.value !== "bedtime";
}

function saveSleepPreset() {
  if (state.sleepPresets.length >= MAX_SLEEP_PRESETS) {
    showToast(`最多保存 ${MAX_SLEEP_PRESETS} 个睡前方案`);
    return;
  }
  const mode = ui.sleepPresetModeSelect?.value || "shutdown";
  const minutes = Math.round(Number.parseFloat(ui.sleepPresetMinutesInput?.value || "45"));
  if (mode !== "screen" && (!Number.isFinite(minutes) || minutes < 1 || minutes > 720)) {
    showToast("请输入 1 到 720 分钟");
    return;
  }
  const preset = normalizeSleepPreset({
    id: newLocalID("sleep"),
    label: ui.sleepPresetNameInput?.value || "",
    minutes,
    mode,
    keepVolume: ui.sleepPresetKeepVolumeToggle?.checked,
  });
  if (!preset) {
    return;
  }
  clearActiveLocalProfile();
  state.sleepPresets = normalizeSleepPresets([preset, ...state.sleepPresets]);
  persistSleepPresets();
  renderSleepPresets();
  if (ui.sleepPresetNameInput) {
    ui.sleepPresetNameInput.value = "";
  }
  showToast("睡前方案已保存");
}

async function deleteSleepPreset(preset) {
  const confirmed = await confirmWithHold("删除睡前方案", `确认删除“${preset.label || sleepPresetTitle(preset)}”？`);
  if (!confirmed) {
    return;
  }
  clearActiveLocalProfile();
  state.sleepPresets = state.sleepPresets.filter((item) => item.id !== preset.id);
  if (!state.sleepPresets.length) {
    state.sleepPresets = normalizeSleepPresets(DEFAULT_SLEEP_PRESETS);
  }
  persistSleepPresets();
  renderSleepPresets();
  showToast("睡前方案已删除");
}

async function runSleepPreset(preset, sourceElement) {
  const normalized = normalizeSleepPreset(preset);
  if (!normalized) {
    showToast("睡前方案不可用");
    return false;
  }
  if (normalized.mode === "screen") {
    return executeAction({ label: normalized.label || "关闭屏幕", type: "system", action: "display_off" }, sourceElement);
  }
  if (normalized.mode === "shutdown") {
    return schedulePowerMinutes("shutdown", normalized.minutes, sourceElement);
  }
  const volumeCopy = normalized.keepVolume ? "保留音量，" : "降低音量，";
  const confirmed = await confirmWithHold(normalized.label || "临睡模式", `确认调暗屏幕、${volumeCopy}${normalized.minutes} 分钟后关机并关闭显示器？`);
  if (!confirmed) {
    return false;
  }
  const steps = [
    { type: "system", action: "brightness_set_25" },
    ...(normalized.keepVolume ? [] : [
      { type: "media", action: "volume_down", delay: 120 },
      { type: "media", action: "volume_down", delay: 120 },
    ]),
    { type: "system", action: `shutdown_schedule_${normalized.minutes * 60}`, confirm: true, delay: 160 },
    { type: "system", action: "display_off", delay: 180 },
  ];
  for (const step of steps) {
    const ok = await postAction(actionPayload(step));
    if (!ok) {
      return false;
    }
    if (step.delay) {
      await wait(step.delay);
    }
  }
  flashElement(sourceElement);
  showToast(`${normalized.label || "临睡模式"}已执行`);
  refreshBootstrap(true);
  return true;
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
  if (!ui.smartActionGrid) {
    return;
  }
  const actions = smartActionsForTab(state.activeTab);
  const pageSize = 3;
  const pages = Math.max(1, Math.ceil(actions.length / pageSize));
  const start = (state.smartBatch % pages) * pageSize;
  const visible = actions.slice(start, start + pageSize);
  ui.smartActionGrid.replaceChildren(...visible.map(createActionButton));
}

function smartActionsForTab(tab) {
  const base = SMART_ACTIONS[tab] || SMART_ACTIONS.keyboard;
  if (tab !== "launch") {
    return base;
  }
  return mergeSmartActions(launchSmartActions(), base);
}

function mergeSmartActions(primary = [], fallback = []) {
  const output = [];
  const seen = new Set();
  [...primary, ...fallback].forEach((item) => {
    const key = smartActionKey(item);
    if (!key || seen.has(key)) {
      return;
    }
    seen.add(key);
    output.push(item);
  });
  return output;
}

function smartActionKey(item) {
  if (!item) {
    return "";
  }
  if (item.type === "launcher" || item.type === "tv" || item.type === "macro") {
    return `${item.type}:${item.targetId || item.id || ""}`;
  }
  return `${item.type || ""}:${item.action || item.key || item.label || ""}`;
}

function launchSmartActions() {
  const entries = [];
  const seen = new Set();
  const push = (type, item) => {
    const id = item?.id || "";
    const key = `${type}:${id}`;
    if (!id || seen.has(key)) {
      return;
    }
    seen.add(key);
    entries.push({ type, item });
  };

  const sortedTVProfiles = sortTVProfilesByLauncherUsage(state.tvProfiles || []);
  recentLaunchTargets(state.launchers || [], sortedTVProfiles).forEach((entry) => push(entry.type, entry.item));
  sortedTVProfiles.forEach((profile) => push("tv", profile));
  launcherShortcutItems(state.launchers || []).forEach((launcher) => push("launcher", launcher));

  return entries.slice(0, 6).map((entry, index) => createLaunchSmartAction(entry, index));
}

function createLaunchSmartAction(entry, index) {
  const { type, item } = entry;
  const linkedLauncher = type === "tv" ? launcherByID(item.launcherId) : item;
  const lastUsedAt = type === "tv" ? linkedLauncher?.lastUsedAt : item.lastUsedAt;
  const wasUsed = Date.parse(lastUsedAt || "") > 0;
  const name = item.name || (type === "tv" ? "TV Mode" : "启动器");
  return {
    label: type === "tv" ? `启动 ${name}` : `打开 ${name}`,
    hint: wasUsed ? launchLastUsedLabel(lastUsedAt) : launchTargetLabel(item, type, linkedLauncher),
    icon: type === "tv" ? "▦" : (item.kind === "command" ? "⌘" : "↗"),
    type,
    targetId: item.id,
    strong: wasUsed && index === 0,
  };
}

function cycleSmartActions() {
  state.smartBatch += 1;
  renderSmartActions();
  flashElement(ui.smartNextButton);
}

async function executeThumbFlow(flow, sourceElement) {
  if (flow.disabled) {
    showToast(`${flow.label || "入口"}暂不可用`);
    return false;
  }
  if (flow.mode) {
    setControlMode(flow.mode, true);
  }
  if (flow.tab) {
    setActiveTab(flow.tab, { openDrawer: true });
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

  if (config.type === "cast-next") {
    const ok = await playNextCast();
    if (ok) {
      flashElement(sourceElement);
    }
    return ok;
  }

  if (config.type === "custom-edit") {
    startNewMacro();
    setActiveTab("custom", { openDrawer: true });
    setActiveSubcategory("custom", "compose", true);
    flashElement(sourceElement);
    return true;
  }

  if (config.type === "route") {
    const route = parseRouteActionTarget(config.targetId);
    setControlMode(route.mode, true);
    setActiveTab(route.tab, { openDrawer: true, silent: true });
    setActiveSubcategory(route.tab, route.groupId, true);
    flashElement(sourceElement);
    showToast(`已打开${routeActionMeta(config.targetId).label}`);
    return true;
  }

  if (config.type === "macro") {
    const macro = state.macros.find((item) => item.id === config.targetId) || config;
    return executeMacro(macro, sourceElement);
  }

  if (config.type === "cast-favorite" || config.type === "cast-history") {
    return executeSavedCastAction(config, sourceElement);
  }

  if (config.type === "display-move") {
    const display = displayByTarget(config.targetId);
    return moveForegroundWindowToDisplay(display, sourceElement, config.label || "");
  }

  if (config.type === "display-move-next") {
    return moveForegroundWindowToNextDisplay(sourceElement);
  }

  if (config.type === "display-map-copy") {
    return copyDisplayMap(sourceElement);
  }

  if (config.type === "display-preview") {
    const display = displayByTarget(config.targetId);
    if (!display) {
      showToast("显示器不可用");
      return false;
    }
    setActiveTab("system", { openDrawer: true, silent: true });
    setActiveSubcategory("system", "display", true);
    refreshScreenPreview(display, sourceElement);
    showToast(`正在刷新 ${displayActionLabel(display)} 预览`);
    return true;
  }

  if (config.type === "cast-target") {
    const display = displayByTarget(config.targetId);
    if (!display) {
      showToast("显示器不可用");
      return false;
    }
    rememberCastReceiverDisplay(castDisplayTarget(display));
    flashElement(sourceElement);
    showToast(`后续投屏默认到 ${displayActionLabel(display)}`);
    return true;
  }

  if (config.type === "display-ddc") {
    const display = displayByTarget(config.targetId);
    return probeDisplayCapabilities(display, sourceElement);
  }

  if (config.type === "system") {
    const ready = await ensureSystemActionReady(config, sourceElement);
    if (!ready) {
      return false;
    }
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
    if (config.type === "tv") {
      activateTVRemoteLayout();
    }
    announceAction(config);
    if (config.type === "system" || config.type === "launcher" || config.type === "tv") {
      refreshBootstrap(true);
    }
  }
  return ok;
}

async function ensureSystemActionReady(config, sourceElement) {
  const blocked = controlActionBlockReason();
  if (blocked) {
    showToast(blocked);
    return false;
  }
  const ddcAction = displayDDCActionInfo(config.action);
  if (!ddcAction) {
    return true;
  }
  const display = displayByTarget(ddcAction.targetId);
  if (!display) {
    return true;
  }
  return ensureDisplayDDCReady(display, ddcAction.feature, sourceElement);
}

async function ensureDisplayDDCReady(display, feature, sourceElement) {
  const target = castDisplayTarget(display);
  if (!target) {
    showToast("显示器不可用");
    return false;
  }
  let blocked = displayDDCBlockReason(display, feature);
  if (blocked) {
    showToast(blocked);
    return false;
  }
  let justProbed = false;
  if (!displayCapabilityResult(display)) {
    const probed = await probeDisplayCapabilities(display, sourceElement);
    if (!probed) {
      return false;
    }
    justProbed = true;
    blocked = displayDDCBlockReason(display, feature);
    if (blocked) {
      if (!justProbed) {
        showToast(blocked);
      }
      return false;
    }
  }
  return true;
}

function displayDDCActionInfo(action) {
  const value = String(action || "");
  const brightness = value.match(/^display_brightness_\d+_(.+)$/);
  if (brightness) {
    return { feature: "brightness", targetId: brightness[1] };
  }
  const contrast = value.match(/^display_contrast_\d+_(.+)$/);
  if (contrast) {
    return { feature: "contrast", targetId: contrast[1] };
  }
  const volume = value.match(/^display_volume_\d+_(.+)$/);
  if (volume) {
    return { feature: "volume", targetId: volume[1] };
  }
  const input = value.match(/^display_input_[^_]+_(.+)$/);
  if (input) {
    return { feature: "inputSource", targetId: input[1] };
  }
  const power = value.match(/^display_power_(?:off|on)_(.+)$/);
  if (power) {
    return { feature: "power", targetId: power[1] };
  }
  const sleepWake = value.match(/^display_(?:sleep|wake)_(.+)$/);
  if (sleepWake) {
    return { feature: "power", targetId: sleepWake[1] };
  }
  return null;
}

async function executeSavedCastAction(config, sourceElement) {
  const isFavorite = config.type === "cast-favorite";
  const list = isFavorite ? state.castFavorites : state.castHistory;
  const item = list.find((entry) => entry.id === config.targetId);
  if (!item) {
    showToast(isFavorite ? "投屏收藏已不存在" : "最近投屏已不存在");
    return false;
  }
  const payload = isFavorite ? castFavoritePayload(item) : castHistoryPayload(item);
  const ok = await startCastPayload(payload, { toastMessage: isFavorite ? "已投屏收藏内容" : "已重投最近内容" });
  if (ok) {
    flashElement(sourceElement);
  }
  return ok;
}

function activateTVRemoteLayout() {
  setControlMode("button", true);
  state.activeSubcategories = { ...state.activeSubcategories, media: "all" };
  localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
  setActiveTab("media", { openDrawer: true, silent: true });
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
  if (routine.id === "cinema") {
    activateTVRemoteLayout();
  }
  showToast(`${routine.label}已执行`);
  if (routine.steps.some((step) => step.type === "system")) {
    refreshBootstrap(true);
  }
  return true;
}

function speechRecognitionConstructor() {
  return window.SpeechRecognition || window.webkitSpeechRecognition || null;
}

function ensureVoiceRecognition() {
  const Recognition = speechRecognitionConstructor();
  state.voice.supported = Boolean(Recognition);
  if (!Recognition) {
    syncVoiceUI("不可用");
    return null;
  }
  if (state.voice.recognition) {
    return state.voice.recognition;
  }

  const recognition = new Recognition();
  recognition.lang = "zh-CN";
  recognition.continuous = false;
  recognition.interimResults = false;
  recognition.maxAlternatives = 1;
  recognition.onstart = () => {
    state.voice.listening = true;
    state.voice.lastStatus = "监听中";
    syncVoiceUI();
  };
  recognition.onresult = (event) => {
    const transcript = Array.from(event.results || [])
      .map((result) => result?.[0]?.transcript || "")
      .join("")
      .trim();
    handleVoiceResult(transcript);
  };
  recognition.onerror = (event) => {
    state.voice.requested = false;
    state.voice.listening = false;
    state.voice.lastStatus = voiceErrorLabel(event.error);
    syncVoiceUI();
    if (event.error !== "no-speech" && event.error !== "aborted") {
      showToast(state.voice.lastStatus);
    }
  };
  recognition.onend = () => {
    state.voice.requested = false;
    state.voice.listening = false;
    if (!state.voice.lastStatus || state.voice.lastStatus === "监听中") {
      state.voice.lastStatus = "未监听";
    }
    syncVoiceUI();
  };
  state.voice.recognition = recognition;
  return recognition;
}

function voiceErrorLabel(error) {
  switch (error) {
    case "not-allowed":
    case "service-not-allowed":
      return "权限不可用";
    case "audio-capture":
      return "麦克风不可用";
    case "network":
      return "语音服务不可用";
    case "no-speech":
      return "未听到指令";
    default:
      return "识别失败";
  }
}

function startVoiceControl() {
  const recognition = ensureVoiceRecognition();
  if (!recognition) {
    showToast("当前浏览器不支持语音识别");
    return;
  }
  if (state.voice.listening || state.voice.requested) {
    return;
  }
  state.voice.requested = true;
  state.voice.lastTranscript = "";
  state.voice.lastStatus = "监听中";
  syncVoiceUI();
  try {
    recognition.start();
  } catch {
    state.voice.requested = false;
    state.voice.listening = false;
    state.voice.lastStatus = "识别启动失败";
    syncVoiceUI();
    showToast("语音识别启动失败");
  }
}

function stopVoiceControl(silent = false) {
  const recognition = state.voice.recognition;
  state.voice.requested = false;
  state.voice.listening = false;
  state.voice.lastStatus = "未监听";
  if (recognition) {
    try {
      recognition.abort();
    } catch {
      // ignore browser-specific abort errors
    }
  }
  syncVoiceUI();
  if (!silent) {
    showToast("语音监听已停止");
  }
}

function syncVoiceUI(status = "") {
  if (!ui.voiceSupportState || !ui.voiceListenState || !ui.voiceTranscript) {
    return;
  }
  state.voice.supported = Boolean(speechRecognitionConstructor());
  const effectiveStatus = status || state.voice.lastStatus || "未监听";
  ui.voiceSupportState.textContent = state.voice.supported ? "浏览器语音" : "不可用";
  ui.voiceListenState.textContent = state.voice.listening || state.voice.requested ? "监听中" : effectiveStatus;
  ui.voiceTranscript.textContent = state.voice.lastTranscript || "暂停、全屏、复制映射";
  if (ui.voiceStartButton) {
    ui.voiceStartButton.disabled = !state.voice.supported || state.voice.listening || state.voice.requested;
  }
  if (ui.voiceStopButton) {
    ui.voiceStopButton.disabled = !state.voice.supported || (!state.voice.listening && !state.voice.requested);
  }
}

function handleVoiceResult(transcript) {
  state.voice.requested = false;
  state.voice.listening = false;
  state.voice.lastTranscript = transcript || "";
  const command = matchVoiceCommand(transcript);
  if (!command) {
    state.voice.lastStatus = "未识别";
    syncVoiceUI();
    showToast("未识别语音指令");
    return;
  }
  state.voice.lastStatus = command.label;
  syncVoiceUI();
  void executeVoiceCommand(command);
}

function normalizeVoiceText(text) {
  return String(text || "")
    .toLowerCase()
    .replace(/[，。！？、,.!?;；:："'“”‘’\s]/g, "");
}

function addVoiceSavedCastToken(tokens, value) {
  const token = normalizeVoiceText(value);
  if (
    token.length >= 2
    && !["投屏", "收藏", "投屏收藏", "最近", "最近投屏", "待播", "队列", "链接", "网页", "媒体"].includes(token)
  ) {
    tokens.add(token);
  }
}

function addVoiceSavedCastTokenVariants(tokens, value) {
  const raw = String(value || "").trim();
  if (!raw) {
    return;
  }
  addVoiceSavedCastToken(tokens, raw);
  raw.split(/[\s\-_/|｜·•,，.。:：;；!?！？()[\]（）【】《》<>]+/g).forEach((part) => {
    addVoiceSavedCastToken(tokens, part);
  });
  const compact = normalizeVoiceText(raw);
  addVoiceSavedCastToken(tokens, compact.replace(/第?[0-9一二两三四五六七八九十百]+[集话期季部]/g, ""));
  addVoiceSavedCastToken(tokens, compact.replace(/[0-9一二两三四五六七八九十百]+p$/g, ""));
}

function voiceSavedCastTokens(item) {
  const tokens = new Set();
  const url = item?.url || "";
  [
    castSavedItemTitle(item),
    castQueueTitleFromURL(url),
    item?.title,
    item?.source,
    castQueueHost(url),
  ].forEach((value) => addVoiceSavedCastTokenVariants(tokens, value));
  try {
    const parsed = new URL(url);
    addVoiceSavedCastTokenVariants(tokens, parsed.hostname.replace(/^www\./, ""));
    parsed.pathname.split("/").filter(Boolean).slice(-3).forEach((part) => {
      addVoiceSavedCastTokenVariants(tokens, decodeURIComponent(part));
    });
  } catch {
    // Invalid URLs are ignored; the title/source tokens are still useful.
  }
  return [...tokens].sort((a, b) => b.length - a.length);
}

function voiceCastContentNeedle(value) {
  let needle = value;
  [
    "帮我",
    "请",
    "把",
    "将",
    "一下",
    "这个",
    "那个",
    "内容",
    "视频",
    "电影",
    "电视剧",
    "投屏",
    "播放",
    "打开",
    "重投",
    "最近",
    "历史",
    "上次",
    "收藏",
    "常用",
    "常看",
    "加入待播",
    "加到待播",
    "待播",
    "加入队列",
    "加到队列",
    "队列",
    "排队",
    "电视",
  ].forEach((word) => {
    needle = needle.split(normalizeVoiceText(word)).join("");
  });
  return needle;
}

function voiceHasAny(value, keywords) {
  return keywords.some((keyword) => value.includes(normalizeVoiceText(keyword)));
}

function findVoiceSavedCastItem(value, items) {
  const needle = voiceCastContentNeedle(value);
  let best = null;
  (items || []).forEach((item, index) => {
    voiceSavedCastTokens(item).forEach((token) => {
      let score = 0;
      if (value.includes(token)) {
        score = 1000 + token.length;
      } else if (needle.length >= 2 && token.includes(needle)) {
        score = 700 + needle.length;
      } else if (needle.length >= 3 && needle.includes(token)) {
        score = 500 + token.length;
      }
      if (score && (!best || score > best.score || (score === best.score && index < best.index))) {
        best = { item, score, index };
      }
    });
  });
  return best?.item || null;
}

function voiceSavedCastCommand(kind, item, operation) {
  const isFavorite = kind === "favorite";
  const title = castSavedItemTitle(item);
  const payload = isFavorite ? () => castFavoritePayload(item) : () => castHistoryPayload(item);
  if (operation === "queue") {
    return {
      label: isFavorite ? `收藏加入待播 ${title}` : `最近加入待播 ${title}`,
      run: async (sourceElement) => {
        const ok = await queueCastPayload(payload(), isFavorite ? "已加入收藏投屏" : "已加入最近投屏");
        if (ok) flashElement(sourceElement);
        return ok;
      },
    };
  }
  if (operation === "favorite") {
    return {
      label: `收藏最近 ${title}`,
      run: async (sourceElement) => {
        const ok = await saveCastFavoritePayload(payload(), "已收藏最近投屏");
        if (ok) flashElement(sourceElement);
        return ok;
      },
    };
  }
  return {
    label: isFavorite ? `投屏收藏 ${title}` : `重投 ${title}`,
    run: async (sourceElement) => {
      const ok = await startCastPayload(payload(), { toastMessage: isFavorite ? "已投屏收藏内容" : "已重投最近内容" });
      if (ok) flashElement(sourceElement);
      return ok;
    },
  };
}

function matchVoiceSavedCastCommand(value) {
  const queueIntent = voiceHasAny(value, ["加入待播", "加到待播", "待播", "加入队列", "加到队列", "队列", "排队"]);
  const favoriteIntent = voiceHasAny(value, ["收藏", "常用", "常看"]);
  const historyIntent = voiceHasAny(value, ["最近", "重投", "历史", "上次"]);
  const castIntent = voiceHasAny(value, ["投屏", "播放", "打开"]);
  if (!queueIntent && !favoriteIntent && !historyIntent && !castIntent) {
    return null;
  }

  const favorite = findVoiceSavedCastItem(value, state.castFavorites);
  const history = findVoiceSavedCastItem(value, state.castHistory);
  if (favoriteIntent && historyIntent && history && !favorite) {
    return voiceSavedCastCommand("history", history, "favorite");
  }
  if (favoriteIntent && !historyIntent && favorite) {
    return voiceSavedCastCommand("favorite", favorite, queueIntent ? "queue" : "start");
  }
  if (historyIntent && history) {
    const operation = favoriteIntent && !queueIntent ? "favorite" : (queueIntent ? "queue" : "start");
    return voiceSavedCastCommand("history", history, operation);
  }
  if (queueIntent) {
    if (favorite) return voiceSavedCastCommand("favorite", favorite, "queue");
    if (history) return voiceSavedCastCommand("history", history, "queue");
  }
  if (castIntent) {
    if (favorite) return voiceSavedCastCommand("favorite", favorite, "start");
    if (history) return voiceSavedCastCommand("history", history, "start");
  }
  return null;
}

function addVoiceDynamicToken(tokens, value) {
  const token = normalizeVoiceText(value);
  if (
    token.length >= 2
    && ![
      "启动",
      "启动器",
      "打开",
      "运行",
      "执行",
      "进入",
      "宏",
      "宏命令",
      "自定义",
      "自定",
      "按钮",
      "常用",
      "视频",
      "浏览器",
      "系统",
      "网页",
      "本地命令",
      "tvmode",
      "电视模式",
      "全屏",
    ].includes(token)
  ) {
    tokens.add(token);
  }
}

function addVoiceDynamicTokenVariants(tokens, value) {
  const raw = String(value || "").trim();
  if (!raw) {
    return;
  }
  addVoiceDynamicToken(tokens, raw);
  raw.split(/[\s\-_/|｜·•,，.。:：;；!?！？()[\]（）【】《》<>]+/g).forEach((part) => {
    addVoiceDynamicToken(tokens, part);
  });
}

function addVoiceDynamicURLTokens(tokens, value) {
  try {
    const parsed = new URL(value);
    addVoiceDynamicTokenVariants(tokens, parsed.hostname.replace(/^www\./, ""));
    parsed.pathname.split("/").filter(Boolean).slice(-3).forEach((part) => {
      addVoiceDynamicTokenVariants(tokens, decodeURIComponent(part));
    });
  } catch {
    addVoiceDynamicTokenVariants(tokens, value);
  }
}

function voiceLauncherTokens(launcher) {
  const tokens = new Set();
  [
    launcher?.name,
    launcher?.category,
    launcher?.description,
    launcher?.kind,
    launchKindLabel(launcher?.kind),
    launchCategoryLabel(launcher?.category),
  ].forEach((value) => addVoiceDynamicTokenVariants(tokens, value));
  addVoiceDynamicURLTokens(tokens, launcher?.target || "");
  return [...tokens].sort((a, b) => b.length - a.length);
}

function voiceTVTokens(profile) {
  const tokens = new Set();
  const launcher = launcherByID(profile?.launcherId);
  [
    profile?.name,
    profile?.description,
    launcher?.name,
    launcher?.category,
    launcher?.description,
    "TV Mode",
  ].forEach((value) => addVoiceDynamicTokenVariants(tokens, value));
  addVoiceDynamicURLTokens(tokens, launcher?.target || "");
  return [...tokens].sort((a, b) => b.length - a.length);
}

function voiceMacroTokens(macro) {
  const tokens = new Set();
  [
    macro?.name,
    macro?.description,
    macro?.category,
    macroCategoryLabel(macro?.category),
    macro?.id,
  ].forEach((value) => addVoiceDynamicTokenVariants(tokens, value));
  return [...tokens].sort((a, b) => b.length - a.length);
}

function voiceDynamicNeedle(value) {
  let needle = value;
  [
    "帮我",
    "请",
    "把",
    "将",
    "一下",
    "这个",
    "那个",
    "打开",
    "启动",
    "运行",
    "执行",
    "进入",
    "开一下",
    "开",
    "启动器",
    "快捷启动",
    "tvmode",
    "电视模式",
    "全屏模式",
    "电视",
    "宏命令",
    "宏",
    "自定义按钮",
    "自定按钮",
  ].forEach((word) => {
    needle = needle.split(normalizeVoiceText(word)).join("");
  });
  return needle;
}

function findVoiceDynamicItem(value, items, tokenFactory) {
  const needle = voiceDynamicNeedle(value);
  let best = null;
  (items || []).forEach((item, index) => {
    tokenFactory(item).forEach((token) => {
      let score = 0;
      if (value.includes(token)) {
        score = 1000 + token.length;
      } else if (needle.length >= 2 && token.includes(needle)) {
        score = 700 + needle.length;
      } else if (needle.length >= 3 && needle.includes(token)) {
        score = 500 + token.length;
      }
      if (score && (!best || score > best.score || (score === best.score && index < best.index))) {
        best = { item, score, index };
      }
    });
  });
  return best?.item || null;
}

function matchVoiceDynamicActionCommand(value) {
  const launcherIntent = voiceHasAny(value, ["打开", "启动", "进入", "开一下", "开", "快捷启动", "启动器"]);
  const tvIntent = voiceHasAny(value, ["TV Mode", "电视模式", "全屏模式", "电视全屏", "启动电视"]);
  const macroIntent = voiceHasAny(value, ["运行", "执行", "宏命令", "宏", "自定义按钮", "自定按钮"]);
  if (!launcherIntent && !tvIntent && !macroIntent) {
    return null;
  }

  const macro = findVoiceDynamicItem(value, state.macros, voiceMacroTokens);
  const tv = findVoiceDynamicItem(value, state.tvProfiles, voiceTVTokens);
  const launcher = findVoiceDynamicItem(value, state.launchers, voiceLauncherTokens);
  const onlyTV = tvIntent && state.tvProfiles.length === 1 ? state.tvProfiles[0] : null;
  if (macroIntent && macro) {
    return {
      label: `执行宏命令 ${macro.name || "宏命令"}`,
      run: (sourceElement) => executeMacro(macro, sourceElement),
    };
  }
  if (tvIntent && (tv || onlyTV)) {
    const profile = tv || onlyTV;
    return {
      label: `启动 ${profile.name || "TV Mode"}`,
      action: { type: "tv", targetId: profile.id, label: profile.name || "TV Mode" },
    };
  }
  if (launcherIntent && launcher) {
    return {
      label: `打开 ${launcher.name || "启动器"}`,
      action: { type: "launcher", targetId: launcher.id, label: launcher.name || "启动器" },
    };
  }
  if (launcherIntent && tv) {
    return {
      label: `启动 ${tv.name || "TV Mode"}`,
      action: { type: "tv", targetId: tv.id, label: tv.name || "TV Mode" },
    };
  }
  if ((launcherIntent || macroIntent) && macro) {
    return {
      label: `执行宏命令 ${macro.name || "宏命令"}`,
      run: (sourceElement) => executeMacro(macro, sourceElement),
    };
  }
  return null;
}

function voiceDisplayNumberWords(index) {
  switch (Number(index || 0)) {
    case 1:
      return ["一", "壹"];
    case 2:
      return ["二", "两", "贰"];
    case 3:
      return ["三", "叁"];
    case 4:
      return ["四", "肆"];
    case 5:
      return ["五", "伍"];
    case 6:
      return ["六", "陆"];
    case 7:
      return ["七", "柒"];
    case 8:
      return ["八", "捌"];
    case 9:
      return ["九", "玖"];
    case 10:
      return ["十", "拾"];
    default:
      return [];
  }
}

function voiceDisplayTokenCandidates(display) {
  const tokens = [];
  const index = Number(display?.index || 0);
  if (index > 0) {
    const number = String(index);
    tokens.push(
      `e${number}`,
      `${number}屏`,
      `屏${number}`,
      `第${number}屏`,
      `${number}号屏`,
      `第${number}号屏`,
      `显示器${number}`,
      `第${number}显示器`,
    );
    voiceDisplayNumberWords(index).forEach((word) => {
      tokens.push(
        `${word}屏`,
        `第${word}屏`,
        `${word}号屏`,
        `第${word}号屏`,
        `显示器${word}`,
        `第${word}显示器`,
      );
    });
  }
  tokens.push(display?.alias, display?.name, display?.adapter, display?.deviceName, display?.monitorId);
  return [...new Set(tokens.map(normalizeVoiceText).filter((token) => token.length >= 2))];
}

function voiceDisplayFromText(value) {
  const displays = sortedActiveDisplays();
  if (!displays.length) {
    return null;
  }
  if (value.includes("主屏")) {
    return displays.find((display) => display.primary) || null;
  }
  if (value.includes("预览屏") || value.includes("当前预览")) {
    return selectedPreviewDisplay();
  }
  if (value.includes("当前应用所在屏") || value.includes("当前窗口所在屏") || value.includes("前台所在屏")) {
    return foregroundDisplay();
  }
  const candidates = displays.flatMap((display) => voiceDisplayTokenCandidates(display).map((token) => ({ display, token })));
  candidates.sort((a, b) => b.token.length - a.token.length);
  return candidates.find((candidate) => value.includes(candidate.token))?.display || null;
}

function voiceBrightnessLevel(value) {
  if (value.includes("100") || value.includes("一百") || value.includes("满亮") || value.includes("最亮")) {
    return 100;
  }
  if (value.includes("75") || value.includes("七十五") || value.includes("调亮") || value.includes("亮一点")) {
    return 75;
  }
  if (value.includes("50") || value.includes("五十") || value.includes("一半") || value.includes("半亮")) {
    return 50;
  }
  if (value.includes("25") || value.includes("二十五") || value.includes("调暗") || value.includes("暗一点") || value.includes("最低")) {
    return 25;
  }
  return 0;
}

function matchVoiceDisplayCommand(value) {
  const display = voiceDisplayFromText(value);
  const target = display ? castDisplayTarget(display) : "";
  if (!display || !target) {
    return null;
  }
  const has = (...keywords) => keywords.some((keyword) => value.includes(normalizeVoiceText(keyword)));
  const label = displayActionLabel(display);
  const command = (title, config) => ({ label: title, action: { label: title, ...config } });
  const brightness = voiceBrightnessLevel(value);
  if ((has("亮度", "调亮", "亮一点", "调暗", "暗一点", "最亮", "最低") || brightness > 0) && brightness > 0) {
    return command(`${label} 亮度 ${brightness}%`, { type: "system", action: `display_brightness_${brightness}_${target}` });
  }
  if (has("投屏")) {
    return command(`投屏到 ${label}`, { type: "cast-target", targetId: target });
  }
  if (has("预览", "截图", "看看", "看一下", "画面")) {
    return command(`预览 ${label}`, { type: "display-preview", targetId: target });
  }
  if (has("识别", "编号", "标号", "找一下")) {
    return command(`识别 ${label}`, { type: "system", action: `display_identify_${target}` });
  }
  if (has("移到", "移动", "挪到", "切到", "移屏", "移应用")) {
    return command(`当前应用移到 ${label}`, { type: "display-move", targetId: target });
  }
  if (has("关屏", "关闭屏", "关闭显示器", "息屏", "熄屏", "关闭", "关掉")) {
    return command(`关闭 ${label}`, {
      type: "system",
      action: `display_power_off_${target}`,
      confirm: displayPowerOffConfirmMessage(display),
    });
  }
  if (has("开屏", "打开屏", "打开显示器", "唤醒", "亮屏", "打开")) {
    return command(`打开 ${label}`, { type: "system", action: `display_power_on_${target}` });
  }
  return null;
}

function matchVoiceCommand(text) {
  const value = normalizeVoiceText(text);
  if (!value) {
    return null;
  }
  const has = (...keywords) => keywords.some((keyword) => value.includes(keyword));
  const hasAny = (groups) => groups.some((group) => group.every((keyword) => value.includes(keyword)));
  const action = (label, config) => ({ label, action: { label, ...config } });
  const tab = (label, targetTab, groupId = "") => ({ label, tab: targetTab, groupId });
  const mode = (label, targetMode) => ({ label, mode: targetMode });
  const routine = (label, routineId) => ({ label, routineId });
  const shouldControlCast = () => Boolean(state.cast?.active && (state.activeTab === "cast" || has("投屏", "电视")));
  const playbackAction = (label, fallback, castAction) => shouldControlCast()
    ? action(label, { type: "cast-control", action: castAction })
    : action(label, fallback);

  if (has("取消定时", "取消关机", "取消重启")) {
    return action("取消定时", { type: "system", action: "shutdown_cancel" });
  }
  if (has("十五分钟", "15分钟", "一刻钟")) {
    if (has("重启")) {
      return action("15 分钟重启", { type: "system", action: "restart_schedule_900", confirm: "确认 15 分钟后自动重启？" });
    }
    if (has("关机", "睡觉", "睡前")) {
      return action("15 分钟关机", { type: "system", action: "shutdown_schedule_900", confirm: "确认 15 分钟后自动关机？" });
    }
  }
  if (has("三十分钟", "30分钟", "半小时")) {
    if (has("重启")) {
      return action("30 分钟重启", { type: "system", action: "restart_schedule_1800", confirm: "确认 30 分钟后自动重启？" });
    }
    if (has("关机", "睡觉", "睡前")) {
      return action("30 分钟关机", { type: "system", action: "shutdown_schedule_1800", confirm: "确认 30 分钟后自动关机？" });
    }
  }
  if (has("六十分钟", "60分钟", "一小时", "1小时")) {
    if (has("重启")) {
      return action("60 分钟重启", { type: "system", action: "restart_schedule_3600", confirm: "确认 60 分钟后自动重启？" });
    }
    if (has("关机", "睡觉", "睡前")) {
      return action("60 分钟关机", { type: "system", action: "shutdown_schedule_3600", confirm: "确认 60 分钟后自动关机？" });
    }
  }
  if (has("临睡") || (has("睡前") && has("关屏", "熄屏", "息屏", "黑屏", "关闭屏幕"))) {
    return routine("临睡模式", "bedtime");
  }
  if (has("睡前")) {
    return routine("睡前 30", "sleep_30");
  }
  if (has("立即关机") || (has("关机") && !has("分钟", "小时"))) {
    return action("关机", { type: "system", action: "shutdown", confirm: "确认立即关闭电脑？" });
  }
  if (has("重启") && !has("分钟", "小时")) {
    return action("重启", { type: "system", action: "restart", confirm: "确认立即重启电脑？" });
  }
  if (has("睡眠")) {
    return action("睡眠", { type: "system", action: "sleep", confirm: "确认让电脑进入睡眠？" });
  }

  if (hasAny([["投屏", "下一条"], ["待播", "下一条"], ["队列", "下一条"], ["播放", "待播"]])) {
    return action("投屏下一条", { type: "cast-next" });
  }
  const savedCastCommand = matchVoiceSavedCastCommand(value);
  if (savedCastCommand) {
    return savedCastCommand;
  }
  const dynamicActionCommand = matchVoiceDynamicActionCommand(value);
  if (dynamicActionCommand) {
    return dynamicActionCommand;
  }
  if (hasAny([["当前", "下一屏"], ["应用", "下一屏"], ["窗口", "下一屏"], ["前台", "下一屏"], ["移屏", "下一屏"]])) {
    return action("当前应用下一屏", { type: "display-move-next" });
  }
  if (hasAny([["识别", "全部"], ["识别", "所有"], ["全部", "编号"], ["显示器", "编号"], ["屏幕", "编号"]])) {
    return action("识别全部 E 屏", { type: "system", action: "display_identify_all" });
  }
  if (hasAny([
    ["复制", "映射"],
    ["复制", "显示器"],
    ["复制", "e屏"],
    ["复制", "屏幕"],
    ["发我", "映射"],
    ["导出", "映射"],
  ])) {
    return { label: "复制 E 屏映射", run: (sourceElement) => copyDisplayMap(sourceElement) };
  }
  const displayCommand = matchVoiceDisplayCommand(value);
  if (displayCommand) {
    return displayCommand;
  }

  if (has("播放", "暂停", "继续", "停一下", "停下")) {
    return playbackAction("播放 / 暂停", { type: "media", action: "play_pause" }, "play_pause");
  }
  if (has("静音", "取消静音")) {
    return playbackAction("静音", { type: "media", action: "mute" }, "mute");
  }
  if (hasAny([["音量", "大"], ["声音", "大"], ["加", "音量"], ["增大", "音量"]])) {
    return playbackAction("音量 +", { type: "media", action: "volume_up" }, "volume_up");
  }
  if (hasAny([["音量", "小"], ["声音", "小"], ["减", "音量"], ["降低", "音量"]])) {
    return playbackAction("音量 -", { type: "media", action: "volume_down" }, "volume_down");
  }
  if (has("下一集", "下一话", "下一视频")) {
    return playbackAction("下一集", { type: "shortcut", action: "video_next_episode" }, "next_episode");
  }
  if (has("上一集", "上一话", "上一视频")) {
    return playbackAction("上一集", { type: "shortcut", action: "video_prev_episode" }, "prev_episode");
  }
  if (has("下一首", "下一个")) {
    return action("下一首", { type: "media", action: "next" });
  }
  if (has("上一首", "上一个")) {
    return action("上一首", { type: "media", action: "previous" });
  }
  if (has("快进")) {
    return playbackAction("快进", { type: "shortcut", action: "video_seek_forward" }, "seek_forward");
  }
  if (has("快退")) {
    return playbackAction("快退", { type: "shortcut", action: "video_seek_back" }, "seek_back");
  }
  if (has("弹幕", "关弹幕", "开弹幕")) {
    return action("弹幕", { type: "shortcut", action: "video_danmaku_toggle" });
  }
  if (has("网页全屏")) {
    return action("网页全屏", { type: "shortcut", action: "video_web_fullscreen" });
  }
  if (has("播放器全屏")) {
    return action("播放器全屏", { type: "shortcut", action: "video_player_fullscreen" });
  }
  if (has("全屏", "退出全屏")) {
    return playbackAction("全屏", { type: "shortcut", action: "browser_fullscreen" }, "fullscreen");
  }
  if (has("后退", "上一页")) {
    return action("后退", { type: "shortcut", action: "browser_back" });
  }
  if (has("前进", "下一页")) {
    return action("前进", { type: "shortcut", action: "browser_forward" });
  }
  if (has("刷新")) {
    return action("刷新", { type: "shortcut", action: "browser_refresh" });
  }
  if (has("地址栏", "输入网址", "搜索")) {
    return { label: "地址栏", tab: "keyboard", action: { label: "地址栏", type: "shortcut", action: "browser_address" } };
  }
  if (hasAny([["停止", "投屏"], ["结束", "投屏"], ["退出", "投屏"]])) {
    return { label: "停止投屏", castStop: true };
  }
  if (has("返回", "退出")) {
    return action("ESC", { type: "key", key: "esc" });
  }
  if (has("回桌面", "显示桌面", "桌面")) {
    return action("桌面", { type: "shortcut", action: "desktop" });
  }
  if (has("锁屏")) {
    return action("锁屏", { type: "system", action: "lock" });
  }
  if (has("关闭屏幕", "关屏", "息屏", "黑屏", "离开屏幕")) {
    return routine("离开屏幕", "away");
  }
  if (has("唤醒屏幕", "亮屏", "打开屏幕")) {
    return action("唤醒屏幕", { type: "system", action: "display_on" });
  }
  if (has("观影", "看电影")) {
    return routine("观影启动", "cinema");
  }
  if (has("找片")) {
    return { label: "找片", tab: "keyboard", action: { label: "输入网址", type: "shortcut", action: "browser_address" } };
  }

  if (has("触控板", "触摸板")) {
    return mode("触控板", "touch");
  }
  if (has("空鼠", "陀螺仪")) {
    return mode("空鼠", "air");
  }
  if (has("遥控盘", "方向键", "遥控器")) {
    return mode("遥控盘", "button");
  }

  if (hasAny([["分享", "入口"], ["分享", "链接"], ["分享", "遥控"], ["分享", "面板"]])) {
    return { label: "分享当前遥控入口", run: (sourceElement) => shareCurrentRemoteRoute(sourceElement) };
  }
  if (hasAny([["复制", "入口"], ["复制", "链接"], ["复制", "遥控"], ["复制", "面板"]])) {
    return { label: "复制当前遥控入口", run: (sourceElement) => copyCurrentRemoteRoute(sourceElement) };
  }
  if (hasAny([["当前", "首屏"], ["当前", "dock"], ["入口", "首屏"], ["面板", "首屏"]])) {
    return { label: "当前入口放到快捷场景", run: (sourceElement) => pinCurrentRouteToThumbFlow(sourceElement) };
  }
  if (hasAny([["当前", "快捷"], ["入口", "快捷"], ["面板", "快捷"], ["当前", "3x3"]])) {
    return { label: "当前入口放到快捷", run: (sourceElement) => pinCurrentRouteToPrimary(sourceElement) };
  }

  if (has("投屏")) {
    return tab("投屏", "cast");
  }
  if (has("浏览器")) {
    return tab("浏览器", "browser");
  }
  if (has("视频", "媒体")) {
    return tab("视频", "media");
  }
  if (has("键盘", "输入")) {
    return tab("键盘", "keyboard");
  }
  if (has("文件")) {
    return tab("文件", "files");
  }
  if (has("启动", "应用")) {
    return tab("启动", "launch");
  }
  if (has("系统")) {
    return tab("系统", "system");
  }
  if (has("自定", "宏命令", "自定义")) {
    return tab("自定", "custom");
  }
  if (has("设置")) {
    return tab("设置", "settings");
  }

  return null;
}

async function executeVoiceCommand(command) {
  const sourceElement = ui.settingsVoiceCard || ui.voiceStartButton;
  let navigated = false;
  if (command.mode) {
    setControlMode(command.mode);
    navigated = true;
  }
  if (command.tab) {
    setActiveTab(command.tab, { openDrawer: true });
    navigated = true;
    if (command.groupId) {
      setActiveSubcategory(command.tab, command.groupId, true);
    }
  }
  if (command.routineId) {
    const routine = ROUTINES.find((item) => item.id === command.routineId);
    if (routine) {
      return executeRoutine(routine, sourceElement);
    }
  }
  if (command.castStop) {
    return stopRemoteCast();
  }
  if (command.run) {
    return command.run(sourceElement);
  }
  if (command.action) {
    return executeAction(command.action, sourceElement);
  }
  if (navigated) {
    flashElement(sourceElement);
    return true;
  }
  showToast(`已切到${command.label}`);
  flashElement(sourceElement);
  return true;
}

function actionPayload(config) {
  switch (config.type) {
    case "key":
      return { type: "key", key: config.key, modifiers: config.modifiers || [] };
    case "text":
      return { type: "text", text: config.text || "" };
    case "shortcut":
    case "media":
      return { type: config.type, action: config.action };
    case "system":
      return { type: "system", action: config.action, confirm: Boolean(config.confirm) };
    case "macro":
      return { type: "macro", targetId: config.targetId, confirm: Boolean(config.confirm) };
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
  ui.confirmSheet.addEventListener("pointerdown", (event) => {
    if (!state.confirmResolve || !state.confirmHoldTimer) {
      return;
    }
    const secondaryPointer = state.confirmPointerId === null || event.pointerId !== state.confirmPointerId;
    if (!secondaryPointer) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    cancelConfirmHold();
  }, true);
  ui.confirmSheet.addEventListener("pointerup", (event) => {
    if (event.target?.dataset?.confirmCancel !== undefined) {
      resolveConfirm(false);
    }
  });
  ui.confirmHoldButton.addEventListener("pointerdown", startConfirmHold);
  ui.confirmHoldButton.addEventListener("pointermove", handleConfirmPointerMove);
  ui.confirmHoldButton.addEventListener("pointerup", finishConfirmPointer);
  ui.confirmHoldButton.addEventListener("pointerleave", finishConfirmPointer);
  ui.confirmHoldButton.addEventListener("pointercancel", finishConfirmPointer);
  ui.confirmHoldButton.addEventListener("lostpointercapture", finishConfirmPointer);
  ui.confirmHoldButton.addEventListener("keydown", (event) => {
    if ((event.key === "Enter" || event.key === " ") && !event.repeat) {
      startConfirmHold(event);
    }
  });
  ui.confirmHoldButton.addEventListener("keyup", (event) => {
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      cancelConfirmHold();
    }
  });
  ui.confirmHoldButton.addEventListener("blur", cancelConfirmHold);
  document.addEventListener("keydown", (event) => {
    if (state.confirmResolve) {
      if (event.key === "Escape") {
        resolveConfirm(false);
      } else if (event.key === "Tab") {
        const focusable = [ui.confirmCancel, ui.confirmHoldButton];
        const currentIndex = focusable.indexOf(document.activeElement);
        const nextIndex = event.shiftKey
          ? (currentIndex <= 0 ? focusable.length - 1 : currentIndex - 1)
          : (currentIndex < 0 || currentIndex === focusable.length - 1 ? 0 : currentIndex + 1);
        event.preventDefault();
        focusable[nextIndex].focus({ preventScroll: true });
      }
    } else if (event.key === "Escape" && ui.commandSearchPanel && !ui.commandSearchPanel.classList.contains("hidden")) {
      closeQuickCommandSearch();
    }
  });
  window.addEventListener("blur", cancelConfirmHold);
}

function confirmWithHold(title, message) {
  return new Promise((resolve) => {
    cancelConfirmHold();
    state.confirmReturnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    state.confirmResolve = resolve;
    ui.confirmTitle.textContent = title;
    ui.confirmMessage.textContent = message;
    ui.confirmHoldFill.style.transform = "scaleX(0)";
    ui.confirmSheet.classList.remove("hidden");
    ui.confirmSheet.setAttribute("aria-hidden", "false");
    ui.confirmCancel.focus({ preventScroll: true });
  });
}

function startConfirmHold(event) {
  if (!state.confirmResolve) {
    return;
  }
  const pointerId = Number.isFinite(event.pointerId) ? event.pointerId : null;
  if (pointerId !== null && ((event.button !== undefined && event.button !== 0) || event.isPrimary === false)) {
    event.preventDefault();
    cancelConfirmHold();
    return;
  }
  event.preventDefault();
  if (state.confirmHoldTimer) {
    return;
  }
  if (pointerId !== null) {
    if (state.confirmPointerId !== null) {
      cancelConfirmHold();
      return;
    }
    state.confirmPointerId = pointerId;
    state.confirmPointerStartX = event.clientX;
    state.confirmPointerStartY = event.clientY;
  } else if (state.confirmPointerId !== null) {
    return;
  }
  const holdMs = 1000;
  state.confirmHoldStartedAt = performance.now();
  ui.confirmHoldButton.classList.add("is-holding");
  if (pointerId !== null) {
    try {
      ui.confirmHoldButton.setPointerCapture?.(pointerId);
      state.confirmPointerCaptured = Boolean(ui.confirmHoldButton.hasPointerCapture?.(pointerId));
    } catch {
      state.confirmPointerCaptured = false;
    }
  }
  const tick = () => {
    if (state.confirmPointerCaptured && state.confirmPointerId !== null && !ui.confirmHoldButton.hasPointerCapture?.(state.confirmPointerId)) {
      cancelConfirmHold();
      return;
    }
    const progress = Math.min(1, (performance.now() - state.confirmHoldStartedAt) / holdMs);
    ui.confirmHoldFill.style.transform = `scaleX(${progress})`;
  };
  tick();
  state.confirmProgressTimer = window.setInterval(tick, 50);
  state.confirmHoldTimer = window.setTimeout(() => {
    resolveConfirm(true);
  }, holdMs);
}

function handleConfirmPointerMove(event) {
  if (state.confirmPointerId === null || event.pointerId !== state.confirmPointerId) {
    return;
  }
  const rect = ui.confirmHoldButton.getBoundingClientRect();
  const outside = event.clientX < rect.left - CONFIRM_HOLD_BOUNDARY_SLOP_PX ||
    event.clientX > rect.right + CONFIRM_HOLD_BOUNDARY_SLOP_PX ||
    event.clientY < rect.top - CONFIRM_HOLD_BOUNDARY_SLOP_PX ||
    event.clientY > rect.bottom + CONFIRM_HOLD_BOUNDARY_SLOP_PX;
  const moved = Math.hypot(
    event.clientX - state.confirmPointerStartX,
    event.clientY - state.confirmPointerStartY,
  ) > CONFIRM_HOLD_POINTER_SLOP_PX;
  if (outside || moved) {
    cancelConfirmHold();
  }
}

function finishConfirmPointer(event) {
  if (state.confirmPointerId === null || event.pointerId !== state.confirmPointerId) {
    return;
  }
  cancelConfirmHold();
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
  const pointerId = state.confirmPointerId;
  state.confirmPointerId = null;
  state.confirmPointerStartX = 0;
  state.confirmPointerStartY = 0;
  state.confirmPointerCaptured = false;
  if (Number.isFinite(pointerId) && ui.confirmHoldButton?.hasPointerCapture?.(pointerId)) {
    try {
      ui.confirmHoldButton.releasePointerCapture(pointerId);
    } catch {
      // Pointer capture can disappear when the page loses focus.
    }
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
  ui.confirmSheet.setAttribute("aria-hidden", "true");
  const returnFocus = state.confirmReturnFocus;
  state.confirmReturnFocus = null;
  returnFocus?.focus?.({ preventScroll: true });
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
    syncAuthCookie();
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
  const requestSeq = ++state.bootstrapRequestSeq;
  const castRequestSeq = ++state.castStatusRequestSeq;
  try {
    const data = await request("/api/bootstrap", { method: "GET", auth: true });
    if (requestSeq !== state.bootstrapRequestSeq) {
      return false;
    }
    state.bootstrap = data;
    const applyCast = castRequestSeq === state.castStatusRequestSeq;
    if (applyCast) {
      state.castStatusUnavailable = false;
    }
    renderBootstrap(data, { applyCast });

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
    return true;
  } catch (error) {
    if (requestSeq !== state.bootstrapRequestSeq) {
      return false;
    }
    if (!silent) {
      showToast(error.message);
    }
    setConnectionState("服务不可达", "status-danger");
    if (castRequestSeq === state.castStatusRequestSeq) {
      markCastStatusUnavailable();
    }
    return false;
  }
}

function castStatusNeedsPolling(status = state.cast) {
  return Boolean(status?.active || castNeedsRecovery(status));
}

async function refreshCastStatus(silent = true) {
  if (!state.token || !state.bootstrap?.paired || !castStatusNeedsPolling()) {
    return false;
  }
  const requestSeq = ++state.castStatusRequestSeq;
  try {
    const status = await request("/api/cast/status", { method: "GET", auth: true });
    if (requestSeq !== state.castStatusRequestSeq) {
      return false;
    }
    state.castStatusUnavailable = false;
    state.cast = status || null;
    renderRemoteCast(state.cast);
    return true;
  } catch (error) {
    if (requestSeq !== state.castStatusRequestSeq) {
      return false;
    }
    markCastStatusUnavailable();
    if (!silent) {
      showToast(error.message);
    }
    return false;
  }
}

function markCastStatusUnavailable() {
  if (!castStatusNeedsPolling()) {
    return;
  }
  state.castStatusUnavailable = true;
  renderRemoteCast(state.cast);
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
    syncAuthCookie();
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

function renderBootstrap(data, options = {}) {
  if (options.applyCast !== false) {
    state.cast = data.cast || null;
  }
  state.browserSource = data.browserSource || null;
  state.castCompatibility = data.castCompatibility || null;
  if (data.castQueue) {
    applyCastQueueResponse(data.castQueue);
  }
  applyCastFavoritesResponse(data.castFavorites);
  applyCastHistoryResponse(data.castHistory);
  state.displays = data.displays || [];
  state.displayError = data.displayError || "";
  pruneDisplayCapabilities();
  state.discovery = data.discovery || null;
  state.wakeTargets = data.wakeTargets || [];
  state.wakeAdapters = data.wakeAdapters || [];
  state.files = data.files || [];
  state.foregroundWindow = data.foregroundWindow || null;
  state.foregroundError = data.foregroundError || "";
  state.sceneSuggestion = data.sceneSuggestion || null;
  syncHostsFromBootstrap(data);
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
    if (data.canControl) {
      state.takeoverRequesting = false;
      const connectionLabel = state.wsReady ? "主控已连接" : "等待主控连接";
      const controllerLabel = state.wsReady ? `已配对：${data.deviceLabel || state.deviceLabel || "本机"}` : connectionLabel;
      setConnectionState(connectionLabel, state.wsReady ? "status-ok" : "status-pending", controllerLabel);
      ui.lockBanner.classList.add("hidden");
      ui.lockBanner.replaceChildren();
      renderSceneSuggestion(data);
    } else {
      if (state.takeoverRequesting && !isOwnTakeoverPending(data)) {
        state.takeoverRequesting = false;
      }
      setConnectionState("主控被占用", "status-danger", `主控被 ${data.controllerLabel || "其他设备"} 占用`);
      renderControlLockBanner(data);
      renderSceneSuggestion(null);
    }
  } else {
    ui.pairScreen.classList.remove("hidden");
    ui.remoteScreen.classList.add("hidden");
    document.body.classList.remove("is-remote-active");
    setConnectionState(data.requiresPairCode === false ? "可信局域网连接中" : "等待配对", "status-pending");
    ui.lockBanner.classList.add("hidden");
    renderSceneSuggestion(null);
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
  renderMacros(data.macros || []);
  renderDisplayList(state.displays, state.displayError);
  renderForegroundWindowCard();
  renderCastFavorites();
  renderCastHistory();
  renderWakeManager();
  renderSharedFiles();
  void consumePendingSharedFile();
  void consumePendingSharedCast(data);
  renderRemoteCast(state.cast);
  renderCastCompatibility();
  renderScheduledShutdown(data.scheduledShutdown);
  syncDragState();
  renderCommandSearchResults();
}

function renderSceneSuggestion(data) {
  if (!ui.sceneSuggestionCard) {
    return;
  }
  const suggestion = data?.sceneSuggestion;
  const windowInfo = data?.foregroundWindow || {};
  if (!data?.canControl || !suggestion || suggestion.confidence === "low" || suggestion.tab === state.activeTab) {
    ui.sceneSuggestionCard.classList.add("hidden");
    return;
  }
  ui.sceneSuggestionBadge.textContent = suggestion.label || "当前窗口";
  ui.sceneSuggestionTitle.textContent = foregroundWindowLabel(windowInfo);
  ui.sceneSuggestionHint.textContent = suggestion.hint || "切到推荐面板";
  ui.sceneSuggestionButton.textContent = sceneSuggestionButtonLabel(suggestion);
  ui.sceneSuggestionCard.classList.remove("hidden");
}

function foregroundWindowLabel(windowInfo) {
  const title = String(windowInfo?.title || "").trim();
  if (title) {
    return title.length > 42 ? `${title.slice(0, 42)}...` : title;
  }
  return String(windowInfo?.process || "").trim() || "当前前台窗口";
}

function foregroundWindowMeta(windowInfo, error = "") {
  if (error) {
    return `读取失败：${error}`;
  }
  const parts = [
    foregroundDisplayMeta(windowInfo),
    windowInfo?.process ? `进程 ${windowInfo.process}` : "",
    windowInfo?.pid ? `PID ${windowInfo.pid}` : "",
    windowInfo?.className ? `类 ${windowInfo.className}` : "",
  ].filter(Boolean);
  return parts.join(" · ") || "将移动当前前台窗口";
}

function foregroundDisplayMeta(windowInfo) {
  if (windowInfo?.displayIndex) {
    return `位于 E${windowInfo.displayIndex}`;
  }
  if (windowInfo?.displayName) {
    return windowInfo.displayName;
  }
  return "";
}

function renderForegroundWindowCard() {
  if (!ui.foregroundWindowCard || !ui.foregroundWindowTitle || !ui.foregroundWindowMeta) {
    return;
  }
  const windowInfo = state.foregroundWindow || {};
  ui.foregroundWindowTitle.textContent = foregroundWindowLabel(windowInfo);
  ui.foregroundWindowMeta.textContent = foregroundWindowMeta(windowInfo, state.foregroundError);
  const previewDisplay = selectedPreviewDisplay();
  const canMove = Boolean(previewDisplay && castDisplayTarget(previewDisplay) && !state.displayError);
  const nextDisplay = nextForegroundDisplay();
  const canMoveNext = Boolean(nextDisplay && castDisplayTarget(nextDisplay) && !state.displayError);
  if (ui.foregroundMoveNextButton) {
    ui.foregroundMoveNextButton.disabled = !canMoveNext;
    ui.foregroundMoveNextButton.textContent = nextDisplay?.index ? `下一屏 E${nextDisplay.index}` : "下一屏";
  }
  if (ui.foregroundMovePreviewButton) {
    ui.foregroundMovePreviewButton.disabled = !canMove;
    ui.foregroundMovePreviewButton.textContent = previewDisplay?.index ? `预览 E${previewDisplay.index}` : "预览屏";
  }
}

function selectedPreviewDisplay() {
  const target = state.previewDisplayID;
  if (target) {
    const selected = displayByTarget(target);
    if (selected) {
      return selected;
    }
  }
  return state.displays.find((display) => display.primary) || state.displays[0] || null;
}

function displayByTarget(target) {
  const value = String(target || "").trim();
  if (!value) {
    return null;
  }
  return (state.displays || []).find((display) => {
    const index = Number(display.index || 0);
    return castDisplayTarget(display) === value ||
      display.id === value ||
      display.deviceName === value ||
      display.monitorId === value ||
      (index > 0 && (value === `display-${index}` || value === `e${index}` || value === String(index)));
  }) || null;
}

function sortedActiveDisplays() {
  return [...(state.displays || [])]
    .filter((display) => castDisplayTarget(display))
    .sort((a, b) => (a.index || 0) - (b.index || 0));
}

function foregroundDisplay() {
  const info = state.foregroundWindow || {};
  const displayID = String(info.displayId || "").trim();
  if (displayID) {
    const byID = state.displays.find((display) => castDisplayTarget(display) === displayID || display.id === displayID);
    if (byID) {
      return byID;
    }
  }
  const displayIndex = Number(info.displayIndex || 0);
  if (displayIndex > 0) {
    const byIndex = state.displays.find((display) => Number(display.index || 0) === displayIndex);
    if (byIndex) {
      return byIndex;
    }
  }
  return null;
}

function nextForegroundDisplay() {
  const displays = sortedActiveDisplays();
  if (displays.length < 2) {
    return null;
  }
  const current = foregroundDisplay() || selectedPreviewDisplay();
  const currentTarget = current ? castDisplayTarget(current) : "";
  const currentIndex = currentTarget ? displays.findIndex((display) => castDisplayTarget(display) === currentTarget) : -1;
  return displays[(currentIndex >= 0 ? currentIndex + 1 : 0) % displays.length];
}

function syncPreviewDisplayActions() {
  const display = selectedPreviewDisplay();
  const target = display ? castDisplayTarget(display) : "";
  const disabled = Boolean(state.displayError || !target);
  const label = display ? displayActionLabel(display) : "当前屏幕";
  if (ui.previewIdentifyButton) {
    ui.previewIdentifyButton.disabled = disabled;
    ui.previewIdentifyButton.textContent = `识别 ${label}`;
  }
  if (ui.previewRefreshButton) {
    ui.previewRefreshButton.disabled = disabled;
    ui.previewRefreshButton.textContent = `刷新 ${label}`;
  }
  if (ui.displayIdentifyAllButton) {
    ui.displayIdentifyAllButton.disabled = Boolean(state.displayError || sortedActiveDisplays().length === 0);
  }
  if (ui.displayCopyMapButton) {
    ui.displayCopyMapButton.disabled = Boolean(!state.displayError && sortedActiveDisplays().length === 0);
  }
}

function moveForegroundWindowToPreview(sourceElement) {
  const display = selectedPreviewDisplay();
  return moveForegroundWindowToDisplay(display, sourceElement, `当前应用移到 ${displayActionLabel(display)}`, "先选择要移动到的 E 屏");
}

async function moveForegroundWindowToNextDisplay(sourceElement) {
  const display = nextForegroundDisplay();
  if (!display || !castDisplayTarget(display)) {
    showToast(sortedActiveDisplays().length < 2 ? "需要至少两个显示器" : "没有可切换的 E 屏");
    return false;
  }
  return moveForegroundWindowToDisplay(display, sourceElement, `当前应用下一屏 ${displayActionLabel(display)}`);
}

async function moveForegroundWindowToDisplay(display, sourceElement, label = "", emptyMessage = "显示器不可用") {
  const target = display ? castDisplayTarget(display) : "";
  if (!target) {
    showToast(emptyMessage);
    return false;
  }
  const ok = await executeAction({
    type: "system",
    label: label || `当前应用移到 ${displayActionLabel(display)}`,
    action: `window_move_display_${target}`,
  }, sourceElement);
  if (ok) {
    syncForegroundWindowMove(display);
  }
  return ok;
}

function syncForegroundWindowMove(display) {
  const target = castDisplayTarget(display);
  if (!target) {
    return;
  }
  const current = state.foregroundWindow || {};
  state.foregroundWindow = {
    ...current,
    displayId: target,
    displayIndex: display.index || current.displayIndex,
    displayName: displayPreferredName(display) || current.displayName,
    x: Number.isFinite(display.x) ? display.x : current.x,
    y: Number.isFinite(display.y) ? display.y : current.y,
    width: display.width || current.width,
    height: display.height || current.height,
  };
  state.foregroundError = "";
  state.previewDisplayID = target;
  renderDisplayList(state.displays, state.displayError);
  renderForegroundWindowCard();
}

function identifyPreviewDisplay(sourceElement) {
  const display = selectedPreviewDisplay();
  const target = display ? castDisplayTarget(display) : "";
  if (!target) {
    showToast("先选择要识别的 E 屏");
    return false;
  }
  return executeAction({
    type: "system",
    label: `识别 E${display.index || "?"}`,
    action: `display_identify_${target}`,
  }, sourceElement);
}

function identifyAllDisplays(sourceElement) {
  if (state.displayError || sortedActiveDisplays().length === 0) {
    showToast(state.displayError || "没有可识别的 E 屏");
    return false;
  }
  return executeAction({
    type: "system",
    label: "识别全部 E 屏",
    action: "display_identify_all",
  }, sourceElement);
}

function sceneSuggestionButtonLabel(suggestion) {
  const scene = SCENE_TABS.find((item) => item.tab === suggestion?.tab);
  return scene ? `切到${scene.label}` : "切换";
}

function applySceneSuggestion() {
  const suggestion = state.sceneSuggestion;
  if (!suggestion?.tab || !ACTION_GROUPS[suggestion.tab]) {
    return;
  }
  setActiveTab(suggestion.tab, { openDrawer: true });
  if (suggestion.group) {
    setActiveSubcategory(suggestion.tab, suggestion.group, true);
  }
  ui.sceneSuggestionCard?.classList.add("hidden");
}

function syncHostsFromBootstrap(data) {
  const nextHosts = [];
  const current = createCurrentHostEntry(data);
  if (current) {
    nextHosts.push(current);
  }
  nextHosts.push(...hostsFromDiscovery(data.discovery));
  mergeHostHistory(nextHosts);
  renderHostLists();
}

function createCurrentHostEntry(data) {
  const primaryURL = normalizeRemoteURL(data.primaryURL || window.location.href);
  if (!primaryURL) {
    return null;
  }
  const now = new Date().toISOString();
  return {
    id: String(data.hostId || "").trim() || hostOrigin(primaryURL),
    name: data.deviceName || "CAATV Host",
    primaryURL,
    urls: mergeURLLists([primaryURL], data.urls || []),
    source: "当前",
    lastSeenAt: now,
    lastConnectedAt: now,
  };
}

function hostsFromDiscovery(discovery) {
  return (discovery?.devices || []).map((device) => {
    const addressURL = device.address && device.port ? `http://${formatHostAddress(device.address)}:${device.port}/remote` : "";
    const primaryURL = normalizeRemoteURL(device.primaryURL || device.urls?.[0] || addressURL);
    if (!primaryURL) {
      return null;
    }
    return {
      id: String(device.id || "").trim() || hostOrigin(primaryURL),
      name: device.name || device.hostname || "CAATV Host",
      primaryURL,
      urls: mergeURLLists([primaryURL], device.urls || [], [addressURL]),
      source: device.source || "Bonjour",
      lastSeenAt: normalizeTime(device.lastSeen || device.lastSeenAt) || new Date().toISOString(),
    };
  }).filter(Boolean);
}

function formatHostAddress(address) {
  return address.includes(":") && !address.startsWith("[") ? `[${address}]` : address;
}

function mergeHostHistory(hosts) {
  if (!hosts.length) {
    renderHostLists();
    return;
  }
  state.hostHistory = normalizeHostHistory([...state.hostHistory, ...hosts]);
  saveHostHistory();
}

function saveHostHistory() {
  localStorage.setItem(STORAGE_KEYS.hostHistory, JSON.stringify(state.hostHistory));
}

function normalizeHostHistory(hosts) {
  const byKey = new Map();
  hosts.forEach((entry) => {
    const host = sanitizeHostEntry(entry);
    if (!host) {
      return;
    }
    const key = hostKey(host);
    const existing = byKey.get(key);
    if (!existing) {
      byKey.set(key, host);
      return;
    }
    byKey.set(key, {
      ...existing,
      ...host,
      name: host.name || existing.name,
      primaryURL: host.primaryURL || existing.primaryURL,
      urls: mergeURLLists(existing.urls || [], host.urls || []),
      source: host.source || existing.source,
      lastSeenAt: maxTime(existing.lastSeenAt, host.lastSeenAt),
      lastConnectedAt: maxTime(existing.lastConnectedAt, host.lastConnectedAt),
    });
  });
  return [...byKey.values()].sort(compareHostsByRecency).slice(0, MAX_HOST_HISTORY);
}

function sanitizeHostEntry(entry) {
  if (!entry || typeof entry !== "object") {
    return null;
  }
  const primaryURL = normalizeRemoteURL(entry.primaryURL || entry.url || entry.urls?.[0]);
  if (!primaryURL) {
    return null;
  }
  const name = String(entry.name || entry.deviceName || "CAATV Host").trim().slice(0, 48) || "CAATV Host";
  const source = String(entry.source || "历史").trim().slice(0, 24) || "历史";
  return {
    id: String(entry.id || "").trim() || hostOrigin(primaryURL),
    name,
    primaryURL,
    urls: mergeURLLists([primaryURL], entry.urls || []),
    source,
    lastSeenAt: normalizeTime(entry.lastSeenAt || entry.lastSeen || entry.updatedAt),
    lastConnectedAt: normalizeTime(entry.lastConnectedAt || entry.connectedAt),
  };
}

function compareHostsByRecency(a, b) {
  const aTime = Date.parse(a.lastConnectedAt || a.lastSeenAt || "") || 0;
  const bTime = Date.parse(b.lastConnectedAt || b.lastSeenAt || "") || 0;
  if (aTime !== bTime) {
    return bTime - aTime;
  }
  return String(a.name || "").localeCompare(String(b.name || ""), "zh-CN");
}

function mergeURLLists(...groups) {
  const urls = [];
  const seen = new Set();
  groups.flat().forEach((value) => {
    const url = normalizeRemoteURL(value);
    if (!url || seen.has(url)) {
      return;
    }
    seen.add(url);
    urls.push(url);
  });
  return urls.slice(0, 5);
}

function normalizeRemoteURL(value) {
  if (!value || typeof value !== "string") {
    return "";
  }
  try {
    const url = new URL(value, window.location.href);
    if (!["http:", "https:"].includes(url.protocol)) {
      return "";
    }
    url.pathname = "/remote";
    url.search = "";
    url.hash = "";
    return url.toString();
  } catch {
    return "";
  }
}

function hostOrigin(value) {
  const remoteURL = normalizeRemoteURL(value);
  if (!remoteURL) {
    return "";
  }
  try {
    return new URL(remoteURL).origin;
  } catch {
    return "";
  }
}

function hostKey(host) {
  return host.id || hostOrigin(host.primaryURL) || host.primaryURL;
}

function normalizeTime(value) {
  if (!value) {
    return "";
  }
  const parsed = new Date(value);
  return Number.isNaN(parsed.getTime()) ? "" : parsed.toISOString();
}

function maxTime(a, b) {
  const aTime = Date.parse(a || "") || 0;
  const bTime = Date.parse(b || "") || 0;
  if (!aTime && !bTime) {
    return "";
  }
  return new Date(Math.max(aTime, bTime)).toISOString();
}

function importTransferredHosts() {
  const url = new URL(window.location.href);
  const value = url.searchParams.get("hosts");
  if (!value) {
    return;
  }
  const imported = decodeHostTransfer(value);
  if (imported.length) {
    state.hostHistory = normalizeHostHistory([...state.hostHistory, ...imported]);
    saveHostHistory();
  }
  url.searchParams.delete("hosts");
  window.history.replaceState({ caatvRoute: true }, "", `${url.pathname}${url.search}${url.hash}`);
}

function encodeHostTransfer(hosts) {
  try {
    const slim = normalizeHostHistory(hosts).slice(0, 8).map((host) => ({
      id: host.id,
      name: host.name,
      primaryURL: host.primaryURL,
      urls: host.urls,
      source: host.source,
      lastSeenAt: host.lastSeenAt,
      lastConnectedAt: host.lastConnectedAt,
    }));
    const bytes = new TextEncoder().encode(JSON.stringify(slim));
    let binary = "";
    bytes.forEach((byte) => {
      binary += String.fromCharCode(byte);
    });
    return btoa(binary).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "");
  } catch {
    return "";
  }
}

function decodeHostTransfer(value) {
  try {
    const padded = `${value}${"=".repeat((4 - (value.length % 4)) % 4)}`.replace(/-/g, "+").replace(/_/g, "/");
    const binary = atob(padded);
    const bytes = Uint8Array.from(binary, (char) => char.charCodeAt(0));
    const parsed = JSON.parse(new TextDecoder().decode(bytes));
    return Array.isArray(parsed) ? normalizeHostHistory(parsed) : [];
  } catch {
    return [];
  }
}

function renderHostLists() {
  const discovery = state.discovery || {};
  const count = discovery.devices?.length || 0;
  const statusText = count ? `${discovery.status || "Bonjour 已发现"} · ${count} 台` : (discovery.status || "暂无 Bonjour 发现");
  [ui.hostDiscoveryStatus, ui.pairHostDiscoveryStatus].filter(Boolean).forEach((target) => {
    target.textContent = statusText;
  });

  const hosts = [...state.hostHistory].sort(compareHostsForDisplay);
  renderHostList(ui.hostList, hosts);
  renderHostList(ui.pairHostList, hosts);
  ui.pairHostsCard?.classList.toggle("hidden", hosts.length === 0);
}

function compareHostsForDisplay(a, b) {
  const currentDelta = Number(isCurrentHost(b)) - Number(isCurrentHost(a));
  if (currentDelta !== 0) {
    return currentDelta;
  }
  return compareHostsByRecency(a, b);
}

function renderHostList(container, hosts) {
  if (!container) {
    return;
  }
  if (!hosts.length) {
    const empty = document.createElement("div");
    empty.className = "display-empty inline-note";
    empty.textContent = "暂无历史主机";
    container.replaceChildren(empty);
    return;
  }
  container.replaceChildren(...hosts.map(createHostCard));
}

function createHostCard(host) {
  const current = isCurrentHost(host);
  const card = document.createElement("article");
  card.className = "host-card";
  card.classList.toggle("is-current", current);

  const head = document.createElement("div");
  head.className = "host-card-head";

  const badge = document.createElement("span");
  badge.className = "host-card-badge";
  badge.setAttribute("aria-hidden", "true");
  badge.textContent = current ? "本" : "▣";
  head.appendChild(badge);

  const title = document.createElement("div");
  title.className = "host-card-title";
  const name = document.createElement("strong");
  name.textContent = host.name || "CAATV Host";
  title.appendChild(name);
  const url = document.createElement("small");
  url.textContent = hostOrigin(host.primaryURL) || host.primaryURL;
  title.appendChild(url);
  head.appendChild(title);
  card.appendChild(head);

  const meta = document.createElement("div");
  meta.className = "host-card-meta";
  const source = document.createElement("span");
  source.textContent = current ? "当前连接" : (host.source || "历史");
  meta.appendChild(source);
  const seen = document.createElement("span");
  seen.textContent = formatHostSeen(host);
  meta.appendChild(seen);
  card.appendChild(meta);

  const actions = document.createElement("div");
  actions.className = "host-card-actions";
  if (current) {
    const pill = document.createElement("span");
    pill.className = "host-current-pill";
    pill.textContent = "当前主机";
    actions.appendChild(pill);
  } else {
    const switchButton = document.createElement("button");
    switchButton.type = "button";
    switchButton.className = "primary-button host-switch-button";
    switchButton.textContent = "切换";
    switchButton.addEventListener("click", () => switchHost(host));
    actions.appendChild(switchButton);
  }

  const forgetButton = document.createElement("button");
  forgetButton.type = "button";
  forgetButton.className = "action-button host-forget-button";
  forgetButton.textContent = current ? "保留" : "忘记";
  forgetButton.disabled = current;
  forgetButton.addEventListener("click", () => forgetHost(host));
  actions.appendChild(forgetButton);
  card.appendChild(actions);

  return card;
}

function isCurrentHost(host) {
  if (!host) {
    return false;
  }
  const currentID = state.bootstrap?.hostId || "";
  if (currentID && host.id === currentID) {
    return true;
  }
  return hostOrigin(host.primaryURL) === window.location.origin;
}

function formatHostSeen(host) {
  if (isCurrentHost(host)) {
    return "在线";
  }
  const value = host.lastConnectedAt || host.lastSeenAt;
  return value ? `最近 ${formatDateTime(value)}` : "历史记录";
}

function switchHost(host) {
  if (isCurrentHost(host)) {
    showToast("已经在当前主机");
    return;
  }
  const target = buildHostSwitchURL(host);
  if (!target) {
    showToast("主机地址不可用");
    return;
  }
  window.location.assign(target);
}

function buildHostSwitchURL(host) {
  const primaryURL = normalizeRemoteURL(host.primaryURL);
  if (!primaryURL) {
    return "";
  }
  const url = new URL(primaryURL);
  const transfer = encodeHostTransfer([...state.hostHistory, createCurrentHostEntry(state.bootstrap || {})].filter(Boolean));
  if (transfer) {
    url.searchParams.set("hosts", transfer);
  }
  return url.toString();
}

function forgetHost(host) {
  const key = hostKey(host);
  state.hostHistory = state.hostHistory.filter((item) => hostKey(item) !== key);
  saveHostHistory();
  renderHostLists();
}

async function refreshHostDiscovery(sourceElement) {
  if (state.hostDiscoveryRefreshing) {
    return;
  }
  state.hostDiscoveryRefreshing = true;
  setHostRefreshState(true);
  try {
    const discovery = await request("/api/discovery", { method: "POST", auth: false });
    state.discovery = discovery;
    mergeHostHistory(hostsFromDiscovery(discovery));
    renderHostLists();
    flashElement(sourceElement);
    showToast("主机列表已刷新");
    await refreshBootstrap(true);
  } catch (error) {
    showToast(error.message);
  } finally {
    state.hostDiscoveryRefreshing = false;
    setHostRefreshState(false);
  }
}

function setHostRefreshState(loading) {
  [ui.refreshHostDiscoveryButton, ui.pairRefreshHostDiscoveryButton].filter(Boolean).forEach((button) => {
    button.disabled = loading;
    button.textContent = loading ? "刷新中" : "刷新";
  });
}

function isOwnTakeoverPending(data) {
  const takeover = data.controlTakeover;
  if (!takeover?.active) {
    return false;
  }
  const label = data.deviceLabel || state.deviceLabel;
  return Boolean(label && takeover.requesterLabel === label);
}

function renderControlLockBanner(data) {
  ui.lockBanner.replaceChildren();
  const text = document.createElement("span");
  text.textContent = `当前主控：${data.controllerLabel || "其他设备"}`;
  ui.lockBanner.appendChild(text);

  const button = document.createElement("button");
  button.type = "button";
  button.className = "takeover-request-button";
  button.textContent = state.takeoverRequesting ? "已请求" : "请求接管";
  button.disabled = state.takeoverRequesting;
  button.addEventListener("click", requestControlTakeover);
  ui.lockBanner.appendChild(button);
  ui.lockBanner.classList.remove("hidden");
}

async function requestControlTakeover() {
  if (state.takeoverRequesting) {
    return;
  }
  state.takeoverRequesting = true;
  try {
    const info = await request("/api/control/takeover/request", { method: "POST", auth: true });
    if (info.active) {
      showToast("接管请求已发送到桌面端");
    } else {
      showToast("当前已可接管");
    }
    await refreshBootstrap(true);
  } catch (error) {
    state.takeoverRequesting = false;
    showToast(error.message);
  }
}

function renderLaunchers(launchers, tvProfiles, syncPanel = true) {
  state.launchers = launchers;
  state.tvProfiles = tvProfiles;
  const sortedTVProfiles = sortTVProfilesByLauncherUsage(tvProfiles);
  const shortcutLaunchers = launcherShortcutItems(launchers);
  const recentLaunchItems = recentLaunchTargets(launchers, sortedTVProfiles);
  ui.launcherGrid.replaceChildren(...launchers.map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.tvGrid.replaceChildren(...sortedTVProfiles.map((profile) => createLaunchCard(profile, "tv")));
  ui.quickLaunchGrid?.replaceChildren(...shortcutLaunchers.slice(0, 3).map((launcher) => createLaunchCard(launcher, "launcher")));
  ui.quickTvGrid?.replaceChildren(...sortedTVProfiles.slice(0, 3).map((profile) => createLaunchCard(profile, "tv")));
  renderMobileEntryPanel();
  renderRecentLaunchTargets(recentLaunchItems);
  renderLauncherManager();
  renderPrimaryActionSurfaces();
  if (syncPanel && state.activeTab === "launch") {
    renderCommandPanel();
    renderSmartActions();
  }
  if (state.activeTab === "custom") {
    renderMacroActionSelect();
  }
}

function launcherShortcutItems(launchers) {
  const recent = [...launchers].filter((launcher) => Date.parse(launcher.lastUsedAt || "") > 0);
  if (!recent.length) {
    return launchers;
  }
  return recent.sort(compareLaunchersByLastUsed);
}

function compareLaunchersByLastUsed(a, b) {
  const aTime = Date.parse(a.lastUsedAt || "") || 0;
  const bTime = Date.parse(b.lastUsedAt || "") || 0;
  if (aTime !== bTime) {
    return bTime - aTime;
  }
  const aOrder = Number(a.order || 0);
  const bOrder = Number(b.order || 0);
  if (aOrder !== bOrder) {
    return aOrder - bOrder;
  }
  return String(a.name || "").localeCompare(String(b.name || ""), "zh-CN");
}

function recentLaunchTargets(launchers, tvProfiles) {
  const items = [];
  for (const launcher of launchers) {
    const time = Date.parse(launcher.lastUsedAt || "") || 0;
    if (time > 0) {
      items.push({ type: "launcher", item: launcher, time });
    }
  }
  for (const profile of tvProfiles) {
    const launcher = launcherByID(profile.launcherId);
    const time = Date.parse(launcher?.lastUsedAt || "") || 0;
    if (time > 0) {
      items.push({ type: "tv", item: profile, time });
    }
  }
  const seen = new Set();
  return items
    .sort((a, b) => b.time - a.time)
    .filter((entry) => {
      const key = `${entry.type}:${entry.item.id}`;
      if (seen.has(key)) {
        return false;
      }
      seen.add(key);
      return true;
    })
    .slice(0, 4);
}

function renderRecentLaunchTargets(items) {
  if (!ui.launcherRecentCard || !ui.launcherRecentGrid || !ui.launcherRecentStatus) {
    return;
  }
  ui.launcherRecentCard.classList.toggle("hidden", !items.length);
  ui.launcherRecentStatus.textContent = items.length ? `${items.length} 个` : "暂无";
  if (!items.length) {
    ui.launcherRecentGrid.replaceChildren();
    return;
  }
  ui.launcherRecentGrid.replaceChildren(...items.map((entry) => createLaunchCard(entry.item, entry.type)));
}

function sortTVProfilesByLauncherUsage(profiles) {
  return [...profiles].sort((a, b) => {
    const aLauncher = launcherByID(a.launcherId);
    const bLauncher = launcherByID(b.launcherId);
    const aTime = Date.parse(aLauncher?.lastUsedAt || "") || 0;
    const bTime = Date.parse(bLauncher?.lastUsedAt || "") || 0;
    if (aTime !== bTime) {
      return bTime - aTime;
    }
    const aOrder = Number(aLauncher?.order || 0);
    const bOrder = Number(bLauncher?.order || 0);
    if (aOrder !== bOrder) {
      return aOrder - bOrder;
    }
    return String(a.name || "").localeCompare(String(b.name || ""), "zh-CN");
  });
}

function renderLauncherManager() {
  if (!ui.launcherManageList || !ui.launcherManageCount) {
    return;
  }
  ui.launcherManageCount.textContent = `${state.launchers.length} 个`;
  if (ui.launcherAdminSummaryMeta) {
    ui.launcherAdminSummaryMeta.textContent = state.launchers.length ? `${state.launchers.length} 个 · 新增 / 编辑 / 排序` : "新增第一个入口";
  }
  if (ui.launcherAdminDetails && (!state.launchers.length || state.launcherEditingId)) {
    ui.launcherAdminDetails.open = true;
  }
  if (!state.launchers.length) {
    ui.launcherManageList.replaceChildren(createDisplayEmpty("暂无启动入口"));
    return;
  }
  ui.launcherManageList.replaceChildren(...state.launchers.map((launcher, index) => createLauncherManageItem(launcher, index)));
}

function launcherPinnedActionID(launcher) {
  const tvProfile = state.tvProfiles.find((profile) => profile.launcherId === launcher.id);
  if (tvProfile) {
    return dynamicPrimaryActionID("tv", tvProfile.id);
  }
  return dynamicPrimaryActionID("launcher", launcher.id);
}

function createLauncherManageItem(launcher, index) {
  const item = document.createElement("article");
  item.className = "launcher-manage-item";

  const title = document.createElement("div");
  title.className = "launcher-manage-title";
  const name = document.createElement("strong");
  name.textContent = launcher.name || "未命名入口";
  title.appendChild(name);
  const meta = document.createElement("span");
  meta.textContent = `${launchKindLabel(launcher.kind)} · ${launchCategoryLabel(launcher.category)}${launcher.fullscreen ? " · TV" : ""}`;
  title.appendChild(meta);
  item.appendChild(title);

  const target = document.createElement("span");
  target.className = "inline-note launcher-manage-target";
  target.textContent = launchTargetLabel(launcher, "launcher", launcher);
  item.appendChild(target);

  const pinActions = document.createElement("div");
  pinActions.className = "launcher-pin-actions";
  const actionID = launcherPinnedActionID(launcher);
  appendActionPinButtons(pinActions, actionID, launcher.name || "启动入口");
  item.appendChild(pinActions);

  const actions = document.createElement("div");
  actions.className = "launcher-manage-actions";

  const moveUp = document.createElement("button");
  moveUp.type = "button";
  moveUp.className = "action-button launcher-reorder-button";
  moveUp.textContent = "↑";
  moveUp.title = "上移";
  moveUp.ariaLabel = "上移启动入口";
  moveUp.disabled = index === 0;
  moveUp.addEventListener("click", () => moveLauncher(launcher, -1));

  const moveDown = document.createElement("button");
  moveDown.type = "button";
  moveDown.className = "action-button launcher-reorder-button";
  moveDown.textContent = "↓";
  moveDown.title = "下移";
  moveDown.ariaLabel = "下移启动入口";
  moveDown.disabled = index >= state.launchers.length - 1;
  moveDown.addEventListener("click", () => moveLauncher(launcher, 1));

  const edit = document.createElement("button");
  edit.type = "button";
  edit.className = "action-button";
  edit.textContent = "编辑";
  edit.addEventListener("click", () => editLauncher(launcher));

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "删除";
  remove.addEventListener("click", () => deleteLauncher(launcher));

  actions.append(moveUp, moveDown, edit, remove);
  item.appendChild(actions);
  return item;
}

function renderMacros(macros = []) {
  state.macros = macros;
  renderPrimaryActionSurfaces();
  if (!ui.macroGrid) {
    return;
  }
  renderMacroGroupFilter(macros);
  const filtered = macroFilterItems(macros);
  const sorted = [...filtered].sort((a, b) => {
    const aTime = Date.parse(a.lastUsedAt || "") || 0;
    const bTime = Date.parse(b.lastUsedAt || "") || 0;
    if (aTime !== bTime) {
      return bTime - aTime;
    }
    return String(a.name || "").localeCompare(String(b.name || ""), "zh-CN");
  });
  if (!sorted.length) {
    const empty = document.createElement("div");
    empty.className = "display-empty inline-note";
    empty.textContent = macros.length ? "当前分组没有按钮" : "还没有自定义按钮";
    ui.macroGrid.replaceChildren(empty);
    return;
  }
  ui.macroGrid.replaceChildren(...sorted.map(createMacroCard));
}

function renderMacroGroupFilter(macros = state.macros) {
  if (!ui.macroGroupFilter) {
    return;
  }
  const groups = macroGroupOptions(macros);
  if (!groups.some((group) => group.id === state.macroFilterCategory)) {
    state.macroFilterCategory = "all";
  }
  ui.macroGroupFilter.replaceChildren(...groups.map((group) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "macro-group-button";
    button.classList.toggle("is-active", state.macroFilterCategory === group.id);
    button.textContent = group.label;
    button.addEventListener("click", () => {
      state.macroFilterCategory = group.id;
      renderMacros(state.macros);
    });
    return button;
  }));
}

function macroGroupOptions(macros = []) {
  const counts = new Map();
  macros.forEach((macro) => {
    const category = normalizeMacroCategory(macro.category, macro.builtin);
    counts.set(category, (counts.get(category) || 0) + 1);
  });
  const options = [{ id: "all", label: `全部 ${macros.length}` }];
  MACRO_CATEGORY_OPTIONS.forEach((category) => {
    const count = counts.get(category.id) || 0;
    if (count > 0 || category.id === "custom") {
      options.push({ id: category.id, label: `${category.label} ${count}` });
    }
  });
  [...counts.keys()].forEach((id) => {
    if (!MACRO_CATEGORY_LABELS[id]) {
      options.push({ id, label: `${macroCategoryLabel(id)} ${counts.get(id)}` });
    }
  });
  return options;
}

function macroFilterItems(macros = []) {
  if (state.macroFilterCategory === "all") {
    return macros;
  }
  return macros.filter((macro) => normalizeMacroCategory(macro.category, macro.builtin) === state.macroFilterCategory);
}

function createMacroCard(macro) {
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
  const meta = document.createElement("span");
  meta.className = "inline-note";
  const categoryLabel = macroCategoryLabel(macro.category, macro.builtin);
  meta.textContent = macro.description ? `${categoryLabel} · ${macro.description}` : `${categoryLabel} · ${macro.steps?.length || 0} 个步骤`;
  titleWrap.appendChild(meta);
  head.appendChild(titleWrap);

  if (macro.confirm) {
    const confirm = document.createElement("span");
    confirm.className = "mini-pill";
    confirm.textContent = "需确认";
    head.appendChild(confirm);
  }
  card.appendChild(head);

  const steps = document.createElement("div");
  steps.className = "macro-step-list compact";
  (macro.steps || []).slice(0, 4).forEach((step, index) => {
    steps.appendChild(createMacroStepItem(step, index));
  });
  card.appendChild(steps);

  const actions = document.createElement("div");
  actions.className = "macro-actions";
  const run = document.createElement("button");
  run.type = "button";
  run.className = "primary-button";
  run.textContent = "执行";
  run.addEventListener("click", () => executeMacro(macro, run));
  actions.appendChild(run);

  const actionID = dynamicPrimaryActionID("macro", macro.id);
  appendActionPinButtons(actions, actionID, macro.name || "宏命令");

  const edit = document.createElement("button");
  edit.type = "button";
  edit.className = "action-button";
  edit.textContent = "编辑";
  edit.addEventListener("click", () => editMacro(macro));
  actions.appendChild(edit);

  if (!macro.builtin) {
    const remove = document.createElement("button");
    remove.type = "button";
    remove.className = "action-button action-danger";
    remove.textContent = "删除";
    remove.addEventListener("click", () => deleteMacro(macro));
    actions.appendChild(remove);
  }
  card.appendChild(actions);
  return card;
}

function normalizeMacroCategory(category, builtin = false) {
  const value = String(category || "").trim().toLowerCase();
  if (value) {
    return value.slice(0, 24);
  }
  return builtin ? "custom" : "custom";
}

function macroCategoryLabel(category, builtin = false) {
  const value = normalizeMacroCategory(category, builtin);
  return MACRO_CATEGORY_LABELS[value] || value;
}

function macroActionLibrary() {
  const base = [
    { label: "全屏", hint: "F11", step: { type: "shortcut", action: "browser_fullscreen" } },
    { label: "地址栏", hint: "Ctrl + L", step: { type: "shortcut", action: "browser_address" } },
    { label: "显示桌面", hint: "Win + D", step: { type: "shortcut", action: "desktop" } },
    { label: "切任务", hint: "Alt + Tab", step: { type: "shortcut", action: "alt_tab" } },
    { label: "播放 / 暂停", hint: "Media", step: { type: "media", action: "play_pause" } },
    { label: "音量 -", hint: "Media", step: { type: "media", action: "volume_down" } },
    { label: "音量 +", hint: "Media", step: { type: "media", action: "volume_up" } },
    { label: "静音", hint: "Media", step: { type: "media", action: "mute" } },
    { label: "亮度 25%", hint: "显示器", step: { type: "system", action: "brightness_set_25" } },
    { label: "亮度 75%", hint: "显示器", step: { type: "system", action: "brightness_set_75" } },
    { label: "屏幕关闭", hint: "显示器", step: { type: "system", action: "display_off" } },
    { label: "30 分钟关机", hint: "需确认", step: { type: "system", action: "shutdown_schedule_1800" } },
    { label: "30 分钟重启", hint: "需确认", step: { type: "system", action: "restart_schedule_1800" } },
  ];
  const castActions = macroCastActionLibrary();
  const displayActions = macroDisplayActionLibrary();
  const launchers = state.launchers.map((launcher) => ({
    label: `打开 ${launcher.name}`,
    hint: launcher.kind || "启动器",
    step: { type: "launcher", targetId: launcher.id },
  }));
  const tvProfiles = state.tvProfiles.map((profile) => ({
    label: `TV ${profile.name}`,
    hint: "TV Mode",
    step: { type: "tv", targetId: profile.id },
  }));
  const snippets = state.textSnippets.map((snippet) => ({
    label: `发送 ${snippet.label || snippetLabel(snippet.text)}`,
    hint: "文本片段",
    step: { type: "text", text: snippet.text },
  }));
  return [...base, ...castActions, ...displayActions, ...snippets, ...tvProfiles, ...launchers];
}

function macroCastActionLibrary() {
  const controlActions = castActionsForStatus(state.cast).filter((action) => !action.disabled).flatMap((action) => {
    if (action.type === "cast-control") {
      return [{
        label: castMacroActionLabel(action),
        hint: action.hint || "投屏控制",
        step: { type: "cast", action: action.action },
      }];
    }
    if (action.type === "cast-next") {
      return [{
        label: "投屏下一条",
        hint: "待播队列",
        step: { type: "cast", action: "queue_next" },
      }];
    }
    return [];
  });
  controlActions.push({ label: "停止投屏", hint: "当前 Cast 会话", step: { type: "cast", action: "stop" } });
  const savedCastActions = [
    ...state.castFavorites.flatMap((item) => {
      const title = castSavedItemTitle(item);
      return [
        {
          label: `投屏收藏 ${title}`,
          hint: castSavedItemHint(item, "投屏收藏"),
          step: { type: "cast", action: "favorite_start", targetId: item.id },
        },
        {
          label: `收藏加入待播 ${title}`,
          hint: castSavedItemHint(item, "投屏收藏"),
          step: { type: "cast", action: "favorite_queue", targetId: item.id },
        },
      ];
    }),
    ...state.castHistory.flatMap((item) => {
      const title = castSavedItemTitle(item);
      return [
        {
          label: `重投 ${title}`,
          hint: castSavedItemHint(item, "最近投屏"),
          step: { type: "cast", action: "history_start", targetId: item.id },
        },
        {
          label: `最近加入待播 ${title}`,
          hint: castSavedItemHint(item, "最近投屏"),
          step: { type: "cast", action: "history_queue", targetId: item.id },
        },
      ];
    }),
  ];
  const handoffActions = sortedActiveDisplays().flatMap((display) => {
    const target = castDisplayTarget(display);
    if (!target) {
      return [];
    }
    return [{
      label: `投屏移到 ${displayActionLabel(display)}`,
      hint: displayPreferredName(display),
      step: { type: "cast", action: "handoff_display", targetId: target },
    }];
  });
  return [...controlActions, ...savedCastActions, ...handoffActions]
    .filter((item) => !macroStepConflictsWithPageCastTransition(item.step, state.cast));
}

function castMacroActionLabel(action) {
  const label = String(action?.label || "控制");
  return label.startsWith("投屏") ? label : `投屏${label}`;
}

function macroDisplayActionLibrary() {
  return sortedActiveDisplays().flatMap((display) => {
    const target = castDisplayTarget(display);
    if (!target) {
      return [];
    }
    const label = displayActionLabel(display);
    const name = displayPreferredName(display);
    const brightnessBlocked = displayDDCBlockReason(display, "brightness");
    const contrastBlocked = displayDDCBlockReason(display, "contrast");
    const inputBlocked = displayDDCBlockReason(display, "inputSource");
    const volumeBlocked = displayDDCBlockReason(display, "volume");
    const powerBlocked = displayDDCBlockReason(display, "power");
    const items = [
      { label: `识别 ${label}`, hint: name, step: { type: "system", action: `display_identify_${target}` } },
      { label: `移应用到 ${label}`, hint: "当前前台窗口", step: { type: "system", action: `window_move_display_${target}` } },
    ];
    if (!powerBlocked) {
      items.push(
        { label: `打开 ${label}`, hint: "DDC/CI 电源", step: { type: "system", action: `display_power_on_${target}` } },
        { label: `休眠 ${label}`, hint: "DDC/CI 电源 · 需确认", step: { type: "system", action: `display_sleep_${target}` } },
        { label: `关闭 ${label}`, hint: "DDC/CI 电源 · 需确认", step: { type: "system", action: `display_power_off_${target}` } },
      );
    }
    if (!brightnessBlocked) {
      [25, 50, 75, 100].forEach((level) => {
        items.push({
          label: `${label} 亮度 ${level}%`,
          hint: "DDC/CI 亮度",
          step: { type: "system", action: `display_brightness_${level}_${target}` },
        });
      });
    }
    if (!contrastBlocked) {
      DISPLAY_CONTRAST_LEVELS.forEach((level) => {
        items.push({
          label: `${label} 对比度 ${level}`,
          hint: "DDC/CI 对比度",
          step: { type: "system", action: `display_contrast_${level}_${target}` },
        });
      });
    }
    if (!inputBlocked) {
      DISPLAY_INPUT_ACTIONS.forEach((source) => {
        items.push({
          label: `${label} 切到 ${source.label}`,
          hint: "DDC/CI 输入源",
          step: { type: "system", action: `display_input_${source.value}_${target}` },
        });
      });
    }
    if (!volumeBlocked) {
      DISPLAY_VOLUME_LEVELS.forEach((level) => {
        items.push({
          label: `${label} 音量 ${level}`,
          hint: "DDC/CI 音量",
          step: { type: "system", action: `display_volume_${level}_${target}` },
        });
      });
    }
    return items;
  });
}

function renderMacroActionSelect() {
  if (!ui.macroStepSelect) {
    return;
  }
  const options = macroActionLibrary();
  const previous = ui.macroStepSelect.value;
  ui.macroStepSelect.replaceChildren(...options.map((item, index) => {
    const option = document.createElement("option");
    option.value = String(index);
    option.textContent = `${item.label} · ${item.hint}`;
    return option;
  }));
  if (previous && Number(previous) < options.length) {
    ui.macroStepSelect.value = previous;
  }
}

function addMacroDraftStep() {
  const options = macroActionLibrary();
  const selected = options[Number(ui.macroStepSelect.value || 0)];
  if (!selected) {
    return;
  }
  const step = { ...selected.step };
  if (state.macroDraftSteps.length > 0) {
    step.delayMs = MACRO_DEFAULT_DELAY_MS;
  }
  state.macroDraftSteps = [...state.macroDraftSteps, step];
  renderMacroDraft();
}

function addMacroTextStep() {
  const text = ui.macroTextStepInput?.value.trim() || "";
  if (!text) {
    showToast("请输入要加入宏命令的文本");
    return;
  }
  const step = { type: "text", text };
  if (state.macroDraftSteps.length > 0) {
    step.delayMs = MACRO_DEFAULT_DELAY_MS;
  }
  state.macroDraftSteps = [...state.macroDraftSteps, step];
  ui.macroTextStepInput.value = "";
  renderMacroDraft();
}

function renderMacroDraft() {
  if (!ui.macroStepPreview) {
    return;
  }
  ui.macroEditorTitle.textContent = state.macroEditingId ? "编辑按钮" : "新建按钮";
  if (!state.macroDraftSteps.length) {
    const empty = document.createElement("div");
    empty.className = "macro-step-item inline-note";
    empty.textContent = "未加入动作";
    ui.macroStepPreview.replaceChildren(empty);
    return;
  }
  ui.macroStepPreview.replaceChildren(...state.macroDraftSteps.map(createMacroDraftStepItem));
}

function createMacroDraftStepItem(step, index) {
  const item = createMacroStepItem(step, index);
  const controls = document.createElement("div");
  controls.className = "macro-step-controls";

  const moveUp = document.createElement("button");
  moveUp.type = "button";
  moveUp.className = "smart-cycle-button";
  moveUp.textContent = "↑";
  moveUp.ariaLabel = "上移步骤";
  moveUp.disabled = index <= 0;
  moveUp.addEventListener("click", () => moveMacroDraftStep(index, -1));
  controls.appendChild(moveUp);

  const moveDown = document.createElement("button");
  moveDown.type = "button";
  moveDown.className = "smart-cycle-button";
  moveDown.textContent = "↓";
  moveDown.ariaLabel = "下移步骤";
  moveDown.disabled = index >= state.macroDraftSteps.length - 1;
  moveDown.addEventListener("click", () => moveMacroDraftStep(index, 1));
  controls.appendChild(moveDown);

  const delayField = document.createElement("label");
  delayField.className = "macro-step-delay";
  const delayLabel = document.createElement("span");
  delayLabel.textContent = "延时";
  const delayInput = document.createElement("input");
  delayInput.type = "number";
  delayInput.min = "0";
  delayInput.max = String(MACRO_MAX_DELAY_MS);
  delayInput.step = "50";
  delayInput.inputMode = "numeric";
  delayInput.value = String(sanitizeMacroDelay(step.delayMs));
  delayInput.addEventListener("input", () => {
    updateMacroDraftStep(index, { delayMs: sanitizeMacroDelay(delayInput.value) });
  });
  delayField.append(delayLabel, delayInput);
  controls.appendChild(delayField);

  const canContinueAfterError = !isDangerousMacroStep(step);
  const continueLabel = document.createElement("label");
  continueLabel.className = "toggle-line macro-step-continue";
  const continueToggle = document.createElement("input");
  continueToggle.type = "checkbox";
  continueToggle.checked = Boolean(step.continueOnError) && canContinueAfterError;
  continueToggle.disabled = !canContinueAfterError;
  continueToggle.addEventListener("change", () => {
    updateMacroDraftStep(index, { continueOnError: continueToggle.checked });
  });
  const continueText = document.createElement("span");
  continueText.textContent = "失败后继续";
  continueLabel.append(continueToggle, continueText);
  controls.appendChild(continueLabel);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "smart-cycle-button";
  remove.textContent = "移除";
  remove.addEventListener("click", () => {
    state.macroDraftSteps = state.macroDraftSteps.filter((_, current) => current !== index);
    renderMacroDraft();
  });
  controls.appendChild(remove);
  item.appendChild(controls);
  return item;
}

function createMacroStepItem(step, index) {
  const item = document.createElement("div");
  item.className = "macro-step-item";
  const number = document.createElement("span");
  number.className = "macro-step-index";
  number.textContent = String(index + 1);
  item.appendChild(number);
  const body = document.createElement("span");
  body.className = "macro-step-body";
  const text = document.createElement("span");
  text.className = "macro-step-label";
  text.textContent = describeMacroStep(step);
  body.appendChild(text);
  const meta = document.createElement("span");
  meta.className = "macro-step-meta";
  meta.textContent = describeMacroStepMeta(step);
  body.appendChild(meta);
  item.appendChild(body);
  return item;
}

function updateMacroDraftStep(index, patch) {
  if (index < 0 || index >= state.macroDraftSteps.length) {
    return;
  }
  const next = { ...state.macroDraftSteps[index], ...patch };
  if (isDangerousMacroStep(next)) {
    next.continueOnError = false;
  }
  state.macroDraftSteps = state.macroDraftSteps.map((step, current) => current === index ? next : step);
}

function moveMacroDraftStep(index, direction) {
  const nextIndex = index + direction;
  if (index < 0 || nextIndex < 0 || index >= state.macroDraftSteps.length || nextIndex >= state.macroDraftSteps.length) {
    return;
  }
  const steps = [...state.macroDraftSteps];
  const [step] = steps.splice(index, 1);
  steps.splice(nextIndex, 0, step);
  state.macroDraftSteps = steps;
  renderMacroDraft();
}

function sanitizeMacroDelay(value) {
  const parsed = Number.parseInt(value, 10);
  if (!Number.isFinite(parsed)) {
    return 0;
  }
  return Math.round(clamp(parsed, 0, MACRO_MAX_DELAY_MS));
}

function normalizeMacroStepForSave(step) {
  const next = {
    ...step,
    delayMs: sanitizeMacroDelay(step.delayMs),
    continueOnError: Boolean(step.continueOnError),
  };
  if (isDangerousMacroStep(next)) {
    next.continueOnError = false;
  }
  return next;
}

function isDangerousMacroStep(step) {
  return step?.type === "system" && (
    step.action === "sleep" ||
    step.action === "restart" ||
    step.action === "shutdown" ||
    String(step.action || "").startsWith("shutdown_schedule_") ||
    String(step.action || "").startsWith("restart_schedule_") ||
    String(step.action || "").startsWith("display_power_off_") ||
    String(step.action || "").startsWith("display_sleep_")
  );
}

function describeMacroStepMeta(step) {
  const parts = [];
  const delay = sanitizeMacroDelay(step?.delayMs);
  if (delay > 0) {
    parts.push(`延时 ${delay}ms`);
  }
  parts.push(step?.continueOnError && !isDangerousMacroStep(step) ? "失败后继续" : "失败中止");
  return parts.join(" · ");
}

function describeMacroStep(step) {
  if (!step) {
    return "未知动作";
  }
  if (step.type === "launcher") {
    const launcher = state.launchers.find((item) => item.id === step.targetId);
    return `打开 ${launcher?.name || step.targetId}`;
  }
  if (step.type === "tv") {
    const profile = state.tvProfiles.find((item) => item.id === step.targetId);
    return `TV Mode ${profile?.name || step.targetId}`;
  }
  if (step.type === "cast") {
    return describeCastMacroAction(step);
  }
  const allActions = [...BROWSER_ACTIONS, ...MEDIA_ACTIONS, ...VIDEO_SITE_ACTIONS, ...SYSTEM_ACTIONS, ...KEYBOARD_ACTIONS];
  const found = allActions.find((item) => item.type === step.type && (item.action === step.action || item.key === step.key));
  if (found) {
    return found.label;
  }
  if (step.type === "system") {
    const displayAction = describeDisplayMacroAction(step.action);
    if (displayAction) {
      return displayAction;
    }
  }
  if (step.type === "text") {
    return `发送 ${snippetLabel(step.text)}`;
  }
  return step.action || step.key || step.type;
}

function describeCastMacroAction(step) {
  if (step?.action === "handoff_display") {
    const display = displayByTarget(step.targetId);
    return `投屏移到 ${display ? displayActionLabel(display) : step.targetId || "指定显示器"}`;
  }
  if (step?.action === "queue_next") {
    return "投屏下一条";
  }
  if (step?.action === "stop") {
    return "停止投屏";
  }
  if (step?.action === "favorite_start" || step?.action === "favorite_queue") {
    const item = state.castFavorites.find((entry) => entry.id === step.targetId);
    const title = item ? castSavedItemTitle(item) : step.targetId || "投屏收藏";
    return step.action === "favorite_queue" ? `收藏加入待播 ${title}` : `投屏收藏 ${title}`;
  }
  if (step?.action === "history_start" || step?.action === "history_queue") {
    const item = state.castHistory.find((entry) => entry.id === step.targetId);
    const title = item ? castSavedItemTitle(item) : step.targetId || "最近投屏";
    return step.action === "history_queue" ? `最近加入待播 ${title}` : `重投 ${title}`;
  }
  const found = CAST_ACTION_GROUPS.cast.find((item) => item.action === step?.action);
  return found ? castMacroActionLabel(found) : `投屏控制 ${step?.action || ""}`;
}

function describeDisplayMacroAction(action) {
  const value = String(action || "");
  const movePrefix = "window_move_display_";
  if (value.startsWith(movePrefix)) {
    const display = displayByTarget(value.slice(movePrefix.length));
    return `移应用到 ${display ? displayActionLabel(display) : value.slice(movePrefix.length)}`;
  }
  const identifyPrefix = "display_identify_";
  if (value.startsWith(identifyPrefix)) {
    const display = displayByTarget(value.slice(identifyPrefix.length));
    return `识别 ${display ? displayActionLabel(display) : value.slice(identifyPrefix.length)}`;
  }
  const brightnessMatch = value.match(/^display_brightness_(25|50|75|100)_(.+)$/);
  if (brightnessMatch) {
    const display = displayByTarget(brightnessMatch[2]);
    return `${display ? displayActionLabel(display) : brightnessMatch[2]} 亮度 ${brightnessMatch[1]}%`;
  }
  const contrastMatch = value.match(/^display_contrast_(\d+)_(.+)$/);
  if (contrastMatch) {
    const display = displayByTarget(contrastMatch[2]);
    return `${display ? displayActionLabel(display) : contrastMatch[2]} 对比度 ${contrastMatch[1]}`;
  }
  const volumeMatch = value.match(/^display_volume_(\d+)_(.+)$/);
  if (volumeMatch) {
    const display = displayByTarget(volumeMatch[2]);
    return `${display ? displayActionLabel(display) : volumeMatch[2]} 音量 ${volumeMatch[1]}`;
  }
  const inputMatch = value.match(/^display_input_([^_]+)_(.+)$/);
  if (inputMatch) {
    const display = displayByTarget(inputMatch[2]);
    return `${display ? displayActionLabel(display) : inputMatch[2]} 切到 ${displayInputSourceLabel(inputMatch[1])}`;
  }
  const sleepPrefix = "display_sleep_";
  if (value.startsWith(sleepPrefix)) {
    const target = value.slice(sleepPrefix.length);
    const display = displayByTarget(target);
    return `休眠 ${display ? displayActionLabel(display) : target}`;
  }
  const powerPrefix = "display_power_";
  if (value.startsWith(powerPrefix)) {
    const rest = value.slice(powerPrefix.length);
    const off = rest.startsWith("off_");
    const on = rest.startsWith("on_");
    if (off || on) {
      const target = rest.slice(off ? 4 : 3);
      const display = displayByTarget(target);
      return `${off ? "关闭" : "打开"} ${display ? displayActionLabel(display) : target}`;
    }
  }
  return "";
}

function macroNeedsConfirm(macro) {
  if (macro?.confirm) {
    return true;
  }
  return (macro?.steps || []).some(isDangerousMacroStep);
}

function macroStepConflictsWithPageCastTransition(step, status) {
  if (!pageCastTransitionBlocked(status) || step?.type !== "cast") {
    return false;
  }
  const safeActions = new Set(["stop", "favorite_queue", "history_queue"]);
  return !safeActions.has(String(step.action || "").toLowerCase());
}

function macroConflictsWithPageCastTransition(macro, status = state.cast) {
  return (macro?.steps || []).some((step) => macroStepConflictsWithPageCastTransition(step, status));
}

function startNewMacro() {
  state.macroEditingId = "";
  state.macroDraftSteps = [];
  ui.macroNameInput.value = "";
  ui.macroIconInput.value = "◇";
  ui.macroDescriptionInput.value = "";
  if (ui.macroTextStepInput) {
    ui.macroTextStepInput.value = "";
  }
  syncMacroCategorySelect("custom");
  renderMacroDraft();
}

function editMacro(macro) {
  state.macroEditingId = macro.id || "";
  state.macroDraftSteps = (macro.steps || []).map((step) => ({ ...step }));
  ui.macroNameInput.value = macro.name || "";
  ui.macroIconInput.value = macro.icon || "◇";
  ui.macroDescriptionInput.value = macro.description || "";
  syncMacroCategorySelect(normalizeMacroCategory(macro.category, macro.builtin));
  setActiveSubcategory("custom", "compose", true);
  renderMacroDraft();
}

function syncMacroCategorySelect(category) {
  if (!ui.macroCategorySelect) {
    return;
  }
  const value = normalizeMacroCategory(category);
  const exists = Array.from(ui.macroCategorySelect.options).some((option) => option.value === value);
  if (!exists) {
    const option = document.createElement("option");
    option.value = value;
    option.textContent = macroCategoryLabel(value);
    ui.macroCategorySelect.appendChild(option);
  }
  ui.macroCategorySelect.value = value;
}

function resetMacroDraft() {
  startNewMacro();
  showToast("已清空草稿");
}

async function saveMacroDraft() {
  const name = ui.macroNameInput.value.trim();
  if (!name) {
    showToast("请输入按钮名称");
    return;
  }
  if (!state.macroDraftSteps.length) {
    showToast("至少加入一个动作");
    return;
  }
  const payload = {
    id: state.macroEditingId,
    name,
    icon: ui.macroIconInput.value.trim() || "◇",
    description: ui.macroDescriptionInput.value.trim(),
    category: ui.macroCategorySelect?.value || "custom",
    steps: state.macroDraftSteps.map(normalizeMacroStepForSave),
  };
  payload.confirm = macroNeedsConfirm(payload);
  ui.macroSaveButton.disabled = true;
  try {
    await request("/api/macros", { method: "POST", auth: true, body: payload });
    await refreshBootstrap(true);
    startNewMacro();
    setActiveSubcategory("custom", "all", true);
    showToast("自定义按钮已保存");
  } catch (error) {
    showToast(error.message);
  } finally {
    ui.macroSaveButton.disabled = false;
  }
}

async function deleteMacro(macro) {
  const confirmed = await confirmWithHold("删除自定义按钮", `确认删除“${macro.name || "未命名"}”？`);
  if (!confirmed) {
    return;
  }
  try {
    await request("/api/macros/delete", { method: "POST", auth: true, body: { id: macro.id } });
    await refreshBootstrap(true);
    showToast("自定义按钮已删除");
  } catch (error) {
    showToast(error.message);
  }
}

async function executeMacro(macro, sourceElement) {
  if (!macro?.targetId && !macro?.id) {
    showToast("宏命令不存在");
    return false;
  }
  if (macroConflictsWithPageCastTransition(macro)) {
    showToast(pageCastTransitionBlockMessage(state.cast));
    return false;
  }
  const needsConfirm = macroNeedsConfirm(macro);
  if (needsConfirm) {
    const confirmed = await confirmWithHold(macro.name || "宏命令", "这个宏包含高风险动作，按住确认后执行。");
    if (!confirmed) {
      return false;
    }
  }
  const ok = await postAction({ type: "macro", targetId: macro.targetId || macro.id, confirm: needsConfirm });
  if (ok) {
    flashElement(sourceElement);
    showToast(`${macro.name || macro.label || "宏命令"}已执行`);
    refreshBootstrap(true);
  }
  return ok;
}

async function copyDisplayMap(sourceElement) {
  const text = displayMapText();
  if (!text) {
    showToast("没有可复制的显示器信息");
    return false;
  }
  try {
    await writeTextToClipboard(text);
    flashElement(sourceElement);
    showToast("E 屏映射已复制");
    return true;
  } catch {
    showToast("复制 E 屏映射失败");
    return false;
  }
}

function displayMapText() {
  const displays = sortedActiveDisplays();
  if (!displays.length && !state.displayError) {
    return "";
  }
  const lines = [
    "CAATV E Display Map",
    `Generated: ${formatDateTime(new Date())}`,
    `Host: ${state.bootstrap?.deviceName || ui.deviceNameLabel?.textContent || "-"}`,
  ];
  if (state.displayError) {
    lines.push(`Display Error: ${state.displayError}`);
  }
  const foreground = state.foregroundWindow || null;
  if (foreground || state.foregroundError) {
    lines.push(`Foreground: ${foregroundWindowLabel(foreground)} ${foregroundDisplayMeta(foreground) ? `(${foregroundDisplayMeta(foreground)})` : ""}`.trim());
    if (state.foregroundError) {
      lines.push(`Foreground Error: ${state.foregroundError}`);
    }
  }
  const defaultCast = displayByTarget(defaultCastReceiverDisplayID());
  const activeCast = displayByTarget(activeCastReceiverDisplayID());
  lines.push(`Default Cast Display: ${defaultCast ? displayActionLabel(defaultCast) : "auto"}`);
  lines.push(`Current Cast Display: ${activeCast ? displayActionLabel(activeCast) : "-"}`);
  lines.push("Displays:");
  displays.forEach((display) => {
    const target = castDisplayTarget(display);
    const flags = [
      display.primary ? "primary" : "",
      target && target === state.previewDisplayID ? "preview" : "",
      target && target === defaultCastReceiverDisplayID() ? "default-cast" : "",
      target && target === activeCastReceiverDisplayID() ? "current-cast" : "",
    ].filter(Boolean);
    lines.push(`- ${displayActionLabel(display)}: ${displayResolution(display)} @ ${display.x ?? 0},${display.y ?? 0}${flags.length ? ` [${flags.join(", ")}]` : ""}`);
    lines.push(`  System: ${displaySystemName(display) || "-"}`);
    lines.push(`  Target: ${target || "-"}`);
  });
  return lines.join("\n");
}

function renderDisplayList(displays = [], displayError = "") {
  if (!ui.displayList || !ui.displayStatus) {
    return;
  }
  if (displayError) {
    ui.displayStatus.textContent = "读取失败";
    ui.displayTopology?.classList.add("hidden");
    ui.displayMapLegend?.classList.add("hidden");
    ui.displayMapLegend?.replaceChildren();
    syncPreviewDisplayActions();
    ui.displayList.replaceChildren(createDisplayEmpty(`显示器信息不可用：${displayError}`));
    return;
  }
  if (!displays.length) {
    ui.displayStatus.textContent = "未发现显示器";
    ui.displayTopology?.classList.add("hidden");
    ui.displayMapLegend?.classList.add("hidden");
    ui.displayMapLegend?.replaceChildren();
    syncPreviewDisplayActions();
    ui.displayList.replaceChildren(createDisplayEmpty("当前没有可用的显示器信息"));
    return;
  }

  const sorted = [...displays].sort((a, b) => (a.index || 0) - (b.index || 0));
  const primary = sorted.find((display) => display.primary);
  if (!state.previewDisplayID && primary) {
    state.previewDisplayID = castDisplayTarget(primary);
  }
  if (state.previewDisplayID && !sorted.some((display) => castDisplayTarget(display) === state.previewDisplayID)) {
    state.previewDisplayID = primary ? castDisplayTarget(primary) : castDisplayTarget(sorted[0]);
  }
  const defaultCastID = defaultCastReceiverDisplayID();
  const activeCastID = activeCastReceiverDisplayID();
  if (defaultCastID && !sorted.some((display) => castDisplayTarget(display) === defaultCastID)) {
    rememberCastReceiverDisplay("", { syncViews: false });
  }
  const previewDisplay = sorted.find((display) => castDisplayTarget(display) === state.previewDisplayID);
  const defaultCastDisplay = sorted.find((display) => castDisplayTarget(display) === defaultCastID);
  const activeCastDisplay = sorted.find((display) => castDisplayTarget(display) === activeCastID);
  ui.displayStatus.textContent = [
    `${sorted.length} 个显示器`,
    primary ? `主屏 ${displayActionLabel(primary)}` : "",
    previewDisplay ? `预览 ${displayActionLabel(previewDisplay)}` : "",
    activeCastDisplay && defaultCastDisplay && activeCastID === defaultCastID ? `投屏 ${displayActionLabel(activeCastDisplay)}` : "",
    activeCastDisplay && activeCastID !== defaultCastID ? `当前投屏 ${displayActionLabel(activeCastDisplay)}` : "",
    defaultCastDisplay && activeCastID !== defaultCastID ? `默认 ${displayActionLabel(defaultCastDisplay)}` : "",
  ].filter(Boolean).join(" · ");
  syncPreviewDisplayActions();
  renderDisplayTopology(sorted);
  renderDisplayMapLegend(sorted);
  ui.displayList.replaceChildren(...sorted.map(createDisplayCard));
}

function createDisplayEmpty(text) {
  const item = document.createElement("div");
  item.className = "display-empty inline-note";
  item.textContent = text;
  return item;
}

function renderDisplayMapLegend(displays) {
  if (!ui.displayMapLegend) {
    return;
  }
  if (!displays.length) {
    ui.displayMapLegend.classList.add("hidden");
    ui.displayMapLegend.replaceChildren();
    return;
  }
  ui.displayMapLegend.classList.remove("hidden");
  ui.displayMapLegend.replaceChildren(...displays.map(createDisplayMapRow));
}

function createDisplayMapRow(display) {
  const target = castDisplayTarget(display);
  const defaultCastTarget = defaultCastReceiverDisplayID();
  const activeCastTarget = activeCastReceiverDisplayID();
  const currentForeground = foregroundDisplay();
  const currentForegroundTarget = currentForeground ? castDisplayTarget(currentForeground) : "";
  const row = document.createElement("button");
  row.type = "button";
  row.className = "display-map-row";
  row.classList.toggle("is-preview", Boolean(target && target === state.previewDisplayID));
  row.classList.toggle("is-cast-target", Boolean(target && (target === defaultCastTarget || target === activeCastTarget)));
  row.ariaLabel = `刷新 ${displayActionLabel(display)} 预览`;
  row.addEventListener("click", () => refreshScreenPreview(display, row));

  const code = document.createElement("span");
  code.className = "display-map-code";
  code.textContent = displayCode(display);
  row.appendChild(code);

  const copy = document.createElement("span");
  copy.className = "display-map-copy";
  const title = document.createElement("strong");
  title.textContent = displayPreferredName(display);
  copy.appendChild(title);
  const meta = document.createElement("span");
  meta.textContent = `${displayResolution(display)} · ${displayOriginLabel(display)}`;
  copy.appendChild(meta);
  row.appendChild(copy);

  const flags = document.createElement("span");
  flags.className = "display-map-flags";
  displayMapFlags(display, {
    target,
    defaultCastTarget,
    activeCastTarget,
    currentForegroundTarget,
  }).forEach((flag) => {
    const pill = document.createElement("span");
    pill.textContent = flag;
    flags.appendChild(pill);
  });
  row.appendChild(flags);
  return row;
}

function displayMapFlags(display, targets) {
  const flags = [];
  if (display.primary) {
    flags.push("主屏");
  }
  if (targets.target && targets.target === state.previewDisplayID) {
    flags.push("预览");
  }
  if (targets.target && targets.target === targets.currentForegroundTarget) {
    flags.push("当前应用");
  }
  if (targets.target && targets.target === targets.activeCastTarget) {
    flags.push("当前投屏");
  }
  if (targets.target && targets.target === targets.defaultCastTarget && targets.activeCastTarget !== targets.defaultCastTarget) {
    flags.push("默认投屏");
  }
  return flags.length ? flags : ["可选"];
}

function createDisplayCard(display) {
  const card = document.createElement("article");
  card.className = "display-card";
  const target = castDisplayTarget(display);
  const defaultCastTarget = defaultCastReceiverDisplayID();
  const activeCastTarget = activeCastReceiverDisplayID();
  const isDefaultCastTarget = Boolean(target && target === defaultCastTarget);
  const isActiveCastTarget = Boolean(target && target === activeCastTarget);
  if (display.primary) {
    card.classList.add("is-primary");
  }
  if (target && target === state.previewDisplayID) {
    card.classList.add("is-preview");
  }
  if (isDefaultCastTarget || isActiveCastTarget) {
    card.classList.add("is-cast-target");
  }

  const header = document.createElement("div");
  header.className = "display-card-head";

  const badge = document.createElement("span");
  badge.className = "display-badge";
  badge.textContent = `E${display.index || "?"}`;
  header.appendChild(badge);

  const titleWrap = document.createElement("div");
  titleWrap.className = "display-title";
  const title = document.createElement("strong");
  title.textContent = displayPreferredName(display);
  titleWrap.appendChild(title);

  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = displayTitleMeta(display);
  titleWrap.appendChild(meta);
  header.appendChild(titleWrap);

  if (display.primary) {
    const primary = document.createElement("span");
    primary.className = "mini-pill";
    primary.textContent = "主屏";
    header.appendChild(primary);
  }
  if (isActiveCastTarget && isDefaultCastTarget) {
    const castTarget = document.createElement("span");
    castTarget.className = "mini-pill";
    castTarget.textContent = "投屏";
    header.appendChild(castTarget);
  } else {
    if (isActiveCastTarget) {
      const castCurrent = document.createElement("span");
      castCurrent.className = "mini-pill";
      castCurrent.textContent = "当前投屏";
      header.appendChild(castCurrent);
    }
    if (isDefaultCastTarget) {
      const castDefault = document.createElement("span");
      castDefault.className = "mini-pill";
      castDefault.textContent = "默认投屏";
      header.appendChild(castDefault);
    }
  }
  card.appendChild(header);

  const device = document.createElement("span");
  device.className = "inline-note display-device";
  device.textContent = display.deviceName || display.monitorId || display.id;
  card.appendChild(device);

  const capability = document.createElement("span");
  capability.className = "inline-note display-device";
  capability.textContent = displayCapabilitySummary(display);
  card.appendChild(capability);

  card.appendChild(createDisplayAliasEditor(display));

  const actions = createDisplayActions(display);
  card.appendChild(actions);

  return card;
}

const DISPLAY_INPUT_ACTIONS = [
  { label: "HDMI1", value: "hdmi1" },
  { label: "HDMI2", value: "hdmi2" },
  { label: "DP1", value: "dp1" },
  { label: "DP2", value: "dp2" },
  { label: "USB-C", value: "usbc" },
];

const DISPLAY_CONTRAST_LEVELS = [50, 75, 100];
const DISPLAY_VOLUME_LEVELS = [0, 25, 50];

function createDisplayActions(display) {
  const actions = document.createElement("div");
  actions.className = "display-card-actions";

  const locationActions = document.createElement("div");
  locationActions.className = "display-action-row display-action-row-core";
  locationActions.appendChild(createDisplayAction("识别", "display_identify", display));
  locationActions.appendChild(createPreviewAction(display));
  locationActions.appendChild(createDisplayAction("移应用", "window_move_display", display));
  locationActions.appendChild(createCastReceiverDisplayAction(display));
  actions.appendChild(locationActions);

  const hardwareGroup = document.createElement("div");
  hardwareGroup.className = "display-control-group";
  const hardwareHead = document.createElement("div");
  hardwareHead.className = "display-control-head";
  const title = document.createElement("strong");
  title.textContent = "硬件控制";
  hardwareHead.appendChild(title);
  const hint = document.createElement("span");
  hint.textContent = displayCapabilityCompactSummary(display);
  hardwareHead.appendChild(hint);
  hardwareGroup.appendChild(hardwareHead);

  const brightnessActions = document.createElement("div");
  brightnessActions.className = "display-action-row display-action-row-hardware";
  brightnessActions.appendChild(createDisplayProbeAction(display));
  [25, 50, 75, 100].forEach((level) => {
    brightnessActions.appendChild(createDisplayBrightnessAction(display, level));
  });
  hardwareGroup.appendChild(brightnessActions);

  const inputActions = document.createElement("div");
  inputActions.className = "display-action-row display-action-row-hardware";
  DISPLAY_INPUT_ACTIONS.forEach((source) => {
    inputActions.appendChild(createDisplayInputAction(display, source));
  });
  hardwareGroup.appendChild(inputActions);

  const adjustmentActions = document.createElement("div");
  adjustmentActions.className = "display-action-row display-action-row-hardware";
  DISPLAY_CONTRAST_LEVELS.forEach((level) => {
    adjustmentActions.appendChild(createDisplayLevelAction(display, "contrast", "对比", "display_contrast", level));
  });
  DISPLAY_VOLUME_LEVELS.forEach((level) => {
    adjustmentActions.appendChild(createDisplayLevelAction(display, "volume", "音量", "display_volume", level));
  });
  hardwareGroup.appendChild(adjustmentActions);

  const powerActions = document.createElement("div");
  powerActions.className = "display-action-row display-action-row-power";
  powerActions.appendChild(createDisplayPowerAction("关闭屏", "display_power_off", display));
  powerActions.appendChild(createDisplayPowerAction("休眠屏", "display_sleep", display));
  powerActions.appendChild(createDisplayPowerAction("打开屏", "display_power_on", display));
  hardwareGroup.appendChild(powerActions);

  actions.appendChild(hardwareGroup);
  return actions;
}

function renderDisplayTopology(displays) {
  if (!ui.displayTopology) {
    return;
  }
  if (!displays.length) {
    ui.displayTopology.classList.add("hidden");
    ui.displayTopology.replaceChildren();
    return;
  }
  ui.displayTopology.classList.remove("hidden", "is-linear");
  const positioned = displays.filter((display) => displayGeometryValid(display));
  if (!positioned.length) {
    ui.displayTopology.classList.add("is-linear");
    ui.displayTopology.replaceChildren(...displays.map((display) => createDisplayTopologyChip(display)));
    return;
  }
  const bounds = displayTopologyBounds(positioned);
  const stage = document.createElement("div");
  stage.className = "display-topology-stage";
  stage.style.aspectRatio = `${Math.max(bounds.width, 1)} / ${Math.max(bounds.height, 1)}`;
  stage.replaceChildren(...positioned.map((display) => createDisplayTopologyScreen(display, bounds)));
  ui.displayTopology.replaceChildren(stage);
}

function displayGeometryValid(display) {
  return Number.isFinite(display?.x) &&
    Number.isFinite(display?.y) &&
    Number(display?.width || 0) > 0 &&
    Number(display?.height || 0) > 0;
}

function displayTopologyBounds(displays) {
  let minX = Infinity;
  let minY = Infinity;
  let maxX = -Infinity;
  let maxY = -Infinity;
  for (const display of displays) {
    minX = Math.min(minX, display.x);
    minY = Math.min(minY, display.y);
    maxX = Math.max(maxX, display.x + display.width);
    maxY = Math.max(maxY, display.y + display.height);
  }
  return { minX, minY, width: maxX - minX, height: maxY - minY };
}

function createDisplayTopologyScreen(display, bounds) {
  const button = createDisplayTopologyChip(display);
  button.classList.add("display-topology-screen");
  button.style.left = `${((display.x - bounds.minX) / bounds.width) * 100}%`;
  button.style.top = `${((display.y - bounds.minY) / bounds.height) * 100}%`;
  button.style.width = `${(display.width / bounds.width) * 100}%`;
  button.style.height = `${(display.height / bounds.height) * 100}%`;
  return button;
}

function createDisplayTopologyChip(display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "display-topology-chip";
  const target = castDisplayTarget(display);
  const defaultCastTarget = defaultCastReceiverDisplayID();
  const activeCastTarget = activeCastReceiverDisplayID();
  const isDefaultCastTarget = Boolean(target && target === defaultCastTarget);
  const isActiveCastTarget = Boolean(target && target === activeCastTarget);
  button.classList.toggle("is-primary", Boolean(display.primary));
  button.classList.toggle("is-preview", Boolean(target && target === state.previewDisplayID));
  button.classList.toggle("is-cast-target", isDefaultCastTarget || isActiveCastTarget);
  button.title = `${displayPreferredName(display)} · ${displayMeta(display)}`;
  button.ariaLabel = `预览 E${display.index || "?"}`;

  const label = document.createElement("strong");
  label.textContent = `E${display.index || "?"}`;
  button.appendChild(label);

  const meta = document.createElement("span");
  meta.textContent = displayTopologyMeta(display, isDefaultCastTarget, isActiveCastTarget);
  button.appendChild(meta);

  button.addEventListener("click", () => refreshScreenPreview(display, button));
  return button;
}

function displayTopologyMeta(display, isDefaultCastTarget, isActiveCastTarget) {
  const suffix = display.alias ? ` · ${display.alias}` : "";
  if (isDefaultCastTarget && isActiveCastTarget) {
    return `投屏目标${suffix}`;
  }
  if (isActiveCastTarget) {
    return `当前投屏${suffix}`;
  }
  if (isDefaultCastTarget) {
    return `默认投屏${suffix}`;
  }
  if (display.primary) {
    return `主屏${suffix}`;
  }
  return display.alias || displayResolution(display);
}

function displayMeta(display) {
  const resolution = display.width && display.height ? `${display.width}×${display.height}` : "分辨率未知";
  const origin = Number.isFinite(display.x) && Number.isFinite(display.y) ? `坐标 ${display.x},${display.y}` : "坐标未知";
  return `${resolution} · ${origin}`;
}

function displayPreferredName(display) {
  return display?.alias || display?.name || display?.adapter || display?.deviceName || `显示器 E${display?.index || ""}`.trim();
}

function displayCode(display) {
  return `E${display?.index || "?"}`;
}

function displayActionLabel(display) {
  const alias = String(display?.alias || "").trim();
  return alias ? `${displayCode(display)} ${alias}` : displayCode(display);
}

function defaultCastReceiverDisplayID() {
  return String(state.castReceiverDisplayID || "").trim();
}

function activeCastReceiverDisplayID() {
  return state.cast?.active ? String(state.cast.receiverDisplayId || "").trim() : "";
}

function displaySystemName(display) {
  return display?.name || display?.adapter || display?.deviceName || display?.monitorId || display?.id || "";
}

function displayTitleMeta(display) {
  const systemName = displaySystemName(display);
  const base = displayMeta(display);
  if (display?.alias && systemName && systemName !== display.alias) {
    return `${systemName} · ${base}`;
  }
  return base;
}

function displayResolution(display) {
  return display.width && display.height ? `${display.width}×${display.height}` : "未知";
}

function displayOriginLabel(display) {
  return Number.isFinite(display?.x) && Number.isFinite(display?.y) ? `${display.x},${display.y}` : "坐标未知";
}

function createDisplayAliasEditor(display) {
  const row = document.createElement("div");
  row.className = "display-alias-row";
  const input = document.createElement("input");
  input.type = "text";
  input.maxLength = 24;
  input.value = display.alias || "";
  input.placeholder = display.index ? `给 E${display.index} 备注` : "显示器备注";
  row.appendChild(input);

  const save = document.createElement("button");
  save.type = "button";
  save.className = "action-button display-alias-save";
  save.textContent = "保存";
  save.addEventListener("click", () => saveDisplayAlias(display, input.value, save));
  input.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
      event.preventDefault();
      saveDisplayAlias(display, input.value, save);
    }
  });
  row.appendChild(save);

  const clear = document.createElement("button");
  clear.type = "button";
  clear.className = "action-button display-alias-clear";
  clear.textContent = "清除";
  clear.disabled = !display.alias;
  clear.addEventListener("click", () => {
    input.value = "";
    saveDisplayAlias(display, "", clear);
  });
  row.appendChild(clear);
  return row;
}

async function saveDisplayAlias(display, alias, sourceElement) {
  const target = castDisplayTarget(display);
  if (!target) {
    showToast("显示器不可用");
    return false;
  }
  try {
    const response = await request("/api/displays/alias", {
      method: "POST",
      auth: true,
      body: { targetId: target, alias: String(alias || "").trim() },
    });
    if (Array.isArray(response.displays)) {
      state.displays = response.displays;
    } else {
      state.displays = state.displays.map((item) => castDisplayTarget(item) === target ? { ...item, alias: String(alias || "").trim() } : item);
    }
    flashElement(sourceElement);
    showToast(alias ? "显示器备注已保存" : "显示器备注已清除");
    renderDisplayList(state.displays, state.displayError);
    renderCastStartDisplayPicker();
    renderCastDisplayHandoff(state.cast);
    renderCastQueue();
    renderCastFavorites();
    renderCastHistory();
    renderForegroundWindowCard();
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

function createDisplayAction(label, actionPrefix, display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = label;
  const target = display.id || `display-${display.index}`;
  button.addEventListener("click", () => {
    if (actionPrefix === "window_move_display") {
      moveForegroundWindowToDisplay(display, button, `当前应用移到 ${displayActionLabel(display)}`);
      return;
    }
    executeAction({
      type: "system",
      label,
      action: `${actionPrefix}_${target}`,
    }, button);
  });
  return button;
}

function createDisplayBrightnessAction(display, level) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button display-brightness-button";
  button.textContent = `${level}%`;
  const target = display.id || `display-${display.index}`;
  const blocked = displayDDCBlockReason(display, "brightness");
  button.disabled = Boolean(blocked);
  button.title = blocked || `设置 ${displayActionLabel(display)} 亮度 ${level}%`;
  button.addEventListener("click", () => {
    executeDisplayDDCAction(display, "brightness", `${displayActionLabel(display)} 亮度 ${level}%`, `display_brightness_${level}_${target}`, button);
  });
  return button;
}

function createDisplayInputAction(display, source) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = source.label;
  const target = display.id || `display-${display.index}`;
  const blocked = displayDDCBlockReason(display, "inputSource");
  button.disabled = Boolean(blocked);
  button.title = blocked || `切换 ${displayActionLabel(display)} 到 ${source.label}`;
  button.addEventListener("click", () => {
    executeDisplayDDCAction(display, "inputSource", `${displayActionLabel(display)} 输入源 ${source.label}`, `display_input_${source.value}_${target}`, button);
  });
  return button;
}

function createDisplayLevelAction(display, feature, label, actionPrefix, level) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = `${label}${level}`;
  const target = display.id || `display-${display.index}`;
  const blocked = displayDDCBlockReason(display, feature);
  button.disabled = Boolean(blocked);
  button.title = blocked || `设置 ${displayActionLabel(display)} ${displayDDCFeatureLabel(feature)} ${level}`;
  button.addEventListener("click", () => {
    executeDisplayDDCAction(display, feature, `${displayActionLabel(display)} ${displayDDCFeatureLabel(feature)} ${level}`, `${actionPrefix}_${level}_${target}`, button);
  });
  return button;
}

function createDisplayPowerAction(label, actionPrefix, display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = label;
  const target = display.id || `display-${display.index}`;
  const blocked = displayDDCBlockReason(display, "power");
  button.disabled = Boolean(blocked);
  button.title = blocked || `${label} ${displayActionLabel(display)}`;
  button.addEventListener("click", () => {
    const action = `${actionPrefix}_${target}`;
    executeDisplayDDCAction(display, "power", label, action, button, displayActionOptions(action, display));
  });
  return button;
}

function executeDisplayDDCAction(display, feature, label, action, sourceElement, options = {}) {
  const blocked = displayDDCBlockReason(display, feature);
  if (blocked) {
    showToast(blocked);
    return false;
  }
  return executeAction({ type: "system", label, action, ...options }, sourceElement);
}

function createDisplayProbeAction(display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = "检测";
  button.title = "检测 DDC/CI 亮度、电源、输入源、对比度与音量兼容性";
  button.addEventListener("click", () => probeDisplayCapabilities(display, button));
  return button;
}

async function probeDisplayCapabilities(display, sourceElement) {
  const target = castDisplayTarget(display);
  if (!target) {
    showToast("显示器不可用");
    return false;
  }
  state.displayCapabilities[target] = { loading: true };
  renderDisplayList(state.displays, state.displayError);
  renderPrimaryActionSurfaces();
  try {
    const result = await request("/api/displays/probe", {
      method: "POST",
      auth: true,
      body: { targetId: target },
    });
    state.displayCapabilities[target] = result;
    renderDisplayList(state.displays, state.displayError);
    renderPrimaryActionSurfaces();
    flashElement(sourceElement);
    showToast(displayCapabilityToast(result));
    return true;
  } catch (error) {
    state.displayCapabilities[target] = { error: error.message };
    renderDisplayList(state.displays, state.displayError);
    renderPrimaryActionSurfaces();
    showToast(error.message);
    return false;
  }
}

function displayCapabilitySummary(display) {
  const target = castDisplayTarget(display);
  const result = target ? state.displayCapabilities[target] : null;
  if (!result) {
    return "DDC/CI 未检测";
  }
  if (result.loading) {
    return "DDC/CI 检测中";
  }
  if (result.error) {
    return `DDC/CI 检测失败：${result.error}`;
  }
  const details = displayCapabilityDetails(result);
  const monitors = Number(result.physicalMonitors || 0);
  return `${result.supported ? "DDC/CI 可用" : "DDC/CI 未确认"} · ${details.join(" · ")}${monitors ? ` · ${monitors} 个物理屏` : ""}`;
}

function displayCapabilityCompactSummary(display) {
  const target = castDisplayTarget(display);
  const result = target ? state.displayCapabilities[target] : null;
  if (!result) {
    return "先检测";
  }
  if (result.loading) {
    return "检测中";
  }
  if (result.error) {
    return "检测失败";
  }
  const parts = [
    result.brightness?.supported ? "亮度" : "",
    result.contrast?.supported ? "对比度" : "",
    result.inputSource?.supported ? "输入源" : "",
    result.volume?.supported ? "音量" : "",
    result.power?.supported ? "电源" : "",
  ].filter(Boolean);
  return parts.length ? parts.join(" / ") : "不支持";
}

function displayCapabilityDetails(result) {
  return [
    result.brightness?.supported ? displayFeatureDetail("亮度", result.brightness) : "亮度不支持",
    result.contrast?.supported ? displayFeatureDetail("对比度", result.contrast) : "对比度不支持",
    result.inputSource?.supported ? displayFeatureDetail("输入源", result.inputSource) : "输入源不支持",
    result.volume?.supported ? displayFeatureDetail("音量", result.volume) : "音量不支持",
    result.power?.supported ? "电源可控" : "电源不支持",
  ];
}

function displayFeatureDetail(label, feature) {
  const max = Number(feature?.maximum || 0);
  if (max > 0) {
    return `${label} ${feature.current}/${max}`;
  }
  return `${label}可控`;
}

function displayCapabilityResult(display) {
  const target = castDisplayTarget(display);
  return target ? state.displayCapabilities[target] : null;
}

function displayDDCBlockReason(display, feature) {
  const result = displayCapabilityResult(display);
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
  const label = displayDDCFeatureLabel(feature);
  return `检测结果显示 ${displayActionLabel(display)} 不支持 DDC/CI ${label}控制`;
}

function displayDDCFeatureLabel(feature) {
  return {
    brightness: "亮度",
    contrast: "对比度",
    inputSource: "输入源",
    volume: "音量",
    power: "电源",
  }[feature] || "硬件";
}

function displayCapabilityToast(result) {
  if (!result?.supported) {
    return result?.message || "未确认 DDC/CI 支持";
  }
  const details = [];
  if (result.brightness?.supported) {
    const max = Number(result.brightness.maximum || 0);
    details.push(max ? `亮度 ${result.brightness.current}/${max}` : "亮度可控");
  }
  if (result.contrast?.supported) {
    details.push(displayFeatureDetail("对比度", result.contrast));
  }
  if (result.inputSource?.supported) {
    details.push(displayFeatureDetail("输入源", result.inputSource));
  }
  if (result.volume?.supported) {
    details.push(displayFeatureDetail("音量", result.volume));
  }
  if (result.power?.supported) {
    details.push("电源可控");
  }
  return `E${result.displayIndex || "?"} DDC/CI：${details.join("，") || "可用"}`;
}

function displayActionOptions(action, display) {
  if (!action.startsWith("display_power_off_") && !action.startsWith("display_sleep_")) {
    return {};
  }
  return { confirm: displayPowerOffConfirmMessage(display, action.startsWith("display_sleep_") ? "休眠" : "关闭") };
}

function displayPowerOffConfirmMessage(display, verb = "关闭") {
  const label = displayActionLabel(display);
  const notes = [];
  const target = castDisplayTarget(display);
  if (display.primary) {
    notes.push("主屏");
  }
  if (target && target === defaultCastReceiverDisplayID()) {
    notes.push("默认投屏目标");
  }
  if (target && target === activeCastReceiverDisplayID()) {
    notes.push("当前投屏所在屏");
  }
  const foreground = foregroundDisplay();
  if (foreground && castDisplayTarget(foreground) === target) {
    notes.push("当前应用所在屏");
  }
  const scope = notes.length ? `这是${notes.join("、")}。` : "";
  return `确认${verb} ${label}？${scope}如果显示器不支持远程唤醒，可能需要手动打开。`;
}

function pruneDisplayCapabilities() {
  const activeTargets = new Set((state.displays || []).map(castDisplayTarget).filter(Boolean));
  state.displayCapabilities = Object.fromEntries(Object.entries(state.displayCapabilities || {}).filter(([target]) => activeTargets.has(target)));
}

function createCastReceiverDisplayAction(display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  const target = castDisplayTarget(display);
  const active = target && target === defaultCastReceiverDisplayID();
  button.classList.toggle("action-strong", Boolean(active));
  button.textContent = active ? "默认投屏" : "设为投屏";
  button.addEventListener("click", () => {
    if (!target) {
      showToast("显示器不可用");
      return;
    }
    rememberCastReceiverDisplay(target);
    flashElement(button);
    showToast(`后续投屏默认到 ${displayActionLabel(display)}`);
  });
  return button;
}

function createPreviewAction(display) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button";
  button.textContent = "预览";
  button.addEventListener("click", () => refreshScreenPreview(display, button));
  return button;
}

function refreshScreenPreview(display, sourceElement) {
  if (!ui.previewImage || !ui.previewStatus) {
    return;
  }
  const targetID = castDisplayTarget(display) || state.previewDisplayID || castDisplayTarget(state.displays.find((item) => item.primary)) || castDisplayTarget(state.displays[0]) || "";
  state.previewDisplayID = targetID;
  const selectedDisplay = display || state.displays.find((item) => castDisplayTarget(item) === targetID);
  const label = selectedDisplay?.index ? `E${selectedDisplay.index}` : "当前屏幕";
  renderDisplayList(state.displays, state.displayError);
  renderForegroundWindowCard();
  ui.previewStatus.textContent = `${label} 预览刷新中`;
  const url = new URL("/api/preview", window.location.href);
  if (targetID) {
    url.searchParams.set("display", targetID);
  }
  if (state.token) {
    url.searchParams.set("token", state.token);
  }
  url.searchParams.set("ts", String(Date.now()));
  ui.previewImage.onload = () => {
    ui.previewStatus.textContent = `${label} · ${new Date().toLocaleTimeString("zh-CN", { hour12: false })}`;
    flashElement(sourceElement);
  };
  ui.previewImage.onerror = () => {
    ui.previewStatus.textContent = "预览失败";
    showToast("画面预览失败");
  };
  ui.previewImage.src = `${url.pathname}${url.search}`;
}

function renderWakeManager() {
  if (!ui.wakeTargetList || !ui.wakeAdapterList) {
    return;
  }
  const targets = state.wakeTargets || [];
  const adapters = state.wakeAdapters || [];
  if (!targets.length) {
    ui.wakeTargetList.replaceChildren(createWakeEmpty("暂无唤醒目标"));
  } else {
    ui.wakeTargetList.replaceChildren(...targets.map(createWakeTargetCard));
  }

  if (!adapters.length) {
    ui.wakeAdapterList.replaceChildren(createWakeEmpty("未读取到可用于唤醒的本机网卡"));
  } else {
    ui.wakeAdapterList.replaceChildren(...adapters.map(createWakeAdapterCard));
  }
}

function createWakeEmpty(text) {
  const item = document.createElement("div");
  item.className = "display-empty inline-note";
  item.textContent = text;
  return item;
}

function createWakeTargetCard(target) {
  const card = document.createElement("article");
  card.className = "wake-card";

  const head = document.createElement("div");
  head.className = "display-card-head";
  const badge = document.createElement("span");
  badge.className = "display-badge";
  badge.textContent = "W";
  head.appendChild(badge);

  const titleWrap = document.createElement("div");
  titleWrap.className = "display-title";
  const title = document.createElement("strong");
  title.textContent = target.name || "未命名目标";
  titleWrap.appendChild(title);
  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = `${target.mac || "-"} · ${target.broadcast || "255.255.255.255"}:${target.port || 9}`;
  titleWrap.appendChild(meta);
  head.appendChild(titleWrap);
  card.appendChild(head);

  const actions = document.createElement("div");
  actions.className = "display-card-actions";
  const wakeButton = document.createElement("button");
  wakeButton.type = "button";
  wakeButton.className = "primary-button";
  wakeButton.textContent = "发送唤醒";
  wakeButton.addEventListener("click", () => sendWakeTarget(target, wakeButton));
  actions.appendChild(wakeButton);

  const deleteButton = document.createElement("button");
  deleteButton.type = "button";
  deleteButton.className = "action-button action-danger";
  deleteButton.textContent = "删除";
  deleteButton.addEventListener("click", () => deleteWakeTarget(target));
  actions.appendChild(deleteButton);
  card.appendChild(actions);
  return card;
}

function createWakeAdapterCard(adapter) {
  const card = document.createElement("article");
  card.className = "wake-adapter-card";

  const copy = document.createElement("div");
  copy.className = "wake-adapter-copy";
  const title = document.createElement("strong");
  title.textContent = adapter.name || "本机网卡";
  copy.appendChild(title);
  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = `${adapter.mac || "-"} · ${adapter.address || "-"} · ${adapter.broadcast || defaultWakeBroadcast()}`;
  copy.appendChild(meta);
  card.appendChild(copy);

  const actions = document.createElement("div");
  actions.className = "wake-adapter-actions";
  const fill = document.createElement("button");
  fill.type = "button";
  fill.className = "action-button";
  fill.textContent = "填入";
  fill.addEventListener("click", () => fillWakeFormFromAdapter(adapter));
  actions.appendChild(fill);

  const save = document.createElement("button");
  save.type = "button";
  save.className = "primary-button";
  save.textContent = "保存";
  save.addEventListener("click", () => saveWakeTargetFromAdapter(adapter, save));
  actions.appendChild(save);

  const copyButton = document.createElement("button");
  copyButton.type = "button";
  copyButton.className = "action-button";
  copyButton.textContent = "复制";
  copyButton.addEventListener("click", () => copyWakeAdapterInfo(adapter, copyButton));
  actions.appendChild(copyButton);
  card.appendChild(actions);
  return card;
}

function fillWakeFormFromAdapter(adapter) {
  if (!adapter) {
    return;
  }
  ui.wakeNameInput.value = `${state.bootstrap?.deviceName || "CAATV"} ${adapter.name || "网卡"}`.slice(0, 36);
  ui.wakeMacInput.value = adapter.mac || "";
  ui.wakeBroadcastInput.value = adapter.broadcast || defaultWakeBroadcast();
  ui.wakePortInput.value = "9";
  showToast("已填入本机网卡信息");
}

function wakeTargetPayloadFromAdapter(adapter) {
  return {
    name: `${state.bootstrap?.deviceName || "CAATV"} ${adapter.name || "网卡"}`.slice(0, 36),
    mac: adapter.mac || "",
    broadcast: adapter.broadcast || defaultWakeBroadcast(),
    port: 9,
  };
}

async function saveWakeTargetFromAdapter(adapter, sourceElement) {
  const payload = wakeTargetPayloadFromAdapter(adapter);
  if (!payload.mac) {
    showToast("网卡缺少 MAC 地址");
    return;
  }
  sourceElement.disabled = true;
  try {
    await request("/api/wake/targets", { method: "POST", auth: true, body: payload });
    flashElement(sourceElement);
    await refreshBootstrap(true);
    showToast("本机唤醒目标已保存");
  } catch (error) {
    showToast(error.message);
  } finally {
    sourceElement.disabled = false;
  }
}

async function copyWakeAdapterInfo(adapter, sourceElement) {
  const payload = wakeTargetPayloadFromAdapter(adapter);
  const text = [
    "CAATV Wake-on-LAN",
    `Name: ${payload.name || "-"}`,
    `MAC: ${payload.mac || "-"}`,
    `Broadcast: ${payload.broadcast || defaultWakeBroadcast()}`,
    `Port: ${payload.port || 9}`,
    state.bootstrap?.primaryURL ? `Host: ${state.bootstrap.primaryURL}` : "",
  ].filter(Boolean).join("\n");
  sourceElement.disabled = true;
  try {
    await writeTextToClipboard(text);
    flashElement(sourceElement);
    showToast("唤醒信息已复制");
  } catch {
    showToast("复制失败");
  } finally {
    sourceElement.disabled = false;
  }
}

async function saveWakeTarget() {
  const payload = {
    name: ui.wakeNameInput.value.trim(),
    mac: ui.wakeMacInput.value.trim(),
    broadcast: ui.wakeBroadcastInput.value.trim() || defaultWakeBroadcast(),
    port: Number.parseInt(ui.wakePortInput.value || "9", 10),
  };
  if (!payload.mac) {
    showToast("请输入 MAC 地址");
    return;
  }
  ui.wakeSaveButton.disabled = true;
  try {
    await request("/api/wake/targets", { method: "POST", auth: true, body: payload });
    ui.wakeNameInput.value = "";
    ui.wakeMacInput.value = "";
    ui.wakeBroadcastInput.value = defaultWakeBroadcast();
    ui.wakePortInput.value = "9";
    await refreshBootstrap(true);
    showToast("唤醒目标已保存");
  } catch (error) {
    showToast(error.message);
  } finally {
    ui.wakeSaveButton.disabled = false;
  }
}

async function sendWakeTarget(target, sourceElement) {
  try {
    await request("/api/wake/send", { method: "POST", auth: true, body: { targetId: target.id } });
    flashElement(sourceElement);
    await refreshBootstrap(true);
    showToast("Magic Packet 已发送");
  } catch (error) {
    showToast(error.message);
  }
}

async function deleteWakeTarget(target) {
  const confirmed = await confirmWithHold("删除唤醒目标", `确认删除“${target.name || "未命名目标"}”？`);
  if (!confirmed) {
    return;
  }
  try {
    await request("/api/wake/targets/delete", { method: "POST", auth: true, body: { id: target.id } });
    await refreshBootstrap(true);
    showToast("唤醒目标已删除");
  } catch (error) {
    showToast(error.message);
  }
}

function defaultWakeBroadcast() {
  return "255.255.255.255";
}

function startNewLauncher(options = {}) {
  state.launcherEditingId = "";
  ui.launcherEditorTitle.textContent = "新增入口";
  ui.launcherNameInput.value = "";
  ui.launcherKindSelect.value = "url";
  ui.launcherTargetInput.value = "";
  ui.launcherCategoryInput.value = "video";
  ui.launcherFullscreenToggle.checked = true;
  ui.launcherDescriptionInput.value = "";
  handleLauncherKindChange();
  if (options.open || options.focus) {
    openLauncherAdmin({ focus: Boolean(options.focus) });
  }
}

function openLauncherAdmin(options = {}) {
  if (ui.launcherAdminDetails) {
    ui.launcherAdminDetails.open = true;
  }
  if (options.focus) {
    window.requestAnimationFrame(() => {
      ui.launcherEditorCard?.scrollIntoView({ behavior: "smooth", block: "start" });
      ui.launcherNameInput?.focus({ preventScroll: true });
    });
  }
}

function handleLauncherKindChange() {
  const isCommand = ui.launcherKindSelect.value === "command";
  ui.launcherTargetInput.placeholder = isCommand ? "C:\\Program Files\\App\\app.exe" : "https://www.bilibili.com";
  if (!ui.launcherCategoryInput.value.trim()) {
    ui.launcherCategoryInput.value = isCommand ? "utility" : "video";
  }
}

function editLauncher(launcher) {
  state.launcherEditingId = launcher.id || "";
  openLauncherAdmin();
  ui.launcherEditorTitle.textContent = "编辑入口";
  ui.launcherNameInput.value = launcher.name || "";
  ui.launcherKindSelect.value = launcher.kind === "command" ? "command" : "url";
  handleLauncherKindChange();
  ui.launcherTargetInput.value = launcher.target || "";
  ui.launcherCategoryInput.value = launcher.category || "";
  ui.launcherFullscreenToggle.checked = Boolean(launcher.fullscreen);
  ui.launcherDescriptionInput.value = launcher.description || "";
  ui.launcherEditorCard?.scrollIntoView({ behavior: "smooth", block: "start" });
}

function resetLauncherDraft() {
  startNewLauncher({ open: true, focus: true });
  showToast("启动器草稿已清空");
}

async function saveLauncherDraft() {
  const payload = {
    id: state.launcherEditingId,
    name: ui.launcherNameInput.value.trim(),
    kind: ui.launcherKindSelect.value,
    target: ui.launcherTargetInput.value.trim(),
    category: ui.launcherCategoryInput.value.trim(),
    description: ui.launcherDescriptionInput.value.trim(),
    fullscreen: ui.launcherFullscreenToggle.checked,
  };
  if (!payload.name) {
    showToast("请输入启动器名称");
    return;
  }
  if (!payload.target) {
    showToast("请输入启动目标");
    return;
  }
  ui.launcherSaveButton.disabled = true;
  try {
    await request("/api/launchers", { method: "POST", auth: true, body: payload });
    await refreshBootstrap(true);
    startNewLauncher();
    setActiveSubcategory("launch", "all", true);
    showToast("启动入口已保存");
  } catch (error) {
    showToast(error.message);
  } finally {
    ui.launcherSaveButton.disabled = false;
  }
}

async function deleteLauncher(launcher) {
  const confirmed = await confirmWithHold("删除启动入口", `确认删除“${launcher.name || "未命名入口"}”？关联 TV Mode 会一起移除。`);
  if (!confirmed) {
    return;
  }
  try {
    await request("/api/launchers/delete", { method: "POST", auth: true, body: { id: launcher.id } });
    await refreshBootstrap(true);
    if (state.launcherEditingId === launcher.id) {
      startNewLauncher();
    }
    showToast("启动入口已删除");
  } catch (error) {
    showToast(error.message);
  }
}

async function moveLauncher(launcher, direction) {
  const currentIndex = state.launchers.findIndex((item) => item.id === launcher.id);
  const nextIndex = currentIndex + direction;
  if (currentIndex < 0 || nextIndex < 0 || nextIndex >= state.launchers.length) {
    return;
  }
  const ids = state.launchers.map((item) => item.id);
  [ids[currentIndex], ids[nextIndex]] = [ids[nextIndex], ids[currentIndex]];
  try {
    await request("/api/launchers/reorder", { method: "POST", auth: true, body: { ids } });
    await refreshBootstrap(true);
    showToast(direction < 0 ? "启动入口已上移" : "启动入口已下移");
  } catch (error) {
    showToast(error.message);
  }
}

function createLaunchCard(item, type) {
  const linkedLauncher = type === "tv" ? launcherByID(item.launcherId) : item;
  const kindLabel = type === "tv" ? "TV Mode" : launchKindLabel(item.kind);
  const categoryLabel = launchCategoryLabel(linkedLauncher?.category || item.category);
  const targetLabel = launchTargetLabel(item, type, linkedLauncher);
  const lastUsedLabel = launchLastUsedLabel(type === "tv" ? linkedLauncher?.lastUsedAt : item.lastUsedAt);
  const actionLabel = type === "tv" ? "打开并全屏" : "直接打开";

  const card = document.createElement("button");
  card.type = "button";
  card.className = type === "tv" ? "quick-card launch-tile is-tv" : "launch-card launch-tile";
  card.setAttribute("aria-label", `${actionLabel}：${item.name}`);

  const head = document.createElement("span");
  head.className = "launch-card-head";

  const badge = document.createElement("span");
  badge.className = "launch-card-badge";
  badge.textContent = type === "tv" ? "TV" : kindLabel;
  head.appendChild(badge);

  const titleBlock = document.createElement("span");
  titleBlock.className = "launch-card-title";

  const title = document.createElement("strong");
  title.textContent = item.name;
  titleBlock.appendChild(title);

  const meta = document.createElement("small");
  meta.textContent = categoryLabel;
  titleBlock.appendChild(meta);
  head.appendChild(titleBlock);
  card.appendChild(head);

  const description = document.createElement("span");
  description.className = "launch-card-target";
  description.textContent = targetLabel;
  card.appendChild(description);

  const foot = document.createElement("span");
  foot.className = "launch-card-foot";

  const lastUsed = document.createElement("span");
  lastUsed.className = "launch-card-last";
  lastUsed.textContent = lastUsedLabel;
  foot.appendChild(lastUsed);

  const action = document.createElement("span");
  action.className = "launch-card-action";
  action.textContent = actionLabel;
  foot.appendChild(action);
  card.appendChild(foot);
  card.addEventListener("click", () => executeAction({ type, targetId: item.id, label: item.name }, card));

  return card;
}

function launcherByID(id) {
  return state.launchers.find((launcher) => launcher.id === id) || null;
}

function launchKindLabel(kind) {
  const key = String(kind || "").toLowerCase();
  return LAUNCH_KIND_LABELS[key] || (kind ? String(kind) : "启动器");
}

function launchCategoryLabel(category) {
  const key = String(category || "").toLowerCase();
  return LAUNCH_CATEGORY_LABELS[key] || (category ? String(category) : "未分类");
}

function launchTargetLabel(item, type, linkedLauncher) {
  if (type === "tv") {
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
  return item.description || item.target || launchKindLabel(item.kind);
}

function launchLastUsedLabel(value) {
  if (!value) {
    return "未使用";
  }
  const date = new Date(value);
  const time = date.getTime();
  if (Number.isNaN(time)) {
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
  return formatDateTime(date);
}

function renderRemoteCast(status) {
  if (!ui.castStatusTitle || !ui.castControlGrid) {
    return;
  }
  renderBottomNavCastStatus(status);
  const active = Boolean(status?.active);
  const recovery = castNeedsRecovery(status);
  const selectedCastGroup = getActiveGroup("cast");
  if (recovery && selectedCastGroup.id !== "all" && selectedCastGroup.id !== "control") {
    state.activeSubcategories = { ...state.activeSubcategories, cast: "control" };
    localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
    if (state.activeTab === "cast") {
      renderCommandPanel();
      return;
    }
  } else if (status && status.active === false && !recovery && (selectedCastGroup.id === "all" || selectedCastGroup.id === "control")) {
    state.activeSubcategories = { ...state.activeSubcategories, cast: "start" };
    localStorage.setItem(STORAGE_KEYS.activeSubcategories, JSON.stringify(state.activeSubcategories));
    if (state.activeTab === "cast") {
      renderCommandPanel();
      return;
    }
  }
  const pageMode = active && String(status?.mode || "").toLowerCase() === "page";
  const statusTitle = active ? (status.title || "未命名投屏") : (recovery ? (status?.title || "投屏待恢复") : "未投屏");
  const statusMeta = state.castStatusUnavailable && (active || recovery)
    ? "服务离线 · 状态待确认"
    : active
      ? (pageMode
        ? [status.source || "CAATV Cast", castPagePresentationLabel(status), status.receiverDisplayName || ""]
        : [status.source || "CAATV Cast", castReceiverStatusLabel(status), formatBrowserPlaybackRate(status.playbackRate), status.receiverDisplayName || ""]
      ).filter(Boolean).join(" · ")
      : recovery
        ? [status?.source || "CAATV Cast", status?.cleanupPending ? "窗口待清理" : "投屏异常", status?.receiverDisplayName || ""].filter(Boolean).join(" · ")
        : "等待链接";
  setTextIfChanged(ui.castStatusTitle, statusTitle);
  setTextIfChanged(ui.castStatusMeta, statusMeta);
  setTextIfChanged(ui.castStatusAnnouncement, `投屏状态：${statusTitle}。${statusMeta}`);
  renderCastProgress(status);
  ui.castProgressPanel?.classList.toggle("hidden", pageMode || !active);
  ui.castPageControlGuide?.classList.toggle("hidden", !pageMode || Boolean(status?.cleanupPending));
  renderCastDisplayHandoff(status);
  const activeCastGroup = getActiveGroup("cast").type;
  ui.castControlCard.classList.toggle("hidden", (!active && !recovery) || state.activeTab !== "cast" || (activeCastGroup !== "cast-control" && activeCastGroup !== "cast-all"));
  if (ui.castStopButton) {
    ui.castStopButton.textContent = !active && recovery ? "重试清理" : "停止投屏";
  }
  const availableActions = castActionsForStatus(status);
  const primaryActions = pageMode
    ? availableActions
    : availableActions.filter((action) => ["play_pause", "seek_back", "seek_forward", "volume_down", "mute", "volume_up"].includes(action.action));
  const advancedActions = pageMode ? [] : availableActions.filter((action) => !primaryActions.includes(action));
  renderActionGrid(ui.castControlGrid, primaryActions);
  renderActionGrid(ui.castAdvancedControlGrid, advancedActions);
  ui.castAdvancedControls?.classList.toggle("hidden", pageMode || advancedActions.length === 0);
}

function castNeedsRecovery(status) {
  const presentation = String(status?.presentationStatus || "").toLowerCase();
  const playback = String(status?.status || "").toLowerCase();
  return Boolean(status?.cleanupPending || status?.error || presentation === "error" || playback === "error");
}

function castActionsForStatus(status) {
  const actions = SMART_ACTIONS.cast || [];
  if (!status?.active && castNeedsRecovery(status)) {
    return [];
  }
  if (!status?.active || String(status.mode || "").toLowerCase() !== "page") {
    return actions.filter((action) => action.action !== "open_external");
  }
  if (status.cleanupPending) {
    return [];
  }
  const transitionBlocked = pageCastTransitionBlocked(status);
  const output = [];
  const reopen = actions.find((action) => action.action === "open_external");
  if (reopen) {
    output.push({ ...reopen, label: "重新打开网页", hint: "桌面投屏窗口", disabled: transitionBlocked });
  }
  if (status.canPrevious) {
    const previous = actions.find((action) => action.action === "previous");
    if (previous) {
      output.push({ ...previous, disabled: transitionBlocked });
    }
  }
  if (state.castQueue.length > 0) {
    const next = actions.find((action) => action.type === "cast-next");
    if (next) {
      output.push({ ...next, action: "queue_next", disabled: transitionBlocked });
    }
  }
  return output;
}

function castPresentationTransitionPending(status) {
  const presentationStatus = String(status?.presentationStatus || "").toLowerCase();
  return presentationStatus === "pending" || presentationStatus === "preparing";
}

function pageCastTransitionBlocked(status) {
  return Boolean(
    status?.active &&
    String(status.mode || "").toLowerCase() === "page" &&
    (status.cleanupPending || castPresentationTransitionPending(status)),
  );
}

function pageCastTransitionBlockMessage(status) {
  return status?.cleanupPending ? "投屏窗口待清理，请先停止投屏" : "桌面窗口仍在打开，请稍候";
}

function castPagePresentationLabel(status) {
  if (status?.cleanupPending) {
    return "窗口待清理";
  }
  switch (String(status?.presentationStatus || "").toLowerCase()) {
    case "pending":
    case "preparing":
      return "正在打开桌面窗口";
    case "error":
      return "桌面窗口异常";
    case "presented":
      return "桌面窗口已打开";
    default:
      return "网页投屏";
  }
}

function castReceiverStatusLabel(status) {
  if (!status?.active) {
    return "等待链接";
  }
  if (status.error) {
    return "投屏异常";
  }
  switch (String(status.status || "loading").toLowerCase()) {
    case "playing":
      return "播放中";
    case "paused":
      return "已暂停";
    case "loaded":
      return status.mode === "page" ? "已在桌面浏览器打开" : "接收页已显示";
    case "ended":
      return "播放结束";
    case "stopped":
      return "已停止";
    case "error":
      return "投屏异常";
    default:
      return Date.parse(status.receiverUpdatedAt || "") > Date.UTC(2000, 0, 1) ? "正在加载内容" : "正在唤起电脑";
  }
}

function renderBottomNavCastStatus(status) {
  if (!ui.bottomNavCastStatus) {
    return;
  }
  const presentation = String(status?.presentationStatus || "").toLowerCase();
  const playback = String(status?.status || "").toLowerCase();
  const failed = castNeedsRecovery(status);
  const active = Boolean(status?.active);
  const unavailable = Boolean(state.castStatusUnavailable && (failed || active));
  const visible = failed || active || unavailable;
  const castButton = ui.bottomNavCastStatus.closest('[data-primary="cast"]');
  ui.bottomNavCastStatus.classList.toggle("hidden", !visible);
  if (!visible) {
    ui.bottomNavCastStatus.removeAttribute("data-state");
    ui.bottomNavCastStatus.textContent = "";
    castButton?.setAttribute("aria-label", "投屏");
    return;
  }
  const label = unavailable
    ? "离线"
    : failed
      ? "异常"
      : (["pending", "preparing"].includes(presentation) || playback === "loading" ? "连接中" : "进行中");
  ui.bottomNavCastStatus.dataset.state = unavailable ? "offline" : (failed ? "error" : "active");
  ui.bottomNavCastStatus.textContent = label;
  castButton?.setAttribute("aria-label", `投屏，${label}`);
}

function renderCastCompatibility() {
  if (!ui.castCompatibilityGrid || !ui.castCompatibilityStatus) {
    return;
  }
  const info = state.castCompatibility || null;
  const rows = castCompatibilityRows(info);
  ui.castCompatibilityStatus.textContent = castCompatibilityStatusLabel(info);
  ui.castCompatibilityGrid.replaceChildren(...rows.map(createCastCompatibilityItem));
}

function jumpToCastCompatibility() {
  if (!ui.castCompatibilityCard) {
    return;
  }
  ui.castCompatibilityCard.scrollIntoView?.({ behavior: "smooth", block: "start" });
  flashElement(ui.castCompatibilityCard);
  showToast("已定位兼容状态");
}

async function refreshCastCompatibility() {
  if (ui.castCompatibilityRefreshButton) {
    ui.castCompatibilityRefreshButton.disabled = true;
  }
  try {
    await refreshBootstrap(true);
    showToast("兼容状态已刷新");
  } finally {
    if (ui.castCompatibilityRefreshButton) {
      ui.castCompatibilityRefreshButton.disabled = false;
    }
  }
}

async function announceCastCompatibility() {
  if (ui.castCompatibilityAnnounceButton) {
    ui.castCompatibilityAnnounceButton.disabled = true;
    ui.castCompatibilityAnnounceButton.textContent = "重发中";
  }
  try {
    const info = await request("/api/cast/compatibility/announce", { method: "POST", auth: true });
    state.castCompatibility = info;
    renderCastCompatibility();
    showToast("发现公告已重发");
  } catch (error) {
    showToast(error.message || "发现公告重发失败");
  } finally {
    if (ui.castCompatibilityAnnounceButton) {
      ui.castCompatibilityAnnounceButton.disabled = false;
      ui.castCompatibilityAnnounceButton.textContent = "重发";
    }
  }
}

async function copyCastCompatibilityReport() {
  const text = castCompatibilityReportText(state.castCompatibility);
  if (!text) {
    showToast("暂无兼容状态");
    return;
  }
  if (ui.castCompatibilityCopyButton) {
    ui.castCompatibilityCopyButton.disabled = true;
  }
  try {
    await writeTextToClipboard(text);
    showToast("已复制兼容状态");
  } catch {
    showToast("复制失败");
  } finally {
    if (ui.castCompatibilityCopyButton) {
      ui.castCompatibilityCopyButton.disabled = false;
    }
  }
}

async function copyDiagnosticsReport() {
  if (ui.castDiagnosticsCopyButton) {
    ui.castDiagnosticsCopyButton.disabled = true;
    ui.castDiagnosticsCopyButton.textContent = "生成中";
  }
  try {
    const report = await request("/api/diagnostics?probe=1", { auth: true });
    applyDiagnosticsReport(report);
    if (!report.report) {
      showToast("暂无诊断报告");
      return;
    }
    await writeTextToClipboard(report.report);
    showToast("诊断报告已复制");
  } catch (error) {
    showToast(error.message || "诊断报告生成失败");
  } finally {
    if (ui.castDiagnosticsCopyButton) {
      ui.castDiagnosticsCopyButton.disabled = false;
      ui.castDiagnosticsCopyButton.textContent = "报告";
    }
  }
}

async function copyValidationChecklist() {
  if (ui.castValidationCopyButton) {
    ui.castValidationCopyButton.disabled = true;
    ui.castValidationCopyButton.textContent = "生成中";
  }
  try {
    const report = await request("/api/diagnostics?probe=1", { auth: true });
    applyDiagnosticsReport(report);
    await writeTextToClipboard(report.validationChecklist || buildValidationChecklist(report));
    showToast("验收清单已复制");
  } catch (error) {
    showToast(error.message || "验收清单生成失败");
  } finally {
    if (ui.castValidationCopyButton) {
      ui.castValidationCopyButton.disabled = false;
      ui.castValidationCopyButton.textContent = "验收";
    }
  }
}

async function copyHostConfigBackup(sourceElement) {
  try {
    const backup = await request("/api/config/backup", { auth: true });
    await writeTextToClipboard(JSON.stringify(backup, null, 2));
    flashElement(sourceElement);
    showToast(hostConfigBackupToast(backup));
    return true;
  } catch (error) {
    showToast(error.message || "配置备份生成失败");
    return false;
  }
}

async function pasteHostConfigBackupToSettings(sourceElement) {
  const text = await readClipboardText();
  if (!text) {
    setMobileHostConfigImportPreview("剪贴板为空", "请复制 Host 配置备份后再读取。", "error");
    showToast("剪贴板为空或不可读取");
    return false;
  }
  if (ui.hostConfigImportInput) {
    ui.hostConfigImportInput.value = text;
    ui.hostConfigImportInput.focus({ preventScroll: true });
  }
  setMobileHostConfigImportPreview("配置已读取", "点击预检并导入会先检查可合并内容。", "pending");
  flashElement(sourceElement);
  showToast("已读取 Host 配置备份");
  return true;
}

async function importHostConfigBackupFromSettings(sourceElement) {
  const text = ui.hostConfigImportInput?.value.trim() || "";
  if (!text) {
    setMobileHostConfigImportPreview("缺少配置备份", "请先粘贴 Host 配置 JSON。", "error");
    showToast("请先粘贴 Host 配置备份");
    return false;
  }
  let backup = null;
  try {
    backup = JSON.parse(text);
  } catch {
    setMobileHostConfigImportPreview("格式错误", "粘贴内容不是有效 JSON，不能导入。", "error");
    showToast("Host 配置备份格式不正确");
    return false;
  }
  setMobileHostConfigImportPreview("配置预检中", "正在检查备份内容，不会写入当前 Host。", "pending");
  let preview = null;
  try {
    preview = await request("/api/config/backup?dryRun=1", {
      method: "POST",
      auth: true,
      body: backup,
    });
  } catch (error) {
    setMobileHostConfigImportPreview("预检失败", error.message || "配置备份不可导入。", "error");
    showToast(error.message || "Host 配置预检失败");
    return false;
  }
  renderMobileHostConfigImportPreview(preview.imported, backup);
  const accepted = await confirmWithHold("导入 Host 配置", hostConfigImportPreviewText(preview.imported, backup));
  if (!accepted) {
    return false;
  }
  try {
    const response = await request("/api/config/backup", {
      method: "POST",
      auth: true,
      body: backup,
    });
    if (ui.hostConfigImportInput) {
      ui.hostConfigImportInput.value = "";
    }
    await refreshBootstrap(true);
    renderMobileHostConfigImportPreview(response.imported, backup, "ok", "导入完成");
    flashElement(sourceElement);
    showToast(hostConfigImportToast(response.imported));
    return true;
  } catch (error) {
    setMobileHostConfigImportPreview("导入失败", error.message || "Host 配置导入失败。", "error");
    showToast(error.message || "Host 配置导入失败");
    return false;
  }
}

async function importHostConfigBackupFromClipboard(sourceElement) {
  openHostConfigTransferFromCommand({ focusImport: true });
  const text = await readClipboardText();
  if (!text) {
    setMobileHostConfigImportPreview("剪贴板为空", "请复制 Host 配置备份后再导入。", "error");
    showToast("剪贴板为空或不可读取");
    return false;
  }
  if (ui.hostConfigImportInput) {
    ui.hostConfigImportInput.value = text;
  }
  let backup = null;
  try {
    backup = JSON.parse(text);
  } catch {
    setMobileHostConfigImportPreview("格式错误", "剪贴板内容不是有效 JSON，不能导入。", "error");
    showToast("Host 配置备份格式不正确");
    return false;
  }
  setMobileHostConfigImportPreview("配置预检中", "正在检查备份内容，不会写入当前 Host。", "pending");
  let preview = null;
  try {
    preview = await request("/api/config/backup?dryRun=1", {
      method: "POST",
      auth: true,
      body: backup,
    });
  } catch (error) {
    setMobileHostConfigImportPreview("预检失败", error.message || "配置备份不可导入。", "error");
    showToast(error.message || "Host 配置预检失败");
    return false;
  }
  renderMobileHostConfigImportPreview(preview.imported, backup);
  const accepted = await confirmWithHold("导入 Host 配置", hostConfigImportPreviewText(preview.imported, backup));
  if (!accepted) {
    return false;
  }
  try {
    const response = await request("/api/config/backup", {
      method: "POST",
      auth: true,
      body: backup,
    });
    if (ui.hostConfigImportInput) {
      ui.hostConfigImportInput.value = "";
    }
    await refreshBootstrap(true);
    renderMobileHostConfigImportPreview(response.imported, backup, "ok", "导入完成");
    flashElement(sourceElement);
    showToast(hostConfigImportToast(response.imported));
    return true;
  } catch (error) {
    setMobileHostConfigImportPreview("导入失败", error.message || "Host 配置导入失败。", "error");
    showToast(error.message || "Host 配置导入失败");
    return false;
  }
}

function hostConfigBackupToast(backup = {}) {
  const counts = backup.counts || {};
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(counts[key] || 0), 0);
  return total ? `Host 配置备份已复制（${total} 项）` : "Host 配置备份已复制";
}

function hostConfigImportToast(imported = {}) {
  const total = ["launchers", "tvProfiles", "macros", "wakeTargets", "castFavorites", "castHistory", "displayAliases"]
    .reduce((sum, key) => sum + Number(imported[key] || 0), 0);
  return total ? `Host 配置已导入（${total} 项）` : "Host 配置已导入";
}

function hostConfigImportPreviewText(imported = {}, backup = {}) {
  const parts = hostConfigImportCountEntries(imported);
  const source = backup.deviceName ? `来源：${backup.deviceName}。` : "";
  const countText = parts.length ? parts.join("，") : "没有可导入内容";
  return `${source}预检通过，将合并 ${countText}。不会导入配对设备或 token。`;
}

function hostConfigImportCountEntries(imported = {}) {
  const labels = [
    ["launchers", "启动器"],
    ["tvProfiles", "TV Mode"],
    ["macros", "宏"],
    ["wakeTargets", "WOL"],
    ["castFavorites", "投屏收藏"],
    ["castHistory", "最近投屏"],
    ["displayAliases", "显示器备注"],
  ];
  return labels
    .map(([key, label]) => [Number(imported[key] || 0), label])
    .filter(([value]) => value > 0)
    .map(([value, label]) => `${label} ${value}`);
}

function setMobileHostConfigImportPreview(title, detail = "", status = "pending", entries = []) {
  if (!ui.hostConfigImportPreview) {
    return;
  }
  ui.hostConfigImportPreview.classList.remove("hidden", "is-ok", "is-error", "is-pending");
  ui.hostConfigImportPreview.classList.add(`is-${status}`);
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
  ui.hostConfigImportPreview.replaceChildren(...children);
}

function renderMobileHostConfigImportPreview(imported = {}, backup = {}, status = "ok", title = "预检通过") {
  const source = backup.deviceName ? `来源：${backup.deviceName}。` : "";
  const entries = hostConfigImportCountEntries(imported);
  const detail = `${source}${entries.length ? "将合并下列配置。" : "没有可导入内容。"}不会导入配对设备或 token。`;
  setMobileHostConfigImportPreview(title, detail, status, entries);
}

function clearMobileHostConfigImportPreview() {
  if (!ui.hostConfigImportPreview) {
    return;
  }
  ui.hostConfigImportPreview.classList.add("hidden");
  ui.hostConfigImportPreview.replaceChildren();
}

function buildValidationChecklist(report = {}) {
  const displays = Array.isArray(report.displays) ? report.displays : [];
  const probes = new Map((report.displayProbes || []).map((probe) => [probe.targetId || castDisplayTarget(probe.display), probe]));
  const urls = [report.primaryURL, ...(report.urls || [])].filter(Boolean);
  const castCompatibility = report.castCompatibility || {};
  const wakeAdapters = Array.isArray(report.wakeAdapters) ? report.wakeAdapters : [];
  const lines = [
    "CAATV Windows 现场验收清单",
    `生成：${formatDateTime(new Date(report.generatedAt || Date.now()))}`,
    `Host：${report.deviceName || "-"}`,
    `平台：${report.platform || "-"} · 执行层：${report.executor || "-"}`,
    `入口：${urls[0] || window.location.origin}`,
    `发起设备：${report.actor || "手机端"}`,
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
      const target = castDisplayTarget(display);
      const probe = probes.get(target);
      lines.push(`- [ ] ${displayActionLabel(display)}：识别覆盖到正确物理屏幕`);
      lines.push("  - [ ] 预览刷新显示该屏画面，E 编号和备注无串屏");
      lines.push("  - [ ] 当前应用可移动到此屏，手机端前台窗口 E 屏立即同步");
      lines.push(`  - [ ] DDC/CI：${validationProbeSummary(probe)}`);
      lines.push("  - [ ] 若 DDC/CI 支持，亮度、输入源、对比度、音量和开 / 休眠 / 关屏按预期工作；不支持时按钮保持禁用或有明确提示");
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
    ...castCompatibilityRouteValidationLines(castCompatibility.routes),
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

function castCompatibilityRouteValidationLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- [ ] 投屏技术路线未返回：确认 Host 已升级并重新复制诊断报告"];
  }
  return routes.map((route) => `- [ ] ${route.label || route.id || "投屏路线"}：${route.useCase || "-"}；边界：${route.boundary || "-"}`);
}

function validationProbeSummary(probe) {
  if (!probe) {
    return "未返回探测结果";
  }
  if (probe.error) {
    return `${probe.status || "error"}，${probe.error}`;
  }
  const capabilities = probe.capabilities || {};
  const details = [
    capabilities.brightness?.supported ? validationCapabilityValue("亮度", capabilities.brightness) : "亮度不支持",
    capabilities.inputSource?.supported ? validationCapabilityValue("输入源", capabilities.inputSource) : "输入源不支持",
    capabilities.contrast?.supported ? validationCapabilityValue("对比度", capabilities.contrast) : "对比度不支持",
    capabilities.volume?.supported ? validationCapabilityValue("音量", capabilities.volume) : "音量不支持",
    capabilities.power?.supported ? "电源支持" : "电源不支持",
  ];
  return `${capabilities.supported ? "支持" : "未确认"}，${details.join("，")}${capabilities.message ? `，${capabilities.message}` : ""}`;
}

function validationCapabilityValue(label, feature) {
  const max = Number(feature?.maximum || 0);
  return max > 0 ? `${label} ${feature.current ?? "-"}/${max}` : `${label}支持`;
}

function applyDiagnosticsReport(report) {
  if (!report) {
    return;
  }
  if (report.castCompatibility) {
    state.castCompatibility = report.castCompatibility;
    renderCastCompatibility();
  }
  if (Array.isArray(report.displays)) {
    state.displays = report.displays;
    state.displayError = report.displayError || "";
  }
  if (Array.isArray(report.displayProbes)) {
    report.displayProbes.forEach((probe) => {
      const target = probe.targetId || castDisplayTarget(probe.display);
      if (!target) {
        return;
      }
      state.displayCapabilities[target] = probe.capabilities || { error: probe.error || "未返回 DDC/CI 探测结果" };
    });
    renderDisplayList(state.displays, state.displayError);
  }
}

function castCompatibilityReportText(info) {
  if (!info) {
    return "";
  }
  const services = Array.isArray(info.services) ? info.services.join(", ") : "";
  const lastSearch = info.lastSSDPSearch || null;
  const recentSearches = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches : [];
  const lastHTTP = info.lastDLNAHTTPRequest || null;
  const recentHTTP = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests : [];
  const externalSearches = recentSearches.filter((item) => !item.local);
  const externalHTTP = recentHTTP.filter((item) => !item.local);
  const externalDIALSearches = externalSearches.filter((item) => item.st === "urn:dial-multiscreen-org:service:dial:1");
  const externalDLNASearches = externalSearches.filter((item) => item.st !== "urn:dial-multiscreen-org:service:dial:1");
  const externalDIALHTTP = externalHTTP.filter((item) => String(item.path || "").startsWith("/dial/"));
  const externalDLNAHTTP = externalHTTP.filter((item) => !String(item.path || "").startsWith("/dial/"));
  const lastAnnounce = info.lastSSDPAnnounce || null;
  return [
    "CAATV Cast Compatibility",
    `Status: ${info.status || "-"}`,
    `SSDP: ${info.ssdpAvailable ? "available" : "unavailable"}`,
    `Last SSDP Search: ${lastSearch ? ssdpSearchReportLine(lastSearch) : "-"}`,
    `Recent SSDP Searches: ${recentSearches.length ? recentSearches.map(ssdpSearchReportLine).join(" | ") : "-"}`,
    `External SSDP Searches: ${externalSearches.length ? externalSearches.map(ssdpSearchReportLine).join(" | ") : "-"}`,
    `Last DLNA HTTP: ${lastHTTP ? dlnaHTTPRequestReportLine(lastHTTP) : "-"}`,
    `Recent DLNA HTTP: ${recentHTTP.length ? recentHTTP.map(dlnaHTTPRequestReportLine).join(" | ") : "-"}`,
    `External DLNA HTTP: ${externalHTTP.length ? externalHTTP.map(dlnaHTTPRequestReportLine).join(" | ") : "-"}`,
    `Last SSDP Announce: ${lastAnnounce ? `${lastAnnounce.actor || "-"} at ${lastAnnounce.at || "-"} (${Number(lastAnnounce.targets || 0)} targets)` : "-"}`,
    `DIAL: ${info.dialAvailable ? "available" : "unavailable"}`,
    `DIAL App: ${info.dialAppURL || info.dialApplicationURL || "-"}`,
    `DLNA Description: ${info.dlnaDescriptionURL || "-"}`,
    `UUID: ${info.uuid || "-"}`,
    `Services: ${services || "-"}`,
    "Routes:",
    ...castCompatibilityRouteLines(info.routes),
    `Event Subscribers: ${Number(info.eventSubscribers || 0)}`,
  ].join("\n");
}

function castCompatibilityRouteLines(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return ["- -"];
  }
  return routes.map((route) => `- ${route.label || route.id || "Route"} [${route.status || "info"}]: ${route.useCase || "-"} Boundary: ${route.boundary || "-"}`);
}

async function writeTextToClipboard(text) {
  if (navigator.clipboard?.writeText) {
    await navigator.clipboard.writeText(text);
    return;
  }
  const textarea = document.createElement("textarea");
  textarea.value = text;
  textarea.setAttribute("readonly", "");
  textarea.style.position = "fixed";
  textarea.style.opacity = "0";
  document.body.appendChild(textarea);
  textarea.select();
  const ok = document.execCommand("copy");
  textarea.remove();
  if (!ok) {
    throw new Error("copy failed");
  }
}

async function copyCurrentRemoteRoute(sourceElement) {
  try {
    const url = currentRemoteRouteURL();
    await writeTextToClipboard(url);
    flashElement(sourceElement);
    showToast("当前遥控入口已复制");
    return true;
  } catch {
    showToast("复制失败");
    return false;
  }
}

async function shareCurrentRemoteRoute(sourceElement) {
  const url = currentRemoteRouteURL();
  const title = "CAATV 遥控入口";
  const text = currentRemoteRouteHint();
  if (navigator.share) {
    try {
      await navigator.share({ title, text, url });
      flashElement(sourceElement);
      showToast("已打开系统分享");
      return true;
    } catch (error) {
      if (error?.name === "AbortError") {
        return false;
      }
      showToast("分享失败，改为复制");
    }
  }
  return copyCurrentRemoteRoute(sourceElement);
}

function castCompatibilityRows(info) {
  if (!info) {
    return [{
      label: "状态",
      value: "等待",
      detail: "等待主机回传兼容层状态",
      status: "checking",
    }];
  }
  const services = Array.isArray(info.services) ? info.services : [];
  const routes = Array.isArray(info.routes) ? info.routes : [];
  const subscriberCount = Number(info.eventSubscribers || 0);
  const lastSearch = info.lastSSDPSearch || null;
  const recentSearches = Array.isArray(info.recentSSDPSearches) ? info.recentSSDPSearches : [];
  const lastHTTP = info.lastDLNAHTTPRequest || null;
  const recentHTTP = Array.isArray(info.recentDLNAHTTPRequests) ? info.recentDLNAHTTPRequests : [];
  const externalSearches = recentSearches.filter((item) => !item.local);
  const externalHTTP = recentHTTP.filter((item) => !item.local);
  const externalDIALSearches = externalSearches.filter((item) => item.st === "urn:dial-multiscreen-org:service:dial:1");
  const externalDLNASearches = externalSearches.filter((item) => item.st !== "urn:dial-multiscreen-org:service:dial:1");
  const externalDIALHTTP = externalHTTP.filter((item) => String(item.path || "").startsWith("/dial/"));
  const externalDLNAHTTP = externalHTTP.filter((item) => !String(item.path || "").startsWith("/dial/"));
  const lastAnnounce = info.lastSSDPAnnounce || null;
  return [
    ...castCompatibilityRouteRows(routes),
    {
      label: "SSDP 发现",
      value: info.ssdpAvailable ? "可发现" : "不可用",
      detail: info.status || "状态未知",
      status: info.ssdpAvailable ? "ok" : "warn",
    },
    {
      label: "最近搜索",
      value: lastSearch ? `${formatBrowserSourceTime(lastSearch.at)} · DLNA 外部 ${externalDLNASearches.length} · DIAL 外部 ${externalDIALSearches.length}` : "未收到",
      detail: lastSearch ? ssdpSearchDetail(lastSearch) : "第三方 App 还没有发起 M-SEARCH",
      status: lastSearch ? (lastSearch.matched ? "ok" : "warn") : "info",
    },
    {
      label: "HTTP 拉取",
      value: lastHTTP ? `${formatBrowserSourceTime(lastHTTP.at)} · DLNA 外部 ${externalDLNAHTTP.length} · DIAL 外部 ${externalDIALHTTP.length}` : "未收到",
      detail: lastHTTP ? dlnaHTTPRequestDetail(lastHTTP) : "若已有 SSDP 搜索但无 HTTP 拉取，优先排查响应是否到达控制端",
      status: lastHTTP ? "ok" : "info",
    },
    {
      label: "发现公告",
      value: lastAnnounce ? formatBrowserSourceTime(lastAnnounce.at) : "未手动重发",
      detail: lastAnnounce ? ssdpAnnounceDetail(lastAnnounce) : "等待手动重发",
      status: lastAnnounce ? "ok" : "info",
    },
    {
      label: "DIAL 入口",
      value: info.dialAvailable ? "可直连" : "不可用",
      detail: info.dialAppURL || info.dialApplicationURL || "-",
      status: info.dialAvailable ? "ok" : "warn",
    },
    {
      label: "DLNA 描述",
      value: services.length ? `${services.length} 项服务` : "未声明",
      detail: info.dlnaDescriptionURL || "-",
      status: services.length ? "info" : "warn",
    },
    {
      label: "事件订阅",
      value: `${Number.isFinite(subscriberCount) ? subscriberCount : 0} 个`,
      detail: shortCastCompatibilityUUID(info.uuid),
      status: subscriberCount > 0 ? "ok" : "info",
    },
  ];
}

function castCompatibilityRouteRows(routes = []) {
  if (!Array.isArray(routes) || !routes.length) {
    return [{
      label: "技术路线",
      value: "未声明",
      detail: "等待主机回传路线摘要",
      status: "checking",
    }];
  }
  return routes.map((route) => ({
    label: route.label || route.id || "投屏路线",
    value: castCompatibilityRouteStatusLabel(route.status),
    detail: [route.useCase, route.boundary ? `边界：${route.boundary}` : ""].filter(Boolean).join(" · "),
    status: castCompatibilityRouteStatus(route.status),
  }));
}

function castCompatibilityRouteStatus(status) {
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

function castCompatibilityRouteStatusLabel(status) {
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

function createCastCompatibilityItem(item) {
  const row = document.createElement("div");
  row.className = `cast-compat-item is-${item.status || "info"}`;

  const badge = document.createElement("span");
  badge.className = "cast-compat-badge";
  badge.textContent = castCompatibilityBadgeLabel(item.status);
  row.appendChild(badge);

  const body = document.createElement("div");
  body.className = "cast-compat-body";
  const title = document.createElement("strong");
  title.textContent = item.label;
  body.appendChild(title);
  const value = document.createElement("span");
  value.textContent = item.value || "-";
  body.appendChild(value);
  if (item.detail) {
    const detail = document.createElement("small");
    detail.textContent = item.detail;
    body.appendChild(detail);
  }
  row.appendChild(body);
  return row;
}

function castCompatibilityStatusLabel(info) {
  if (!info) {
    return "等待";
  }
  if (info.ssdpAvailable) {
    return "SSDP 可发现";
  }
  if (info.dialAvailable) {
    return "DIAL 可直连";
  }
  return "不可用";
}

function castCompatibilityBadgeLabel(status) {
  switch (status) {
    case "ok":
      return "正常";
    case "warn":
      return "注意";
    case "checking":
      return "检查";
    default:
      return "信息";
  }
}

function shortCastCompatibilityUUID(uuid) {
  const value = String(uuid || "").trim();
  if (!value) {
    return "";
  }
  return `UUID ${value.slice(0, 8)}`;
}

function ssdpSearchDetail(search) {
  const parts = [
    search.st || "ssdp:all",
    search.remoteAddr || "",
    search.local ? "本机诊断" : "外部设备",
    `${Number(search.responses || 0)} 个响应`,
    search.mx ? `MX ${search.mx}` : "",
    search.userAgent || "",
    search.locationURL || "",
  ];
  const errors = Number(search.responseErrors || 0);
  if (errors > 0) {
    parts.push(`${errors} 个写出错误`);
  }
  if (search.matched === false) {
    parts.push("未匹配");
  }
  return parts.filter(Boolean).join(" · ");
}

function ssdpSearchReportLine(search) {
  const errors = Number(search.responseErrors || 0);
  const extras = [
    search.local ? "local" : "external",
    `${search.matched ? "matched" : "ignored"}`,
    `${Number(search.responses || 0)} responses`,
    errors > 0 ? `${errors} errors` : "",
    search.mx ? `mx ${search.mx}` : "",
    search.userAgent ? `ua ${search.userAgent}` : "",
    search.locationURL ? `location ${search.locationURL}` : "",
  ].filter(Boolean).join(", ");
  return `${search.st || "-"} from ${search.remoteAddr || "-"} (${extras})`;
}

function dlnaHTTPRequestDetail(request) {
  const parts = [
    [request.method, request.path].filter(Boolean).join(" "),
    request.action || "",
    request.remoteAddr || "",
    request.local ? "本机诊断" : "外部设备",
  ];
  return parts.filter(Boolean).join(" · ");
}

function dlnaHTTPRequestReportLine(request) {
  return `${request.method || "-"} ${request.path || "-"} from ${request.remoteAddr || "-"} (${request.local ? "local" : "external"}, ${request.action || "-"})`;
}

function ssdpAnnounceDetail(announce) {
  const actor = announce.actor || "系统";
  const targets = Number(announce.targets || 0);
  return `${actor} · ${targets} 个目标`;
}

function renderCastDisplayHandoff(status) {
  if (!ui.castDisplayList || !ui.castDisplayStatus) {
    return;
  }
  const active = Boolean(status?.active);
  const displays = [...(state.displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  ui.castDisplayPanel?.classList.toggle("hidden", !active);
  if (!active) {
    ui.castDisplayStatus.textContent = "未投屏";
    ui.castDisplayList.replaceChildren();
    return;
  }
  if (state.displayError) {
    ui.castDisplayStatus.textContent = "读取失败";
    ui.castDisplayList.replaceChildren(createDisplayEmpty(`显示器信息不可用：${state.displayError}`));
    return;
  }
  if (!displays.length) {
    ui.castDisplayStatus.textContent = "未发现显示器";
    ui.castDisplayList.replaceChildren(createDisplayEmpty("当前没有可用的显示器信息"));
    return;
  }
  ui.castDisplayStatus.textContent = castDisplayStatusLabel(status) || "未选择";
  ui.castDisplayList.replaceChildren(...displays.map((display) => createCastDisplayAction(display, status)));
}

function renderCastStartDisplayPicker() {
  if (!ui.castStartDisplayPanel || !ui.castStartDisplayList || !ui.castStartDisplayStatus) {
    return;
  }
  const displays = [...(state.displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (state.displayError || !displays.length) {
    ui.castStartDisplayPanel.classList.add("hidden");
    ui.castStartDisplayList.replaceChildren();
    return;
  }
  ui.castStartDisplayPanel.classList.remove("hidden");
  let selected = displays.find((display) => castDisplayTarget(display) === state.castReceiverDisplayID);
  if (state.castReceiverDisplayID && !selected) {
    state.castReceiverDisplayID = "";
    localStorage.removeItem(STORAGE_KEYS.castReceiverDisplay);
    selected = null;
  }
  const inheritedDisplay = !selected ? castDisplayLabelFromID(activeCastReceiverDisplayID()) : "";
  ui.castStartDisplayStatus.textContent = selected ? displayActionLabel(selected) : (inheritedDisplay ? `自动 · 当前 ${inheritedDisplay}` : "自动");

  const auto = document.createElement("button");
  auto.type = "button";
  auto.className = "action-button display-action-button cast-display-button";
  auto.classList.toggle("action-strong", !state.castReceiverDisplayID);
  auto.textContent = "自动";
  auto.title = inheritedDisplay ? `自动跟随当前投屏：${inheritedDisplay}` : "自动选择接收显示器";
  auto.addEventListener("click", () => rememberCastReceiverDisplay(""));

  ui.castStartDisplayList.replaceChildren(auto, ...displays.map((display) => {
    const button = document.createElement("button");
    button.type = "button";
    button.className = "action-button display-action-button cast-display-button";
    const target = castDisplayTarget(display);
    button.classList.toggle("action-strong", target === state.castReceiverDisplayID);
    button.textContent = displayActionLabel(display);
    button.title = displayPreferredName(display) || target;
    button.addEventListener("click", () => rememberCastReceiverDisplay(target));
    return button;
  }));
}

function createCastDisplayAction(display, status) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button display-action-button cast-display-button";
  const target = castDisplayTarget(display);
  const active = status?.receiverDisplayId && status.receiverDisplayId === target;
  button.classList.toggle("action-strong", Boolean(active));
  button.textContent = `移到 ${displayActionLabel(display)}`;
  button.title = displayPreferredName(display);
  button.disabled = pageCastTransitionBlocked(status);
  button.addEventListener("click", () => handoffRemoteCast(display, button));
  return button;
}

function castDisplayTarget(display) {
  return display?.id || (display?.index ? `display-${display.index}` : "");
}

function rememberCastReceiverDisplay(target, options = {}) {
  state.castReceiverDisplayID = target || "";
  if (state.castReceiverDisplayID) {
    localStorage.setItem(STORAGE_KEYS.castReceiverDisplay, state.castReceiverDisplayID);
  } else {
    localStorage.removeItem(STORAGE_KEYS.castReceiverDisplay);
  }
  renderCastStartDisplayPicker();
  if (options.syncViews === false) {
    return;
  }
  renderDisplayList(state.displays, state.displayError);
  renderCastDisplayHandoff(state.cast);
  renderPrimaryActionSurfaces();
}

function castDisplayStatusLabel(status) {
  const display = (state.displays || []).find((item) => castDisplayTarget(item) === status?.receiverDisplayId);
  if (display) {
    return displayActionLabel(display);
  }
  return status?.receiverDisplayName || "";
}

function renderCastProgress(status) {
  if (!ui.castProgressRange) {
    return;
  }
  const active = Boolean(status?.active);
  const duration = Number(status?.durationSeconds || 0);
  const position = Number(status?.positionSeconds || 0);
  const hasDuration = active && Number.isFinite(duration) && duration > 0;
  ui.castProgressRange.disabled = !hasDuration;
  ui.castProgressRange.max = hasDuration ? String(Math.max(1, Math.round(duration))) : "0";
  ui.castProgressRange.value = String(Math.min(Math.round(position || 0), Math.round(duration || 0)));
  ui.castProgressCurrent.textContent = formatPlaybackTime(position);
  ui.castProgressDuration.textContent = hasDuration ? formatPlaybackTime(duration) : "--:--";
  ui.castErrorText.textContent = status?.error || "";
  ui.castErrorText.classList.toggle("hidden", !status?.error);
}

function renderPendingCastSeek() {
  const value = Number(ui.castProgressRange.value || 0);
  ui.castProgressCurrent.textContent = formatPlaybackTime(value);
}

async function seekRemoteCastFromRange() {
  const value = Number(ui.castProgressRange.value || 0);
  if (!Number.isFinite(value)) {
    return;
  }
  await controlRemoteCast("seek", value);
}

async function pasteCastLink() {
  const text = await readClipboardText();
  const url = extractFirstHTTPURL(text);
  if (!url) {
    showToast("剪贴板里没有可用链接");
    return;
  }
  ui.castUrlInput.value = url;
  resetCastProbeDraft();
  showToast("已粘贴链接");
}

async function probeCastLink() {
  const castURL = normalizeCastInputURL(ui.castUrlInput.value);
  if (!castURL) {
    showToast("请输入完整的 http 或 https 链接");
    return;
  }
  ui.castProbeButton.disabled = true;
  setCastProbeStatus("解析中");
  try {
    const result = await request("/api/cast/probe", {
      method: "POST",
      auth: true,
      body: { url: castURL },
    });
    applyCastProbe(result);
    showToast(result.reason || "已解析链接");
  } catch (error) {
    resetCastProbeDraft("解析失败");
    showToast(error.message);
  } finally {
    ui.castProbeButton.disabled = false;
  }
}

function applyCastProbe(result) {
  const url = normalizeCastInputURL(result?.url);
  if (!url) {
    resetCastProbeDraft("未识别");
    return;
  }
  state.castProbeCandidates = normalizeCastProbeCandidates(result?.candidates, {
    url,
    title: result?.title,
    mode: result?.mode,
    contentType: result?.contentType,
  });
  ui.castUrlInput.value = url;
  const title = String(result?.title || "").trim().slice(0, 80);
  if (title && !ui.castTitleInput.value.trim()) {
    ui.castTitleInput.value = title;
  }
  state.castProbeDraft = {
    url,
    title,
    mode: String(result?.mode || "").trim().slice(0, 24),
    contentType: String(result?.contentType || "").trim().toLowerCase().slice(0, 96),
    sourceUrl: normalizeCastInputURL(result?.sourceUrl || ""),
  };
  setCastProbeStatus(castProbeStatusLabel(result));
  renderCastProbeCandidates();
}

function resetCastProbeDraft(message = "未解析") {
  state.castProbeDraft = null;
  state.castProbeCandidates = [];
  setCastProbeStatus(message);
  renderCastProbeCandidates();
}

function setCastProbeStatus(message) {
  if (ui.castProbeStatus) {
    ui.castProbeStatus.textContent = message;
  }
}

function castProbeStatusLabel(result) {
  const mode = String(result?.mode || "").toLowerCase();
  const modeLabel = mode === "media" ? "媒体" : "网页";
  const reason = String(result?.reason || "").replace(/^识别为/, "");
  return reason ? `${modeLabel} · ${reason}` : modeLabel;
}

function normalizeCastProbeCandidates(candidates, fallback = {}) {
  const seen = new Set();
  const output = [];
  const add = (candidate) => {
    const url = normalizeCastInputURL(candidate?.url);
    if (!url || seen.has(url) || output.length >= MAX_CAST_PROBE_CANDIDATES) {
      return;
    }
    seen.add(url);
    output.push({
      url,
      title: String(candidate?.title || fallback.title || "").trim().slice(0, 80),
      type: String(candidate?.type || "").trim().slice(0, 24),
      contentType: String(candidate?.contentType || "").trim().slice(0, 48),
      mode: String(candidate?.mode || fallback.mode || "").trim().slice(0, 24),
    });
  };
  (Array.isArray(candidates) ? candidates : []).forEach(add);
  if (!output.length && String(fallback.mode || "").toLowerCase() === "media") {
    add({
      url: fallback.url,
      title: fallback.title,
      type: "media",
      contentType: fallback.contentType,
      mode: "media",
    });
  }
  return output;
}

function renderCastProbeCandidates() {
  if (!ui.castProbeCandidates) {
    return;
  }
  const candidates = normalizeCastProbeCandidates(state.castProbeCandidates);
  state.castProbeCandidates = candidates;
  if (!candidates.length) {
    ui.castProbeCandidates.classList.add("hidden");
    ui.castProbeCandidates.replaceChildren();
    return;
  }
  ui.castProbeCandidates.replaceChildren(...candidates.map(createCastProbeCandidateItem));
  ui.castProbeCandidates.classList.remove("hidden");
}

function createCastProbeCandidateItem(candidate) {
  const row = document.createElement("div");
  row.className = "cast-source-item";

  const main = document.createElement("div");
  main.className = "cast-source-main";

  const title = document.createElement("strong");
  title.textContent = candidate.title || castQueueTitleFromURL(candidate.url);
  main.appendChild(title);

  const meta = document.createElement("span");
  meta.textContent = [browserCandidateTypeLabel(candidate), castQueueHost(candidate.url)].filter(Boolean).join(" · ");
  main.appendChild(meta);
  row.appendChild(main);

  const actions = document.createElement("div");
  actions.className = "cast-source-actions cast-history-actions with-favorite";

  const use = document.createElement("button");
  use.type = "button";
  use.className = "action-button";
  use.textContent = "使用";
  use.addEventListener("click", () => useCastProbeCandidate(candidate));
  actions.appendChild(use);

  const play = document.createElement("button");
  play.type = "button";
  play.className = "action-button action-strong";
  play.textContent = "投屏";
  play.addEventListener("click", () => startCastPayload(castProbeCandidatePayload(candidate), { toastMessage: "已投屏候选源" }));
  actions.appendChild(play);

  const queue = document.createElement("button");
  queue.type = "button";
  queue.className = "action-button";
  queue.textContent = "待播";
  queue.addEventListener("click", () => queueCastPayload(castProbeCandidatePayload(candidate), "已加入候选源"));
  actions.appendChild(queue);

  const favorite = document.createElement("button");
  favorite.type = "button";
  favorite.className = "action-button";
  favorite.textContent = "收藏";
  favorite.addEventListener("click", () => saveCastFavoritePayload(castProbeCandidatePayload(candidate), "已收藏候选源"));
  actions.appendChild(favorite);

  row.appendChild(actions);
  return row;
}

function useCastProbeCandidate(candidate) {
  ui.castUrlInput.value = candidate.url;
  if (candidate.title && !ui.castTitleInput.value.trim()) {
    ui.castTitleInput.value = candidate.title;
  }
  state.castProbeDraft = {
    url: candidate.url,
    title: candidate.title || "",
    mode: candidate.mode || "",
    contentType: candidate.contentType || "",
    sourceUrl: "",
  };
  setCastProbeStatus(`${candidate.mode === "media" ? "媒体" : "网页"} · 已选择候选`);
  showToast("已选择候选源");
}

function castProbeCandidatePayload(candidate) {
  return {
    id: newLocalID("probe"),
    url: candidate.url,
    title: candidate.title || ui.castTitleInput.value.trim(),
    source: "链接解析",
    mode: candidate.mode || "",
    contentType: candidate.contentType || "",
    addedAt: new Date().toISOString(),
  };
}

function extractFirstHTTPURL(text) {
  const match = String(text || "").match(/https?:\/\/[^\s<>"'，。；、]+/i);
  if (!match) {
    return "";
  }
  return normalizeCastInputURL(match[0].replace(/[),.;!?]+$/, ""));
}

async function startRemoteCast() {
  const payload = castQueuePayloadFromInputs();
  if (!payload) {
    return;
  }
  await startCastPayload(payload, { clearInputs: true });
}

function castQueuePayloadFromInputs() {
  const castURL = normalizeCastInputURL(ui.castUrlInput.value);
  const title = ui.castTitleInput.value.trim();
  if (!ui.castUrlInput.value.trim()) {
    showToast("请输入投屏链接");
    return null;
  }
  if (!castURL) {
    showToast("请输入完整的 http 或 https 链接");
    return null;
  }
  return {
    id: newLocalID("cast"),
    url: castURL,
    title,
    source: "手机遥控器",
    mode: state.castProbeDraft?.url === castURL ? state.castProbeDraft.mode : "",
    contentType: state.castProbeDraft?.url === castURL ? state.castProbeDraft.contentType : "",
    addedAt: new Date().toISOString(),
  };
}

async function startCastPayload(payload, options = {}) {
  const startButton = ui.castStartButton;
  const previousStartLabel = startButton?.textContent || "投到桌面端";
  if (startButton) {
    startButton.disabled = true;
    startButton.textContent = "正在唤起电脑…";
  }
  try {
    const castPayload = withCastReceiverDisplay(payload);
    const status = await request("/api/cast/start", {
      method: "POST",
      auth: true,
      body: {
        url: castPayload.url,
        title: castPayload.title || "",
        source: castPayload.source || "手机遥控器",
        mode: castPayload.mode || "",
        contentType: castPayload.contentType || "",
        receiverDisplayId: castPayload.receiverDisplayId || "",
      },
    });
    state.cast = status;
    rememberCastHistoryLocal(status);
    touchCastFavoriteLocal(castPayload.url);
    renderRemoteCast(status);
    if (options.clearInputs) {
      ui.castUrlInput.value = "";
      ui.castTitleInput.value = "";
    }
    setActiveSubcategory("cast", "control", true);
    const toastMessage = options.toastMessage === false
      ? false
      : (options.toastMessage || (options.fromQueue ? "已播放下一条" : "已发送到桌面端投屏"));
    if (toastMessage !== false) {
      showToast(status.status === "playing" ? toastMessage : "请求已发送，正在等待电脑接收");
    }
    window.requestAnimationFrame(() => ui.castControlCard?.scrollIntoView({ behavior: "smooth", block: "start" }));
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  } finally {
    if (startButton) {
      startButton.disabled = false;
      startButton.textContent = previousStartLabel;
    }
  }
}

async function queueRemoteCast() {
  const payload = castQueuePayloadFromInputs();
  if (!payload) {
    return;
  }
  const queued = await queueCastPayload(payload);
  if (queued) {
    ui.castUrlInput.value = "";
    ui.castTitleInput.value = "";
  }
}

async function saveCastFavoriteFromInputs() {
  const payload = castQueuePayloadFromInputs();
  if (!payload) {
    return;
  }
  await saveCastFavoritePayload(payload, "已收藏投屏链接");
}

async function queueCastPayload(payload, toastMessage = "已加入投屏队列") {
  try {
    const castPayload = withCastReceiverDisplay(payload);
    const queue = await request("/api/cast/queue", {
      method: "POST",
      auth: true,
      body: castPayload,
    });
    applyCastQueueResponse(queue);
    rememberCastHistoryLocal(castPayload);
    touchCastFavoriteLocal(castPayload.url);
    if (toastMessage !== false) {
      showToast(toastMessage);
    }
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

async function saveCastFavoritePayload(payload, toastMessage = "已收藏投屏链接") {
  try {
    const castPayload = withCastReceiverDisplay(payload);
    const favorites = await request("/api/cast/favorites/save", {
      method: "POST",
      auth: true,
      body: castPayload,
    });
    applyCastFavoritesResponse(favorites);
    if (toastMessage !== false) {
      showToast(toastMessage);
    }
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

async function playNextCast() {
  if (pageCastTransitionBlocked(state.cast)) {
    showToast(pageCastTransitionBlockMessage(state.cast));
    return false;
  }
  if (state.cast?.active) {
    try {
      state.cast = await request("/api/cast/control", {
        method: "POST",
        auth: true,
        body: { id: state.cast.id, action: "queue_next" },
      });
      rememberCastHistoryLocal(state.cast);
      renderRemoteCast(state.cast);
      setActiveSubcategory("cast", "control", true);
      showToast("已播放下一条");
      await refreshBootstrap(true);
      return true;
    } catch (error) {
      showToast(error.message);
      void refreshBootstrap(true);
      return false;
    }
  }
  try {
    const response = await request("/api/cast/queue/next", {
      method: "POST",
      auth: true,
    });
    return applyQueuedCastPlayResponse(response, "已播放下一条");
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

async function playQueuedCast(item) {
  try {
    const response = await request("/api/cast/queue/play", {
      method: "POST",
      auth: true,
      body: { id: item.id },
    });
    return applyQueuedCastPlayResponse(response, "已播放队列项目");
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

async function removeQueuedCast(id) {
  try {
    const queue = await request("/api/cast/queue/remove", {
      method: "POST",
      auth: true,
      body: { id },
    });
    applyCastQueueResponse(queue);
    showToast("已移出待播队列");
  } catch (error) {
    showToast(error.message);
  }
}

async function moveQueuedCast(item, direction) {
  const currentIndex = state.castQueue.findIndex((queued) => queued.id === item.id);
  const nextIndex = currentIndex + direction;
  if (currentIndex < 0 || nextIndex < 0 || nextIndex >= state.castQueue.length) {
    return;
  }
  const ids = state.castQueue.map((queued) => queued.id);
  [ids[currentIndex], ids[nextIndex]] = [ids[nextIndex], ids[currentIndex]];
  try {
    const queue = await request("/api/cast/queue/reorder", {
      method: "POST",
      auth: true,
      body: { ids },
    });
    applyCastQueueResponse(queue);
    showToast(direction < 0 ? "待播已上移" : "待播已下移");
  } catch (error) {
    showToast(error.message);
  }
}

async function clearCastQueue() {
  if (!state.castQueue.length) {
    return;
  }
  try {
    const queue = await request("/api/cast/queue/clear", {
      method: "POST",
      auth: true,
    });
    applyCastQueueResponse(queue);
    showToast("已清空待播队列");
  } catch (error) {
    showToast(error.message);
  }
}

function applyQueuedCastPlayResponse(response, toastMessage) {
  if (response?.cast) {
    state.cast = response.cast;
    rememberCastHistoryLocal(response.cast);
    touchCastFavoriteLocal(response.cast.url);
    renderRemoteCast(state.cast);
  }
  if (response?.queue) {
    applyCastQueueResponse(response.queue);
  }
  setActiveSubcategory("cast", "control", true);
  showToast(toastMessage);
  return true;
}

function applyCastQueueResponse(response) {
  const items = Array.isArray(response?.items) ? response.items : Array.isArray(response) ? response : [];
  const max = Number(response?.max || 0);
  state.castQueueMax = Number.isFinite(max) && max > 0 ? max : MAX_CAST_QUEUE;
  state.castQueue = normalizeCastQueue(items, state.castQueueMax);
  localStorage.setItem(STORAGE_KEYS.castQueue, JSON.stringify(state.castQueue));
  renderCastQueue();
  renderPrimaryActionSurfaces();
}

function normalizeCastQueue(items, limit = MAX_CAST_QUEUE) {
  const seen = new Set();
  const output = [];
  const maxItems = Math.max(MAX_CAST_QUEUE, Number(limit || 0) || 0);
  for (const item of items || []) {
    const url = normalizeCastInputURL(item?.url);
    if (!url || seen.has(url)) {
      continue;
    }
    seen.add(url);
    output.push({
      id: String(item?.id || newLocalID("cast")),
      url,
      title: String(item?.title || "").trim().slice(0, 80),
      source: String(item?.source || "手机遥控器").trim().slice(0, 32) || "手机遥控器",
      mode: String(item?.mode || "").trim().slice(0, 24),
      contentType: String(item?.contentType || "").trim().toLowerCase().slice(0, 96),
      receiverDisplayId: String(item?.receiverDisplayId || "").trim().slice(0, 48),
      addedAt: String(item?.addedAt || new Date().toISOString()),
    });
    if (output.length >= maxItems) {
      break;
    }
  }
  return output;
}

function applyCastHistoryResponse(items) {
  state.castHistory = normalizeCastHistory(items);
  renderCastHistory();
  renderPrimaryActionSurfaces();
}

function applyCastFavoritesResponse(items) {
  state.castFavorites = normalizeCastFavorites(items);
  renderCastFavorites();
  renderPrimaryActionSurfaces();
}

function touchCastFavoriteLocal(rawURL) {
  const url = normalizeCastInputURL(rawURL);
  if (!url || !state.castFavorites.length) {
    return;
  }
  const now = new Date().toISOString();
  let changed = false;
  state.castFavorites = state.castFavorites.map((item) => {
    if (item.url !== url) {
      return item;
    }
    changed = true;
    return { ...item, lastUsedAt: now };
  });
  if (changed) {
    state.castFavorites = normalizeCastFavorites(state.castFavorites);
    renderCastFavorites();
  }
}

function rememberCastHistoryLocal(item) {
  const normalized = normalizeCastHistory([{
    id: item?.id,
    url: item?.url,
    title: item?.title,
    source: item?.source,
    mode: item?.mode,
    contentType: item?.contentType,
    receiverDisplayId: item?.receiverDisplayId,
    lastCastAt: new Date().toISOString(),
    count: 1,
  }, ...state.castHistory]);
  state.castHistory = normalized;
  renderCastHistory();
}

async function removeCastFavorite(item) {
  try {
    const favorites = await request("/api/cast/favorites/remove", {
      method: "POST",
      auth: true,
      body: { id: item.id, url: item.url },
    });
    applyCastFavoritesResponse(favorites);
    showToast("已移除投屏收藏");
  } catch (error) {
    showToast(error.message);
  }
}

async function clearCastFavorites() {
  if (!state.castFavorites.length) {
    return;
  }
  try {
    const favorites = await request("/api/cast/favorites/clear", {
      method: "POST",
      auth: true,
    });
    applyCastFavoritesResponse(favorites);
    showToast("已清空投屏收藏");
  } catch (error) {
    showToast(error.message);
  }
}

async function removeCastHistory(item) {
  try {
    const history = await request("/api/cast/history/remove", {
      method: "POST",
      auth: true,
      body: { id: item.id, url: item.url },
    });
    applyCastHistoryResponse(history);
    showToast("已移除最近投屏");
  } catch (error) {
    showToast(error.message);
  }
}

async function clearCastHistory() {
  if (!state.castHistory.length) {
    return;
  }
  try {
    const history = await request("/api/cast/history/clear", {
      method: "POST",
      auth: true,
    });
    applyCastHistoryResponse(history);
    showToast("已清空最近投屏");
  } catch (error) {
    showToast(error.message);
  }
}

function normalizeCastHistory(items, limit = MAX_CAST_HISTORY) {
  const seen = new Set();
  const output = [];
  for (const item of items || []) {
    const url = normalizeCastInputURL(item?.url);
    if (!url || seen.has(url)) {
      continue;
    }
    seen.add(url);
    output.push({
      id: String(item?.id || newLocalID("history")),
      url,
      title: String(item?.title || "").trim().slice(0, 80),
      source: String(item?.source || "").trim().slice(0, 32),
      mode: String(item?.mode || "").trim().slice(0, 24),
      contentType: String(item?.contentType || "").trim().toLowerCase().slice(0, 96),
      receiverDisplayId: String(item?.receiverDisplayId || "").trim().slice(0, 48),
      lastCastAt: String(item?.lastCastAt || item?.addedAt || new Date().toISOString()),
      count: Math.max(1, Number(item?.count || 1) || 1),
    });
    if (output.length >= limit) {
      break;
    }
  }
  return output;
}

function normalizeCastFavorites(items, limit = MAX_CAST_FAVORITES) {
  const seen = new Set();
  const output = [];
  for (const item of items || []) {
    const url = normalizeCastInputURL(item?.url);
    if (!url || seen.has(url)) {
      continue;
    }
    seen.add(url);
    output.push({
      id: String(item?.id || newLocalID("favorite")),
      url,
      title: String(item?.title || "").trim().slice(0, 80),
      source: String(item?.source || "").trim().slice(0, 32),
      mode: String(item?.mode || "").trim().slice(0, 24),
      contentType: String(item?.contentType || "").trim().toLowerCase().slice(0, 96),
      receiverDisplayId: String(item?.receiverDisplayId || "").trim().slice(0, 48),
      savedAt: String(item?.savedAt || item?.addedAt || new Date().toISOString()),
      lastUsedAt: String(item?.lastUsedAt || ""),
    });
    if (output.length >= limit) {
      break;
    }
  }
  return output.sort(compareCastFavoriteItems);
}

function compareCastFavoriteItems(a, b) {
  const aTime = Date.parse(a?.lastUsedAt || a?.savedAt || "") || 0;
  const bTime = Date.parse(b?.lastUsedAt || b?.savedAt || "") || 0;
  if (aTime !== bTime) {
    return bTime - aTime;
  }
  return String(a?.title || a?.url || "").localeCompare(String(b?.title || b?.url || ""), "zh-CN");
}

function normalizeCastInputURL(value) {
  try {
    const parsed = new URL(String(value || "").trim());
    if (parsed.protocol !== "http:" && parsed.protocol !== "https:") {
      return "";
    }
    return parsed.toString();
  } catch {
    return "";
  }
}

function renderBrowserCastSource() {
  if (!ui.castBrowserSourceCard || !ui.castBrowserSourceList) {
    return;
  }
  const source = state.browserSource;
  const sourceURL = normalizeCastInputURL(source?.url);
  if (!sourceURL) {
    ui.castBrowserSourceCard.classList.add("hidden");
    ui.castBrowserSourceList.replaceChildren();
    return;
  }
  const candidates = browserCastSourceItems(source, sourceURL);
  ui.castBrowserSourceTitle.textContent = source.title || castQueueTitleFromURL(sourceURL);
  ui.castBrowserSourceMeta.textContent = [
    source.source || "桌面浏览器",
    formatBrowserSourceTime(source.updatedAt),
    formatBrowserPlayerMeta(source.player),
    `${Math.max(0, candidates.length - 1)} 个媒体候选`,
  ].filter(Boolean).join(" · ");
  ui.castBrowserSourceList.replaceChildren(...candidates.map((item) => createBrowserCastSourceItem(item, source)));
  ui.castBrowserSourceCard.classList.remove("hidden");
}

function browserCastSourceItems(source, sourceURL) {
  const items = [{
    url: sourceURL,
    title: source.title || castQueueTitleFromURL(sourceURL),
    mode: "page",
    type: "当前页",
    player: source.player,
  }];
  const seen = new Set([sourceURL]);
  for (const candidate of source.candidates || []) {
    const url = normalizeCastInputURL(candidate?.url);
    if (!url || seen.has(url)) {
      continue;
    }
    seen.add(url);
    items.push({
      url,
      title: String(candidate?.title || "").trim() || castQueueTitleFromURL(url),
      mode: String(candidate?.mode || "media").trim() || "media",
      type: browserCandidateTypeLabel(candidate),
    });
  }
  return items;
}

function createBrowserCastSourceItem(item, source) {
  const row = document.createElement("div");
  row.className = "cast-source-item";

  const main = document.createElement("div");
  main.className = "cast-source-main";

  const title = document.createElement("strong");
  title.textContent = item.title || castQueueTitleFromURL(item.url);
  main.appendChild(title);

  const meta = document.createElement("span");
  meta.textContent = [item.type || "候选", formatBrowserPlayerMeta(item.player), castQueueHost(item.url)].filter(Boolean).join(" · ");
  main.appendChild(meta);
  row.appendChild(main);

  const actions = document.createElement("div");
  actions.className = "cast-source-actions cast-history-actions";

  const play = document.createElement("button");
  play.type = "button";
  play.className = "action-button action-strong";
  play.textContent = "投屏";
  play.addEventListener("click", () => startCastPayload(browserCastPayload(item, source), { toastMessage: "已投屏浏览器候选" }));
  actions.appendChild(play);

  const queue = document.createElement("button");
  queue.type = "button";
  queue.className = "action-button";
  queue.textContent = "待播";
  queue.addEventListener("click", () => queueCastPayload(browserCastPayload(item, source), "已加入浏览器候选"));
  actions.appendChild(queue);

  const favorite = document.createElement("button");
  favorite.type = "button";
  favorite.className = "action-button";
  favorite.textContent = "收藏";
  favorite.addEventListener("click", () => saveCastFavoritePayload(browserCastPayload(item, source), "已收藏浏览器候选"));
  actions.appendChild(favorite);

  row.appendChild(actions);
  return row;
}

function browserCastPayload(item, source) {
  return {
    id: newLocalID("browsercast"),
    url: item.url,
    title: item.title || source?.title || "",
    source: source?.source || "桌面浏览器",
    mode: item.mode || "page",
    addedAt: new Date().toISOString(),
  };
}

function withCastReceiverDisplay(payload) {
  if (!payload) {
    return payload;
  }
  const receiverDisplayId = castPayloadReceiverDisplayID(payload);
  if (!receiverDisplayId) {
    return { ...payload };
  }
  return { ...payload, receiverDisplayId };
}

function castPayloadReceiverDisplayID(payload) {
  const explicit = String(payload?.receiverDisplayId || "").trim();
  if (explicit) {
    return explicit;
  }
  const defaultTarget = defaultCastReceiverDisplayID();
  if (defaultTarget) {
    return defaultTarget;
  }
  return activeCastReceiverDisplayID();
}

function browserCandidateTypeLabel(candidate) {
  const type = String(candidate?.type || "").trim();
  const contentType = String(candidate?.contentType || "").trim();
  if (type && contentType) {
    return `${type} · ${contentType}`;
  }
  return type || contentType || "媒体";
}

function formatBrowserPlayerMeta(player) {
  if (!player?.present) {
    return "";
  }
  const status = formatBrowserPlayerStatus(player.status);
  const duration = Number(player.durationSeconds || 0);
  const position = Number(player.positionSeconds || 0);
  const rate = formatBrowserPlaybackRate(player.playbackRate);
  if (Number.isFinite(duration) && duration > 0) {
    return `${status} ${formatPlaybackTime(position)} / ${formatPlaybackTime(duration)}${rate ? ` · ${rate}` : ""}`;
  }
  if (Number.isFinite(position) && position > 0) {
    return `${status} ${formatPlaybackTime(position)}${rate ? ` · ${rate}` : ""}`;
  }
  return `${status}${rate ? ` · ${rate}` : ""}`;
}

function formatBrowserPlaybackRate(value) {
  const rate = Number(value || 0);
  if (!Number.isFinite(rate) || rate <= 0 || Math.abs(rate - 1) < 0.01) {
    return "";
  }
  return `${rate.toFixed(rate % 1 === 0 ? 0 : 2).replace(/0$/, "").replace(/\.$/, "")}x`;
}

function formatBrowserPlayerStatus(status) {
  switch (String(status || "").toLowerCase()) {
    case "playing":
      return "播放中";
    case "paused":
      return "已暂停";
    case "ended":
      return "已结束";
    case "loading":
      return "载入中";
    case "seeking":
      return "跳转中";
    case "waiting":
      return "缓冲中";
    default:
      return "检测到媒体";
  }
}

function formatBrowserSourceTime(value) {
  if (!value) {
    return "刚刚";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "刚刚";
  }
  const delta = Date.now() - date.getTime();
  if (delta < 90 * 1000) {
    return "刚刚";
  }
  if (delta < 60 * 60 * 1000) {
    return `${Math.max(1, Math.round(delta / 60 / 1000))} 分钟前`;
  }
  return formatDateTime(date);
}

function renderCastQueue() {
  if (!ui.castQueueList || !ui.castQueueCount) {
    return;
  }
  state.castQueue = normalizeCastQueue(state.castQueue, state.castQueueMax);
  ui.castQueueCount.textContent = state.castQueue.length ? `${state.castQueue.length} 条` : "0 条";
  if (ui.castQueueClearButton) {
    ui.castQueueClearButton.disabled = !state.castQueue.length;
  }
  if (!state.castQueue.length) {
    ui.castQueueList.replaceChildren(createDisplayEmpty("暂无待播链接"));
    return;
  }
  ui.castQueueList.replaceChildren(...state.castQueue.map(createCastQueueItem));
}

function renderCastFavorites() {
  if (!ui.castFavoritesList || !ui.castFavoritesCount) {
    return;
  }
  state.castFavorites = normalizeCastFavorites(state.castFavorites);
  ui.castFavoritesCount.textContent = state.castFavorites.length ? `${state.castFavorites.length} 条` : "0 条";
  if (ui.castFavoritesClearButton) {
    ui.castFavoritesClearButton.disabled = !state.castFavorites.length;
  }
  if (!state.castFavorites.length) {
    ui.castFavoritesList.replaceChildren(createDisplayEmpty("暂无投屏收藏"));
    return;
  }
  ui.castFavoritesList.replaceChildren(...state.castFavorites.map(createCastFavoriteItem));
}

function renderCastHistory() {
  if (!ui.castHistoryList || !ui.castHistoryCount) {
    return;
  }
  state.castHistory = normalizeCastHistory(state.castHistory);
  ui.castHistoryCount.textContent = state.castHistory.length ? `${state.castHistory.length} 条` : "0 条";
  if (ui.castHistoryClearButton) {
    ui.castHistoryClearButton.disabled = !state.castHistory.length;
  }
  if (!state.castHistory.length) {
    ui.castHistoryList.replaceChildren(createDisplayEmpty("暂无最近投屏"));
    return;
  }
  ui.castHistoryList.replaceChildren(...state.castHistory.map(createCastHistoryItem));
}

function createCastFavoriteItem(item) {
  const row = document.createElement("div");
  row.className = "cast-source-item";

  const main = document.createElement("div");
  main.className = "cast-source-main";

  const title = document.createElement("strong");
  title.textContent = item.title || castQueueTitleFromURL(item.url);
  main.appendChild(title);

  const targetDisplay = castDisplayLabelFromID(item.receiverDisplayId);
  const timeLabel = item.lastUsedAt ? `上次 ${formatBrowserSourceTime(item.lastUsedAt)}` : `收藏 ${formatBrowserSourceTime(item.savedAt)}`;
  const meta = document.createElement("span");
  meta.textContent = [
    item.source || castQueueHost(item.url),
    targetDisplay ? `到 ${targetDisplay}` : "",
    timeLabel,
  ].filter(Boolean).join(" · ");
  main.appendChild(meta);
  row.appendChild(main);

  const actions = document.createElement("div");
  actions.className = "cast-source-actions cast-history-actions with-pins";

  const play = document.createElement("button");
  play.type = "button";
  play.className = "action-button action-strong";
  play.textContent = "投屏";
  play.addEventListener("click", () => startCastPayload(castFavoritePayload(item), { toastMessage: "已投屏收藏内容" }));
  actions.appendChild(play);

  const queue = document.createElement("button");
  queue.type = "button";
  queue.className = "action-button";
  queue.textContent = "待播";
  queue.addEventListener("click", () => queueCastPayload(castFavoritePayload(item), "已加入收藏投屏"));
  actions.appendChild(queue);

  appendCastSavedPinButtons(actions, "cast-favorite", item);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "移除";
  remove.addEventListener("click", () => removeCastFavorite(item));
  actions.appendChild(remove);

  row.appendChild(actions);
  const displayPicker = createCastFavoriteDisplayPicker(item);
  if (displayPicker) {
    row.appendChild(displayPicker);
  }
  return row;
}

function appendCastSavedPinButtons(container, type, item) {
  if (!item?.id) {
    return;
  }
  appendActionPinButtons(container, dynamicPrimaryActionID(type, item.id), castSavedItemTitle(item));
}

function castFavoritePayload(item) {
  return {
    id: newLocalID("favoritecast"),
    url: item.url,
    title: item.title || castQueueTitleFromURL(item.url),
    source: item.source || "投屏收藏",
    mode: item.mode || "",
    receiverDisplayId: item.receiverDisplayId || "",
    addedAt: new Date().toISOString(),
  };
}

function createCastHistoryItem(item) {
  const row = document.createElement("div");
  row.className = "cast-source-item";

  const main = document.createElement("div");
  main.className = "cast-source-main";

  const title = document.createElement("strong");
  title.textContent = item.title || castQueueTitleFromURL(item.url);
  main.appendChild(title);

  const targetDisplay = castDisplayLabelFromID(item.receiverDisplayId);
  const meta = document.createElement("span");
  meta.textContent = [
    item.source || castQueueHost(item.url),
    targetDisplay ? `到 ${targetDisplay}` : "",
    item.count > 1 ? `${item.count} 次` : "",
    formatBrowserSourceTime(item.lastCastAt),
  ].filter(Boolean).join(" · ");
  main.appendChild(meta);
  row.appendChild(main);

  const actions = document.createElement("div");
  actions.className = "cast-source-actions cast-history-actions with-favorite with-pins";

  const play = document.createElement("button");
  play.type = "button";
  play.className = "action-button action-strong";
  play.textContent = "投屏";
  play.addEventListener("click", () => startCastPayload(castHistoryPayload(item), { toastMessage: "已重投最近内容" }));
  actions.appendChild(play);

  const queue = document.createElement("button");
  queue.type = "button";
  queue.className = "action-button";
  queue.textContent = "待播";
  queue.addEventListener("click", () => queueCastPayload(castHistoryPayload(item), "已加入最近投屏"));
  actions.appendChild(queue);

  const favorite = document.createElement("button");
  favorite.type = "button";
  favorite.className = "action-button";
  favorite.textContent = "收藏";
  favorite.addEventListener("click", () => saveCastFavoritePayload(castHistoryPayload(item), "已收藏最近投屏"));
  actions.appendChild(favorite);

  appendCastSavedPinButtons(actions, "cast-history", item);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "移除";
  remove.addEventListener("click", () => removeCastHistory(item));
  actions.appendChild(remove);

  row.appendChild(actions);
  const displayPicker = createCastHistoryDisplayPicker(item);
  if (displayPicker) {
    row.appendChild(displayPicker);
  }
  return row;
}

function castHistoryPayload(item) {
  return {
    id: newLocalID("historycast"),
    url: item.url,
    title: item.title || castQueueTitleFromURL(item.url),
    source: item.source || "最近投屏",
    mode: item.mode || "",
    receiverDisplayId: item.receiverDisplayId || "",
    addedAt: new Date().toISOString(),
  };
}

function castCommandCandidateTitle(item) {
  return item?.title || castQueueTitleFromURL(item?.url);
}

function castCommandCandidateHint(item, fallback) {
  return [
    browserCandidateTypeLabel(item) || fallback,
    formatBrowserPlayerMeta(item?.player),
    castQueueHost(item?.url),
  ].filter(Boolean).join(" · ");
}

function castCommandCandidateKeywords(item, extra = []) {
  return [
    item?.title,
    item?.url,
    item?.type,
    item?.contentType,
    item?.mode,
    castQueueHost(item?.url),
    ...extra,
  ];
}

function castSavedItemTitle(item) {
  return item?.title || castQueueTitleFromURL(item?.url);
}

function castSavedItemHint(item, fallback) {
  const targetDisplay = castDisplayLabelFromID(item?.receiverDisplayId);
  const host = castQueueHost(item?.url);
  return [
    item?.source || fallback || host,
    targetDisplay ? `到 ${targetDisplay}` : "",
    host,
  ].filter(Boolean).join(" · ");
}

function castSavedItemKeywords(item, extra = []) {
  return [
    item?.title,
    item?.url,
    item?.source,
    item?.mode,
    item?.receiverDisplayId,
    castDisplayLabelFromID(item?.receiverDisplayId),
    castQueueHost(item?.url),
    ...extra,
  ];
}

function createCastQueueItem(item, index) {
  const row = document.createElement("article");
  row.className = "cast-queue-item";

  const main = document.createElement("div");
  main.className = "cast-queue-main";

  const title = document.createElement("strong");
  title.textContent = item.title || castQueueTitleFromURL(item.url);

  const meta = document.createElement("span");
  const targetDisplay = castDisplayLabelFromID(item.receiverDisplayId);
  meta.textContent = [
    index === 0 ? "下一条" : `第 ${index + 1} 条`,
    item.source || castQueueHost(item.url),
    targetDisplay ? `到 ${targetDisplay}` : "",
  ].filter(Boolean).join(" · ");
  main.append(title, meta);

  const actions = document.createElement("div");
  actions.className = "cast-queue-actions";

  const moveUp = document.createElement("button");
  moveUp.type = "button";
  moveUp.className = "action-button cast-queue-reorder-button";
  moveUp.textContent = "↑";
  moveUp.title = "上移";
  moveUp.ariaLabel = "上移待播项目";
  moveUp.disabled = index === 0;
  moveUp.addEventListener("click", () => moveQueuedCast(item, -1));

  const moveDown = document.createElement("button");
  moveDown.type = "button";
  moveDown.className = "action-button cast-queue-reorder-button";
  moveDown.textContent = "↓";
  moveDown.title = "下移";
  moveDown.ariaLabel = "下移待播项目";
  moveDown.disabled = index >= state.castQueue.length - 1;
  moveDown.addEventListener("click", () => moveQueuedCast(item, 1));

  const playButton = document.createElement("button");
  playButton.type = "button";
  playButton.className = "action-button action-strong";
  playButton.textContent = "播放";
  playButton.addEventListener("click", () => playQueuedCast(item));

  const removeButton = document.createElement("button");
  removeButton.type = "button";
  removeButton.className = "action-button action-danger";
  removeButton.textContent = "移除";
  removeButton.addEventListener("click", () => removeQueuedCast(item.id));

  actions.append(moveUp, moveDown, playButton, removeButton);
  row.append(main, actions);
  const displayPicker = createCastQueueDisplayPicker(item);
  if (displayPicker) {
    row.appendChild(displayPicker);
  }
  return row;
}

function createCastQueueDisplayPicker(item) {
  const displays = [...(state.displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (state.displayError || !displays.length) {
    return null;
  }
  const currentTarget = String(item.receiverDisplayId || "").trim();
  const picker = document.createElement("div");
  picker.className = "cast-queue-display-picker";

  const label = document.createElement("span");
  label.textContent = "目标";
  picker.appendChild(label);

  const choices = document.createElement("div");
  choices.className = "cast-queue-display-choices";
  choices.appendChild(createCastQueueDisplayChoice(item, "", "自动", !currentTarget));
  displays.forEach((display) => {
    const target = castDisplayTarget(display);
    if (!target) {
      return;
    }
    choices.appendChild(createCastQueueDisplayChoice(item, target, displayActionLabel(display), currentTarget === target));
  });
  picker.appendChild(choices);
  return picker;
}

function createCastQueueDisplayChoice(item, target, label, active) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button cast-queue-display-button";
  button.classList.toggle("action-strong", Boolean(active));
  button.textContent = label;
  button.title = label;
  button.setAttribute("aria-current", active ? "true" : "false");
  button.addEventListener("click", () => updateQueuedCastDisplay(item, target, button));
  return button;
}

async function updateQueuedCastDisplay(item, target, sourceElement) {
  try {
    const queue = await request("/api/cast/queue/display", {
      method: "POST",
      auth: true,
      body: { id: item.id, receiverDisplayId: target || "" },
    });
    applyCastQueueResponse(queue);
    flashElement(sourceElement);
    showToast(target ? "待播目标已更新" : "待播目标已设为自动");
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

function createCastFavoriteDisplayPicker(item) {
  const displays = [...(state.displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (state.displayError || !displays.length) {
    return null;
  }
  const currentTarget = String(item.receiverDisplayId || "").trim();
  const picker = document.createElement("div");
  picker.className = "cast-queue-display-picker cast-favorite-display-picker";

  const label = document.createElement("span");
  label.textContent = "收藏目标";
  picker.appendChild(label);

  const choices = document.createElement("div");
  choices.className = "cast-queue-display-choices";
  choices.appendChild(createCastFavoriteDisplayChoice(item, "", "自动", !currentTarget));
  displays.forEach((display) => {
    const target = castDisplayTarget(display);
    if (!target) {
      return;
    }
    choices.appendChild(createCastFavoriteDisplayChoice(item, target, displayActionLabel(display), currentTarget === target));
  });
  picker.appendChild(choices);
  return picker;
}

function createCastFavoriteDisplayChoice(item, target, label, active) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button cast-queue-display-button";
  button.classList.toggle("action-strong", Boolean(active));
  button.textContent = label;
  button.title = label;
  button.setAttribute("aria-current", active ? "true" : "false");
  button.addEventListener("click", () => updateCastFavoriteDisplay(item, target, button));
  return button;
}

async function updateCastFavoriteDisplay(item, target, sourceElement) {
  try {
    const favorites = await request("/api/cast/favorites/display", {
      method: "POST",
      auth: true,
      body: { id: item.id || item.url, receiverDisplayId: target || "" },
    });
    applyCastFavoritesResponse(favorites);
    flashElement(sourceElement);
    showToast(target ? "收藏目标已更新" : "收藏目标已设为自动");
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

function createCastHistoryDisplayPicker(item) {
  const displays = [...(state.displays || [])].sort((a, b) => (a.index || 0) - (b.index || 0));
  if (state.displayError || !displays.length) {
    return null;
  }
  const currentTarget = String(item.receiverDisplayId || "").trim();
  const picker = document.createElement("div");
  picker.className = "cast-queue-display-picker cast-history-display-picker";

  const label = document.createElement("span");
  label.textContent = "重投目标";
  picker.appendChild(label);

  const choices = document.createElement("div");
  choices.className = "cast-queue-display-choices";
  choices.appendChild(createCastHistoryDisplayChoice(item, "", "自动", !currentTarget));
  displays.forEach((display) => {
    const target = castDisplayTarget(display);
    if (!target) {
      return;
    }
    choices.appendChild(createCastHistoryDisplayChoice(item, target, displayActionLabel(display), currentTarget === target));
  });
  picker.appendChild(choices);
  return picker;
}

function createCastHistoryDisplayChoice(item, target, label, active) {
  const button = document.createElement("button");
  button.type = "button";
  button.className = "action-button cast-queue-display-button";
  button.classList.toggle("action-strong", Boolean(active));
  button.textContent = label;
  button.title = label;
  button.setAttribute("aria-current", active ? "true" : "false");
  button.addEventListener("click", () => updateCastHistoryDisplay(item, target, button));
  return button;
}

async function updateCastHistoryDisplay(item, target, sourceElement) {
  try {
    const history = await request("/api/cast/history/display", {
      method: "POST",
      auth: true,
      body: { id: item.id || item.url, receiverDisplayId: target || "" },
    });
    applyCastHistoryResponse(history);
    flashElement(sourceElement);
    showToast(target ? "重投目标已更新" : "重投目标已设为自动");
    return true;
  } catch (error) {
    showToast(error.message);
    return false;
  }
}

function castQueueTitleFromURL(value) {
  try {
    const parsed = new URL(value);
    const leaf = parsed.pathname.split("/").filter(Boolean).pop();
    return decodeURIComponent(leaf || parsed.hostname.replace(/^www\./, ""));
  } catch {
    return "未命名投屏";
  }
}

function castQueueHost(value) {
  try {
    return new URL(value).hostname.replace(/^www\./, "") || "链接";
  } catch {
    return "链接";
  }
}

function castDisplayLabelFromID(target) {
  const displayID = String(target || "").trim();
  if (!displayID) {
    return "";
  }
  const display = (state.displays || []).find((item) => castDisplayTarget(item) === displayID);
  if (display) {
    return displayActionLabel(display);
  }
  const match = displayID.match(/^display-(\d+)$/);
  return match ? `E${match[1]}` : displayID;
}

async function controlRemoteCast(action, value = 0) {
  if (!state.cast?.active) {
    showToast("当前没有投屏内容");
    return false;
  }
  if (String(state.cast.mode || "").toLowerCase() === "page") {
    const allowed = new Set(["open_external", "previous"]);
    if (!allowed.has(action) || (action === "previous" && !state.cast.canPrevious)) {
      showToast("网页投屏请用触控板操作桌面窗口");
      return false;
    }
    if (pageCastTransitionBlocked(state.cast)) {
      showToast(pageCastTransitionBlockMessage(state.cast));
      return false;
    }
  }
  try {
    state.cast = await request("/api/cast/control", {
      method: "POST",
      auth: true,
      body: { id: state.cast.id, action, value },
    });
    renderRemoteCast(state.cast);
    return true;
  } catch (error) {
    showToast(error.message);
    void refreshBootstrap(true);
    return false;
  }
}

async function handoffRemoteCast(display, sourceElement) {
  if (!state.cast?.active) {
    showToast("当前没有投屏内容");
    return false;
  }
  if (pageCastTransitionBlocked(state.cast)) {
    showToast(pageCastTransitionBlockMessage(state.cast));
    return false;
  }
  const target = castDisplayTarget(display);
  if (!target) {
    showToast("显示器不可用");
    return false;
  }
  try {
    state.cast = await request("/api/cast/control", {
      method: "POST",
      auth: true,
      body: { id: state.cast.id, action: "handoff_display", targetId: target },
    });
    flashElement(sourceElement);
    renderRemoteCast(state.cast);
    rememberCastReceiverDisplay(target);
    const label = castDisplayStatusLabel(state.cast) || displayActionLabel(display);
    showToast(`投屏已移到 ${label}`);
    await refreshBootstrap(true);
    return true;
  } catch (error) {
    showToast(error.message);
    void refreshBootstrap(true);
    return false;
  }
}

async function stopRemoteCast() {
  const recovery = castNeedsRecovery(state.cast);
  if (!state.cast?.active && !recovery) {
    showToast("当前没有投屏内容");
    return;
  }
  try {
    state.cast = await request("/api/cast/stop", {
      method: "POST",
      auth: true,
      body: { id: state.cast.id },
    });
    state.castStatusUnavailable = false;
    renderRemoteCast(state.cast);
    if (!castNeedsRecovery(state.cast)) {
      setActiveSubcategory("cast", "start");
    }
    showToast(recovery ? "投屏窗口已清理" : "已停止投屏");
  } catch (error) {
    showToast(error.message);
    void refreshBootstrap(true);
  }
}

function renderSharedFiles() {
  if (!ui.fileList || !ui.fileStatus) {
    return;
  }
  const files = state.files || [];
  const hasFiles = files.length > 0;
  pruneSelectedFileIDs(files);
  renderSharedFileFolderOptions(files);
  renderSharedFileFolderBrowser(files);
  const filtered = currentVisibleSharedFiles();
  const selectedCount = state.selectedFileIDs.size;
  const statusText = fileFilterActive(state.fileSearchQuery, state.fileTypeFilter, state.fileFolderFilter)
    ? `${filtered.length} / ${files.length} 个文件`
    : (files.length ? `${files.length} 个文件` : "暂无文件");
  ui.fileStatus.textContent = selectedCount > 0 ? `${statusText} · 已选 ${selectedCount}` : statusText;
  ui.fileStatus.classList.toggle("has-selection", selectedCount > 0);
  ui.fileLibraryTools?.classList.toggle("hidden", !hasFiles);
  ui.fileList.classList.toggle("is-empty", !hasFiles || filtered.length === 0);
  if (ui.fileClearButton) {
    ui.fileClearButton.disabled = !hasFiles;
  }
  renderSharedFileSelectionState(filtered);
  if (!hasFiles) {
    ui.fileList.replaceChildren(createFileEmpty("还没有传到电脑的文件", "先从上方选择文件或文件夹，选好后再上传。"));
    return;
  }
  if (!filtered.length) {
    ui.fileList.replaceChildren(createFileEmpty("没有匹配文件", "试试更换类型、目录，或清除搜索条件。"));
    return;
  }
  ui.fileList.replaceChildren(...filtered.map(createFileCard));
}

function pruneSelectedFileIDs(files) {
  const existing = new Set((files || []).map((file) => file.id).filter(Boolean));
  [...state.selectedFileIDs].forEach((id) => {
    if (!existing.has(id)) {
      state.selectedFileIDs.delete(id);
    }
  });
}

function renderSharedFileSelectionState(visibleFiles = currentVisibleSharedFiles()) {
  const files = state.files || [];
  const hasFiles = files.length > 0;
  const selectedCount = state.selectedFileIDs.size;
  const hasSelection = selectedCount > 0;
  const selectedFiles = selectedSharedFiles(visibleFiles);
  const selectedCastableCount = selectedFiles.filter(fileCastable).length;
  const selectedFavoriteableCount = selectedFiles.filter((file) => fileCastable(file) && !fileIsFavorited(file)).length;
  const visibleSelectable = (visibleFiles || []).map((file) => file.id).filter(Boolean);
  const visibleUnselected = visibleSelectable.filter((id) => !state.selectedFileIDs.has(id));
  if (ui.fileManageDetails) {
    const hadSelection = ui.fileManageDetails.dataset.selectionActive === "true";
    ui.fileManageDetails.classList.toggle("hidden", !hasFiles);
    ui.fileManageDetails.classList.toggle("has-selection", hasSelection);
    if (!hasFiles) {
      ui.fileManageDetails.open = false;
    } else if (hasSelection && !hadSelection) {
      ui.fileManageDetails.open = true;
    } else if (!hasSelection && hadSelection) {
      ui.fileManageDetails.open = false;
    }
    ui.fileManageDetails.dataset.selectionActive = String(hasSelection);
  }
  if (ui.fileManageTitle) {
    const filtered = visibleSelectable.length;
    const filterActive = fileFilterActive(state.fileSearchQuery, state.fileTypeFilter, state.fileFolderFilter);
    ui.fileManageTitle.textContent = filterActive ? `管理 ${filtered} / ${files.length} 个文件` : `管理 ${files.length} 个文件`;
  }
  if (ui.fileManageSelection) {
    ui.fileManageSelection.textContent = hasSelection ? `已选 ${selectedCount}` : "选择与批量";
    ui.fileManageSelection.classList.toggle("is-active", hasSelection);
  }
  if (ui.fileBulkSelectionStatus) {
    ui.fileBulkSelectionStatus.textContent = hasSelection ? `已选择 ${selectedCount} 个文件` : "选择文件后批量操作";
  }
  ui.fileBulkActions?.classList.toggle("hidden", !hasSelection);
  if (ui.fileSelectVisibleButton) {
    ui.fileSelectVisibleButton.disabled = visibleUnselected.length === 0;
    ui.fileSelectVisibleButton.textContent = visibleSelectable.length > 0 && visibleUnselected.length === 0 ? "已全选" : "全选当前";
  }
  if (ui.fileClearSelectionButton) {
    ui.fileClearSelectionButton.disabled = !hasSelection;
    ui.fileClearSelectionButton.classList.toggle("hidden", !hasSelection);
  }
  if (ui.fileCastSelectedButton) {
    ui.fileCastSelectedButton.disabled = selectedCastableCount === 0;
    ui.fileCastSelectedButton.textContent = selectedCastableCount > 0 ? `投屏选中 ${selectedCastableCount}` : "投屏选中";
  }
  if (ui.fileQueueSelectedButton) {
    ui.fileQueueSelectedButton.disabled = selectedCastableCount === 0;
    ui.fileQueueSelectedButton.textContent = selectedCastableCount > 0 ? `待播选中 ${selectedCastableCount}` : "待播选中";
  }
  if (ui.fileFavoriteSelectedButton) {
    ui.fileFavoriteSelectedButton.disabled = selectedFavoriteableCount === 0;
    ui.fileFavoriteSelectedButton.textContent = selectedFavoriteableCount > 0 ? `收藏选中 ${selectedFavoriteableCount}` : "收藏选中";
  }
  if (ui.fileCopySelectedLinksButton) {
    ui.fileCopySelectedLinksButton.disabled = selectedCount === 0;
    ui.fileCopySelectedLinksButton.textContent = selectedCount > 0 ? `复制链接 ${selectedCount}` : "复制选中链接";
  }
  if (ui.fileMoveSelectedButton) {
    ui.fileMoveSelectedButton.disabled = selectedCount === 0;
    ui.fileMoveSelectedButton.textContent = selectedCount > 0 ? `移动选中 ${selectedCount}` : "移动选中";
  }
  if (ui.fileDownloadSelectedButton) {
    ui.fileDownloadSelectedButton.disabled = selectedCount === 0;
    ui.fileDownloadSelectedButton.textContent = selectedCount > 0 ? `下载选中 ${selectedCount}` : "下载选中";
  }
  if (ui.fileDeleteSelectedButton) {
    ui.fileDeleteSelectedButton.disabled = selectedCount === 0;
    ui.fileDeleteSelectedButton.textContent = selectedCount > 0 ? `删除选中 ${selectedCount}` : "删除选中";
  }
}

function currentVisibleSharedFiles() {
  return sortSharedFiles(filterSharedFiles(state.files || [], state.fileSearchQuery, state.fileTypeFilter, state.fileFolderFilter), state.fileSortOrder);
}

function selectVisibleSharedFiles() {
  const ids = currentVisibleSharedFiles().map((file) => file.id).filter(Boolean);
  if (!ids.length) {
    showToast("当前没有可选择的文件");
    return false;
  }
  ids.forEach((id) => state.selectedFileIDs.add(id));
  renderSharedFiles();
  showToast(`已选择当前 ${ids.length} 个文件`);
  return true;
}

function clearSharedFileSelection() {
  if (!state.selectedFileIDs.size) {
    return false;
  }
  state.selectedFileIDs.clear();
  renderSharedFiles();
  showToast("已取消选择");
  return true;
}

async function copySelectedSharedFileLinks() {
  const files = selectedSharedFiles();
  if (!files.length) {
    showToast("请先选择文件");
    return false;
  }
  const links = files.map((file) => fileDownloadURL(file)).join("\n");
  try {
    await writeTextToClipboard(links);
    showToast(`已复制 ${files.length} 个下载链接`);
    return true;
  } catch {
    showToast("复制失败");
    return false;
  }
}

function selectedSharedFileMoveDefault(files = selectedSharedFiles()) {
  if (files.length) {
    const folders = new Set(files.map(sharedFileFolderPath));
    if (folders.size === 1) {
      return [...folders][0] || "";
    }
  }
  return fileFolderPathFromFilter(state.fileFolderFilter) || "";
}

function sharedFileFolderFilterFromFolder(folder) {
  const path = String(folder || "").trim().replaceAll("\\", "/").split("/").filter(Boolean).join("/");
  return path ? `folder:${path}` : "root";
}

function selectedSharedFiles(visibleFiles = currentVisibleSharedFiles()) {
  const output = [];
  const seen = new Set();
  const pushSelected = (file) => {
    const id = file?.id;
    if (!id || seen.has(id) || !state.selectedFileIDs.has(id)) {
      return;
    }
    seen.add(id);
    output.push(file);
  };
  (visibleFiles || []).forEach(pushSelected);
  (state.files || []).forEach(pushSelected);
  return output;
}

function selectedCastableSharedFiles(visibleFiles) {
  return selectedSharedFiles(visibleFiles).filter(fileCastable);
}

function filterSharedFiles(files, query, type, folder = "all") {
  const normalizedQuery = String(query || "").trim().toLowerCase();
  const normalizedType = String(type || "all");
  const normalizedFolder = String(folder || "all");
  return (files || []).filter((file) => {
    if (!fileMatchesTypeFilter(file, normalizedType)) {
      return false;
    }
    if (!fileMatchesFolderFilter(file, normalizedFolder)) {
      return false;
    }
    if (!normalizedQuery) {
      return true;
    }
    return fileSearchKeywords(file).some((value) => String(value || "").toLowerCase().includes(normalizedQuery));
  });
}

function sortSharedFiles(files, order) {
  return [...(files || [])].sort((a, b) => compareSharedFiles(a, b, order));
}

function compareSharedFiles(a, b, order) {
  switch (order) {
    case "oldest":
      return compareFileTime(a, b) || compareFileName(a, b);
    case "name":
      return compareFileName(a, b) || compareFileTime(b, a);
    case "size":
      return Number(b?.size || 0) - Number(a?.size || 0) || compareFileName(a, b);
    case "newest":
    default:
      return compareFileTime(b, a) || compareFileName(a, b);
  }
}

function compareFileTime(a, b) {
  return (Date.parse(a?.uploadedAt || "") || 0) - (Date.parse(b?.uploadedAt || "") || 0);
}

function compareFileName(a, b) {
  return String(a?.relativePath || a?.name || a?.id || "").localeCompare(String(b?.relativePath || b?.name || b?.id || ""), "zh-Hans", { numeric: true, sensitivity: "base" });
}

function fileFilterActive(query, type, folder) {
  return Boolean(String(query || "").trim()) || (type && type !== "all") || (folder && folder !== "all");
}

function renderSharedFileFolderOptions(files) {
  if (!ui.fileFolderFilter) {
    return;
  }
  const options = fileFolderFilterOptions(files);
  const current = state.fileFolderFilter || "all";
  const hasCurrent = current === "all" || options.some((option) => option.value === current);
  if (!hasCurrent) {
    state.fileFolderFilter = "all";
  }
  const selected = state.fileFolderFilter || "all";
  const optionElements = [new Option("全部目录", "all")];
  options.forEach((option) => {
    optionElements.push(new Option(option.label, option.value));
  });
  ui.fileFolderFilter.replaceChildren(...optionElements);
  ui.fileFolderFilter.value = selected;
  ui.fileFolderFilter.disabled = options.length === 0;
}

function renderSharedFileFolderBrowser(files) {
  if (!ui.fileFolderTrail || !ui.fileFolderBrowser) {
    return;
  }
  const current = state.fileFolderFilter || "all";
  const folders = fileFolderBrowserEntries(files, current, sharedFileFolderPath);
  ui.fileFolderTrail.replaceChildren(...fileFolderTrailItems(current).map((item) => createFileFolderButton(item, selectSharedFileFolderFilter, "file-folder-crumb", item.value === current)));
  if (!folders.length) {
    ui.fileFolderBrowser.replaceChildren(createFileFolderEmpty(current === "all" ? "暂无目录" : "没有子目录"));
    return;
  }
  ui.fileFolderBrowser.replaceChildren(...folders.map((item) => createFileFolderButton(item, selectSharedFileFolderFilter, "file-folder-chip", item.value === current)));
}

function createFileFolderButton(item, onSelect, className, active = false) {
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
  button.addEventListener("click", () => onSelect(item.value));
  return button;
}

function createFileFolderEmpty(text) {
  const item = document.createElement("span");
  item.className = "inline-note";
  item.textContent = text;
  return item;
}

function selectSharedFileFolderFilter(value) {
  state.fileFolderFilter = value || "all";
  if (ui.fileFolderFilter) {
    ui.fileFolderFilter.value = state.fileFolderFilter;
  }
  renderSharedFiles();
}

function fileFolderTrailItems(filter) {
  const folder = fileFolderPathFromFilter(filter);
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

function fileFolderBrowserEntries(files, filter, folderPathFn) {
  const current = fileFolderPathFromFilter(filter);
  const entries = new Map();
  let rootCount = 0;
  (files || []).forEach((file) => {
    const folder = folderPathFn(file);
    if (!folder) {
      rootCount += 1;
    }
    const child = fileFolderDirectChild(folder, current);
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

function fileFolderDirectChild(folder, current) {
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

function fileFolderPathFromFilter(filter) {
  if (!filter || filter === "all") {
    return null;
  }
  if (filter === "root") {
    return "";
  }
  return filter.startsWith("folder:") ? filter.slice("folder:".length) : null;
}

function fileFolderFilterOptions(files) {
  const counts = new Map();
  (files || []).forEach((file) => {
    const folder = sharedFileFolderPath(file);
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

function fileMatchesFolderFilter(file, folderFilter) {
  if (!folderFilter || folderFilter === "all") {
    return true;
  }
  const folder = sharedFileFolderPath(file);
  if (folderFilter === "root") {
    return folder === "";
  }
  if (!folderFilter.startsWith("folder:")) {
    return true;
  }
  const target = folderFilter.slice("folder:".length);
  return folder === target || folder.startsWith(`${target}/`);
}

function sharedFileFolderPath(file) {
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

async function consumePendingSharedCast(data) {
  const pending = state.pendingSharedCast;
  if (!pending?.url) {
    return;
  }
  // Only auto-cast once the device is paired and actually allowed to control the
  // host; otherwise leave it pre-filled so the user can start it after pairing.
  if (!data?.paired || !data?.canControl) {
    return;
  }
  state.pendingSharedCast = null;
  await startCastPayload({
    id: newLocalID("cast"),
    url: pending.url,
    title: pending.title || "",
    source: "手机分享",
    mode: "",
    addedAt: new Date().toISOString(),
  }, { toastMessage: "已自动投屏分享链接", clearInputs: true });
}

async function consumePendingSharedFile() {
  const pending = state.pendingSharedFiles;
  if (!pending?.ids?.length) {
    return;
  }
  const filesById = new Map((state.files || []).map((item) => [item.id, item]));
  const files = pending.ids.map((id) => filesById.get(id)).filter(Boolean);
  if (files.length !== pending.ids.length) {
    return;
  }
  state.pendingSharedFiles = null;
  const castable = files.filter(fileCastable);
  if (pending.cast && castable.length) {
    const [first, ...rest] = castable;
    const started = await castSharedFile(first, { toastMessage: "已上传并投屏分享媒体" });
    if (!started) {
      return;
    }
    for (const file of rest) {
      await queueSharedFile(file, { toastMessage: "已把分享媒体加入待播" });
    }
    return;
  }
  const mediaCount = castable.length;
  if (files.length > 1) {
    showToast(mediaCount ? `已上传 ${files.length} 个分享文件，${mediaCount} 个可投屏` : `已上传 ${files.length} 个分享文件`);
  } else {
    showToast(mediaCount ? "已上传分享媒体" : "已上传分享文件");
  }
}

function renderFileSelectionSummary() {
  if (!ui.fileSelectionSummary) {
    return;
  }
  const files = selectedSharedUploadFiles();
  const summary = summarizeSelectedFiles(files);
  const hasSelection = summary.count > 0;
  ui.fileSelectionSummary.textContent = summary.text;
  ui.fileSelectionSummary.classList.toggle("is-error", summary.tooLargeCount > 0);
  ui.fileSelectionSummary.classList.toggle("hidden", !hasSelection);
  ui.fileUploadCommitActions?.classList.toggle("hidden", !hasSelection);
  if (ui.fileUploadButton) {
    ui.fileUploadButton.disabled = !hasSelection || summary.tooLargeCount > 0;
    ui.fileUploadButton.textContent = hasSelection ? `上传 ${summary.count} 个文件` : "上传文件";
  }
  if (ui.fileUploadCastButton) {
    ui.fileUploadCastButton.disabled = summary.castableCount === 0 || summary.tooLargeCount > 0;
  }
}

function summarizeSelectedFiles(files) {
  const count = files.length;
  if (!count) {
    return { count: 0, castableCount: 0, tooLargeCount: 0, text: "未选择文件" };
  }
  const totalSize = files.reduce((total, file) => total + Number(file.size || 0), 0);
  const castableCount = files.filter(isSelectedFileCastable).length;
  const tooLargeCount = files.filter((file) => Number(file.size || 0) > MAX_UPLOAD_BYTES).length;
  const folderCount = selectedFolderCount(files);
  const parts = [`${count} 个文件`, formatFileSize(totalSize)];
  if (folderCount > 0) {
    parts.push(`${folderCount} 个目录`);
  }
  if (count > MAX_UPLOAD_BATCH_COUNT) {
    parts.push(`${Math.ceil(count / MAX_UPLOAD_BATCH_COUNT)} 批上传`);
  }
  if (castableCount > 0) {
    parts.push(`${castableCount} 个可投屏`);
  } else {
    parts.push("无可投屏媒体");
  }
  if (tooLargeCount > 0) {
    parts.push(`${tooLargeCount} 个超过 128 MB`);
  }
  return { count, castableCount, tooLargeCount, text: parts.join(" · ") };
}

function selectedSharedUploadFiles() {
  const folderFiles = Array.from(ui.fileFolderInput?.files || []);
  if (folderFiles.length) {
    return folderFiles;
  }
  return Array.from(ui.fileInput?.files || []);
}

function selectedFolderCount(files) {
  const roots = new Set();
  files.forEach((file) => {
    const relative = String(file?.webkitRelativePath || "").trim();
    const root = relative.split("/").filter(Boolean)[0] || "";
    if (root) {
      roots.add(root);
    }
  });
  return roots.size;
}

function isSelectedFileCastable(file) {
  const type = String(file?.type || "").toLowerCase();
  if (type.startsWith("video/") || type.startsWith("audio/")) {
    return true;
  }
  const ext = String(file?.name || "").split(".").pop()?.toLowerCase() || "";
  return CASTABLE_FILE_EXTENSIONS.has(ext);
}

function fileMediaKind(file) {
  const type = String(file?.contentType || file?.type || "").toLowerCase();
  if (type.startsWith("video/")) {
    return "video";
  }
  if (type.startsWith("audio/")) {
    return "audio";
  }
  const ext = String(file?.name || "").split(".").pop()?.toLowerCase() || "";
  if (VIDEO_FILE_EXTENSIONS.has(ext)) {
    return "video";
  }
  if (AUDIO_FILE_EXTENSIONS.has(ext)) {
    return "audio";
  }
  return "other";
}

function fileMatchesTypeFilter(file, type) {
  if (!type || type === "all") {
    return true;
  }
  const kind = fileMediaKind(file);
  if (type === "other") {
    return kind === "other";
  }
  return kind === type;
}

function createFileEmpty(text, hint = "") {
  const item = document.createElement("div");
  item.className = "display-empty file-empty";
  const title = document.createElement("strong");
  title.textContent = text;
  item.appendChild(title);
  if (hint) {
    const copy = document.createElement("span");
    copy.textContent = hint;
    item.appendChild(copy);
  }
  return item;
}

function createFileCard(file) {
  const card = document.createElement("article");
  card.className = "file-card";
  card.dataset.fileId = file.id || "";

  const head = document.createElement("div");
  head.className = "display-card-head";
  const select = createFileSelectControl(file);
  head.appendChild(select);
  const badge = document.createElement("span");
  badge.className = "display-badge";
  badge.textContent = fileIcon(file);
  head.appendChild(badge);

  const titleWrap = document.createElement("div");
  titleWrap.className = "display-title";
  const title = document.createElement("strong");
  title.textContent = file.name || "未命名文件";
  titleWrap.appendChild(title);
  const meta = document.createElement("span");
  meta.className = "inline-note";
  meta.textContent = `${formatFileSize(file.size)} · ${formatFileTime(file.uploadedAt)}${file.uploadedBy ? ` · ${file.uploadedBy}` : ""}`;
  titleWrap.appendChild(meta);
  if (file.relativePath && file.relativePath !== file.name) {
    const pathMeta = document.createElement("span");
    pathMeta.className = "inline-note";
    pathMeta.textContent = `路径：${file.relativePath}`;
    titleWrap.appendChild(pathMeta);
  }
  head.appendChild(titleWrap);
  card.appendChild(head);

  const actions = document.createElement("div");
  actions.className = "file-card-actions";
  const primaryActions = document.createElement("div");
  primaryActions.className = "file-card-primary-actions";
  const secondaryActions = document.createElement("div");
  secondaryActions.className = "file-card-secondary-actions";
  const download = document.createElement("a");
  download.className = "primary-button file-download-button";
  download.href = fileDownloadHref(file);
  download.target = "_blank";
  download.rel = "noreferrer";
  download.textContent = "下载";
  primaryActions.appendChild(download);

  const copyLink = document.createElement("button");
  copyLink.type = "button";
  copyLink.className = "action-button";
  copyLink.textContent = "复制链接";
  copyLink.addEventListener("click", () => copySharedFileDownloadLink(file, copyLink));
  secondaryActions.appendChild(copyLink);

  if (fileCastable(file)) {
    primaryActions.classList.add("with-cast-action");

    const cast = document.createElement("button");
    cast.type = "button";
    cast.className = "action-button action-strong";
    cast.textContent = "投屏";
    cast.addEventListener("click", () => castSharedFile(file));
    primaryActions.appendChild(cast);

    const queue = document.createElement("button");
    queue.type = "button";
    queue.className = "action-button";
    queue.textContent = "待播";
    queue.addEventListener("click", () => queueSharedFile(file));
    secondaryActions.appendChild(queue);

    const favorite = document.createElement("button");
    favorite.type = "button";
    favorite.className = "action-button";
    favorite.textContent = fileIsFavorited(file) ? "已收藏" : "收藏";
    favorite.disabled = fileIsFavorited(file);
    favorite.addEventListener("click", () => favoriteSharedFile(file));
    secondaryActions.appendChild(favorite);

    appendSharedFilePinButtons(secondaryActions, file);
  }

  const rename = document.createElement("button");
  rename.type = "button";
  rename.className = "action-button";
  rename.textContent = "重命名";
  rename.addEventListener("click", () => enterSharedFileRename(card, file));
  secondaryActions.appendChild(rename);

  const remove = document.createElement("button");
  remove.type = "button";
  remove.className = "action-button action-danger";
  remove.textContent = "删除";
  remove.addEventListener("click", () => deleteSharedFile(file));
  secondaryActions.appendChild(remove);

  const moreActions = document.createElement("details");
  moreActions.className = "file-card-more";
  const moreSummary = document.createElement("summary");
  moreSummary.className = "file-card-more-summary";
  const moreLabel = document.createElement("span");
  moreLabel.textContent = "更多操作";
  const moreHint = document.createElement("span");
  moreHint.className = "file-card-more-hint";
  moreHint.textContent = fileCastable(file) ? "待播、收藏、整理" : "复制、整理、删除";
  moreSummary.append(moreLabel, moreHint);
  moreActions.append(moreSummary, secondaryActions);
  actions.append(primaryActions, moreActions);
  card.appendChild(actions);
  return card;
}

function createFileSelectControl(file) {
  const label = document.createElement("label");
  label.className = "file-select-control";
  const input = document.createElement("input");
  input.type = "checkbox";
  input.disabled = !file.id;
  input.checked = state.selectedFileIDs.has(file.id);
  input.setAttribute("aria-label", `选择 ${file.name || "未命名文件"}`);
  input.addEventListener("change", () => {
    if (input.checked) {
      state.selectedFileIDs.add(file.id);
    } else {
      state.selectedFileIDs.delete(file.id);
    }
    renderSharedFileSelectionState();
    renderSharedFiles();
  });
  const text = document.createElement("span");
  text.textContent = "选择";
  label.append(input, text);
  return label;
}

function downloadSharedFile(file, sourceElement) {
  const link = document.createElement("a");
  link.href = fileDownloadHref(file);
  link.target = "_blank";
  link.rel = "noreferrer";
  link.download = file?.name || "";
  document.body.appendChild(link);
  link.click();
  link.remove();
  flashElement(sourceElement);
  showToast("已打开文件下载");
  return true;
}

async function copySharedFileDownloadLink(file, sourceElement) {
  try {
    await writeTextToClipboard(fileDownloadURL(file));
    flashElement(sourceElement);
    showToast("文件下载链接已复制");
    return true;
  } catch {
    showToast("复制失败");
    return false;
  }
}

function openSharedFileRename(file) {
  setActiveTab("files", { openDrawer: true, silent: true });
  setActiveSubcategory("files", "all", true);
  requestAnimationFrame(() => {
    const card = Array.from(ui.fileList?.children || []).find((item) => item.dataset.fileId === file.id);
    if (!card) {
      showToast("请在文件列表中重命名");
      return;
    }
    enterSharedFileRename(card, file);
  });
  return true;
}

function enterSharedFileRename(card, file) {
  if (!card || card.dataset.renaming === "1") {
    return;
  }
  const titleWrap = card.querySelector(".display-title");
  if (!titleWrap) {
    return;
  }
  const previous = Array.from(titleWrap.childNodes);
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
    card.dataset.renaming = "";
    titleWrap.replaceChildren(...previous);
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
      showToast("文件名不能为空");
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
    const ok = await renameSharedFile(file, name);
    if (!ok && card.isConnected) {
      save.disabled = false;
      cancel.disabled = false;
      input.disabled = false;
      input.focus();
    }
  });
  card.dataset.renaming = "1";
  titleWrap.replaceChildren(form);
  requestAnimationFrame(() => {
    input.focus();
    input.select();
  });
}

async function renameSharedFile(file, name) {
  try {
    await request("/api/files/rename", { method: "POST", auth: true, body: { id: file.id, name } });
    await refreshBootstrap(true);
    showToast("文件已重命名");
    return true;
  } catch (error) {
    showToast(error.message || "文件重命名失败");
    return false;
  }
}

async function uploadSharedFiles(options = {}) {
  const files = selectedSharedUploadFiles();
  if (!files.length) {
    showToast("请选择要上传的文件");
    return;
  }
  ui.fileUploadButton.disabled = true;
  if (ui.fileUploadCastButton) {
    ui.fileUploadCastButton.disabled = true;
  }
  try {
    const uploaded = [];
    const batches = sharedUploadFileBatches(files);
    let uploadedCount = 0;
    for (const batch of batches) {
      if (ui.fileSelectionSummary) {
        ui.fileSelectionSummary.textContent = `正在上传 ${uploadedCount + 1}-${uploadedCount + batch.length} / ${files.length}`;
      }
      uploaded.push(...await uploadSharedFileBatch(batch));
      uploadedCount += batch.length;
    }
    if (ui.fileInput) {
      ui.fileInput.value = "";
    }
    if (ui.fileFolderInput) {
      ui.fileFolderInput.value = "";
    }
    if (options.castAfterUpload) {
      await castUploadedFiles(uploaded);
    }
    await refreshBootstrap(true);
    if (!options.castAfterUpload) {
      showToast(files.length > 1 ? `已上传 ${files.length} 个文件` : "文件已上传");
    }
  } catch (error) {
    showToast(error.message);
  } finally {
    renderFileSelectionSummary();
  }
}

function sharedUploadFileBatches(files) {
  const batches = [];
  for (let index = 0; index < files.length; index += MAX_UPLOAD_BATCH_COUNT) {
    batches.push(files.slice(index, index + MAX_UPLOAD_BATCH_COUNT));
  }
  return batches;
}

async function uploadSharedFileBatch(files) {
  const form = new FormData();
  files.forEach((file) => {
    form.append("file", file, file.name);
    form.append("path", file.webkitRelativePath || "");
  });
  const result = await requestForm("/api/files/batch", { method: "POST", auth: true, body: form });
  return Array.isArray(result.files) ? result.files : [];
}

async function castUploadedFiles(files) {
  const castable = (files || []).filter(fileCastable);
  if (!castable.length) {
    showToast("已上传，但没有可投屏的音视频文件");
    return;
  }
  const [first, ...rest] = castable;
  const started = await castSharedFile(first, { toastMessage: "已上传并投屏" });
  if (!started) {
    return;
  }
  for (const file of rest) {
    await queueSharedFile(file, { toastMessage: "已把其余音视频加入待播" });
  }
}

async function deleteSharedFile(file) {
  const confirmed = await confirmWithHold("删除文件", `确认删除“${file.name || "未命名文件"}”？`);
  if (!confirmed) {
    return;
  }
  try {
    await request("/api/files/delete", { method: "POST", auth: true, body: { id: file.id } });
    await removeFileCastFavorite(file);
    await refreshBootstrap(true);
    showToast("文件已删除");
  } catch (error) {
    showToast(error.message);
  }
}

async function deleteSelectedSharedFiles() {
  const ids = [...state.selectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showToast("请先选择文件");
    return false;
  }
  const confirmed = await confirmWithHold("删除选中文件", `确认删除 ${ids.length} 个已上传文件？`);
  if (!confirmed) {
    return false;
  }
  if (ui.fileDeleteSelectedButton) {
    ui.fileDeleteSelectedButton.disabled = true;
  }
  try {
    const result = await request("/api/files/delete-batch", { method: "POST", auth: true, body: { ids } });
    state.selectedFileIDs.clear();
    await refreshBootstrap(true);
    showToast(result.count ? `已删除 ${result.count} 个文件` : "没有文件被删除");
    return true;
  } catch (error) {
    showToast(error.message || "批量删除失败");
    return false;
  } finally {
    renderSharedFileSelectionState();
  }
}

async function downloadSelectedSharedFiles() {
  const ids = [...state.selectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showToast("请先选择文件");
    return false;
  }
  if (ui.fileDownloadSelectedButton) {
    ui.fileDownloadSelectedButton.disabled = true;
  }
  try {
    const response = await fetch("/api/files/download-batch", {
      method: "POST",
      headers: {
        Accept: "application/zip",
        "Content-Type": "application/json",
        ...(state.token ? { "X-CAATV-Token": state.token } : {}),
      },
      body: JSON.stringify({ ids }),
    });
    if (!response.ok) {
      throw new Error(await responseErrorMessage(response, "打包下载失败"));
    }
    const blob = await response.blob();
    saveBlobDownload(blob, responseFilename(response) || "caatv-files.zip");
    showToast(`已打包 ${ids.length} 个文件`);
    return true;
  } catch (error) {
    showToast(error.message || "打包下载失败");
    return false;
  } finally {
    renderSharedFileSelectionState();
  }
}

async function moveSelectedSharedFiles() {
  const ids = [...state.selectedFileIDs].filter(Boolean);
  if (!ids.length) {
    showToast("请先选择文件");
    return false;
  }
  const folder = window.prompt("目标目录（留空表示根目录）", selectedSharedFileMoveDefault());
  if (folder === null) {
    return false;
  }
  if (ui.fileMoveSelectedButton) {
    ui.fileMoveSelectedButton.disabled = true;
  }
  try {
    const result = await request("/api/files/move-batch", { method: "POST", auth: true, body: { ids, folder } });
    state.selectedFileIDs.clear();
    state.fileFolderFilter = sharedFileFolderFilterFromFolder(result.folder);
    await refreshBootstrap(true);
    showToast(result.count ? `已移动 ${result.count} 个文件` : "没有文件被移动");
    return true;
  } catch (error) {
    showToast(error.message || "移动文件失败");
    return false;
  } finally {
    renderSharedFileSelectionState();
  }
}

async function castSelectedSharedFiles() {
  if (!state.selectedFileIDs.size) {
    showToast("请先选择文件");
    return false;
  }
  const files = selectedCastableSharedFiles();
  if (!files.length) {
    showToast("选中文件里没有可投屏的音视频");
    return false;
  }
  if (ui.fileCastSelectedButton) {
    ui.fileCastSelectedButton.disabled = true;
  }
  if (ui.fileQueueSelectedButton) {
    ui.fileQueueSelectedButton.disabled = true;
  }
  const [first, ...rest] = files;
  const started = await castSharedFile(first, { toastMessage: false });
  if (!started) {
    renderSharedFileSelectionState();
    return false;
  }
  let queued = 0;
  let failed = 0;
  for (const file of rest) {
    const payload = castPayloadFromFile(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    if (await queueCastPayload(payload, false)) {
      queued += 1;
    } else {
      failed += 1;
    }
  }
  renderSharedFileSelectionState();
  if (rest.length) {
    showToast(failed ? `已投屏 1 个，${queued} 个加入待播，${failed} 个失败` : `已投屏 1 个，${queued} 个加入待播`);
  } else {
    showToast("已投屏选中文件");
  }
  return true;
}

async function queueSelectedSharedFiles() {
  if (!state.selectedFileIDs.size) {
    showToast("请先选择文件");
    return false;
  }
  const files = selectedCastableSharedFiles();
  if (!files.length) {
    showToast("选中文件里没有可待播的音视频");
    return false;
  }
  if (ui.fileQueueSelectedButton) {
    ui.fileQueueSelectedButton.disabled = true;
  }
  let queued = 0;
  let failed = 0;
  for (const file of files) {
    const payload = castPayloadFromFile(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    if (await queueCastPayload(payload, false)) {
      queued += 1;
    } else {
      failed += 1;
    }
  }
  renderSharedFileSelectionState();
  if (queued) {
    showToast(failed ? `已把 ${queued} 个文件加入待播，${failed} 个失败` : `已把 ${queued} 个文件加入待播`);
    return true;
  }
  if (failed) {
    showToast(`待播失败 ${failed} 个文件`);
    return false;
  }
  showToast("没有文件加入待播");
  return false;
}

async function favoriteSelectedSharedFiles() {
  if (!state.selectedFileIDs.size) {
    showToast("请先选择文件");
    return false;
  }
  const castable = selectedCastableSharedFiles();
  if (!castable.length) {
    showToast("选中文件里没有可收藏的音视频");
    return false;
  }
  const files = castable.filter((file) => !fileIsFavorited(file));
  if (!files.length) {
    showToast("选中音视频已在收藏中");
    return false;
  }
  if (ui.fileFavoriteSelectedButton) {
    ui.fileFavoriteSelectedButton.disabled = true;
  }
  let saved = 0;
  let failed = 0;
  for (const file of files) {
    const payload = castPayloadFromFile(file);
    if (!payload) {
      failed += 1;
      continue;
    }
    if (await saveCastFavoritePayload(payload, false)) {
      saved += 1;
    } else {
      failed += 1;
    }
  }
  if (saved) {
    renderSharedFiles();
    showToast(failed ? `已收藏 ${saved} 个文件，${failed} 个失败` : `已收藏 ${saved} 个文件`);
    return true;
  }
  renderSharedFileSelectionState();
  if (failed) {
    showToast(`收藏失败 ${failed} 个文件`);
    return false;
  }
  showToast("没有文件被收藏");
  return false;
}

async function clearSharedFiles() {
  const count = (state.files || []).length;
  if (!count) {
    showToast("暂无可清空的文件");
    return false;
  }
  const confirmed = await confirmWithHold("清空文件", `确认删除 ${count} 个已上传文件？`);
  if (!confirmed) {
    return false;
  }
  if (ui.fileClearButton) {
    ui.fileClearButton.disabled = true;
  }
  try {
    const result = await request("/api/files/clear", { method: "POST", auth: true });
    state.selectedFileIDs.clear();
    await refreshBootstrap(true);
    showToast(result.count ? `已清空 ${result.count} 个文件` : "文件已清空");
    return true;
  } catch (error) {
    showToast(error.message || "文件清空失败");
    return false;
  } finally {
    if (ui.fileClearButton?.isConnected) {
      ui.fileClearButton.disabled = (state.files || []).length === 0;
    }
  }
}

function fileDownloadHref(file) {
  const url = new URL(fileDownloadURL(file));
  return `${url.pathname}${url.search}`;
}

async function responseErrorMessage(response, fallback) {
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

function responseFilename(response) {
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

function saveBlobDownload(blob, filename) {
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || "caatv-files.zip";
  document.body.appendChild(link);
  link.click();
  link.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function fileDownloadURL(file) {
  const raw = file?.downloadUrl || `/api/files/download?id=${encodeURIComponent(file?.id || "")}`;
  const url = new URL(raw, window.location.href);
  if (state.token) {
    url.searchParams.set("token", state.token);
  }
  return url.toString();
}

function fileStreamURL(file) {
  const raw = file?.streamUrl || "";
  if (!raw) {
    return "";
  }
  return new URL(raw, window.location.href).toString();
}

function fileCastable(file) {
  return Boolean(file?.castable && fileStreamURL(file));
}

function castPayloadFromFile(file) {
  const url = fileStreamURL(file);
  if (!url) {
    return null;
  }
  return {
    id: newLocalID("filecast"),
    url,
    title: file.name || "本地媒体",
    source: "手机文件",
    mode: "media",
    addedAt: new Date().toISOString(),
  };
}

async function castSharedFile(file, options = {}) {
  const payload = castPayloadFromFile(file);
  if (!payload) {
    showToast("文件不能投屏");
    return false;
  }
  return startCastPayload(payload, { toastMessage: options.toastMessage === false ? false : (options.toastMessage || "已投屏文件") });
}

async function queueSharedFile(file, options = {}) {
  const payload = castPayloadFromFile(file);
  if (!payload) {
    showToast("文件不能加入待播");
    return false;
  }
  return queueCastPayload(payload, options.toastMessage || "文件已加入待播");
}

async function favoriteSharedFile(file, options = {}) {
  const payload = castPayloadFromFile(file);
  if (!payload) {
    showToast("文件不能收藏");
    return false;
  }
  const ok = await saveCastFavoritePayload(payload, options.toastMessage || "已收藏本地媒体");
  if (ok) {
    renderSharedFiles();
  }
  return ok;
}

function appendSharedFilePinButtons(container, file) {
  container.appendChild(createPinShortcutButton("dock", (button) => pinSharedFileCastShortcut(file, "dock", button)));
  container.appendChild(createPinShortcutButton("quick", (button) => pinSharedFileCastShortcut(file, "quick", button)));
}

async function pinSharedFileCastShortcut(file, target, sourceElement) {
  const payload = castPayloadFromFile(file);
  if (!payload) {
    showToast("文件不能固定到投屏入口");
    return false;
  }
  let favorite = fileCastFavorite(file);
  const wasFavorited = Boolean(favorite);
  if (!favorite) {
    if (sourceElement) {
      sourceElement.disabled = true;
    }
    const ok = await saveCastFavoritePayload(payload, "已收藏本地媒体");
    if (!ok) {
      if (sourceElement?.isConnected) {
        sourceElement.disabled = false;
      }
      return false;
    }
    favorite = fileCastFavorite(file);
  }
  if (!favorite?.id) {
    if (sourceElement?.isConnected) {
      sourceElement.disabled = false;
    }
    showToast("收藏同步后才能固定");
    return false;
  }
  const actionID = dynamicPrimaryActionID("cast-favorite", favorite.id);
  const label = favorite.title || payload.title || file?.name || "本地媒体";
  const pinned = target === "dock"
    ? pinActionToThumbFlow(actionID, label, sourceElement)
    : pinPrimaryActionID(actionID, label, sourceElement);
  if (!wasFavorited) {
    renderSharedFiles();
  } else if (sourceElement?.isConnected) {
    sourceElement.disabled = false;
  }
  return pinned;
}

function fileIsFavorited(file) {
  return Boolean(fileCastFavorite(file));
}

function fileCastFavorite(file) {
  const url = normalizeCastInputURL(fileStreamURL(file));
  if (!url) {
    return null;
  }
  return (state.castFavorites || []).find((item) => normalizeCastInputURL(item.url) === url) || null;
}

async function removeFileCastFavorite(file) {
  const favorite = fileCastFavorite(file);
  if (!favorite) {
    return;
  }
  try {
    const favorites = await request("/api/cast/favorites/remove", {
      method: "POST",
      auth: true,
      body: { id: favorite.id, url: favorite.url },
    });
    applyCastFavoritesResponse(favorites);
  } catch {
    // Deleting the file is more important; a stale favorite can still be removed manually.
  }
}

function fileIcon(file) {
  const contentType = String(file?.contentType || "");
  if (contentType.startsWith("image/")) return "IMG";
  if (contentType.startsWith("video/")) return "VID";
  if (contentType.startsWith("audio/")) return "AUD";
  const name = String(file?.name || "");
  const ext = name.includes(".") ? name.split(".").pop().slice(0, 3).toUpperCase() : "FILE";
  return ext || "FILE";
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

function formatFileTime(value) {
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
    });
  } catch {
    return value;
  }
}

async function sendText() {
  const text = await composerTextOrClipboard();
  if (!text) {
    return;
  }
  const ok = await postAction({ type: "text", text });
  if (ok) {
    ui.textInput.value = "";
    rememberTextSnippetUsage(text);
    showToast("文本已发送");
  }
}

async function openComposerTextInAddressBar() {
  const text = await composerTextOrClipboard();
  if (!text) {
    return;
  }
  const focused = await postAction({ type: "shortcut", action: "browser_address" });
  if (!focused) {
    return;
  }
  const sent = await postAction({ type: "text", text });
  if (!sent) {
    return;
  }
  const submitted = await postAction({ type: "key", key: "enter" });
  if (submitted) {
    ui.textInput.value = "";
    rememberTextSnippetUsage(text);
    showToast("已发送到地址栏");
  }
}

async function loadClipboardIntoComposer() {
  const text = await readClipboardText();
  if (!text) {
    showToast("剪贴板为空或不可读取");
    return;
  }
  ui.textInput.value = text;
  ui.textInput.focus();
  showToast("已读取剪贴板");
}

async function composerTextOrClipboard() {
  const typed = ui.textInput.value;
  if (typed.trim()) {
    return typed;
  }
  const clipboardText = await readClipboardText();
  if (clipboardText) {
    ui.textInput.value = clipboardText;
    return clipboardText;
  }
  showToast("请输入文本或允许读取剪贴板");
  return "";
}

async function readClipboardText() {
  if (!navigator.clipboard?.readText) {
    return "";
  }
  try {
    return (await navigator.clipboard.readText()).trim();
  } catch {
    return "";
  }
}

async function saveTextSnippetFromComposer() {
  const text = await composerTextOrClipboard();
  if (!text) {
    return;
  }
  const snippet = {
    id: newLocalID("snippet"),
    label: snippetLabel(text),
    text,
    createdAt: new Date().toISOString(),
    lastUsedAt: new Date().toISOString(),
  };
  state.textSnippets = normalizeTextSnippets([
    snippet,
    ...state.textSnippets.filter((item) => item.text !== text),
  ]);
  persistTextSnippets();
  renderTextSnippets();
  showToast("片段已保存");
}

function renderTextSnippets() {
  if (!ui.snippetList || !ui.snippetCount) {
    return;
  }
  ui.snippetCount.textContent = String(state.textSnippets.length);
  if (!state.textSnippets.length) {
    const empty = document.createElement("div");
    empty.className = "snippet-empty";
    empty.textContent = "暂无片段";
    ui.snippetList.replaceChildren(empty);
    return;
  }

  ui.snippetList.replaceChildren(...state.textSnippets.map((snippet) => {
    const item = document.createElement("article");
    item.className = "snippet-item";

    const body = document.createElement("button");
    body.type = "button";
    body.className = "snippet-body";
    body.addEventListener("click", () => fillTextSnippet(snippet));

    const title = document.createElement("strong");
    title.textContent = snippet.label || snippetLabel(snippet.text);
    const preview = document.createElement("span");
    preview.textContent = snippet.text;
    body.append(title, preview);

    const actions = document.createElement("div");
    actions.className = "snippet-actions";

    const sendButton = document.createElement("button");
    sendButton.type = "button";
    sendButton.className = "action-button action-strong";
    sendButton.textContent = "发送";
    sendButton.addEventListener("click", () => sendTextSnippet(snippet, false));

    const openButton = document.createElement("button");
    openButton.type = "button";
    openButton.className = "action-button";
    openButton.textContent = "打开";
    openButton.addEventListener("click", () => sendTextSnippet(snippet, true));

    const deleteButton = document.createElement("button");
    deleteButton.type = "button";
    deleteButton.className = "action-button action-danger";
    deleteButton.textContent = "删除";
    deleteButton.addEventListener("click", () => deleteTextSnippet(snippet.id));

    actions.append(sendButton, openButton, deleteButton);
    item.append(body, actions);
    return item;
  }));
}

function fillTextSnippet(snippet) {
  ui.textInput.value = snippet.text || "";
  ui.textInput.focus();
  rememberTextSnippetUsage(snippet.text);
  showToast("片段已填入");
}

async function sendTextSnippet(snippet, toAddressBar) {
  const text = snippet.text || "";
  if (!text.trim()) {
    return;
  }
  ui.textInput.value = text;
  if (toAddressBar) {
    await openComposerTextInAddressBar();
  } else {
    await sendText();
  }
  rememberTextSnippetUsage(text);
}

function deleteTextSnippet(id) {
  state.textSnippets = state.textSnippets.filter((snippet) => snippet.id !== id);
  persistTextSnippets();
  renderTextSnippets();
  showToast("片段已删除");
}

function rememberTextSnippetUsage(text) {
  const index = state.textSnippets.findIndex((snippet) => snippet.text === text);
  if (index < 0) {
    return;
  }
  state.textSnippets[index] = {
    ...state.textSnippets[index],
    lastUsedAt: new Date().toISOString(),
  };
  state.textSnippets = normalizeTextSnippets(state.textSnippets);
  persistTextSnippets();
  renderTextSnippets();
}

function persistTextSnippets() {
  localStorage.setItem(STORAGE_KEYS.textSnippets, JSON.stringify(state.textSnippets));
}

function normalizeTextSnippets(items) {
  const seen = new Set();
  const output = [];
  for (const item of items) {
    const text = String(item?.text || "").trim();
    if (!text || seen.has(text)) {
      continue;
    }
    seen.add(text);
    output.push({
      id: String(item?.id || newLocalID("snippet")),
      label: String(item?.label || snippetLabel(text)).slice(0, 36),
      text,
      createdAt: String(item?.createdAt || new Date().toISOString()),
      lastUsedAt: String(item?.lastUsedAt || item?.createdAt || new Date().toISOString()),
    });
  }
  output.sort((a, b) => String(b.lastUsedAt || "").localeCompare(String(a.lastUsedAt || "")));
  return output.slice(0, MAX_TEXT_SNIPPETS);
}

function snippetLabel(text) {
  const firstLine = String(text || "").trim().split(/\r?\n/)[0] || "文本片段";
  try {
    const url = new URL(firstLine);
    return url.hostname.replace(/^www\./, "") || "链接";
  } catch {
    return firstLine.slice(0, 28);
  }
}

function newLocalID(prefix) {
  if (window.crypto?.randomUUID) {
    return `${prefix}-${window.crypto.randomUUID()}`;
  }
  return `${prefix}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`;
}

async function scheduleCustomShutdown() {
  const minutes = Math.round(Number.parseFloat(ui.shutdownMinutesInput.value));
  await schedulePowerMinutes("shutdown", minutes, ui.scheduleShutdownButton);
}

async function scheduleCustomRestart() {
  const minutes = Math.round(Number.parseFloat(ui.shutdownMinutesInput.value));
  await schedulePowerMinutes("restart", minutes, ui.scheduleRestartButton);
}

async function schedulePresetShutdown(button) {
  const minutes = Number.parseInt(button.dataset.shutdownMinutes || "", 10);
  await schedulePowerMinutes("shutdown", minutes, button);
}

function openCustomShutdown() {
  setActiveTab("system", { openDrawer: true });
  setActiveSubcategory("system", "timer", true);
}

async function schedulePowerMinutes(action, minutes, sourceElement) {
  if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
    showToast("请输入 1 到 720 分钟");
    return;
  }
  const label = action === "restart" ? "重启" : "关机";
  const confirmed = await confirmWithHold(`定时${label}`, `确认 ${minutes} 分钟后自动${label}？`);
  if (!confirmed) {
    return;
  }
  const ok = await postAction({
    type: "system",
    action: `${action}_schedule_${minutes * 60}`,
    confirm: true,
  });
  if (ok) {
    flashElement(sourceElement);
    showToast(`已设置 ${minutes} 分钟后${label}`);
    refreshBootstrap(true);
  }
}

async function cancelScheduledShutdown() {
  const ok = await postAction({ type: "system", action: "shutdown_cancel" });
  if (ok) {
    showToast("已取消定时任务");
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
      setStatusText("未设置定时任务");
      ui.cancelShutdownButton.disabled = false;
      return;
    }
    const label = scheduledPowerLabel(shutdown);
    const shutdownAt = new Date(shutdown.shutdownAt);
    const remainingMs = shutdownAt.getTime() - Date.now();
    if (!Number.isFinite(remainingMs) || remainingMs <= 0) {
      setStatusText(`定时${label}即将执行`);
      return;
    }
    setStatusText(`已设置 ${formatDateTime(shutdownAt)} ${label}，剩余 ${formatRemaining(remainingMs)}`);
  };

  render();
  if (shutdown) {
    state.shutdownStatusTimer = window.setInterval(render, 1000);
  }
}

function scheduledPowerLabel(info) {
  return info?.action === "restart" ? "重启" : "关机";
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

function formatPlaybackTime(seconds) {
  const safeSeconds = Math.max(0, Math.round(Number(seconds) || 0));
  const hours = Math.floor(safeSeconds / 3600);
  const minutes = Math.floor((safeSeconds % 3600) / 60);
  const rest = safeSeconds % 60;
  if (hours > 0) {
    return `${hours}:${String(minutes).padStart(2, "0")}:${String(rest).padStart(2, "0")}`;
  }
  return `${minutes}:${String(rest).padStart(2, "0")}`;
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
  const blocked = controlActionBlockReason();
  if (blocked) {
    showToast(blocked);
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

function controlActionBlockReason() {
  if (!state.token || !state.bootstrap?.paired) {
    return "当前设备尚未配对";
  }
  if (!state.bootstrap?.canControl) {
    return "当前设备尚未取得主控";
  }
  return "";
}

function displayInputSourceLabel(value) {
  const found = DISPLAY_INPUT_ACTIONS.find((source) => source.value === value);
  return found ? found.label : value;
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
    setConnectionState("主控已连接", "status-ok", `已配对：${state.bootstrap?.deviceLabel || state.deviceLabel || "本机"}`);
    startWSHeartbeat();
    if (state.dragLocked) {
      sendPointer({ type: "pointer.down", button: "left" }, true);
    }
  });

  socket.addEventListener("message", (event) => {
    try {
      const message = JSON.parse(event.data);
      if (message.type === "error" && message.message) {
        showToast(message.message);
      } else if (message.type === "pong") {
        clearWSPongTimer();
      } else if (message.type === "device_removed") {
        showToast("当前设备已解绑");
        closeSocket();
        refreshBootstrap(true);
      } else if (message.type === "control_lost") {
        showToast(message.controller ? `主控已切换给 ${message.controller}` : "主控已切换");
        closeSocket();
        refreshBootstrap(true);
      }
    } catch {
      // noop
    }
  });

  socket.addEventListener("close", () => {
    cancelPointerInteractions({ releaseLocked: true, sendRelease: false });
    state.wsReady = false;
    state.ws = null;
    stopWSHeartbeat();
    if (state.bootstrap?.paired && state.bootstrap.canControl) {
      setConnectionState("主控通道断开", "status-danger");
      scheduleReconnect();
    }
  });

  socket.addEventListener("error", () => {
    state.wsReady = false;
    setConnectionState("主控通道异常", "status-danger");
    reconnectSocket("主控通道异常");
  });
}

function closeSocket() {
  cancelPointerInteractions({ releaseLocked: true });
  if (state.reconnectTimer) {
    window.clearTimeout(state.reconnectTimer);
    state.reconnectTimer = 0;
  }
  if (state.ws) {
    state.ws.close();
    state.ws = null;
  }
  stopWSHeartbeat();
  state.wsReady = false;
}

function startWSHeartbeat() {
  stopWSHeartbeat();
  sendWSHeartbeat();
  state.wsHeartbeatTimer = window.setInterval(sendWSHeartbeat, WS_HEARTBEAT_MS);
}

function stopWSHeartbeat() {
  if (state.wsHeartbeatTimer) {
    window.clearInterval(state.wsHeartbeatTimer);
    state.wsHeartbeatTimer = 0;
  }
  clearWSPongTimer();
}

function clearWSPongTimer() {
  if (state.wsPongTimer) {
    window.clearTimeout(state.wsPongTimer);
    state.wsPongTimer = 0;
  }
}

function sendWSHeartbeat() {
  if (!state.ws || state.ws.readyState !== WebSocket.OPEN) {
    return;
  }
  clearWSPongTimer();
  try {
    state.ws.send(JSON.stringify({ type: "ping" }));
    state.wsPongTimer = window.setTimeout(() => reconnectSocket("主控心跳超时"), WS_PONG_TIMEOUT_MS);
  } catch {
    reconnectSocket("主控心跳发送失败");
  }
}

function reconnectSocket(reason) {
  cancelPointerInteractions({ releaseLocked: true });
  stopWSHeartbeat();
  state.wsReady = false;
  if (state.ws) {
    try {
      state.ws.close();
    } catch {
      // noop
    }
    state.ws = null;
  }
  setConnectionState(reason || "主控通道异常", "status-danger");
  scheduleReconnect();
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

function setConnectionState(label, className, controllerLabel = label) {
  setTextIfChanged(ui.connectionBadge, label);
  ui.connectionBadge.classList.remove("status-ok", "status-danger", "status-pending");
  ui.connectionBadge.classList.add(className);
  if (ui.controllerState) {
    ui.controllerState.classList.remove("status-ok", "status-danger", "status-pending");
    ui.controllerState.classList.add(className);
    setTextIfChanged(ui.controllerState, controllerLabel);
  }
}

function setTextIfChanged(element, value) {
  if (!element) {
    return false;
  }
  const next = String(value ?? "");
  if (element.textContent === next) {
    return false;
  }
  element.textContent = next;
  return true;
}

function handleSensitivityChange(event) {
  state.sensitivity = Number.parseFloat(event.target.value);
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.sensitivity, String(state.sensitivity));
  applyPreferences();
}

function handleScrollSensitivityChange(event) {
  state.scrollSensitivity = Number.parseFloat(event.target.value);
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.scrollSensitivity, String(state.scrollSensitivity));
  applyPreferences();
}

function handleHandToggle(event) {
  state.leftHanded = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.hand, state.leftHanded ? "left" : "right");
  applyPreferences();
}

function handleTapToClickToggle(event) {
  state.tapToClick = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.tapToClick, state.tapToClick ? "true" : "false");
  applyPreferences();
}

function handleThreeFingerDragToggle(event) {
  state.threeFingerDrag = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.threeFingerDrag, state.threeFingerDrag ? "true" : "false");
  applyPreferences();
}

function handleNaturalScrollToggle(event) {
  state.naturalScroll = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.naturalScroll, state.naturalScroll ? "true" : "false");
  applyPreferences();
}

function handleLargeTextToggle(event) {
  state.largeText = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.largeText, state.largeText ? "true" : "false");
  syncAccessibilityUI();
  showToast(state.largeText ? "大字模式已开启" : "大字模式已关闭");
}

function handleHighContrastToggle(event) {
  state.highContrast = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.highContrast, state.highContrast ? "true" : "false");
  syncAccessibilityUI();
  showToast(state.highContrast ? "高对比已开启" : "高对比已关闭");
}

function handleSimpleRemoteToggle(event) {
  state.simpleRemote = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.simpleRemote, state.simpleRemote ? "true" : "false");
  syncAccessibilityUI();
  showToast(state.simpleRemote ? "极简遥控已开启" : "极简遥控已关闭");
}

function handleHapticFeedbackToggle(event) {
  state.hapticFeedback = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.hapticFeedback, state.hapticFeedback ? "true" : "false");
  syncAccessibilityUI();
  if (state.hapticFeedback) {
    vibrate([8, 20, 8]);
  }
  showToast(state.hapticFeedback ? "触感反馈已开启" : "触感反馈已关闭");
}

async function handleScreenWakeToggle(event) {
  state.keepScreenAwake = event.target.checked;
  clearActiveLocalProfile();
  localStorage.setItem(STORAGE_KEYS.keepScreenAwake, state.keepScreenAwake ? "true" : "false");
  if (state.keepScreenAwake) {
    await syncScreenWakeLock({ fromUser: true });
  } else {
    await releaseScreenWakeLock();
    showToast("防息屏已关闭");
  }
  syncAccessibilityUI();
}

function handleVisibilityChange() {
  if (document.hidden) {
    cancelPointerInteractions({ releaseLocked: true });
    void releaseScreenWakeLock();
    syncAccessibilityUI();
    return;
  }
  if (state.keepScreenAwake) {
    void syncScreenWakeLock({ silent: true });
  } else {
    syncAccessibilityUI();
  }
  void refreshBootstrap(true);
}

async function syncScreenWakeLock(options = {}) {
  const { silent = false, fromUser = false } = options;
  if (!state.keepScreenAwake) {
    await releaseScreenWakeLock();
    syncAccessibilityUI();
    return;
  }
  if (!isScreenWakeSupported()) {
    state.screenWake.error = screenWakeUnsupportedMessage();
    state.keepScreenAwake = false;
    localStorage.setItem(STORAGE_KEYS.keepScreenAwake, "false");
    syncAccessibilityUI();
    if (!silent || fromUser) {
      showToast(state.screenWake.error);
    }
    return;
  }
  if (document.hidden) {
    syncAccessibilityUI();
    return;
  }
  if (state.screenWake.lock || state.screenWake.requesting) {
    syncAccessibilityUI();
    return;
  }

  state.screenWake.requesting = true;
  state.screenWake.error = "";
  syncAccessibilityUI();
  try {
    const lock = await navigator.wakeLock.request("screen");
    state.screenWake.lock = lock;
    lock.addEventListener("release", () => {
      if (state.screenWake.lock === lock) {
        state.screenWake.lock = null;
      }
      syncAccessibilityUI();
      if (state.keepScreenAwake && !document.hidden) {
        window.setTimeout(() => syncScreenWakeLock({ silent: true }), 250);
      }
    });
    if (!silent) {
      showToast("防息屏已开启");
    }
  } catch (error) {
    state.screenWake.error = screenWakeErrorMessage(error);
    if (fromUser) {
      state.keepScreenAwake = false;
      localStorage.setItem(STORAGE_KEYS.keepScreenAwake, "false");
    }
    if (!silent || fromUser) {
      showToast(state.screenWake.error);
    }
  } finally {
    state.screenWake.requesting = false;
    syncAccessibilityUI();
  }
}

async function releaseScreenWakeLock() {
  const lock = state.screenWake.lock;
  state.screenWake.lock = null;
  state.screenWake.requesting = false;
  if (!lock) {
    return;
  }
  try {
    await lock.release();
  } catch {
    // noop
  }
}

function isScreenWakeSupported() {
  return Boolean(window.isSecureContext && navigator.wakeLock?.request);
}

function screenWakeUnsupportedMessage() {
  if (!window.isSecureContext) {
    return "防息屏需要 HTTPS 或本机地址";
  }
  return "当前浏览器不支持防息屏";
}

function screenWakeErrorMessage(error) {
  if (error?.name === "NotAllowedError") {
    return "浏览器拒绝防息屏权限";
  }
  if (error?.name === "NotSupportedError") {
    return "当前浏览器不支持防息屏";
  }
  return "防息屏开启失败";
}

function applyPreferences() {
  ui.sensitivityRange.value = String(state.sensitivity);
  ui.scrollSensitivityRange.value = String(state.scrollSensitivity);
  ui.sensitivityValue.textContent = `${state.sensitivity.toFixed(2)}x`;
  ui.airMouseValue.textContent = `${state.sensitivity.toFixed(2)}x`;
  ui.sensitivityMeter.textContent = `当前 ${state.sensitivity.toFixed(2)}x`;
  ui.scrollSensitivityValue.textContent = `当前 ${state.scrollSensitivity.toFixed(2)}x`;
  ui.leftHandToggle.checked = state.leftHanded;
  ui.tapToClickToggle.checked = state.tapToClick;
  ui.threeFingerDragToggle.checked = state.threeFingerDrag;
  ui.naturalScrollToggle.checked = state.naturalScroll;
  document.body.classList.toggle("left-handed", state.leftHanded);
  ui.settingsSummary.textContent = `默认模式：${controlModeLabel(state.controlMode)}；轻点左键 ${state.tapToClick ? "已开启" : "已关闭"}；三指拖动 ${state.threeFingerDrag ? "已开启" : "已关闭"}；防息屏 ${state.keepScreenAwake ? "已开启" : "未开启"}。`;
  syncAirMouseUI();
  syncAccessibilityUI();
}

function syncAccessibilityUI() {
  document.body.classList.toggle("access-large-text", state.largeText);
  document.body.classList.toggle("access-high-contrast", state.highContrast);
  document.body.classList.toggle("is-simple-remote", state.simpleRemote);
  ui.simpleRemotePanel?.classList.toggle("hidden", !state.simpleRemote);
  if (ui.largeTextToggle) {
    ui.largeTextToggle.checked = state.largeText;
  }
  if (ui.highContrastToggle) {
    ui.highContrastToggle.checked = state.highContrast;
  }
  if (ui.simpleRemoteToggle) {
    ui.simpleRemoteToggle.checked = state.simpleRemote;
  }
  if (ui.hapticFeedbackToggle) {
    ui.hapticFeedbackToggle.checked = state.hapticFeedback;
  }
  if (ui.screenWakeToggle) {
    ui.screenWakeToggle.checked = state.keepScreenAwake;
    ui.screenWakeToggle.disabled = !state.keepScreenAwake && !isScreenWakeSupported();
  }
  if (ui.screenWakeState) {
    ui.screenWakeState.textContent = screenWakeStateText();
  }
}

function screenWakeStateText() {
  if (state.screenWake.requesting) {
    return "正在开启";
  }
  if (state.keepScreenAwake && state.screenWake.lock) {
    return "保持常亮中";
  }
  if (state.keepScreenAwake && document.hidden) {
    return "回到页面后恢复";
  }
  if (state.screenWake.error) {
    return state.screenWake.error;
  }
  if (!isScreenWakeSupported()) {
    return screenWakeUnsupportedMessage();
  }
  return state.keepScreenAwake ? "等待浏览器恢复" : "未开启";
}

const PRIMARY_TABS = [
  { id: "control", label: "控制", icon: "◉", subs: ["control", "keyboard", "browser", "media"] },
  { id: "cast", label: "投屏", icon: "▣", subs: ["cast"] },
  { id: "launch", label: "启动", icon: "▦", subs: ["launch"] },
  { id: "files", label: "文件", icon: "⇪", subs: ["files"] },
  { id: "advanced", label: "更多", icon: "⚙", subs: ["settings", "system", "custom"] },
];

const PANEL_META = {
  control: { label: "遥控", hint: "方向键 / 触控板 / 空鼠" },
  keyboard: { label: "键盘", hint: "文本 / Enter" },
  browser: { label: "浏览器", hint: "地址栏 / 标签" },
  media: { label: "视频", hint: "音量 / 快进" },
  cast: { label: "投屏", hint: "链接 / 播控" },
  launch: { label: "启动", hint: "TV Mode / 直接打开" },
  files: { label: "文件", hint: "上传 / 下载" },
  custom: { label: "自定", hint: "宏 / 组合键" },
  system: { label: "系统", hint: "关机 / 亮度 / 唤醒" },
  settings: { label: "设置", hint: "迁移 / 手势 / 偏好" },
};

function primaryTabForPanel(panel) {
  const found = PRIMARY_TABS.find((item) => item.subs.includes(panel));
  return found ? found.id : "control";
}

function setPrimaryTab(primaryId, options = {}) {
  const primary = PRIMARY_TABS.find((item) => item.id === primaryId) || PRIMARY_TABS[0];
  const sub = options.sub && primary.subs.includes(options.sub) ? options.sub : primary.subs[0];
  setActiveTab(sub, { silent: options.silent });
}

function syncPrimaryForPanel(panel) {
  const primaryId = primaryTabForPanel(panel);
  state.primaryTab = primaryId;
  const primary = PRIMARY_TABS.find((item) => item.id === primaryId);
  ui.bottomNavButtons?.forEach((button) => {
    const active = button.dataset.primary === primaryId;
    button.classList.toggle("is-active", active);
    button.setAttribute("aria-selected", String(active));
  });
  ui.headerAdvancedButton?.classList.toggle("is-active", primaryId === "advanced");
  ui.headerAdvancedButton?.setAttribute("aria-pressed", String(primaryId === "advanced"));
  renderSubTabBar(primary);
}

function renderSubTabBar(primary) {
  if (!ui.subTabBar) {
    return;
  }
  if (!primary || primary.subs.length <= 1) {
    ui.subTabBar.replaceChildren();
    ui.subTabBar.classList.add("hidden");
    return;
  }
  ui.subTabBar.classList.remove("hidden");
  ui.subTabBar.replaceChildren(...primary.subs.map((sub) => {
    const meta = PANEL_META[sub] || { label: sub };
    const button = document.createElement("button");
    button.type = "button";
    button.className = "sub-tab-button";
    button.dataset.sub = sub;
    button.setAttribute("role", "tab");
    const active = sub === state.activeTab;
    button.classList.toggle("is-active", active);
    button.setAttribute("aria-selected", String(active));
    const title = document.createElement("span");
    title.textContent = meta.label;
    button.appendChild(title);
    button.addEventListener("click", () => setActiveTab(sub));
    return button;
  }));
}

function setActiveTab(tab, options = {}) {
  const normalizedTab = tab === "control" || ACTION_GROUPS[tab] ? tab : "control";
  if (normalizedTab !== state.activeTab) {
    cancelPointerInteractions({ releaseLocked: true });
  }
  state.activeTab = normalizedTab;
  localStorage.setItem(STORAGE_KEYS.activeTab, normalizedTab);
  state.smartBatch = 0;
  document.querySelectorAll(".panel").forEach((panel) => {
    panel.classList.toggle("hidden", panel.id !== `panel-${normalizedTab}`);
    panel.classList.toggle("is-active", panel.id === `panel-${normalizedTab}`);
  });
  if (normalizedTab === "control") {
    if (ui.commandDrawerTitle) ui.commandDrawerTitle.textContent = "控制";
    if (ui.commandDrawerHint) ui.commandDrawerHint.textContent = "遥控盘 / 触控板 / 空鼠";
    ui.subCategoryBar?.replaceChildren();
    ui.subCategoryBar?.classList.add("hidden");
  } else {
    ui.subCategoryBar?.classList.remove("hidden");
    renderCommandPanel();
    renderSmartActions();
  }
  syncPrimaryForPanel(normalizedTab);
  syncRemoteRouteURL();
  if (!options.silent) {
    window.scrollTo({ top: 0, behavior: "smooth" });
    const meta = PANEL_META[normalizedTab];
    if (meta) {
      showToast(`已切到${meta.label}`);
    }
  }
}

// The panel content is now inline (always visible); the former drawer
// open/close maps onto the quick-command search overlay so existing callers
// (sub-category navigation, search result selection, Escape) keep working.
function openCommandDrawer() {}

function closeCommandDrawer() {
  closeQuickCommandSearch();
}

function isMobileViewport() {
  return window.matchMedia?.("(max-width: 760px)").matches || false;
}

function setControlMode(mode, silent = false) {
  const shouldCloseDrawer = !silent && !ui.commandDrawer.classList.contains("hidden");
  const normalizedMode = normalizeControlMode(mode);
  if (normalizedMode !== state.controlMode) {
    cancelPointerInteractions({ releaseLocked: true });
  }
  state.controlMode = normalizedMode;
  if (!silent && state.activeTab !== "control") {
    setPrimaryTab("control", { sub: "control", silent: true });
  }
  if (!silent) {
    clearActiveLocalProfile();
  }
  localStorage.setItem(STORAGE_KEYS.controlMode, state.controlMode);
  ui.buttonModeButton.classList.toggle("is-active", state.controlMode === "button");
  ui.touchModeButton.classList.toggle("is-active", state.controlMode === "touch");
  ui.airModeButton.classList.toggle("is-active", state.controlMode === "air");
  ui.buttonModeButton.setAttribute("aria-selected", String(state.controlMode === "button"));
  ui.touchModeButton.setAttribute("aria-selected", String(state.controlMode === "touch"));
  ui.airModeButton.setAttribute("aria-selected", String(state.controlMode === "air"));
  ui.modePanelButton.classList.toggle("hidden", state.controlMode !== "button");
  ui.modePanelTouch.classList.toggle("hidden", state.controlMode !== "touch");
  ui.modePanelAir.classList.toggle("hidden", state.controlMode !== "air");
  if (state.controlMode !== "air") {
    disableAirMouse(true);
  }
  applyPreferences();
  syncRemoteRouteURL();
  renderMobileEntryPanel();
  if (shouldCloseDrawer) {
    closeCommandDrawer();
  }
  if (!silent) {
    showToast(`已切到${controlModeLabel(state.controlMode)}模式`);
  }
}

function normalizeControlMode(mode) {
  return mode === "touch" || mode === "air" ? mode : "button";
}

function controlModeLabel(mode) {
  switch (mode) {
    case "touch":
      return "触控板";
    case "air":
      return "空鼠";
    default:
      return "遥控盘";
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
  syncAuthCookie();
}

function syncAuthCookie() {
  const secure = window.location.protocol === "https:" ? "; Secure" : "";
  if (state.token) {
    document.cookie = `${AUTH_COOKIE_NAME}=${encodeURIComponent(state.token)}; Path=/; Max-Age=31536000; SameSite=Lax${secure}`;
  } else {
    document.cookie = `${AUTH_COOKIE_NAME}=; Path=/; Max-Age=0; SameSite=Lax${secure}`;
  }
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

async function enableAirMouse() {
  if (state.controlMode !== "air") {
    setControlMode("air", true);
  }

  if (!("DeviceOrientationEvent" in window)) {
    syncAirMouseUI("本机没有动作传感器");
    showToast("当前设备不支持空鼠");
    return;
  }

  const permitted = await requestAirMousePermission();
  if (!permitted) {
    return;
  }

  installAirMouseListener();
  state.airMouse.enabled = true;
  state.airMouse.hasSample = false;
  state.airMouse.sampleCount = 0;
  state.airMouse.lastStatusAt = 0;
  syncAirMouseUI("保持手机稳定，正在校准");
  vibrate([8, 16, 8]);

  window.setTimeout(() => {
    if (state.airMouse.enabled && state.airMouse.sampleCount === 0) {
      syncAirMouseUI("没有收到传感器数据");
    }
  }, 1400);
}

async function requestAirMousePermission() {
  const orientationEvent = window.DeviceOrientationEvent;
  if (typeof orientationEvent?.requestPermission !== "function") {
    state.airMouse.hasPermission = true;
    return true;
  }

  try {
    const result = await orientationEvent.requestPermission();
    state.airMouse.hasPermission = result === "granted";
    if (!state.airMouse.hasPermission) {
      syncAirMouseUI("动作权限被拒绝");
      showToast("需要动作传感器权限");
      return false;
    }
    return true;
  } catch {
    state.airMouse.hasPermission = false;
    syncAirMouseUI("动作权限不可用");
    showToast("动作权限不可用");
    return false;
  }
}

function installAirMouseListener() {
  if (state.airMouse.listenerInstalled) {
    return;
  }
  window.addEventListener("deviceorientation", handleAirMouseOrientation, true);
  state.airMouse.listenerInstalled = true;
}

function disableAirMouse(silent = false) {
  const wasEnabled = state.airMouse.enabled;
  state.airMouse.enabled = false;
  state.airMouse.hasSample = false;
  state.airMouse.sampleCount = 0;
  syncAirMouseUI();
  updateAirMousePad(0, 0);
  if (wasEnabled && !silent) {
    showToast("空鼠已暂停");
  }
}

function calibrateAirMouse() {
  if (!state.airMouse.enabled) {
    syncAirMouseUI("先启用空鼠");
    showToast("先启用空鼠");
    return;
  }
  state.airMouse.hasSample = false;
  state.airMouse.sampleCount = 0;
  syncAirMouseUI("保持手机稳定，正在校准");
  updateAirMousePad(0, 0);
  vibrate(8);
}

function handleAirMouseOrientation(event) {
  if (!state.airMouse.enabled || state.controlMode !== "air") {
    return;
  }

  const gamma = Number(event.gamma);
  const beta = Number(event.beta);
  if (!Number.isFinite(gamma) || !Number.isFinite(beta)) {
    return;
  }

  state.airMouse.sampleCount += 1;
  if (!state.airMouse.hasSample) {
    state.airMouse.baseGamma = gamma;
    state.airMouse.baseBeta = beta;
    state.airMouse.lastGamma = gamma;
    state.airMouse.lastBeta = beta;
    state.airMouse.hasSample = true;
    syncAirMouseUI("正在控制指针");
    return;
  }

  const rawDX = angleDelta(gamma, state.airMouse.lastGamma);
  const rawDY = angleDelta(beta, state.airMouse.lastBeta);
  state.airMouse.lastGamma = gamma;
  state.airMouse.lastBeta = beta;

  const axes = orientAirMouseAxes(rawDX, rawDY);
  const handFactor = state.leftHanded ? -1 : 1;
  const dx = clamp(applyAirDeadzone(axes.dx) * AIR_MOUSE_SCALE * state.sensitivity * handFactor, -AIR_MOUSE_MAX_STEP, AIR_MOUSE_MAX_STEP);
  const dy = clamp(applyAirDeadzone(axes.dy) * AIR_MOUSE_SCALE * state.sensitivity, -AIR_MOUSE_MAX_STEP, AIR_MOUSE_MAX_STEP);
  if (Math.abs(dx) > 0.01 || Math.abs(dy) > 0.01) {
    queuePointerMove(dx, dy);
  }

  const visual = orientAirMouseAxes(
    clamp(angleDelta(gamma, state.airMouse.baseGamma), -18, 18),
    clamp(angleDelta(beta, state.airMouse.baseBeta), -18, 18),
  );
  updateAirMousePad(visual.dx, visual.dy);

  const now = performance.now();
  if (now - state.airMouse.lastStatusAt > 800) {
    state.airMouse.lastStatusAt = now;
    syncAirMouseUI("正在控制指针");
  }
}

function syncAirMouseUI(hint = "") {
  if (!ui.airMouseState || !ui.airMousePad) {
    return;
  }
  if (state.airMouse.enabled) {
    ui.airMouseState.textContent = state.airMouse.hasSample ? "控制中" : "校准中";
  } else {
    ui.airMouseState.textContent = state.airMouse.hasPermission ? "已暂停" : "未启用";
  }
  ui.airMousePad.classList.toggle("is-active", state.airMouse.enabled);
  ui.airMouseStartButton.disabled = state.airMouse.enabled;
  ui.airMouseStopButton.disabled = !state.airMouse.enabled;
  ui.airMouseCalibrateButton.disabled = !state.airMouse.enabled;
  if (hint) {
    ui.airMouseHint.textContent = hint;
  } else if (state.airMouse.enabled) {
    ui.airMouseHint.textContent = state.airMouse.hasSample ? "移动手机控制指针" : "保持手机稳定，正在校准";
  } else {
    ui.airMouseHint.textContent = "点击启用后移动手机控制指针";
  }
}

function updateAirMousePad(x, y) {
  if (!ui.airMousePad) {
    return;
  }
  ui.airMousePad.style.setProperty("--air-x", `${clamp(x, -18, 18)}px`);
  ui.airMousePad.style.setProperty("--air-y", `${clamp(y, -18, 18)}px`);
}

function orientAirMouseAxes(dx, dy) {
  const angle = Number(screen.orientation?.angle ?? window.orientation ?? 0);
  switch (((angle % 360) + 360) % 360) {
    case 90:
      return { dx: -dy, dy: dx };
    case 270:
      return { dx: dy, dy: -dx };
    case 180:
      return { dx: -dx, dy: -dy };
    default:
      return { dx, dy };
  }
}

function applyAirDeadzone(value) {
  return Math.abs(value) < AIR_MOUSE_DEADZONE ? 0 : value;
}

function angleDelta(next, previous) {
  let delta = next - previous;
  if (delta > 180) delta -= 360;
  if (delta < -180) delta += 360;
  return delta;
}

function clamp(value, min, max) {
  return Math.min(max, Math.max(min, value));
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
  let activePointerId = null;
  let touchPointerId = null;
  let touchStartX = 0;
  let touchStartY = 0;
  let touchMoved = false;
  let touchActivated = false;

  const cancelInteraction = (event) => {
    if (event && activePointerId !== null && event.pointerId !== activePointerId) {
      return;
    }
    button.classList.remove("is-pressed");
    window.clearTimeout(delayTimer);
    window.clearInterval(repeatTimer);
    delayTimer = 0;
    repeatTimer = 0;
    activePointerId = null;
    touchPointerId = null;
    touchMoved = false;
    touchActivated = false;
    state.activeInteractionCancels.delete(cancelInteraction);
  };

  const run = () => {
    handler();
    flashElement(button);
  };

  button.addEventListener("pointerdown", (event) => {
    if (activePointerId !== null) {
      return;
    }
    activePointerId = event.pointerId;
    state.activeInteractionCancels.add(cancelInteraction);
    try {
      button.setPointerCapture?.(event.pointerId);
    } catch {
      // Pointer capture is a best-effort guard on older mobile browsers.
    }
    button.classList.add("is-pressed");
    if (event.pointerType === "touch") {
      touchPointerId = event.pointerId;
      touchStartX = event.clientX;
      touchStartY = event.clientY;
      touchMoved = false;
      touchActivated = false;
      if (repeat) {
        delayTimer = window.setTimeout(() => {
          if (touchMoved || touchPointerId !== event.pointerId) {
            return;
          }
          touchActivated = true;
          run();
          repeatTimer = window.setInterval(run, REMOTE_REPEAT_INTERVAL_MS);
        }, TOUCH_REPEAT_INTENT_DELAY_MS);
      }
      return;
    }

    event.preventDefault();
    run();
    if (!repeat) {
      return;
    }
    delayTimer = window.setTimeout(() => {
      repeatTimer = window.setInterval(handler, REMOTE_REPEAT_INTERVAL_MS);
    }, REMOTE_REPEAT_DELAY_MS);
  });

  button.addEventListener("pointermove", (event) => {
    if (event.pointerId !== touchPointerId || touchMoved) {
      return;
    }
    if (Math.hypot(event.clientX - touchStartX, event.clientY - touchStartY) >= TOUCH_POINTER_ACTIVATION_PX) {
      touchMoved = true;
      cancelInteraction(event);
    }
  });

  button.addEventListener("pointerup", (event) => {
    if (event.pointerId === touchPointerId) {
      if (!touchMoved && !touchActivated) {
        run();
      }
      cancelInteraction(event);
      return;
    }
    cancelInteraction(event);
  });
  button.addEventListener("pointercancel", cancelInteraction);
  button.addEventListener("lostpointercapture", cancelInteraction);
  button.addEventListener("pointerleave", (event) => {
    if (event.pointerId === touchPointerId && !button.hasPointerCapture?.(event.pointerId)) {
      touchMoved = true;
    }
    if (!button.hasPointerCapture?.(event.pointerId)) {
      cancelInteraction(event);
    }
  });
  button.addEventListener("click", (event) => {
    event.preventDefault();
    if (event.detail === 0) {
      run();
    }
  });
}

function bindOKButton() {
  ui.okButton.addEventListener("pointerdown", (event) => {
    if (event.button !== undefined && event.button !== 0) {
      return;
    }
    if (state.okGesture.active) {
      return;
    }
    state.okGesture.active = true;
    state.okGesture.pointerId = event.pointerId;
    state.okGesture.pointerType = event.pointerType || "mouse";
    state.okGesture.dragging = false;
    state.okGesture.longPress = false;
    state.okGesture.moved = false;
    state.okGesture.startX = event.clientX;
    state.okGesture.startY = event.clientY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    if (state.okGesture.pointerType === "touch") {
      ui.okButton.classList.add("is-confirming");
      setRemoteHint("轻点发送 OK；纵向滑动用于滚动页面，不会拖动电脑鼠标。");
      return;
    }
    event.preventDefault();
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
    if (!state.okGesture.active || event.pointerId !== state.okGesture.pointerId) {
      return;
    }
    const dx = event.clientX - state.okGesture.lastX;
    const dy = event.clientY - state.okGesture.lastY;
    state.okGesture.lastX = event.clientX;
    state.okGesture.lastY = event.clientY;
    if (state.okGesture.pointerType === "touch") {
      if (Math.hypot(event.clientX - state.okGesture.startX, event.clientY - state.okGesture.startY) >= TOUCH_POINTER_ACTIVATION_PX) {
        state.okGesture.moved = true;
        ui.okButton.classList.remove("is-confirming");
        setRemoteHint("正在滚动手机页面，OK 不会发送到电脑。");
      }
      return;
    }
    if (!state.okGesture.dragging && (Math.abs(event.clientX - state.okGesture.startX) > 10 || Math.abs(event.clientY - state.okGesture.startY) > 10)) {
      startOKDrag();
    }
    if (state.okGesture.dragging) {
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
    }
  });

  const finish = (event, shouldConfirm = true) => {
    if (!state.okGesture.active || event.pointerId !== state.okGesture.pointerId) {
      return;
    }
    window.clearTimeout(state.okGesture.holdTimer);
    state.okGesture.holdTimer = 0;
    if (state.okGesture.pointerType === "touch") {
      if (shouldConfirm && !state.okGesture.moved) {
        sendPointer({ type: "pointer.click", button: "left" });
        setRemoteHint("OK 确认已发送。");
      } else {
        setRemoteHint("OK 已取消，没有发送确认。");
      }
    } else if (state.okGesture.dragging) {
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
    state.okGesture.pointerId = null;
    state.okGesture.dragging = false;
    state.okGesture.longPress = false;
    state.okGesture.pointerType = "";
    state.okGesture.moved = false;
    ui.okButton.classList.remove("is-holding", "is-confirming");
  };

  ui.okButton.addEventListener("pointerup", (event) => finish(event, true));
  ui.okButton.addEventListener("pointercancel", (event) => finish(event, false));
  ui.okButton.addEventListener("lostpointercapture", (event) => finish(event, false));
  ui.okButton.addEventListener("pointerleave", (event) => {
    if (!ui.okButton.hasPointerCapture?.(event.pointerId)) {
      finish(event, false);
    }
  });
  ui.okButton.addEventListener("click", (event) => {
    event.preventDefault();
    if (event.detail === 0 && !state.okGesture.active && sendPointer({ type: "pointer.click", button: "left" })) {
      flashElement(ui.okButton);
      setRemoteHint("OK 确认已发送。");
    }
  });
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
  if (state.touch.dragActive) {
    resetTouchGesture();
  }
  if (event.touches.length >= 3) {
    if (state.threeFingerDrag && !state.dragLocked) {
      const average = averagePoint(event.touches);
      state.touch.mode = "drag";
      state.touch.dragActive = sendPointer({ type: "pointer.down", button: "left" }, true);
      state.touch.dragSource = "three";
      state.touch.lastAverageX = average.x;
      state.touch.lastAverageY = average.y;
      state.touch.moved = false;
      setTouchpadMode("drag", "三指拖动中");
      updateTouchpadCursor(average.x, average.y);
      syncDragState();
    } else {
      state.touch.mode = "idle";
      setTouchpadMode("idle", "三指手势已拦截");
    }
    event.preventDefault();
    return;
  }

  if (event.touches.length === 2) {
    const average = averagePoint(event.touches);
    const priorPointerMovement = state.touch.mode === "pointer" && (
      state.touch.moved ||
      state.touch.movementStarted ||
      state.touch.travelDistance >= TOUCH_POINTER_TRAVEL_PX
    );
    state.touch.mode = "scroll";
    state.touch.startAverageX = average.x;
    state.touch.startAverageY = average.y;
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    state.touch.moved = priorPointerMovement;
    state.touch.travelDistance = 0;
    state.touch.twoFingerSwipeTriggered = false;
    state.touch.twoFingerVerticalTriggered = false;
    state.touch.twoFingerTapEligible = !priorPointerMovement;
    setTouchpadMode("scroll", "双指滚动 · 左右滑切换");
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
  state.touch.startAt = Date.now();
  state.touch.lastX = touch.clientX;
  state.touch.lastY = touch.clientY;
  state.touch.moved = false;
  state.touch.travelDistance = 0;
  state.touch.movementStarted = false;
  state.touch.edge = detectEdge(touch.clientX, touch.clientY, rect);
  state.touch.edgeTriggered = false;
  state.touch.doubleTapHoldCandidate = isDoubleTapHoldCandidate(touch.clientX, touch.clientY) && !state.touch.edge;
  window.clearTimeout(state.touch.doubleTapHoldTimer);
  if (state.touch.doubleTapHoldCandidate) {
    state.touch.doubleTapHoldTimer = window.setTimeout(startDoubleTapDrag, TOUCH_DOUBLE_TAP_HOLD_MS);
  }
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
    const totalX = average.x - state.touch.startAverageX;
    const totalY = average.y - state.touch.startAverageY;
    const deltaX = average.x - state.touch.lastAverageX;
    const deltaY = state.touch.lastAverageY - average.y;
    state.touch.travelDistance += Math.hypot(deltaX, -deltaY);
    state.touch.lastAverageX = average.x;
    state.touch.lastAverageY = average.y;
    if (Math.hypot(totalX, totalY) >= TOUCH_POINTER_ACTIVATION_PX || state.touch.travelDistance >= TOUCH_POINTER_TRAVEL_PX) {
      state.touch.moved = true;
      state.touch.twoFingerTapEligible = false;
    }
    if (maybeTriggerTwoFingerSwipe(totalX, totalY, average)) {
      event.preventDefault();
      return;
    }
    if (maybeTriggerTwoFingerVerticalAction(totalX, totalY, average)) {
      event.preventDefault();
      return;
    }
    if (!state.touch.twoFingerSwipeTriggered && !state.touch.twoFingerVerticalTriggered && Math.abs(deltaY) > 0.35) {
      state.touch.moved = true;
      queuePointerScroll(deltaY * 18 * state.scrollSensitivity * (state.naturalScroll ? -1 : 1));
      updateTouchpadCursor(average.x, average.y);
    }
    event.preventDefault();
    return;
  }

  if (state.touch.mode === "scroll" && event.touches.length === 1) {
    state.touch.twoFingerTapEligible = false;
    state.touch.moved = true;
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
  state.touch.travelDistance += Math.hypot(dx, dy);

  const totalDX = touch.clientX - state.touch.startX;
  const totalDY = touch.clientY - state.touch.startY;
  const movedBeyondTapSlop =
    Math.hypot(totalDX, totalDY) >= TOUCH_POINTER_ACTIVATION_PX ||
    state.touch.travelDistance >= TOUCH_POINTER_TRAVEL_PX;
  if (movedBeyondTapSlop) {
    state.touch.moved = true;
  }

  if (state.touch.doubleTapHoldCandidate && movedBeyondTapSlop && !state.touch.dragActive) {
    startDoubleTapDrag();
  }
  if (state.touch.dragActive && state.touch.dragSource === "double") {
    if (dx !== 0 || dy !== 0) {
      queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
      updateTouchpadCursor(touch.clientX, touch.clientY);
    }
    event.preventDefault();
    return;
  }

  maybeTriggerEdgeGesture(touch.clientX, touch.clientY);
  updateTouchpadCursor(touch.clientX, touch.clientY);
  if (state.touch.edgeTriggered) {
    event.preventDefault();
    return;
  }

  if (!state.touch.movementStarted) {
    if (!movedBeyondTapSlop) {
      event.preventDefault();
      return;
    }
    state.touch.movementStarted = true;
    clearDoubleTapHold();
    setTouchpadMode("pointer", "正在移动指针");
    queuePointerMove(totalDX * state.sensitivity, totalDY * state.sensitivity);
  } else if (dx !== 0 || dy !== 0) {
    queuePointerMove(dx * state.sensitivity, dy * state.sensitivity);
  }
  event.preventDefault();
}

function handleTouchEnd(event) {
  if (state.touch.mode === "pointer" && event.changedTouches?.length) {
    const touch = event.changedTouches[0];
    const finalDX = touch.clientX - state.touch.lastX;
    const finalDY = touch.clientY - state.touch.lastY;
    state.touch.lastX = touch.clientX;
    state.touch.lastY = touch.clientY;
    state.touch.travelDistance += Math.hypot(finalDX, finalDY);
    if (Math.hypot(touch.clientX - state.touch.startX, touch.clientY - state.touch.startY) >= TOUCH_POINTER_ACTIVATION_PX || state.touch.travelDistance >= TOUCH_POINTER_TRAVEL_PX) {
      state.touch.moved = true;
      state.touch.movementStarted = true;
    }
  }
  const tapCandidate = isTouchTapCandidate();

  if (state.touch.mode === "drag" && state.touch.dragActive) {
    if (event.touches.length < 3) {
      releaseTouchDrag();
      resetTouchGesture();
      resetTouchpadVisual();
      syncDragState();
    }
    event.preventDefault();
    return;
  }

  if (state.touch.edgeTriggered) {
    finishPendingEdgeGesture();
    resetTouchGesture();
    resetTouchpadVisual();
    event.preventDefault();
    return;
  }

  if (state.touch.mode === "scroll" && event.touches.length > 0) {
    event.preventDefault();
    return;
  }

  if (!state.touch.moved && state.touch.twoFingerTapEligible && state.touch.mode === "scroll") {
    const x = state.touch.lastAverageX;
    const y = state.touch.lastAverageY;
    resetTouchGesture();
    resetTouchpadVisual();
    if (sendPointer({ type: "pointer.click", button: "right" })) {
      showTouchpadClickFeedback("右键已发送", x, y);
    }
    event.preventDefault();
    return;
  }

  resetTouchGesture();
  resetTouchpadVisual();
  if (tapCandidate) {
    triggerTap();
  }
  event.preventDefault();
}

function handleTouchCancel() {
  clearDoubleTapHold();
  clearPendingEdgeGesture();
  resetTouchGesture();
  resetTouchpadVisual();
  syncDragState();
}

function isDoubleTapHoldCandidate(x, y) {
  if (state.dragLocked || !state.tapToClick || !state.touch.lastTapAt) {
    return false;
  }
  if (Date.now() - state.touch.lastTapAt > TOUCH_DOUBLE_TAP_MS) {
    return false;
  }
  return Math.abs(x - state.touch.lastTapX) <= TOUCH_DOUBLE_TAP_SLOP_PX &&
    Math.abs(y - state.touch.lastTapY) <= TOUCH_DOUBLE_TAP_SLOP_PX;
}

function startDoubleTapDrag() {
  if (!state.touch.doubleTapHoldCandidate || state.touch.dragActive || state.touch.mode !== "pointer") {
    return;
  }
  window.clearTimeout(state.touch.doubleTapHoldTimer);
  if (!sendPointer({ type: "pointer.down", button: "left" }, true)) {
    return;
  }
  state.touch.mode = "drag";
  state.touch.dragActive = true;
  state.touch.dragSource = "double";
  state.touch.doubleTapHoldCandidate = false;
  state.touch.lastAverageX = state.touch.lastX;
  state.touch.lastAverageY = state.touch.lastY;
  state.touch.moved = true;
  setTouchpadMode("drag", "双击按住拖拽中");
  syncDragState();
  vibrate([10, 18, 10]);
}

function clearDoubleTapHold() {
  window.clearTimeout(state.touch.doubleTapHoldTimer);
  state.touch.doubleTapHoldTimer = 0;
  state.touch.doubleTapHoldCandidate = false;
}

function maybeTriggerTwoFingerSwipe(totalX, totalY, average) {
  if (state.touch.mode !== "scroll" || state.touch.twoFingerSwipeTriggered) {
    return false;
  }
  const absX = Math.abs(totalX);
  const absY = Math.abs(totalY);
  if (absX < TOUCH_TWO_FINGER_SWIPE_PX || absX < absY * TOUCH_TWO_FINGER_AXIS_RATIO) {
    return false;
  }
  const action = twoFingerSwipeAction(totalX);
  state.touch.twoFingerSwipeTriggered = true;
  state.touch.moved = true;
  setTouchpadMode("swipe", `已触发：${action.label}`);
  updateTouchpadCursor(average.x, average.y);
  void executeAction(action);
  vibrate([8, 18, 8]);
  return true;
}

function twoFingerSwipeAction(totalX) {
  const forward = totalX < 0;
  if (state.activeTab === "cast" && state.cast?.active) {
    return {
      type: "cast-control",
      action: forward ? "seek_forward" : "seek_back",
      label: forward ? "投屏快进 10 秒" : "投屏快退 10 秒",
    };
  }
  if (state.activeTab === "media") {
    return {
      type: "shortcut",
      action: forward ? "video_seek_forward" : "video_seek_back",
      label: forward ? "快进 10 秒" : "快退 10 秒",
    };
  }
  return {
    type: "shortcut",
    action: forward ? "browser_next_tab" : "browser_prev_tab",
    label: forward ? "下一标签" : "上一标签",
  };
}

function maybeTriggerTwoFingerVerticalAction(totalX, totalY, average) {
  if (state.touch.mode !== "scroll" || state.touch.twoFingerVerticalTriggered || state.touch.twoFingerSwipeTriggered) {
    return false;
  }
  const absX = Math.abs(totalX);
  const absY = Math.abs(totalY);
  if (absY < TOUCH_TWO_FINGER_VERTICAL_PX || absY < absX * TOUCH_TWO_FINGER_AXIS_RATIO) {
    return false;
  }
  const action = twoFingerVerticalAction(totalY);
  if (!action) {
    return false;
  }
  state.touch.twoFingerVerticalTriggered = true;
  state.touch.moved = true;
  setTouchpadMode("swipe", `已触发：${action.label}`);
  updateTouchpadCursor(average.x, average.y);
  void executeAction(action);
  vibrate([8, 18, 8]);
  return true;
}

function twoFingerVerticalAction(totalY) {
  const up = totalY < 0;
  if (state.activeTab === "cast" && state.cast?.active) {
    return {
      type: "cast-control",
      action: up ? "volume_up" : "volume_down",
      label: up ? "投屏音量 +" : "投屏音量 -",
    };
  }
  if (state.activeTab === "media") {
    return {
      type: "media",
      action: up ? "volume_up" : "volume_down",
      label: up ? "音量 +" : "音量 -",
    };
  }
  return null;
}

function triggerTap() {
  state.touch.lastTapAt = Date.now();
  state.touch.lastTapX = state.touch.lastX;
  state.touch.lastTapY = state.touch.lastY;
  if (sendPointer({ type: "pointer.click", button: "left" })) {
    showTouchpadClickFeedback("左键已发送", state.touch.lastTapX, state.touch.lastTapY);
  }
}

function isTouchTapCandidate() {
  if (state.touch.mode !== "pointer" || state.dragLocked || !state.tapToClick || state.touch.movementStarted) {
    return false;
  }
  const elapsed = Date.now() - state.touch.startAt;
  return elapsed <= TOUCH_TAP_MAX_MS &&
    state.touch.travelDistance < TOUCH_POINTER_TRAVEL_PX &&
    Math.hypot(state.touch.lastX - state.touch.startX, state.touch.lastY - state.touch.startY) < TOUCH_POINTER_ACTIVATION_PX;
}

function maybeTriggerEdgeGesture(currentX, currentY) {
  if (state.touch.edgeTriggered) {
    return;
  }

  const dx = currentX - state.touch.startX;
  const dy = currentY - state.touch.startY;
  let shortcut = "";
  let label = "";
  let localAction = null;

  if (state.touch.edge === "left" && dx > 72 && Math.abs(dx) > Math.abs(dy)) {
    shortcut = "browser_back";
    label = "后退";
  } else if (state.touch.edge === "right" && dx < -72 && Math.abs(dx) > Math.abs(dy)) {
    shortcut = "browser_forward";
    label = "前进";
  } else if (state.touch.edge === "top" && dy > 72 && Math.abs(dy) > Math.abs(dx)) {
    localAction = openQuickCommandSearch;
    label = "找功能";
  } else if (state.touch.edge === "bottom" && dy < -84 && Math.abs(dy) > Math.abs(dx)) {
    startBottomEdgeHoldGesture();
    return;
  }

  if (!shortcut && !localAction) {
    return;
  }

  state.touch.edgeTriggered = true;
  ui.touchpad.classList.add("edge-fired");
  setGestureHint(`已触发：${label}`);
  if (localAction) {
    localAction();
  } else {
    postAction({ type: "shortcut", action: shortcut });
  }
  showToast(label);
  vibrate([10, 30, 10]);
}

function startBottomEdgeHoldGesture() {
  state.touch.edgeTriggered = true;
  state.touch.edgePendingAction = "desktop";
  state.touch.edgeHoldFired = false;
  ui.touchpad.classList.add("edge-fired");
  setGestureHint("松手显示桌面 · 停顿切任务");
  window.clearTimeout(state.touch.edgeHoldTimer);
  state.touch.edgeHoldTimer = window.setTimeout(() => {
    if (state.touch.edgePendingAction !== "desktop") {
      return;
    }
    state.touch.edgePendingAction = "";
    state.touch.edgeHoldFired = true;
    postAction({ type: "shortcut", action: "alt_tab" });
    setGestureHint("已触发：切任务");
    showToast("切任务");
    vibrate([8, 18, 8]);
  }, TOUCH_EDGE_HOLD_MS);
}

function finishPendingEdgeGesture() {
  if (state.touch.edgePendingAction !== "desktop") {
    clearPendingEdgeGesture();
    return;
  }
  window.clearTimeout(state.touch.edgeHoldTimer);
  state.touch.edgeHoldTimer = 0;
  state.touch.edgePendingAction = "";
  if (state.touch.edgeHoldFired) {
    return;
  }
  postAction({ type: "shortcut", action: "desktop" });
  showToast("显示桌面");
  vibrate([10, 30, 10]);
}

function clearPendingEdgeGesture() {
  window.clearTimeout(state.touch.edgeHoldTimer);
  state.touch.edgeHoldTimer = 0;
  state.touch.edgePendingAction = "";
}

function handleMouseDown(event) {
  if (event.button !== 0) {
    return;
  }
  state.touch.mouseActive = true;
  state.touch.lastX = event.clientX;
  state.touch.lastY = event.clientY;
  state.touch.moved = false;
  setTouchpadMode("pointer", "拖动移动指针");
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
  const tapCandidate = !state.touch.moved && !state.dragLocked && state.tapToClick;
  const x = state.touch.lastX;
  const y = state.touch.lastY;
  state.touch.mouseActive = false;
  resetTouchpadVisual();
  if (tapCandidate && sendPointer({ type: "pointer.click", button: "left" }, true)) {
    showTouchpadClickFeedback("左键已发送", x, y);
  }
}

function setTouchpadMode(mode, hint) {
  ui.touchpad.classList.toggle("is-touching", mode === "pointer");
  ui.touchpad.classList.toggle("is-scrolling", mode === "scroll");
  ui.touchpad.classList.toggle("is-swiping", mode === "swipe");
  ui.touchpad.classList.toggle("is-dragging", mode === "drag");
  ui.touchpad.classList.toggle("edge-left-active", mode === "pointer" && state.touch.edge === "left");
  ui.touchpad.classList.toggle("edge-right-active", mode === "pointer" && state.touch.edge === "right");
  ui.touchpad.classList.toggle("edge-top-active", mode === "pointer" && state.touch.edge === "top");
  ui.touchpad.classList.toggle("edge-bottom-active", mode === "pointer" && state.touch.edge === "bottom");
  ui.touchpad.classList.remove("edge-fired");
  setGestureHint(hint);
}

function setGestureHint(message) {
  if (ui.gestureHint) {
    ui.gestureHint.textContent = message || "单指移动 · 双击按住拖动 · 双指滚动 / 横滑 · 三指拖动";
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

function showTouchpadClickFeedback(message, clientX = state.touch.lastX, clientY = state.touch.lastY) {
  if (!ui.touchpad) {
    return;
  }
  window.clearTimeout(state.touch.singleTapTimer);
  if (Number.isFinite(clientX) && Number.isFinite(clientY)) {
    updateTouchpadCursor(clientX, clientY);
  }
  ui.touchpad.classList.add("is-tap-feedback");
  setGestureHint(message);
  state.touch.singleTapTimer = window.setTimeout(() => {
    ui.touchpad.classList.remove("is-tap-feedback");
    ui.touchpadCursor?.classList.add("hidden");
    if (ui.gestureHint?.textContent === message) {
      setGestureHint("");
    }
  }, 520);
}

function resetTouchpadVisual() {
  ui.touchpad.classList.remove(
    "is-touching",
    "is-scrolling",
    "is-swiping",
    "is-dragging",
    "edge-left-active",
    "edge-right-active",
    "edge-top-active",
    "edge-bottom-active",
    "edge-fired",
  );
  ui.touchpadCursor?.classList.add("hidden");
  setGestureHint("");
}

function edgeHint(edge) {
  switch (edge) {
    case "left":
      return "左边缘：后退";
    case "right":
      return "右边缘：前进";
    case "top":
      return "顶部下滑：找功能";
    case "bottom":
      return "底部上滑：桌面；停顿切任务";
    default:
      return "单指移动 · 轻点左键 · 双击按住拖动";
  }
}

function resetTouchGesture(options = {}) {
  releaseTouchDrag(options.sendRelease !== false);
  clearPendingEdgeGesture();
  clearDoubleTapHold();
  state.touch.mode = "idle";
  state.touch.moved = false;
  state.touch.travelDistance = 0;
  state.touch.movementStarted = false;
  state.touch.startAt = 0;
  state.touch.edge = "";
  state.touch.edgeTriggered = false;
  state.touch.edgeHoldFired = false;
  state.touch.dragActive = false;
  state.touch.dragSource = "";
  state.touch.twoFingerSwipeTriggered = false;
  state.touch.twoFingerVerticalTriggered = false;
  state.touch.twoFingerTapEligible = false;
}

function releaseTouchDrag(sendRelease = true) {
  if (!state.touch.dragActive) {
    return false;
  }
  if (sendRelease) {
    sendPointer({ type: "pointer.up", button: "left" }, true);
  }
  state.touch.dragActive = false;
  state.touch.dragSource = "";
  syncDragState();
  return true;
}

function cancelPointerInteractions(options = {}) {
  const sendRelease = options.sendRelease !== false;
  const releaseLocked = options.releaseLocked === true;
  cancelConfirmHold();
  [...state.activeInteractionCancels].forEach((cancel) => cancel());
  state.activeInteractionCancels.clear();
  resetTouchGesture({ sendRelease });
  if (ui.touchpad) {
    resetTouchpadVisual();
  }

  window.clearTimeout(state.okGesture.holdTimer);
  state.okGesture.holdTimer = 0;
  if (state.okGesture.dragging && sendRelease) {
    sendPointer({ type: "pointer.up", button: "left" }, true);
  }
  state.okGesture.active = false;
  state.okGesture.pointerId = null;
  state.okGesture.dragging = false;
  state.okGesture.longPress = false;
  state.okGesture.pointerType = "";
  state.okGesture.moved = false;
  ui.okButton?.classList.remove("is-holding", "is-confirming");

  state.touch.mouseActive = false;
  if (state.pointerQueue.raf) {
    window.cancelAnimationFrame(state.pointerQueue.raf);
  }
  state.pointerQueue.dx = 0;
  state.pointerQueue.dy = 0;
  state.pointerQueue.scroll = 0;
  state.pointerQueue.raf = 0;

  if (releaseLocked && state.dragLocked) {
    if (sendRelease) {
      sendPointer({ type: "pointer.up", button: "left" }, true);
    }
    state.dragLocked = false;
  }
  if (ui.dragState && ui.dragToggleButton) {
    syncDragState();
  }
}

function detectEdge(x, y, rect) {
  if (window.matchMedia("(max-width: 760px), (pointer: coarse), (any-pointer: coarse)").matches || navigator.maxTouchPoints > 0) {
    return "";
  }
  if (x - rect.left < 28) return "left";
  if (rect.right - x < 28) return "right";
  if (y - rect.top < 34) return "top";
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
    ensureSocket();
    if (canPostPointerFallback(payload)) {
      void postPointerFallback(payload, quiet);
      return true;
    }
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

function canPostPointerFallback(payload) {
  return payload?.type === "pointer.click" || payload?.type === "pointer.double_click";
}

async function postPointerFallback(payload, quiet = false) {
  if (!state.token || !state.bootstrap?.paired || !state.bootstrap?.canControl) {
    if (!quiet) {
      showToast("当前设备尚未取得主控");
    }
    return false;
  }
  const action = payload.type === "pointer.double_click" ? "double_click" : "click";
  try {
    await request("/api/action", {
      method: "POST",
      auth: true,
      body: {
        type: "pointer",
        action,
        button: payload.button || "left",
      },
    });
    if (!quiet) {
      setConnectionState("主控通道重连中，点击已发送", "status-pending");
      vibrate(8);
    }
    return true;
  } catch (error) {
    if (!quiet) {
      showToast(error.message || "点击发送失败");
    }
    refreshBootstrap(true);
    return false;
  }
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
    ui.dragState.textContent = state.touch.dragSource === "double" ? "双击拖动中" : "三指拖动中";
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
    showToast(`TV Mode：${config.label || "已启动"}，已切到视频遥控`);
  } else if (config.type === "system" && config.confirm) {
    showToast("高风险动作已确认发送");
  } else {
    showToast(`${config.label || "动作"}已发送`);
  }
}

function vibrate(pattern) {
  if (state.hapticFeedback && navigator.vibrate) {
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

async function requestForm(path, { method = "POST", body, auth = true } = {}) {
  const headers = { Accept: "application/json" };
  if (auth && state.token) {
    headers["X-CAATV-Token"] = state.token;
  }

  const response = await fetch(path, {
    method,
    headers,
    body,
  });
  const contentType = response.headers.get("content-type") || "";
  const data = contentType.includes("application/json") ? await response.json() : {};
  if (!response.ok) {
    throw new Error(data.error || "请求失败");
  }
  return data;
}
