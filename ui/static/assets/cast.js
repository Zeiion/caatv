const castUI = {};
let castStatus = null;
let castLastURL = "";
let castLastMode = "";
let castLastCommandSeq = 0;

document.addEventListener("DOMContentLoaded", () => {
  castUI.idle = document.getElementById("castIdle");
  castUI.stage = document.getElementById("castStage");
  castUI.video = document.getElementById("castVideo");
  castUI.frame = document.getElementById("castFrame");
  castUI.title = document.getElementById("castTitle");
  castUI.source = document.getElementById("castSource");
  castUI.openLink = document.getElementById("castOpenLink");
  castUI.playButton = document.getElementById("castPlayButton");
  castUI.fullscreenButton = document.getElementById("castFullscreenButton");
  castUI.stopButton = document.getElementById("castStopButton");

  castUI.playButton.addEventListener("click", () => sendCastControl("play_pause"));
  castUI.fullscreenButton.addEventListener("click", () => sendCastControl("fullscreen"));
  castUI.stopButton.addEventListener("click", stopCast);
  refreshCastStatus();
  window.setInterval(refreshCastStatus, 900);
});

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
  castUI.frame.classList.toggle("hidden", isMedia);

  if (isMedia) {
    castUI.frame.removeAttribute("src");
    castUI.video.src = status.url;
    castUI.video.play().catch(() => {});
  } else {
    castUI.video.pause();
    castUI.video.removeAttribute("src");
    castUI.frame.src = status.url;
  }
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
    case "fullscreen":
      requestCastFullscreen();
      break;
    case "stop":
      renderCastStatus({ active: false });
      break;
  }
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
