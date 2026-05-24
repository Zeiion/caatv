import { Command } from "@tauri-apps/plugin-shell";

const statusText = document.getElementById("statusText");
const reloadButton = document.getElementById("reloadButton");
const fullscreenButton = document.getElementById("fullscreenButton");
const loadingCard = document.getElementById("loadingCard");
const desktopFrame = document.getElementById("desktopFrame");

let sidecarStarted = false;
let sidecarChild = null;
let sidecarCommand = null;
let sidecarStartPromise = null;
let sidecarRestartTimer = 0;

document.addEventListener("DOMContentLoaded", () => {
  reloadButton.addEventListener("click", () => {
    statusText.textContent = "正在重新连接桌面主页…";
    bootstrapShell().catch((error) => {
      statusText.textContent = error.message;
    });
  });

  fullscreenButton.addEventListener("click", async () => {
    if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await document.documentElement.requestFullscreen();
    }
  });

  bootstrapShell().catch((error) => {
    statusText.textContent = error.message;
  });
});

async function bootstrapShell() {
  statusText.textContent = "正在启动本地 Go sidecar…";
  await startSidecar();
  await waitForDesktop();
}

async function startSidecar() {
  if (sidecarStarted && sidecarChild) {
    return;
  }
  if (sidecarStartPromise) {
    return sidecarStartPromise;
  }

  sidecarStartPromise = spawnSidecar();
  try {
    await sidecarStartPromise;
  } finally {
    sidecarStartPromise = null;
  }
}

async function spawnSidecar() {
  const command = Command.sidecar("binaries/caatv-server", [
    "--addr",
    "127.0.0.1:4545",
    "--name",
    "CAATV Desktop",
  ]);

  command.stdout.on("data", (line) => {
    console.log(`[caatv-sidecar] ${String(line).trimEnd()}`);
  });
  command.stderr.on("data", (line) => {
    console.error(`[caatv-sidecar] ${String(line).trimEnd()}`);
  });
  command.on("error", (error) => {
    sidecarStarted = false;
    sidecarChild = null;
    sidecarCommand = null;
    console.error("[caatv-sidecar] error", error);
    statusText.textContent = "本地服务异常，正在尝试重启…";
    scheduleSidecarRestart();
  });
  command.on("close", (event) => {
    sidecarStarted = false;
    sidecarChild = null;
    sidecarCommand = null;
    console.warn(`[caatv-sidecar] exited code=${event.code} signal=${event.signal}`);
    statusText.textContent = "本地服务已退出，正在尝试重启…";
    scheduleSidecarRestart();
  });

  sidecarCommand = command;
  sidecarChild = await command.spawn();
  sidecarStarted = true;
  console.log(`[caatv-sidecar] pid=${sidecarChild.pid}`);
}

function scheduleSidecarRestart() {
  if (sidecarRestartTimer) {
    return;
  }
  sidecarRestartTimer = window.setTimeout(async () => {
    sidecarRestartTimer = 0;
    try {
      if (!await isDesktopReady()) {
        await startSidecar();
      }
      await waitForDesktop();
    } catch (error) {
      statusText.textContent = error.message;
      scheduleSidecarRestart();
    }
  }, 1500);
}

async function waitForDesktop() {
  for (let attempt = 0; attempt < 40; attempt += 1) {
    if (await isDesktopReady()) {
      statusText.textContent = "本地服务已就绪，桌面主页加载完成。";
      loadingCard.classList.add("hidden");
      desktopFrame.classList.remove("hidden");
      desktopFrame.src = "http://127.0.0.1:4545/desktop";
      return;
    }
    await new Promise((resolve) => window.setTimeout(resolve, 500));
  }
  throw new Error("本地服务启动超时，请检查 sidecar 是否编译成功。");
}

async function isDesktopReady() {
  try {
    const response = await fetch("http://127.0.0.1:4545/api/host");
    return response.ok;
  } catch {
    return false;
  }
}
