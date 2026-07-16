const castUI = {};
let castStatus = null;
let castLastID = "";
let castLastURL = "";
let castLastMode = "";
let castLastContentType = "";
let castLastCommandSeq = 0;
let castLastReportAt = 0;
let castLastEventKey = "";
let castEventsPrimed = false;
let castOsdTimer = 0;
let castOsdVolume = 50;
let castOsdMuted = false;
let castMediaRetry = 0;
let castMediaRetryTimer = 0;
let castResumeTarget = 0;
let castAdaptivePlayer = null;
let castAdaptiveKind = "";
let castAdaptiveGeneration = 0;
let castMediaTeardown = false;
let castSoundProgressGuardTimer = 0;
let castSoundProgressGuardGeneration = -1;
let castMediaProgressGeneration = -1;
let castMediaProgressID = "";
let castMediaProgressURL = "";
let castMediaProgressLastTime = Number.NaN;
let castMediaProgressSeconds = 0;
let castMediaProgressSamples = 0;
let castMediaHealthyGeneration = -1;
let castGateActive = false;
let castSoundBlocked = false;
let castMediaStalled = false;
let castMediaStalledAt = Number.NaN;
let castMediaTimelineFrozen = false;
let castTimelineWatchGeneration = -1;
let castTimelineWatchID = "";
let castTimelineWatchURL = "";
let castTimelineWatchLastTime = Number.NaN;
let castTimelineWatchLastProgressAt = 0;
const CAST_RECEIVER_HEARTBEAT_MS = 5000;
const CAST_MEDIA_MAX_RETRY = 3;
const CAST_MEDIA_HEALTHY_PROGRESS_SECONDS = 1;
const CAST_MEDIA_HEALTHY_PROGRESS_SAMPLES = 2;
const CAST_SOUND_PROGRESS_GUARD_MS = 1800;
const CAST_SOUND_PROGRESS_MIN_SECONDS = 0.15;
const CAST_TIMELINE_WATCH_INTERVAL_MS = 5000;
const CAST_TIMELINE_FREEZE_MS = 35 * 1000;
const CAST_TIMELINE_MIN_PROGRESS_SECONDS = 0.05;
const CAST_RECEIVER_KIND = new URL(window.location.href).searchParams.get("receiver") === "tauri" ? "tauri" : "browser";
const CAST_LAUNCH_ID = new URL(window.location.href).searchParams.get("caatvCast") || "";
const CAST_PRESENTATION_SEQ = Number.parseInt(new URL(window.location.href).searchParams.get("caatvPresentationSeq") || "0", 10) || 0;
const CAST_RECEIVER_ELIGIBLE = CAST_RECEIVER_KIND === "tauri" || Boolean(CAST_LAUNCH_ID);
const CAST_CONTENT_PROBE_TYPE = "caatv:cast-content-probe:v1";
const CAST_CONTENT_READY_TYPE = "caatv:cast-content-ready:v1";
let castWindowCloseRequested = false;

document.addEventListener("DOMContentLoaded", () => {
  castUI.osd = document.getElementById("castOsd");
  castUI.osdTitle = document.getElementById("castOsdTitle");
  castUI.osdMeta = document.getElementById("castOsdMeta");
  castUI.osdMeter = document.getElementById("castOsdMeter");
  castUI.osdMeterFill = document.getElementById("castOsdMeterFill");
  castUI.idle = document.getElementById("castIdle");
  castUI.stage = document.getElementById("castStage");
  castUI.video = document.getElementById("castVideo");
  castUI.frame = document.getElementById("castFrame");
  castUI.externalPanel = document.getElementById("castExternalPanel");
  castUI.externalOpenButton = document.getElementById("castExternalOpenButton");
  castUI.title = document.getElementById("castTitle");
  castUI.source = document.getElementById("castSource");
  castUI.openLink = document.getElementById("castOpenLink");
  castUI.playButton = document.getElementById("castPlayButton");
  castUI.fullscreenButton = document.getElementById("castFullscreenButton");
  castUI.stopButton = document.getElementById("castStopButton");
  castUI.gate = document.getElementById("castGate");
  castUI.gateButton = document.getElementById("castGateButton");
  castUI.gateIcon = document.getElementById("castGateIcon");
  castUI.gateLabel = document.getElementById("castGateLabel");
  castUI.gateHint = document.getElementById("castGateHint");

  castUI.playButton.addEventListener("click", () => sendCastControl("play_pause"));
  castUI.fullscreenButton.addEventListener("click", () => sendCastControl("fullscreen"));
  castUI.stopButton.addEventListener("click", stopCast);
  castUI.externalOpenButton?.addEventListener("click", () => sendCastControl("open_external"));
  bindCastGate();
  bindReceiverStateEvents();
  bindTauriContentProbe();
  reportReceiverPresence();
  refreshCastStatus();
  refreshCastEvents();
  window.setInterval(refreshCastStatus, 900);
  window.setInterval(refreshCastEvents, 1200);
  window.setInterval(reportReceiverHeartbeat, CAST_RECEIVER_HEARTBEAT_MS);
  window.setInterval(observeCastMediaTimeline, CAST_TIMELINE_WATCH_INTERVAL_MS);
  window.addEventListener("pagehide", reportReceiverClosing);
  window.addEventListener("beforeunload", reportReceiverClosing);
});

function bindTauriContentProbe() {
  if (CAST_RECEIVER_KIND !== "tauri") {
    return;
  }
  window.addEventListener("message", handleTauriContentProbe);
}

async function handleTauriContentProbe(event) {
  if (CAST_RECEIVER_KIND !== "tauri" || event?.source !== window.parent || event?.data?.type !== CAST_CONTENT_PROBE_TYPE) {
    return;
  }
  const requestedID = String(event.data.castId || "").trim();
  const requestedSeq = Number(event.data.presentationSeq || 0);
  const probeID = String(event.data.probeId || "").trim().slice(0, 160);
  if (!requestedID || !probeID || requestedID !== CAST_LAUNCH_ID || requestedSeq <= 0 || requestedSeq !== CAST_PRESENTATION_SEQ) {
    return;
  }
  try {
    const response = await fetch("/api/cast/status", {
      cache: "no-store",
      headers: { Accept: "application/json" },
    });
    if (!response.ok) {
      return;
    }
    const status = await response.json();
    if (!status?.active || String(status.mode || "").toLowerCase() === "page" || status.presentationStatus !== "pending") {
      return;
    }
    if (String(status.id || "") !== requestedID || Number(status.presentationSeq || 0) !== requestedSeq) {
      return;
    }
    const heartbeatResponse = await fetch("/api/cast/receiver", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({
        id: requestedID,
        receiverKind: "tauri",
        presentationSeq: requestedSeq,
        status: "loading",
        contentReadyHeartbeat: true,
      }),
    });
    if (!heartbeatResponse.ok) {
      return;
    }
    const heartbeatStatus = await heartbeatResponse.json();
    if (!heartbeatStatus?.active || String(heartbeatStatus.mode || "").toLowerCase() === "page" || heartbeatStatus.presentationStatus !== "pending") {
      return;
    }
    if (String(heartbeatStatus.id || "") !== requestedID || Number(heartbeatStatus.presentationSeq || 0) !== requestedSeq) {
      return;
    }
    const replyOrigin = event.origin && event.origin !== "null" ? event.origin : "*";
    event.source.postMessage({
      type: CAST_CONTENT_READY_TYPE,
      castId: heartbeatStatus.id,
      presentationSeq: requestedSeq,
      probeId: probeID,
      heartbeat: true,
    }, replyOrigin);
  } catch {
    // A failed status read cannot prove that this iframe belongs to the pending cast.
  }
}

function bindReceiverStateEvents() {
  const video = castUI.video;
  video.addEventListener("loadedmetadata", () => {
    applyCastResume();
    reportReceiverState(currentReceiverStatus(), true);
  });
  video.addEventListener("durationchange", () => reportReceiverState(currentReceiverStatus(), true));
  video.addEventListener("canplay", () => {
    reportReceiverState(currentReceiverStatus(), true);
  });
  video.addEventListener("play", () => {
    reportReceiverState(currentReceiverStatus(), true);
  });
  video.addEventListener("pause", () => {
    castMediaStalled = false;
    castMediaStalledAt = Number.NaN;
    clearCastSoundProgressGuard();
    resetCastMediaProgressWindow();
    resetCastMediaTimelineWatchdog();
    reportReceiverState(video.ended ? "ended" : "paused", true);
  });
  video.addEventListener("ended", () => {
    resetCastMediaTimelineWatchdog();
    reportReceiverState("ended", true);
  });
  video.addEventListener("waiting", () => {
    castMediaStalled = true;
    castMediaStalledAt = Number(video.currentTime);
    clearCastSoundProgressGuard();
    resetCastMediaProgressWindow();
    resetCastMediaTimelineWatchdog();
    reportReceiverState("loading", true);
  });
  video.addEventListener("stalled", () => {
    castMediaStalled = true;
    castMediaStalledAt = Number(video.currentTime);
    clearCastSoundProgressGuard();
    resetCastMediaProgressWindow();
    resetCastMediaTimelineWatchdog();
    reportReceiverState("loading", true);
  });
  video.addEventListener("seeking", () => {
    clearCastSoundProgressGuard();
    resetCastMediaProgressWindow();
    resetCastMediaTimelineWatchdog();
  });
  video.addEventListener("timeupdate", () => {
    const currentTime = Number(video.currentTime);
    if (castMediaStalled && Number.isFinite(currentTime) &&
        (!Number.isFinite(castMediaStalledAt) || currentTime - castMediaStalledAt > 0.05)) {
      castMediaStalled = false;
      castMediaStalledAt = Number.NaN;
    }
    observeCastMediaProgress();
    observeCastMediaTimeline();
    reportReceiverState(currentReceiverStatus());
  });
  video.addEventListener("volumechange", () => syncCastVideoVolumeState(video));
  video.addEventListener("error", handleCastMediaError);
}

async function refreshCastStatus() {
  try {
    const response = await fetch("/api/cast/status", { headers: { Accept: "application/json" } });
    if (!response.ok) {
      return;
    }
    const status = await response.json();
    renderCastStatus(status);
  } catch {
    // keep the current screen; the desktop shell may still be starting
  }
}

async function refreshCastEvents() {
  try {
    const response = await fetch("/api/events", { headers: { Accept: "application/json" } });
    if (!response.ok) {
      return;
    }
    const payload = await response.json();
    handleCastOsdEvents(payload.events || []);
  } catch {
    // OSD is best effort; playback should continue even if events are unavailable
  }
}

function handleCastOsdEvents(events) {
  const latest = events[0];
  if (!latest) {
    return;
  }
  const key = eventKey(latest);
  if (!castEventsPrimed) {
    castEventsPrimed = true;
    castLastEventKey = key;
    return;
  }
  if (key && key !== castLastEventKey) {
    castLastEventKey = key;
    showCastOsd(latest.message, formatCastTime(latest.at), castOsdDescriptor(latest.message));
  }
}

function showCastOsd(message, meta, descriptor = null) {
  if (!castUI.osd) {
    return;
  }
  castUI.osdTitle.textContent = descriptor?.title || compactOsdMessage(message);
  castUI.osdMeta.textContent = descriptor?.meta || meta || "刚刚";
  renderCastOsdMeter(descriptor);
  castUI.osd.classList.remove("hidden");
  castUI.osd.classList.add("is-visible");
  window.clearTimeout(castOsdTimer);
  castOsdTimer = window.setTimeout(() => {
    castUI.osd.classList.remove("is-visible");
    castUI.osd.classList.add("hidden");
  }, 3400);
}

function renderCastOsdMeter(descriptor) {
  if (!castUI.osdMeter || !castUI.osdMeterFill) {
    return;
  }
  const hasMeter = Number.isFinite(descriptor?.percent);
  castUI.osd.classList.toggle("has-meter", hasMeter);
  castUI.osd.classList.toggle("is-muted", descriptor?.tone === "muted");
  castUI.osd.classList.toggle("is-progress", descriptor?.tone === "progress");
  castUI.osdMeter.classList.toggle("hidden", !hasMeter);
  if (hasMeter) {
    castUI.osdMeterFill.style.setProperty("--osd-meter", `${Math.max(0, Math.min(100, descriptor.percent))}%`);
  }
}

function castOsdDescriptor(message) {
  const text = String(message || "");
  if (text.includes("媒体控制 volume_up") || text.includes("投屏控制：volume_up")) {
    const local = castVideoVolumeDescriptor("音量 +");
    if (local) {
      return local;
    }
    castOsdMuted = false;
    castOsdVolume = Math.min(100, castOsdVolume + 8);
    return { title: "音量 +", meta: `${castOsdVolume}%`, percent: castOsdVolume };
  }
  if (text.includes("媒体控制 volume_down") || text.includes("投屏控制：volume_down")) {
    const local = castVideoVolumeDescriptor("音量 -");
    if (local) {
      return local;
    }
    castOsdMuted = false;
    castOsdVolume = Math.max(0, castOsdVolume - 8);
    return { title: "音量 -", meta: `${castOsdVolume}%`, percent: castOsdVolume };
  }
  if (text.includes("媒体控制 mute") || text.includes("投屏控制：mute")) {
    const local = castVideoVolumeDescriptor(castUI.video?.muted ? "静音" : "取消静音");
    if (local) {
      return local;
    }
    castOsdMuted = !castOsdMuted;
    return { title: castOsdMuted ? "静音" : "取消静音", meta: castOsdMuted ? "Muted" : `${castOsdVolume}%`, percent: castOsdMuted ? 0 : castOsdVolume, tone: castOsdMuted ? "muted" : "" };
  }
  if (text.includes("媒体控制 play_pause") || text.includes("投屏控制：play_pause")) {
    return castProgressDescriptor("播放 / 暂停");
  }
  if (text.includes("投屏控制：pause")) {
    return castProgressDescriptor("暂停");
  }
  if (text.includes("投屏控制：resume")) {
    return castProgressDescriptor("播放");
  }
  if (text.includes("投屏控制：seek_forward")) {
    return castProgressDescriptor("快进 10 秒");
  }
  if (text.includes("投屏控制：seek_back")) {
    return castProgressDescriptor("快退 10 秒");
  }
  if (text.includes("投屏控制：seek")) {
    return castProgressDescriptor("进度跳转");
  }
  if (text.includes("投屏控制：fullscreen") || text.includes("browser_fullscreen")) {
    return { title: "全屏", meta: "Display" };
  }
  return null;
}

function castProgressDescriptor(title) {
  const duration = Number(castStatus?.durationSeconds || 0);
  const position = Number(castStatus?.positionSeconds || 0);
  if (!Number.isFinite(duration) || duration <= 0) {
    return { title, meta: "Cast" };
  }
  const percent = Math.max(0, Math.min(100, (position / duration) * 100));
  return { title, meta: `${formatDuration(position)} / ${formatDuration(duration)}`, percent, tone: "progress" };
}

function compactOsdMessage(message) {
  const text = String(message || "状态已更新").replace(/^动作执行：/, "").replace(/^桌面动作执行：/, "");
  return text.length > 52 ? `${text.slice(0, 52)}...` : text;
}

function eventKey(event) {
  return `${event?.at || ""}|${event?.message || ""}`;
}

function formatCastTime(value) {
  if (!value) {
    return "刚刚";
  }
  try {
    return new Date(value).toLocaleTimeString("zh-CN", { hour12: false });
  } catch {
    return "刚刚";
  }
}

function formatDuration(seconds) {
  const safe = Math.max(0, Math.floor(Number(seconds) || 0));
  const minutes = Math.floor(safe / 60);
  const rest = safe % 60;
  return `${minutes}:${String(rest).padStart(2, "0")}`;
}

function renderCastStatus(status) {
  castStatus = status;
  if (status.active && !castReceiverOwns(status)) {
    renderPassiveReceiver();
    return;
  }
  if (!status.active) {
    castUI.idle.classList.remove("hidden");
    castUI.stage.classList.add("hidden");
    destroyCastMediaEngine();
    castUI.frame.removeAttribute("src");
    castLastID = "";
    castLastURL = "";
    castLastMode = "";
    castLastContentType = "";
    castLastReportAt = 0;
    castUI.externalPanel?.classList.add("hidden");
    window.clearTimeout(castMediaRetryTimer);
    castMediaRetry = 0;
    castResumeTarget = 0;
    castSoundBlocked = false;
    castMediaStalled = false;
    castMediaStalledAt = Number.NaN;
    hideCastGate();
    closeDedicatedReceiverWindow();
    return;
  }

  castUI.idle.classList.add("hidden");
  castUI.stage.classList.remove("hidden");
  castUI.title.textContent = status.title || "未命名投屏";
  castUI.source.textContent = `${status.source || "CAATV Cast"} · ${status.mode || "page"}`;
  castUI.openLink.href = status.url;

  const nextContentType = normalizeCastMediaContentType(status.contentType, status.url);
  if (status.id !== castLastID || status.url !== castLastURL || status.mode !== castLastMode || nextContentType !== castLastContentType) {
    loadCastTarget(status);
  }
  if (status.commandSeq > castLastCommandSeq) {
    applyCastCommand(status);
    castLastCommandSeq = status.commandSeq;
  }
}

function loadCastTarget(status) {
  castLastID = status.id || "";
  castLastURL = status.url;
  castLastMode = status.mode;
  castLastContentType = normalizeCastMediaContentType(status.contentType, status.url);
  const isMedia = status.mode === "media";
  castUI.video.classList.toggle("hidden", !isMedia);
  castUI.frame.classList.toggle("hidden", isMedia);
  castUI.externalPanel?.classList.add("hidden");

  if (isMedia) {
    castUI.frame.removeAttribute("src");
    window.clearTimeout(castMediaRetryTimer);
    castMediaRetryTimer = 0;
    castMediaRetry = 0;
    // Resume where the session left off (e.g. after a receiver relaunch/crash);
    // a brand-new cast reports position 0 so it simply starts from the top.
    castResumeTarget = Number(status.positionSeconds) || 0;
    // Try sound-on for every new media so the computer auto-plays with audio
    // whenever the browser allows it (e.g. launched with the autoplay flag).
    destroyCastMediaEngine();
    castSoundBlocked = false;
    castMediaStalled = false;
    castMediaStalledAt = Number.NaN;
    castUI.video.muted = false;
    syncCastVideoVolumeState(castUI.video);
    reportReceiverState("loading", true);
    loadCastMediaSource(status);
  } else {
    destroyCastMediaEngine();
    hideCastGate();
    castUI.frame.removeAttribute("src");
    castUI.frame.classList.add("hidden");
    castUI.externalPanel?.classList.remove("hidden");
    reportReceiverState("loaded", true);
    closeDedicatedReceiverWindow();
  }
}

function normalizeCastMediaContentType(value, rawURL = "") {
  let contentType = String(value || "").split(";", 1)[0].trim().toLowerCase();
  if (["application/x-mpegurl", "audio/mpegurl", "audio/x-mpegurl", "video/mpegurl", "video/x-mpegurl"].includes(contentType)) {
    contentType = "application/vnd.apple.mpegurl";
  } else if (contentType === "video/vnd.mpeg.dash.mpd") {
    contentType = "application/dash+xml";
  }
  let pathname = "";
  try {
    pathname = new URL(String(rawURL || ""), window.location.href).pathname.toLowerCase();
  } catch {
    pathname = String(rawURL || "").toLowerCase();
  }
  if (pathname.endsWith(".m3u8")) {
    return "application/vnd.apple.mpegurl";
  }
  if (pathname.endsWith(".mpd")) {
    return "application/dash+xml";
  }
  return contentType;
}

function castMediaEngineKind(status) {
  const contentType = normalizeCastMediaContentType(status?.contentType, status?.url);
  if (contentType === "application/vnd.apple.mpegurl") {
    return "hls";
  }
  if (contentType === "application/dash+xml") {
    return "dash";
  }
  return "native";
}

function loadCastMediaSource(status) {
  const video = castUI.video;
  const kind = castMediaEngineKind(status);
  const generation = castAdaptiveGeneration;

  if (kind === "hls") {
    const nativeHLS = video.canPlayType?.("application/vnd.apple.mpegurl") || video.canPlayType?.("application/x-mpegURL");
    if (nativeHLS) {
      loadNativeCastMedia(status.url);
      return;
    }
    if (!window.Hls?.isSupported?.()) {
      failCastMedia("当前接收器不支持 HLS 播放，请更新 Edge、Chrome 或 WebView2");
      return;
    }
    const player = new window.Hls({
      enableWorker: true,
      backBufferLength: 90,
    });
    castAdaptivePlayer = player;
    castAdaptiveKind = "hls";
    player.on(window.Hls.Events.MEDIA_ATTACHED, () => {
      if (!isCurrentCastMediaPlayer(player, generation, status)) {
        return;
      }
      player.loadSource(status.url);
    });
    player.on(window.Hls.Events.MANIFEST_PARSED, () => {
      if (!isCurrentCastMediaPlayer(player, generation, status)) {
        return;
      }
      applyCastResume();
      playCastVideo();
    });
    player.on(window.Hls.Events.ERROR, (_event, data) => {
      if (!data?.fatal || !isCurrentCastMediaPlayer(player, generation, status)) {
        return;
      }
      scheduleCastMediaRetry(castAdaptiveErrorMessage("HLS", data));
    });
    player.attachMedia(video);
    return;
  }

  if (kind === "dash") {
    if (!window.MediaSource || !window.dashjs?.MediaPlayer) {
      failCastMedia("当前接收器不支持 DASH 播放，请更新 Edge、Chrome 或 WebView2");
      return;
    }
    const player = window.dashjs.MediaPlayer().create();
    castAdaptivePlayer = player;
    castAdaptiveKind = "dash";
    const events = window.dashjs.MediaPlayer.events || {};
    const readyEvent = events.PLAYBACK_METADATA_LOADED || events.STREAM_INITIALIZED;
    if (readyEvent) {
      player.on(readyEvent, () => {
        if (!isCurrentCastMediaPlayer(player, generation, status)) {
          return;
        }
        applyCastResume();
        playCastVideo();
      });
    }
    if (events.ERROR) {
      player.on(events.ERROR, (data) => {
        if (!isCurrentCastMediaPlayer(player, generation, status)) {
          return;
        }
        scheduleCastMediaRetry(castAdaptiveErrorMessage("DASH", data));
      });
    }
    player.initialize(video, status.url, false);
    if (!readyEvent) {
      playCastVideo();
    }
    return;
  }

  loadNativeCastMedia(status.url);
}

function loadNativeCastMedia(url) {
  castAdaptiveKind = "native";
  castUI.video.src = url;
  castUI.video.load?.();
  playCastVideo();
}

function destroyCastMediaEngine() {
  window.clearTimeout(castMediaRetryTimer);
  castMediaRetryTimer = 0;
  clearCastSoundProgressGuard();
  castAdaptiveGeneration += 1;
  castSoundProgressGuardGeneration = -1;
  clearCastMediaProgressObservation();
  const player = castAdaptivePlayer;
  const kind = castAdaptiveKind;
  castAdaptivePlayer = null;
  castAdaptiveKind = "";
  castMediaTeardown = true;
  if (player) {
    try {
      if (kind === "hls") {
        player.destroy?.();
      } else if (kind === "dash") {
        player.reset?.();
      }
    } catch {
      // The player may already have torn itself down after a fatal error.
    }
  }
  const video = castUI.video;
  if (video) {
    video.pause();
    video.removeAttribute("src");
    video.load?.();
  }
  castMediaTeardown = false;
}

function isCurrentCastMediaPlayer(player, generation, status) {
  return castAdaptivePlayer === player &&
    castAdaptiveGeneration === generation &&
    castStatus?.active &&
    castStatus.id === status?.id &&
    castStatus.url === status?.url &&
    castReceiverOwns(castStatus);
}

function castAdaptiveErrorMessage(label, data) {
  const detail = data?.details || data?.error?.message || data?.event?.message || data?.message || "媒体流加载失败";
  return `${label} ${detail}`.slice(0, 180);
}

function failCastMedia(message) {
  window.clearTimeout(castMediaRetryTimer);
  castMediaRetryTimer = 0;
  destroyCastMediaEngine();
  showCastOsd(message, "接收器不支持此媒体");
  reportReceiverState("error", true, message);
}

function markCastMediaHealthy(target) {
  if (!target || !castStatus?.active || castStatus.mode !== "media" ||
      castStatus.id !== target.id || castStatus.url !== target.url ||
      castAdaptiveGeneration !== target.generation || !castReceiverOwns(castStatus)) {
    return;
  }
  castMediaRetry = 0;
  window.clearTimeout(castMediaRetryTimer);
  castMediaRetryTimer = 0;
  castMediaHealthyGeneration = target.generation;
  resetCastMediaProgressWindow();
}

function observeCastMediaProgress() {
  const video = castUI.video;
  if (!video || !castAdaptiveKind || !castStatus?.active || castStatus.mode !== "media" ||
      !castReceiverOwns(castStatus) || video.paused || video.ended || video.seeking || video.error) {
    return;
  }
  const target = {
    id: castStatus.id,
    url: castStatus.url,
    generation: castAdaptiveGeneration,
  };
  if (castMediaHealthyGeneration === target.generation) {
    return;
  }
  const currentTime = Number(video.currentTime);
  if (!Number.isFinite(currentTime)) {
    resetCastMediaProgressWindow();
    return;
  }
  if (castMediaProgressGeneration !== target.generation ||
      castMediaProgressID !== target.id || castMediaProgressURL !== target.url ||
      !Number.isFinite(castMediaProgressLastTime)) {
    castMediaProgressGeneration = target.generation;
    castMediaProgressID = target.id;
    castMediaProgressURL = target.url;
    castMediaProgressLastTime = currentTime;
    castMediaProgressSeconds = 0;
    castMediaProgressSamples = 0;
    return;
  }
  const delta = currentTime - castMediaProgressLastTime;
  castMediaProgressLastTime = currentTime;
  const playbackRate = Number.isFinite(video.playbackRate) && video.playbackRate > 0 ? video.playbackRate : 1;
  const maxStableStep = Math.max(2, playbackRate * 2);
  if (!(delta > 0) || delta > maxStableStep) {
    castMediaProgressSeconds = 0;
    castMediaProgressSamples = 0;
    return;
  }
  castMediaProgressSeconds += delta;
  castMediaProgressSamples += 1;
  if (castMediaProgressSeconds >= CAST_MEDIA_HEALTHY_PROGRESS_SECONDS &&
      castMediaProgressSamples >= CAST_MEDIA_HEALTHY_PROGRESS_SAMPLES) {
    markCastMediaHealthy(target);
  }
}

function resetCastMediaProgressWindow() {
  castMediaProgressLastTime = Number.NaN;
  castMediaProgressSeconds = 0;
  castMediaProgressSamples = 0;
}

function clearCastMediaProgressObservation() {
  castMediaProgressGeneration = -1;
  castMediaProgressID = "";
  castMediaProgressURL = "";
  castMediaHealthyGeneration = -1;
  resetCastMediaProgressWindow();
  resetCastMediaTimelineWatchdog();
}

// A decoder/render pipeline can freeze without firing waiting, stalled, or
// error while readyState remains high. This independent wall-clock watchdog
// keeps checking currentTime after the one-time startup health gate has passed.
// Paused, seeking, ended, and duration-less live streams are intentionally
// excluded. Audio state is irrelevant so muted and volume=0 playback recover
// exactly like audible playback.
function observeCastMediaTimeline(now = Date.now()) {
  const video = castUI.video;
  const duration = Number(video?.duration);
  if (!video || !castAdaptiveKind || !castStatus?.active || castStatus.mode !== "media" ||
      !castReceiverOwns(castStatus) || video.paused || video.ended || video.seeking || video.error ||
      video.readyState < 2 || !Number.isFinite(duration) || duration <= 0) {
    resetCastMediaTimelineWatchdog();
    return false;
  }
  const currentTime = Number(video.currentTime);
  if (!Number.isFinite(currentTime)) {
    resetCastMediaTimelineWatchdog();
    return false;
  }
  const generationChanged = castTimelineWatchGeneration !== castAdaptiveGeneration ||
    castTimelineWatchID !== castStatus.id || castTimelineWatchURL !== castStatus.url;
  if (generationChanged || !Number.isFinite(castTimelineWatchLastTime) || castTimelineWatchLastProgressAt <= 0) {
    castTimelineWatchGeneration = castAdaptiveGeneration;
    castTimelineWatchID = castStatus.id;
    castTimelineWatchURL = castStatus.url;
    castTimelineWatchLastTime = currentTime;
    castTimelineWatchLastProgressAt = now;
    castMediaTimelineFrozen = false;
    return false;
  }

  const delta = currentTime - castTimelineWatchLastTime;
  if (Math.abs(delta) >= CAST_TIMELINE_MIN_PROGRESS_SECONDS) {
    castTimelineWatchLastTime = currentTime;
    castTimelineWatchLastProgressAt = now;
    if (castMediaTimelineFrozen) {
      castMediaTimelineFrozen = false;
      castMediaStalled = false;
      castMediaStalledAt = Number.NaN;
    }
    return false;
  }
  if (now - castTimelineWatchLastProgressAt < CAST_TIMELINE_FREEZE_MS) {
    return false;
  }
  if (!castMediaTimelineFrozen) {
    castMediaTimelineFrozen = true;
    castMediaStalled = true;
    castMediaStalledAt = currentTime;
    reportReceiverState("error", true, "播放时间轴超过 35 秒未推进，正在自动恢复");
  }
  return true;
}

function resetCastMediaTimelineWatchdog() {
  castTimelineWatchGeneration = -1;
  castTimelineWatchID = "";
  castTimelineWatchURL = "";
  castTimelineWatchLastTime = Number.NaN;
  castTimelineWatchLastProgressAt = 0;
  castMediaTimelineFrozen = false;
}

// playCastVideo guarantees the receiver actually starts playing: it first tries
// to play with sound, and if the browser's autoplay policy blocks that it falls
// back to muted playback (always permitted) while surfacing a one-tap gate to
// restore sound. This is what makes "电脑自动播放" reliable across browsers even
// when the receiver was not launched with the autoplay flag.
function playCastVideo() {
  const video = castUI.video;
  const guardTarget = {
    video,
    id: castStatus?.id || "",
    url: castStatus?.url || "",
    generation: castAdaptiveGeneration,
    audible: !video.muted && Number(video.volume) > 0,
  };
  const promise = video.play();
  if (!promise?.catch) {
    hideCastGate();
    return;
  }
  promise
    .then(() => {
      if (guardTarget.audible) {
        castSoundBlocked = false;
        hideCastGate();
      }
      reportReceiverState(currentReceiverStatus(), true);
      armCastSoundProgressGuard(guardTarget);
    })
    .catch(() => {
      castSoundBlocked = true;
      video.muted = true;
      syncCastVideoVolumeState(video);
      const muted = video.play();
      if (!muted?.catch) {
        showCastGate("unmute");
        return;
      }
      muted
        .then(() => {
          showCastGate("unmute");
          reportReceiverState(currentReceiverStatus(), true);
        })
        .catch((error) => {
          showCastGate("play");
          const message = castAutoplayErrorMessage(error);
          reportReceiverState("paused", true, message);
        });
    });
}

function armCastSoundProgressGuard(target) {
  if (!castSoundProgressGuardMatches(target) || target.video.paused || target.video.ended) {
    return;
  }
  if (castSoundProgressGuardGeneration === target.generation) {
    return;
  }
  clearCastSoundProgressGuard();
  castSoundProgressGuardGeneration = target.generation;
  const startedAt = Number(target.video.currentTime);
  if (!Number.isFinite(startedAt)) {
    return;
  }
  castSoundProgressGuardTimer = window.setTimeout(() => {
    castSoundProgressGuardTimer = 0;
    const video = target.video;
    if (!castSoundProgressGuardMatches(target) || video.paused || video.ended || video.seeking || video.error || video.readyState < 2) {
      return;
    }
    const progressed = Number(video.currentTime) - startedAt;
    if (!Number.isFinite(progressed) || progressed >= CAST_SOUND_PROGRESS_MIN_SECONDS) {
      return;
    }
    video.muted = true;
    castSoundBlocked = true;
    syncCastVideoVolumeState(video);
    const muted = video.play();
    if (!muted?.catch) {
      showCastGate("unmute");
      reportReceiverState(currentReceiverStatus(), true);
      return;
    }
    muted
      .then(() => {
        showCastGate("unmute");
        reportReceiverState(currentReceiverStatus(), true);
      })
      .catch(() => {
        video.muted = false;
        syncCastVideoVolumeState(video);
      });
  }, CAST_SOUND_PROGRESS_GUARD_MS);
}

function castSoundProgressGuardMatches(target) {
  return Boolean(
    target?.audible &&
    target.video === castUI.video &&
    castStatus?.active &&
    castStatus.mode === "media" &&
    castStatus.id === target.id &&
    castStatus.url === target.url &&
    castAdaptiveGeneration === target.generation &&
    castReceiverOwns(castStatus) &&
    !target.video.muted &&
    Number(target.video.volume) > 0
  );
}

function clearCastSoundProgressGuard() {
  window.clearTimeout(castSoundProgressGuardTimer);
  castSoundProgressGuardTimer = 0;
}

function castAutoplayErrorMessage(error) {
  if (error?.name === "NotAllowedError") {
    return "浏览器阻止自动播放，请在接收页点击播放或允许自动播放";
  }
  return error?.message || "媒体自动播放失败";
}

function bindCastGate() {
  castUI.gateButton?.addEventListener("click", (event) => {
    event.stopPropagation();
    resumeCastSound();
  });
  // Any real user gesture on the receiver page satisfies the autoplay policy, so
  // a tap/click/keypress anywhere restores sound while the gate is showing.
  ["pointerdown", "keydown"].forEach((type) => {
    document.addEventListener(type, () => {
      if (castGateActive) {
        resumeCastSound();
      }
    });
  });
}

function resumeCastSound() {
  const video = castUI.video;
  if (!video) {
    return;
  }
  video.muted = false;
  syncCastVideoVolumeState(video);
  video.play().then(() => {
    castSoundBlocked = false;
    hideCastGate();
    reportReceiverState(video.paused ? "paused" : "playing", true);
  }).catch(() => {
    castSoundBlocked = true;
    video.muted = true;
    syncCastVideoVolumeState(video);
    video.play().catch(() => {});
  });
}

function showCastGate(mode) {
  castGateActive = true;
  if (!castUI.gate) {
    return;
  }
  const unmute = mode === "unmute";
  if (castUI.gateIcon) {
    castUI.gateIcon.textContent = unmute ? "🔊" : "▶";
  }
  if (castUI.gateLabel) {
    castUI.gateLabel.textContent = unmute ? "点击恢复声音" : "点击开始播放";
  }
  if (castUI.gateHint) {
    castUI.gateHint.textContent = unmute
      ? "已自动静音播放，点按任意位置即可恢复声音。"
      : "浏览器拦截了自动播放，点按任意位置开始播放。";
  }
  castUI.gate.classList.toggle("is-unmute", unmute);
  castUI.gate.classList.toggle("is-play", !unmute);
  castUI.gate.classList.remove("hidden");
}

function hideCastGate() {
  castGateActive = false;
  castUI.gate?.classList.add("hidden");
}

function applyCastResume() {
  const video = castUI.video;
  const target = castResumeTarget;
  castResumeTarget = 0;
  if (!video || !(target > 1)) {
    return;
  }
  const duration = Number(video.duration);
  if (Number.isFinite(duration) && duration > 0 && target >= duration - 1) {
    return;
  }
  try {
    video.currentTime = target;
  } catch {
    // currentTime is not settable yet; the next load attempt will retry.
  }
}

// handleCastMediaError keeps a flaky source alive by retrying the load a few
// times with backoff (resuming the last position) before giving up, instead of
// dead-ending the cast on the first transient CDN/network error.
function handleCastMediaError() {
  const video = castUI.video;
  if (!castStatus?.active || castStatus.mode !== "media" || !castReceiverOwns(castStatus) || !castAdaptiveKind) {
    return;
  }
  const code = video.error?.code ? `媒体错误 ${video.error.code}` : "媒体加载失败";
  scheduleCastMediaRetry(code);
}

function scheduleCastMediaRetry(message = "媒体加载失败") {
  const video = castUI.video;
  if (!castStatus?.active || castStatus.mode !== "media" || !castReceiverOwns(castStatus)) {
    return;
  }
  if (castMediaRetryTimer) {
    return;
  }
  if (castMediaRetry >= CAST_MEDIA_MAX_RETRY) {
    failCastMedia(message);
    return;
  }
  castResumeTarget = Number(video.currentTime) || Number(castStatus.positionSeconds) || castResumeTarget;
  destroyCastMediaEngine();
  castMediaRetry += 1;
  const delay = Math.min(8000, 1000 * 2 ** (castMediaRetry - 1));
  reportReceiverState("loading", true);
  showCastOsd("接收页重连中", `第 ${castMediaRetry} 次重试 · ${message}`);
  const expectedID = castStatus.id;
  const expectedURL = castStatus.url;
  castMediaRetryTimer = window.setTimeout(() => {
    castMediaRetryTimer = 0;
    if (!castStatus?.active || castStatus.mode !== "media" || castStatus.id !== expectedID || castStatus.url !== expectedURL) {
      return;
    }
    loadCastMediaSource(castStatus);
  }, delay);
}

function applyCastCommand(status) {
  const video = castUI.video;
  switch (status.command) {
    case "load":
      if (!video.classList.contains("hidden") && castAdaptiveKind === "native") {
        playCastVideo();
      }
      break;
    case "pause":
      video.pause();
      break;
    case "resume":
      playCastVideo();
      break;
    case "play_pause":
      if (video.paused) {
        playCastVideo();
      } else {
        video.pause();
      }
      break;
    case "seek_back":
      video.currentTime = Math.max(0, video.currentTime - 10);
      reportReceiverState(currentReceiverStatus(), true);
      break;
    case "seek_forward":
      video.currentTime += 10;
      reportReceiverState(currentReceiverStatus(), true);
      break;
    case "seek": {
      const target = Number(status.commandValue);
      video.currentTime = Number.isFinite(target) ? Math.max(0, target) : 0;
      reportReceiverState(currentReceiverStatus(), true);
      break;
    }
    case "prev_episode":
      video.currentTime = 0;
      reportReceiverState(currentReceiverStatus(), true);
      break;
    case "next_episode":
      showCastOsd("投屏控制：next_episode", "等待下一条");
      break;
    case "volume_up":
      setCastVideoVolume(video, 0.08, "音量 +");
      break;
    case "volume_down":
      setCastVideoVolume(video, -0.08, "音量 -");
      break;
    case "mute":
      toggleCastVideoMute(video);
      break;
    case "fullscreen":
      requestCastFullscreen();
      break;
    case "quality_menu":
      showCastOsd("投屏控制：quality_menu", "当前接收页无清晰度菜单");
      break;
    case "speed_down":
      setCastPlaybackRate(video, video.playbackRate - 0.25);
      break;
    case "speed_reset":
      setCastPlaybackRate(video, 1);
      break;
    case "speed_up":
      setCastPlaybackRate(video, video.playbackRate + 0.25);
      break;
    case "stop":
      renderCastStatus({ active: false });
      break;
    case "open_external":
      break;
  }
}

function setCastPlaybackRate(video, rate) {
  const next = Math.max(0.25, Math.min(4, Number(rate) || 1));
  video.playbackRate = next;
  reportReceiverState(currentReceiverStatus(), true);
}

function setCastVideoVolume(video, delta, title) {
  if (!isLocalCastVideoVisible(video)) {
    return;
  }
  const current = Number.isFinite(video.volume) ? video.volume : 0.5;
  const next = Math.max(0, Math.min(1, current + delta));
  video.volume = next;
  if (next > 0) {
    video.muted = false;
  }
  syncCastVideoVolumeState(video);
  if (next > 0 && castSoundBlocked) {
    resumeCastSound();
  }
  reportReceiverState(currentReceiverStatus(), true);
  showCastOsd(`投屏控制：${delta >= 0 ? "volume_up" : "volume_down"}`, "接收页", castVideoVolumeDescriptor(title));
}

function toggleCastVideoMute(video) {
  if (!isLocalCastVideoVisible(video)) {
    return;
  }
  if (video.muted && castSoundBlocked) {
    resumeCastSound();
    return;
  }
  video.muted = !video.muted;
  syncCastVideoVolumeState(video);
  reportReceiverState(currentReceiverStatus(), true);
  showCastOsd("投屏控制：mute", "接收页", castVideoVolumeDescriptor(video.muted ? "静音" : "取消静音"));
}

function syncCastVideoVolumeState(video = castUI.video) {
  if (!video) {
    return;
  }
  castOsdVolume = Math.max(0, Math.min(100, Math.round((Number.isFinite(video.volume) ? video.volume : 0.5) * 100)));
  castOsdMuted = Boolean(video.muted);
}

function castVideoVolumeDescriptor(title) {
  const video = castUI.video;
  if (!isLocalCastVideoVisible(video)) {
    return null;
  }
  syncCastVideoVolumeState(video);
  return {
    title,
    meta: castOsdMuted ? "Muted" : `${castOsdVolume}%`,
    percent: castOsdMuted ? 0 : castOsdVolume,
    tone: castOsdMuted ? "muted" : "",
  };
}

function isLocalCastVideoVisible(video = castUI.video) {
  return Boolean(video && !video.classList.contains("hidden"));
}

function reportReceiverState(status, force = false, error = "") {
  if (castMediaTeardown || !castStatus?.active || !castReceiverOwns(castStatus)) {
    return;
  }
  const now = Date.now();
  if (!force && now - castLastReportAt < 1200) {
    return;
  }
  castLastReportAt = now;

  const payload = {
    id: castStatus.id,
    receiverKind: CAST_RECEIVER_KIND,
    status,
  };
  if (CAST_PRESENTATION_SEQ > 0) {
    payload.presentationSeq = CAST_PRESENTATION_SEQ;
  }
  if (error) {
    payload.error = error;
  }
  if (!castUI.video.classList.contains("hidden")) {
    if (["native", "hls", "dash"].includes(castAdaptiveKind) && Number.isFinite(castUI.video.volume)) {
      payload.receiverMediaEvidence = {
        playbackEngine: castAdaptiveKind,
        muted: Boolean(castUI.video.muted),
        volume: Math.min(1, Math.max(0, castUI.video.volume)),
        soundBlocked: castSoundBlocked,
      };
    } else {
      payload.clearReceiverMediaEvidence = true;
    }
    if (Number.isFinite(castUI.video.currentTime)) {
      payload.positionSeconds = castUI.video.currentTime;
    }
    if (Number.isFinite(castUI.video.duration) && castUI.video.duration > 0) {
      payload.durationSeconds = castUI.video.duration;
    }
    if (Number.isFinite(castUI.video.playbackRate) && castUI.video.playbackRate > 0) {
      payload.playbackRate = castUI.video.playbackRate;
    }
  }

  fetch("/api/cast/receiver", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify(payload),
  }).catch(() => {});
}

function reportReceiverHeartbeat() {
  if (!castStatus?.active) {
    reportReceiverPresence();
    return;
  }
  reportReceiverState(currentReceiverStatus(), true);
}

function reportReceiverPresence() {
  if (!CAST_RECEIVER_ELIGIBLE || CAST_LAUNCH_ID) {
    return;
  }
  fetch("/api/cast/receiver", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ receiverKind: CAST_RECEIVER_KIND, status: "idle" }),
  }).catch(() => {});
}

function currentReceiverStatus() {
  if (castUI.video.classList.contains("hidden")) {
    return "loaded";
  }
  const video = castUI.video;
  if (video.error) {
    return "error";
  }
  if (video.ended) {
    return "ended";
  }
  if (castMediaTimelineFrozen) {
    return "error";
  }
  if (castMediaStalled || video.readyState < 2) {
    return "loading";
  }
  return video.paused ? "paused" : "playing";
}

function reportReceiverClosing() {
  if (!CAST_RECEIVER_ELIGIBLE || CAST_RECEIVER_KIND === "tauri" || !navigator.sendBeacon) {
    return;
  }
  const activeMediaOwner = castStatus?.active && castReceiverOwns(castStatus) && castStatus.mode === "media";
  const inactiveReceiver = !castStatus?.active;
  if (!activeMediaOwner && !inactiveReceiver) {
    return;
  }
  const closing = {
    id: activeMediaOwner ? castStatus.id : "",
    receiverKind: CAST_RECEIVER_KIND,
    status: activeMediaOwner ? "stopped" : "offline",
    error: activeMediaOwner ? "投屏接收页已关闭" : "",
    presentationSeq: activeMediaOwner ? CAST_PRESENTATION_SEQ : 0,
  };
  if (activeMediaOwner) {
    closing.clearReceiverMediaEvidence = true;
  }
  navigator.sendBeacon("/api/cast/receiver", new Blob([JSON.stringify(closing)], { type: "application/json" }));
}

function castReceiverOwns(status) {
  if (!CAST_RECEIVER_ELIGIBLE) {
    return false;
  }
  const selectedKind = String(status?.receiverKind || "").trim();
  if (CAST_RECEIVER_KIND === "tauri") {
    return selectedKind === "tauri";
  }
  if (CAST_LAUNCH_ID && String(status?.id || "") !== CAST_LAUNCH_ID) {
    return false;
  }
  if (CAST_PRESENTATION_SEQ > 0 && Number(status?.presentationSeq || 0) !== CAST_PRESENTATION_SEQ) {
    return false;
  }
  return !selectedKind || selectedKind === "browser";
}

function renderPassiveReceiver() {
  castUI.idle.classList.remove("hidden");
  castUI.stage.classList.add("hidden");
  destroyCastMediaEngine();
  castUI.frame.removeAttribute("src");
  castUI.externalPanel?.classList.add("hidden");
  castLastID = "";
  castLastURL = "";
  castLastMode = "";
  castLastContentType = "";
  castLastReportAt = 0;
  hideCastGate();
  closeDedicatedReceiverWindow();
}

function closeDedicatedReceiverWindow() {
  if (CAST_RECEIVER_KIND !== "browser" || !CAST_LAUNCH_ID || castWindowCloseRequested) {
    return;
  }
  castWindowCloseRequested = true;
  window.setTimeout(() => window.close(), 0);
}

async function sendCastControl(action) {
  const expectedID = castStatus?.id || "";
  if (!expectedID) {
    return false;
  }
  try {
    const response = await fetch("/api/cast/control", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ id: expectedID, action }),
    });
    if (!response.ok) {
      await refreshCastStatus();
      return false;
    }
    const status = await response.json();
    if (castStatus?.id === expectedID) {
      renderCastStatus(status);
    }
    if (action === "fullscreen") {
      requestCastFullscreen();
    }
    return true;
  } catch {
    return false;
  }
}

async function stopCast() {
  const expectedID = castStatus?.id || "";
  if (!expectedID) {
    return false;
  }
  try {
    const response = await fetch("/api/cast/stop", {
      method: "POST",
      headers: { "Content-Type": "application/json", Accept: "application/json" },
      body: JSON.stringify({ id: expectedID }),
    });
    if (!response.ok) {
      await refreshCastStatus();
      return false;
    }
    const status = await response.json();
    if (castStatus?.id === expectedID) {
      renderCastStatus(status);
    }
    return true;
  } catch {
    return false;
  }
}

function requestCastFullscreen() {
  const target = castUI.stage || document.documentElement;
  if (document.fullscreenElement) {
    return;
  }
  target.requestFullscreen?.().catch(() => {});
}
