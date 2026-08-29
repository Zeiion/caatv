import { readFileSync, existsSync } from "node:fs";
import { resolve } from "node:path";
import { spawnSync } from "node:child_process";

const root = resolve(import.meta.dirname, "..");
const checks = [];

function file(path) {
  const absolute = resolve(root, path);
  if (!existsSync(absolute)) throw new Error(`missing ${path}`);
  return readFileSync(absolute, "utf8");
}

function includes(path, patterns) {
  const content = file(path);
  for (const pattern of patterns) {
    if (!content.includes(pattern)) {
      throw new Error(`${path} is missing ${JSON.stringify(pattern)}`);
    }
  }
  checks.push(`${path}: ${patterns.length} contract checks`);
}

includes("internal/app/mdns.go", [
  '"proto":  "caatv"',
  '"path":   "/remote"',
  '"api":    "/api/bootstrap"',
  '"ver":    "2"',
]);
includes("internal/app/app.go", [
  "type MediaGroupState struct",
  'case "media_group":',
  'case "pause_all":',
  'case "resume_paused":',
  'case "focus_session":',
  'case "duck_others":',
  'case "restore_ducked":',
  "AudioRestoreCount",
  "mediaGroupDuckedSnapshot",
  "mediaGroupState",
  "mediaGroupPausedSnapshot",
  "type AutomaticAction struct",
  "AutomaticActions",
  '"/api/playback/rules/session"',
  "browserActionOverridesPlaybackRule",
  "browserRuleOverrides",
]);

includes("internal/app/cast_browser_source.go", [
  "type BrowserRuleApplication struct",
  'json:"ruleApplication,omitempty"',
  'json:"playbackRuleOverridden,omitempty"',
  "sanitizeBrowserRuleApplication",
  "recordBrowserRuleApplication",
]);
includes("internal/app/playback_rules.go", [
  "handlePlaybackRuleSession",
  "browserPlaybackRuleOverrideActive",
  "browserPlaybackRuleOverrideTTL",
  "setBrowserPlaybackRuleOverride",
  "clearBrowserPlaybackRuleRuntimeState",
]);

includes("mobile/android/app/src/main/AndroidManifest.xml", [
  "android.permission.INTERNET",
  "android.permission.CHANGE_WIFI_MULTICAST_STATE",
  "android.permission.ACCESS_LOCAL_NETWORK",
  'android:usesCleartextTraffic="true"',
]);
includes("mobile/android/app/src/main/java/com/zeiion/caatv/mobile/ReceiverDiscovery.kt", [
  'SERVICE_TYPE = "_caatv._tcp."',
  "NsdManager.PROTOCOL_DNS_SD",
  "createMulticastLock",
  'attributes["id"]',
]);
includes("mobile/android/app/src/main/java/com/zeiion/caatv/mobile/MainActivity.kt", [
  'addJavascriptInterface(NativeBridge(), "CAATVNative")',
  "@JavascriptInterface",
  "reconnectLastReceiver()",
  "onShowFileChooser",
  "RippleDrawable",
  "minHeight = dp(48)",
]);

includes("mobile/ios/project.yml", [
  "NSLocalNetworkUsageDescription",
  "NSBonjourServices:",
  "- _caatv._tcp",
  "NSAllowsLocalNetworking: true",
]);
includes("mobile/ios/Sources/ReceiverDiscovery.swift", [
  'searchForServices(ofType: "_caatv._tcp."',
  "NetServiceBrowserDelegate",
  'values["id"]',
]);
includes("mobile/ios/Sources/ReceiverWebView.swift", [
  "window.CAATVNative.openDevicePicker",
  "caatvDevicePicker",
]);
includes("mobile/ios/Sources/ContentView.swift", [
  "NavigationStack",
  "Section(\"附近设备\")",
  ".frame(minHeight: 44)",
  ".accessibilityLabel",
]);
includes("ui/static/assets/remote-v2.js", [
  "window.CAATVNative?.openDevicePicker",
  "openNativePicker.call(window.CAATVNative)",
  "function iconSVG(name)",
  'aria-label="向上"',
  'data-action="display_mode_extend"',
  'data-action="browser_reopen_tab"',
  'class="remote-queue"',
  'foregroundWindow?.process',
  'currentPlayback?.window',
  'kind: "video"',
  'data-action-type="video"',
  'data-action="video_seek_forward"',
  'data-action="video_player_fullscreen"',
  'data-action="present_display"',
  'data-action-type="scene"',
  "mediaSessionId",
  'data-action-type="media_session"',
  "data-media-session-select",
  "播放来源",
  "function browserPlaybackSettingsHTML",
  'data-action="video_speed_up"',
  'data-action="video_captions_toggle"',
  'data-action="video_quality_menu"',
  "browserSourcePageId",
  'kind: "browser_player"',
  "data-browser-source-select",
  "function playbackRuleEditorHTML",
  "function playbackRuleSessionHTML",
  "resumePlaybackRuleForSession",
  'data-playback-rule-resume',
  "function playbackAutomaticActionsHTML",
  'aria-label="最近自动操作"',
  "recentAutomaticActionHint",
  'data-playback-rule-form',
  'autoFullscreen',
  "function sourceVolumeHTML",
  "function mediaSessionTimelineHTML",
  "function mediaGroupActionsHTML",
  "bootstrapSeq",
  "sequence !== state.bootstrapSeq",
  'data-action-type="media_group"',
  'data-action="pause_all"',
  'data-action="resume_paused"',
  'data-action="focus_session"',
  'data-action="duck_others"',
  'data-action="restore_ducked"',
  "audioRestoreCount",
  "session.canSeek",
  "data-media-session-position",
  'action: "set_position"',
  'data-source-volume="${session ? "media_session" : "browser"}"',
  'action: mediaSession ? "set_volume" : "video_set_volume"',
  "audioDevices().length > 1",
  'data-current-device-id=',
  'type: "audio_route"',
  'action: "set_audio_device"',
  "function applicationManagerHTML",
  'data-application-action="force_kill"',
  'type: "application"',
  "window.confirm(message)",
  'const WATCH_MODES = ["mouse", "controller", "other"]',
  "function setupWatchSwipe",
  'id="watchTouchpad"',
  'class="watch-dpad"',
  'class="watch-other-grid"',
  'const WATCH_ENABLED_KEY = "caatv.v2.watchEnabled"',
  "function setWatchEnabled",
  'id="watchModeToggle"',
  "localStorage.setItem(WATCH_ENABLED_KEY",
  "watch-mode-disabled",
  "data-watch-mode-disable",
  "function miniPlaybackModel",
  "function renderMiniPlayer",
  "data-mini-player-open",
  "function openMiniPlayer",
  "function renderPlaybackTimerControl",
  'type: "playback_timer"',
  'action: "schedule_end"',
  "data-playback-timer-minutes",
  "data-playback-timer-end",
  "data-playback-timer-cancel",
  "function resumePoint",
  "data-cast-position",
  "data-cast-start-time",
  "gestureMaxPointers === 2",
  'button: "right"',
  "function handleShakeLocate",
  'action: "locate"',
  "data-cast-value",
  "function queueActionsHTML",
  "function openQueueManager",
  "function manageCastQueue",
  'data-queue-action="first"',
  '"/api/cast/queue/move"',
  "function queueChangeHTML",
  "function undoCastQueueChange",
  'data-queue-undo=',
  '"/api/cast/queue/undo"',
  "function libraryItemActionsHTML",
  "function openLibraryItemMenu",
  "function manageLibraryItem",
  'data-library-item-action="queue_next"',
  "queuePosition",
  "dialog.showModal()",
]);
includes("ui/static/assets/remote-v2.css", [
  "--bg: #0b0b0c",
  "min-height: 44px",
  "border-top: 1px solid var(--border)",
  ".dpad .dpad-ok",
  ".remote-control-group",
  "-webkit-line-clamp: 2",
  ".audio-route-row",
  ".task-manager",
  ".task-actions button",
  ".watch-remote",
  "@media (max-width: 451px) and (max-height: 500px)",
  ".watch-mode-nav button",
  ".watch-exit-mode",
  "html.watch-mode-disabled .watch-remote",
  "html:not(.watch-mode-disabled) .watch-header",
  "min-width: 44px",
  ".media-group-actions",
  ".playback-automation",
  ".playback-rule-session",
  'button[aria-pressed="true"]',
  "@media (prefers-reduced-motion: reduce)",
  ".mini-player",
  ".mini-player-progress",
  ".remote-shell.has-mini-player",
  ".playback-timer-popover",
  ".playback-timer-presets",
  ".playback-timer-presets.supports-end",
  "--primary: #32d583",
  ".cast-timeline",
  ".native-player-actions",
  ".list-actions",
  ".queue-dialog",
  ".queue-sheet-actions",
  ".queue-primary-actions",
  ".queue-change",
  ".two-actions",
]);
includes("ui/static/index.html", [
  'id="watchRemote"',
  'data-watch-mode="mouse"',
  'data-watch-mode="controller"',
  'data-watch-mode="other"',
  'id="miniPlayer"',
  'id="playbackTimerButton"',
  'id="playbackTimerPopover"',
  'id="queueEndCastButton"',
  'remote-v2.css?v=70',
  'remote-v2.js?v=70',
]);
includes("ui/static/assets/desktop-v2.js", [
  "function foregroundVideoInfo",
  "function foregroundVideoHTML",
  "currentPlayback?.window",
  'data-desktop-action-type="video"',
  'data-desktop-action="video_seek_forward"',
  'data-desktop-action="video_player_fullscreen"',
  'data-desktop-action="video_helper_fullscreen"',
  'data-desktop-action="present_display"',
  'data-desktop-action-type="scene"',
  "function mediaSessionsHTML",
  'data-desktop-action-type="media_session"',
  "function desktopPlaybackSettingsHTML",
  'data-desktop-action="video_speed_up"',
  "function browserSourcesHTML",
  "state.data.browserSources",
  "function desktopPlaybackRuleEditorHTML",
  "function desktopPlaybackRuleSessionHTML",
  "resumeDesktopPlaybackRule",
  'data-desktop-playback-rule-resume',
  "function desktopPlaybackAutomaticActionsHTML",
  "desktopRecentAutomaticActionHint",
  'data-desktop-playback-rule-form',
  "function desktopSourceVolumeHTML",
  "function desktopMediaSessionTimelineHTML",
  "function desktopMediaGroupActionsHTML",
  "refreshSeq",
  "sequence !== state.refreshSeq",
  'data-desktop-action-type="media_group"',
  'data-desktop-action="focus_session"',
  'data-desktop-action="duck_others"',
  'data-desktop-action="restore_ducked"',
  "desktopCanDuckOtherMedia",
  "data-desktop-media-session-position",
  'desktopAction("media_session", "set_position"',
  'data-desktop-source-volume="${session ? "media_session" : "browser"}"',
  'session ? "set_volume" : "video_set_volume"',
  "desktopAudioDevices().length > 1",
  'data-current-device-id=',
  'type: "audio_route"',
  'action: "set_audio_device"',
  "function applicationsHTML",
  "function controlDesktopApplication",
  'data-desktop-application-action="force_kill"',
  "function desktopMiniPlaybackModel",
  "function renderDesktopMiniPlayer",
  "data-desktop-mini-open",
  "function renderDesktopPlaybackTimerControl",
  'type: "playback_timer"',
  'action: "schedule_end"',
  "data-desktop-playback-timer-minutes",
  "data-desktop-playback-timer-end",
  "function resumePoint",
  "data-desktop-cast-position",
  "data-cast-start-time",
  "desktop-native-actions",
  'data-desktop-action="video_seek"',
  "function desktopQueueActionsHTML",
  "function openDesktopQueueManager",
  "function manageDesktopQueue",
  'data-desktop-queue-action="first"',
  '"/api/cast/queue/move"',
  "function desktopQueueChangeHTML",
  "function undoDesktopQueueChange",
  'data-desktop-queue-undo=',
  '"/api/cast/queue/undo"',
  "function desktopLibraryActionsHTML",
  "function openDesktopLibraryMenu",
  "function manageDesktopLibraryItem",
  'data-desktop-library-action="queue_next"',
  "queuePosition",
  "dialog.showModal()",
]);
includes("ui/static/assets/host.js", [
  "function presentHostForegroundOnDisplay",
  'type: "scene", action: "present_display", targetId',
  'present.textContent = "移屏播放"',
  "function renderHostMediaSessions",
  'type: "media_session", targetId: session.id, action, value',
  "function createHostMediaSessionVolume",
  "function createHostMediaSessionTimeline",
  "function controlHostMediaGroup",
  "hostCanDuckOtherMedia",
  'controlHostMediaGroup("duck_others"',
  'controlHostMediaGroup("restore_ducked"',
  "hostRefreshSequence",
  "sequence !== hostRefreshSequence",
  'type: "media_group"',
  'controlHostMediaSession(session, "set_position"',
  "function createHostBrowserSourceItem",
  'body: { type: "video", action, targetId: source.pageId, value }',
  "function createHostBrowserVolume",
  "data.browserSources?.length",
  "function createHostPlaybackRuleForm",
  "function createHostPlaybackRuleSession",
  "resumeHostPlaybackRule",
  "function createHostPlaybackAutomaticActions",
  "hostRecentAutomaticActionHint",
  '"/api/playback/rules"',
  "function renderHostAudioRouting",
  "function createHostAudioRoutingItem",
  'type: "audio_route"',
  "devices.length <= 1",
  "function renderHostApplications",
  "function controlHostApplication",
  'action === "force_kill"',
  'queue.textContent = "接着播"',
  'queueEnd.textContent = "队尾"',
  'actions.className = "device-actions file-card-actions"',
  "queuePosition",
  "function renderHostQueueChange",
  "function undoHostQueueChange",
  '"/api/cast/queue/undo"',
]);
includes("ui/static/assets/desktop-v2.css", [
  "--bg: #0b0b0c",
  "--primary: #32d583",
  ".desktop-video-card",
  ".desktop-audio-route-row",
  ".desktop-task-row",
  ".desktop-task-actions button",
  ".desktop-media-group-actions",
  ".desktop-rule-session",
  'button[aria-pressed="true"]',
  ".desktop-mini-player",
  ".desktop-mini-progress",
  ".playback-timer-popover",
  ".playback-timer-presets",
  ".playback-timer-presets.supports-end",
  "@media (prefers-reduced-motion: reduce)",
  ".desktop-cast-timeline",
  ".desktop-native-actions",
  ".list-actions",
  ".queue-dialog",
  ".queue-sheet-actions",
  ".queue-primary-actions",
  ".queue-change",
]);
includes("ui/static/desktop.html", [
  'id="desktopMiniPlayer"',
  'id="desktopPlaybackTimerButton"',
  'id="desktopPlaybackTimerPopover"',
  'data-view="settings" aria-label="设置"',
  'desktop-v2.css?v=70',
  'desktop-v2.js?v=70',
  'content="#0b0b0c"',
]);
includes("ui/static/host.html", [
  'id="hostMediaGroupActions"',
  'id="hostMediaPauseAllButton"',
  'id="hostMediaResumeButton"',
  'id="hostMediaAudioRestoreButton"',
  'id="hostQueueChange"',
  'id="hostQueueUndoButton"',
]);
includes("ui/static/assets/app.tailwind.css", [
  ".host-media-session-actions .action-button",
  ".display-head-actions.host-media-group-actions .action-button",
  '.action-button[aria-pressed="true"]',
  ".host-playback-automation",
  ".host-playback-rule-session",
  ".file-card-actions .action-button",
  ".host-queue-change",
  "@apply min-h-11",
]);
includes("ui/static/assets/cast-helper.js", [
  "const pageID = stablePageID()",
  "captionsAvailable: captions.available",
  "qualityAvailable: quality.available",
  'case "captions_toggle"',
  "command.pageId",
  "function applyPlaybackRule",
  "data?.playbackRule",
  "pendingRuleApplication",
  "ruleApplication: reportedRuleApplication",
  'case "set_volume"',
]);
includes("ui/static/sw.js", [
  'caatv-shell-v70',
  'remote-v2.css?v=70',
  'remote-v2.js?v=70',
  'app.css?v=70',
  'host.js?v=70',
  'desktop-v2.css?v=70',
  'desktop-v2.js?v=70',
]);
includes("ui/static/manifest.webmanifest", [
  '"background_color": "#0b0b0c"',
  '"theme_color": "#0b0b0c"',
]);

const syntax = spawnSync(
  process.execPath,
  ["--check", resolve(root, "ui/static/assets/remote-v2.js")],
  { encoding: "utf8" },
);
if (syntax.status !== 0) {
  throw new Error(syntax.stderr || syntax.stdout || "remote-v2.js syntax check failed");
}
checks.push("remote-v2.js: node --check");

const desktopSyntax = spawnSync(
  process.execPath,
  ["--check", resolve(root, "ui/static/assets/desktop-v2.js")],
  { encoding: "utf8" },
);
if (desktopSyntax.status !== 0) {
  throw new Error(desktopSyntax.stderr || desktopSyntax.stdout || "desktop-v2.js syntax check failed");
}
checks.push("desktop-v2.js: node --check");

const hostSyntax = spawnSync(
  process.execPath,
  ["--check", resolve(root, "ui/static/assets/host.js")],
  { encoding: "utf8" },
);
if (hostSyntax.status !== 0) {
  throw new Error(hostSyntax.stderr || hostSyntax.stdout || "host.js syntax check failed");
}
checks.push("host.js: node --check");

for (const check of checks) console.log("PASS", check);
console.log(`Mobile contract verification passed (${checks.length} groups).`);
