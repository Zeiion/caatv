import { Command } from "@tauri-apps/plugin-shell";

const statusText = document.getElementById("statusText");
const reloadButton = document.getElementById("reloadButton");
const fullscreenButton = document.getElementById("fullscreenButton");
const loadingCard = document.getElementById("loadingCard");
const desktopFrame = document.getElementById("desktopFrame");

let sidecarStarted = false;

document.addEventListener("DOMContentLoaded", () => {
  reloadButton.addEventListener("click", () => {
    statusText.textContent = "正在重新连接桌面主页…";
    waitForDesktop();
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
  if (sidecarStarted) {
    return;
  }
  const command = Command.sidecar("binaries/caatv-server", [
    "--addr",
    "127.0.0.1:4545",
    "--name",
    "CAATV Desktop",
  ]);
  await command.spawn();
  sidecarStarted = true;
}

async function waitForDesktop() {
  for (let attempt = 0; attempt < 40; attempt += 1) {
    try {
      const response = await fetch("http://127.0.0.1:4545/api/host");
      if (response.ok) {
        statusText.textContent = "本地服务已就绪，桌面主页加载完成。";
        loadingCard.classList.add("hidden");
        desktopFrame.classList.remove("hidden");
        desktopFrame.src = "http://127.0.0.1:4545/desktop";
        return;
      }
    } catch {
      // continue polling
    }
    await new Promise((resolve) => window.setTimeout(resolve, 500));
  }
  throw new Error("本地服务启动超时，请检查 sidecar 是否编译成功。");
}
