import { readGoPackage } from "./source-contracts.mjs";
import { fileURLToPath } from "node:url";
import { readFile } from "node:fs/promises";
import process from "node:process";

const root = new URL("../", import.meta.url);
const files = {
  html: await readFile(new URL("desktop/tauri-shell/ui/index.html", root), "utf8"),
  tokens: await readFile(new URL("desktop/tauri-shell/ui/design-system.css", root), "utf8"),
  css: await readFile(new URL("desktop/tauri-shell/ui/app.css", root), "utf8"),
  js: await readFile(new URL("desktop/tauri-shell/ui/app.js", root), "utf8"),
  api: readGoPackage(fileURLToPath(new URL("internal/app", root))),
  rust: await readFile(new URL("desktop/tauri-shell/src-tauri/src/main.rs", root), "utf8"),
  supervisor: await readFile(new URL("desktop/tauri-shell/src-tauri/src/supervisor.rs", root), "utf8"),
  sidecar: await readFile(new URL("desktop/tauri-shell/src-tauri/src/sidecar.rs", root), "utf8"),
};

const checks = [
  ["主窗口不再包含 iframe", !/<iframe\b/i.test(files.html)],
  ["没有旧网页路由标签栏", !/route-tabs|desktopFrame|setFrameRoute/.test(files.html + files.js)],
  ["具备总览、接收与设置三个桌面任务区", ["overview", "receiver", "settings"].every((view) => files.html.includes(`data-view="${view}"`) && files.html.includes(`data-view-panel="${view}"`))],
  ["网页功能只作为外部工具入口", ["remote", "desktop", "host", "cast"].every((route) => files.html.includes(`data-open-route="${route}"`)) && files.js.includes('invoke("open_external_url"')],
  ["桌面专属服务与系统操作齐全", ["stopServiceButton", "restartServiceButton", "autostartToggle", "hideToTrayButton", "copyDiagnosticsButton"].every((id) => files.html.includes(`id="${id}"`))],
  ["桌面壳使用紧凑本机状态接口", files.api.includes('"/api/desktop-shell"') && files.js.includes("/api/desktop-shell")],
  ["Rust 健康检查不再轮询完整 Host 快照", files.supervisor.includes("GET /api/healthz HTTP/1.1") && files.api.includes('"/api/healthz"')],
  ["关闭主窗口会保留托盘监督，显式退出结束监督", /WindowEvent::CloseRequested[^}]*\} = event \{\s*api\.prevent_close\(\);\s*let _ = hide_main_window_impl/.test(files.rust) && /"quit" => \{\s*shutdown_sidecar\(app\)/.test(files.rust)],
  ["启动错误不会被 allSettled 吞掉", !files.js.includes("Promise.allSettled([hydrateAutostart(), ensureLocalService()])") && files.js.includes("serviceFault = readableError(error)")],
  ["sidecar 被拦截或提前退出时提供具体诊断", files.sidecar.includes("Windows 安全防护已阻止内置服务") && files.rust.includes("sidecar_status") && files.js.includes("supervisor?.lastExit")],
  ["桌面品牌使用固定尺寸的 PNG 图标", files.html.includes('<img class="brand-mark" src="./icon.png" width="256" height="256" alt="">')],
  ["状态接口限制本机访问与 Tauri 来源", files.api.includes("isHostLocalRequest(r)") && files.api.includes('origin == "http://tauri.localhost"')],
  ["使用共享深浅色设计令牌", files.html.includes("./design-system.css") && files.tokens.includes("color-scheme: dark") && files.tokens.includes("color-scheme: light") && files.css.includes("--line: var(--border)")],
  ["桌面按钮保持 44px 操作目标", /\.icon-button\s*\{[^}]*width:\s*44px;[^}]*height:\s*44px;/s.test(files.css) && /min-height:\s*46px/.test(files.css)],
  ["包含清晰键盘焦点", files.css.includes("button:focus-visible") && files.css.includes("outline: 2px solid var(--focus)")],
  ["支持减少动态效果", files.css.includes("prefers-reduced-motion")],
  ["窄窗仅重排同一套内容", files.css.includes("@media (max-width: 860px)") && !/mobile-only|desktop-only/.test(files.html)],
];

let failed = 0;
for (const [label, passed] of checks) {
  if (passed) {
    console.log(`PASS ${label}`);
  } else {
    failed += 1;
    console.error(`FAIL ${label}`);
  }
}

console.log(`desktop shell contract: ${checks.length - failed}/${checks.length} passed`);
if (failed) process.exitCode = 1;
