const castUI = {};
let castStatus = null;
let castLastURL = "";
let castLastMode = "";
let castLastCommandSeq = 0;
let castLastReportAt = 0;
let castLastEventKey = "";
let castExternalOpenedForID = "";
let castEventsPrimed = false;
let castOsdTimer = 0;
let castOsdVolume = 50;
let castOsdMuted = false;
const CAST_RECEIVER_HEARTBEAT_MS = 5000;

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

  castUI.playButton.addEventListener("click", () => sendCastControl("play_pause"));
  castUI.fullscreenButton.addEventListener("click", () => sendCastControl("fullscreen"));
  castUI.stopButton.addEventListener("click", stopCast);
  castUI.externalOpenButton?.addEventListener("click", () => sendCastControl("open_external"));
  bindReceiverStateEvents();
  reportReceiverPresence();
  refreshCastStatus();
  refreshCastEvents();
  window.setInterval(refreshCastStatus, 900);
  window.setInterval(refreshCastEvents, 1200);
  window.setInterval(reportReceiverHeartbeat, CAST_RECEIVER_HEARTBEAT_MS);
  window.addEventListener("pagehide", reportReceiverClosing);
  window.addEventListener("beforeunload", reportReceiverClosing);
});

function bindReceiverStateEvents() {
  const video = castUI.video;
  video.addEventListener("loadedmetadata", () => reportReceiverState("loaded", true));
  video.addEventListener("durationchange", () => reportReceiverState("loaded", true));
  video.addEventListener("canplay", () => reportReceiverState(video.paused ? "loaded" : "playing", true));
  video.addEventListener("play", () => reportReceiverState("playing", true));
  video.addEventListener("pause", () => reportReceiverState(video.ended ? "ended" : "paused", true));
  video.addEventListener("ended", () => reportReceiverState("ended", true));
  video.addEventListener("waiting", () => reportReceiverState("loading", true));
  video.addEventListener("timeupdate", () => reportReceiverState(video.paused ? "paused" : "playing"));
  video.addEventListener("error", () => {
    const code = video.error?.code ? `媒体错误 ${video.error.code}` : "媒体加载失败";
    reportReceiverState("error", true, code);
  });
  castUI.frame.addEventListener("load", () => reportReceiverState("loaded", true));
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
    castOsdMuted = false;
    castOsdVolume = Math.min(100, castOsdVolume + 8);
    return { title: "音量 +", meta: `${castOsdVolume}%`, percent: castOsdVolume };
  }
  if (text.includes("媒体控制 volume_down") || text.includes("投屏控制：volume_down")) {
    castOsdMuted = false;
    castOsdVolume = Math.max(0, castOsdVolume - 8);
    return { title: "音量 -", meta: `${castOsdVolume}%`, percent: castOsdVolume };
  }
  if (text.includes("媒体控制 mute") || text.includes("投屏控制：mute")) {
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
  if (!status.active) {
    castUI.idle.classList.remove("hidden");
    castUI.stage.classList.add("hidden");
    castUI.video.pause();
    castUI.video.removeAttribute("src");
    castUI.frame.removeAttribute("src");
    castLastURL = "";
    castLastMode = "";
    castLastReportAt = 0;
    castExternalOpenedForID = "";
    castUI.externalPanel?.classList.add("hidden");
    return;
  }

  castUI.idle.classList.add("hidden");
  castUI.stage.classList.remove("hidden");
  castUI.title.textContent = status.title || "未命名投屏";
  castUI.source.textContent = `${status.source || "CAATV Cast"} · ${status.mode || "page"}`;
  castUI.openLink.href = status.url;

  if (status.url !== castLastURL || status.mode !== castLastMode) {
    loadCastTarget(status);
  }
  if (status.commandSeq > castLastCommandSeq) {
    applyCastCommand(status);
    castLastCommandSeq = status.commandSeq;
  }
}

function loadCastTarget(status) {
  castLastURL = status.url;
  castLastMode = status.mode;
  const isMedia = status.mode === "media";
  castUI.video.classList.toggle("hidden", !isMedia);
  castUI.frame.classList.add("hidden");
  castUI.externalPanel?.classList.toggle("hidden", isMedia);

  if (isMedia) {
    castUI.frame.removeAttribute("src");
    castUI.video.src = status.url;
    reportReceiverState("loading", true);
    castUI.video.play().catch(() => {});
  } else {
    castUI.video.pause();
    castUI.video.removeAttribute("src");
    castUI.frame.removeAttribute("src");
    reportReceiverState("loaded", true);
    maybeOpenExternalCast(status);
  }
}

function maybeOpenExternalCast(status) {
  if (!status?.id || castExternalOpenedForID === status.id) {
    return;
  }
  castExternalOpenedForID = status.id;
  window.setTimeout(() => {
    sendCastControl("open_external");
  }, 120);
}

function applyCastCommand(status) {
  const video = castUI.video;
  switch (status.command) {
    case "load":
      if (!video.classList.contains("hidden")) {
        video.play().catch(() => {});
      }
      break;
    case "pause":
      video.pause();
      break;
    case "resume":
      video.play().catch(() => {});
      break;
    case "play_pause":
      if (video.paused) {
        video.play().catch(() => {});
      } else {
        video.pause();
      }
      break;
    case "seek_back":
      video.currentTime = Math.max(0, video.currentTime - 10);
      break;
    case "seek_forward":
      video.currentTime += 10;
      break;
    case "seek": {
      const target = Number(status.commandValue);
      video.currentTime = Number.isFinite(target) ? Math.max(0, target) : 0;
      reportReceiverState("playing", true);
      break;
    }
    case "fullscreen":
      requestCastFullscreen();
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
  }
}

function setCastPlaybackRate(video, rate) {
  const next = Math.max(0.25, Math.min(4, Number(rate) || 1));
  video.playbackRate = next;
  reportReceiverState("playing", true);
}

function reportReceiverState(status, force = false, error = "") {
  if (!castStatus?.active) {
    return;
  }
  const now = Date.now();
  if (!force && now - castLastReportAt < 1200) {
    return;
  }
  castLastReportAt = now;

  const payload = {
    id: castStatus.id,
    status,
  };
  if (error) {
    payload.error = error;
  }
  if (!castUI.video.classList.contains("hidden")) {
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
  fetch("/api/cast/receiver", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ status: "idle" }),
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
  if (video.readyState < 2) {
    return "loading";
  }
  return video.paused ? "paused" : "playing";
}

function reportReceiverClosing() {
  if (!castStatus?.active || castStatus.mode !== "media" || !navigator.sendBeacon) {
    return;
  }
  const payload = JSON.stringify({
    id: castStatus.id,
    status: "stopped",
    error: "投屏接收页已关闭",
  });
  navigator.sendBeacon("/api/cast/receiver", new Blob([payload], { type: "application/json" }));
}

async function sendCastControl(action) {
  await fetch("/api/cast/control", {
    method: "POST",
    headers: { "Content-Type": "application/json", Accept: "application/json" },
    body: JSON.stringify({ action }),
  }).catch(() => {});
  if (action === "fullscreen") {
    requestCastFullscreen();
  }
}

async function stopCast() {
  await fetch("/api/cast/stop", {
    method: "POST",
    headers: { Accept: "application/json" },
  }).catch(() => {});
  renderCastStatus({ active: false });
}

function requestCastFullscreen() {
  const target = castUI.stage || document.documentElement;
  if (document.fullscreenElement) {
    return;
  }
  target.requestFullscreen?.().catch(() => {});
}
