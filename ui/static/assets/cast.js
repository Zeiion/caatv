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
let castFrameFallbackTimer = 0;
let castFrameLoadedForID = "";
let castMediaRetry = 0;
let castMediaRetryTimer = 0;
let castResumeTarget = 0;
let castGateActive = false;
let castOverlayTimer = 0;
const CAST_RECEIVER_HEARTBEAT_MS = 5000;
// Keep one fast, receiver-local retry for a transient media element failure.
// The Host owns the two visible shared retries after that so every controller
// sees the same countdown and can cancel, retry now, or skip.
const CAST_MEDIA_MAX_RETRY = 1;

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
  bindCastOverlay();

  castUI.playButton.addEventListener("click", () => sendCastControl("play_pause"));
  castUI.fullscreenButton.addEventListener("click", () => sendCastControl("fullscreen"));
  castUI.stopButton.addEventListener("click", stopCast);
  castUI.externalOpenButton?.addEventListener("click", () => sendCastControl("open_external"));
  bindCastGate();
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

function bindCastOverlay() {
  const toggle = document.getElementById("castOverlayToggle");
  const panel = document.getElementById("castOverlayPanel");
  const overlay = toggle.closest(".cast-overlay");
  function collapse() {
    window.clearTimeout(castOverlayTimer);
    panel.hidden = true;
    overlay.classList.add("is-collapsed");
    toggle.setAttribute("aria-expanded", "false");
  }
  function schedule() {
    window.clearTimeout(castOverlayTimer);
    castOverlayTimer = window.setTimeout(() => {
      if (panel.contains(document.activeElement) || overlay.matches(":hover")) return;
      collapse();
    }, 2500);
  }
  toggle.addEventListener("click", () => {
    if (!panel.hidden) { collapse(); return; }
    panel.hidden = false;
    overlay.classList.remove("is-collapsed");
    toggle.setAttribute("aria-expanded", "true");
    schedule();
  });
  overlay.addEventListener("pointerleave", schedule);
  overlay.addEventListener("focusout", schedule);
  overlay.addEventListener("keydown", event => {
    if (event.key === "Escape") { toggle.focus(); collapse(); }
  });
}

function bindReceiverStateEvents() {
  const video = castUI.video;
  video.addEventListener("loadedmetadata", () => {
    applyCastResume();
    reportReceiverState("loaded", true);
  });
  video.addEventListener("durationchange", () => reportReceiverState("loaded", true));
  video.addEventListener("canplay", () => reportReceiverState(video.paused ? "loaded" : "playing", true));
  video.addEventListener("play", () => reportReceiverState("playing", true));
  video.addEventListener("pause", () => reportReceiverState(video.ended ? "ended" : "paused", true));
  video.addEventListener("ended", () => reportReceiverState("ended", true));
  video.addEventListener("waiting", () => reportReceiverState("loading", true));
  video.addEventListener("timeupdate", () => reportReceiverState(video.paused ? "paused" : "playing"));
  video.addEventListener("volumechange", () => syncCastVideoVolumeState(video));
  video.addEventListener("error", handleCastMediaError);
  castUI.frame.addEventListener("load", () => {
    castFrameLoadedForID = castStatus?.id || "";
    clearCastFrameFallback();
    castUI.externalPanel?.classList.add("hidden");
    reportReceiverState("loaded", true);
  });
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
  }, 1600);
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

let danmakuTimer;
function renderCastStatus(status) {
  const overlay = document.getElementById("castDanmaku");
  if (overlay) {
    clearTimeout(danmakuTimer);
    const message = status.active && status.mode === "media" && status.bilibiliOverlay;
    overlay.textContent = message?.text || "";
    overlay.hidden = !message?.text;
    if (!overlay.hidden) danmakuTimer = setTimeout(() => { overlay.hidden = true; overlay.textContent = ""; }, message.remainingMs);
  }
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
    window.clearTimeout(castMediaRetryTimer);
    castMediaRetry = 0;
    castResumeTarget = 0;
    hideCastGate();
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
  clearCastFrameFallback();
  const isMedia = status.mode === "media";
  castUI.video.classList.toggle("hidden", !isMedia);
  // Page casts run in the signed-in desktop browser. Embedding arbitrary video
  // sites here is unreliable because most of them reject iframes; keeping the
  // receiver as a status/control surface avoids a false blank "cast" screen.
  castUI.frame.classList.add("hidden");
  castUI.externalPanel?.classList.add("hidden");

  if (isMedia) {
    castUI.frame.removeAttribute("src");
    window.clearTimeout(castMediaRetryTimer);
    castMediaRetry = 0;
    // Resume where the session left off (e.g. after a receiver relaunch/crash);
    // a brand-new cast reports position 0 so it simply starts from the top.
    castResumeTarget = Number(status.positionSeconds) || 0;
    // Try sound-on for every new media so the computer auto-plays with audio
    // whenever the browser allows it (e.g. launched with the autoplay flag).
    castUI.video.muted = false;
    castUI.video.src = status.url;
    syncCastVideoVolumeState(castUI.video);
    reportReceiverState("loading", true);
    playCastVideo();
  } else {
    castUI.video.pause();
    castUI.video.removeAttribute("src");
    castUI.frame.removeAttribute("src");
    castFrameLoadedForID = "";
    hideCastGate();
    clearCastFrameFallback();
    castExternalOpenedForID = status.id || "";
    castUI.externalPanel?.classList.remove("hidden");
    reportReceiverState("loaded", true);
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

function scheduleCastFrameFallback(status) {
  clearCastFrameFallback();
  castFrameFallbackTimer = window.setTimeout(() => {
    if (!castStatus?.active || castStatus.id !== status.id || castFrameLoadedForID === status.id) {
      return;
    }
    castUI.externalPanel?.classList.remove("hidden");
    maybeOpenExternalCast(status);
  }, 2500);
}

function clearCastFrameFallback() {
  if (!castFrameFallbackTimer) {
    return;
  }
  window.clearTimeout(castFrameFallbackTimer);
  castFrameFallbackTimer = 0;
}

// playCastVideo guarantees the receiver actually starts playing: it first tries
// to play with sound, and if the browser's autoplay policy blocks that it falls
// back to muted playback (always permitted) while surfacing a one-tap gate to
// restore sound. This is what makes "电脑自动播放" reliable across browsers even
// when the receiver was not launched with the autoplay flag.
function playCastVideo() {
  const video = castUI.video;
  const promise = video.play();
  if (!promise?.catch) {
    hideCastGate();
    return;
  }
  promise
    .then(() => {
      hideCastGate();
      reportReceiverState("playing", true);
    })
    .catch(() => {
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
          reportReceiverState("playing", true);
        })
        .catch((error) => {
          showCastGate("play");
          const message = castAutoplayErrorMessage(error);
          reportReceiverState("paused", true, message);
        });
    });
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
    hideCastGate();
    reportReceiverState(video.paused ? "paused" : "playing", true);
  }).catch(() => {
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
  if (!castStatus?.active || castStatus.mode !== "media") {
    return;
  }
  if (castMediaRetry >= CAST_MEDIA_MAX_RETRY) {
    const code = video.error?.code ? `媒体错误 ${video.error.code}` : "媒体加载失败";
    reportReceiverState("error", true, code);
    return;
  }
  castMediaRetry += 1;
  const delay = Math.min(8000, 1000 * 2 ** (castMediaRetry - 1));
  reportReceiverState("loading", true);
  showCastOsd("接收页重连中", `第 ${castMediaRetry} 次重试媒体`);
  window.clearTimeout(castMediaRetryTimer);
  castMediaRetryTimer = window.setTimeout(() => {
    if (!castStatus?.active || castStatus.mode !== "media" || !castStatus.url) {
      return;
    }
    castResumeTarget = Number(castStatus.positionSeconds) || castResumeTarget;
    video.src = castStatus.url;
    video.load?.();
    playCastVideo();
  }, delay);
}

function applyCastCommand(status) {
  const video = castUI.video;
  switch (status.command) {
    case "load":
      if (!video.classList.contains("hidden")) {
        playCastVideo();
      }
      break;
    case "reload":
      if (!video.classList.contains("hidden") && status.url) {
        window.clearTimeout(castMediaRetryTimer);
        castMediaRetry = 0;
        castResumeTarget = Number(status.commandValue) || Number(status.positionSeconds) || 0;
        video.src = status.url;
        video.load?.();
        reportReceiverState("loading", true);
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
      maybeOpenExternalCast(status);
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
  reportReceiverState(currentReceiverStatus(), true);
  showCastOsd(`投屏控制：${delta >= 0 ? "volume_up" : "volume_down"}`, "接收页", castVideoVolumeDescriptor(title));
}

function toggleCastVideoMute(video) {
  if (!isLocalCastVideoVisible(video)) {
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
