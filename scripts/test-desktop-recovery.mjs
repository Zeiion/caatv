import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";

const ui = new URL("../desktop/tauri-shell/ui/", import.meta.url);
const html = readFileSync(new URL("index.html", ui), "utf8");
const app = new vm.Script(readFileSync(new URL("app.js", ui), "utf8"));
const healthy = { deviceName: "CAATV", pairCode: "123456", pairURL: "http://example.test" };

function element() {
  return {
    disabled: false,
    classList: { add() {}, remove() {}, toggle() {} },
    addEventListener(event, handler) { this[event] = handler; },
    getAttribute(name) { return this[name] ?? null; },
    setAttribute(name, value) { this[name] = value; },
    removeAttribute(name) { delete this[name]; },
    replaceChildren() {},
    append() {},
  };
}

function desktop() {
  const elements = Object.fromEntries(Array.from(html.matchAll(/\bid="([^"]+)"/g), ([, id]) => [id, { ...element(), id }]));
  const backend = {
    online: true,
    phase: "running",
    pid: 100,
    nativeRestarts: 0,
    message: "",
    restartError: "",
    exitReason: "",
    data: healthy,
    restarts: 0,
    async start() { this.online = true; },
  };
  let poll;
  let requestSignal;
  let now = 0;
  const context = vm.createContext({
    AbortSignal,
    URL,
    performance: { now: () => now },
    document: {
      addEventListener() {},
      createElement: element,
      querySelectorAll: (selector) => selector === "[id]" ? Object.values(elements) : [],
    },
    window: {
      addEventListener() {},
      setInterval(callback) { poll = callback; return 1; },
      setTimeout(callback, milliseconds) { now += milliseconds; queueMicrotask(callback); return 1; },
      clearTimeout() {},
      __TAURI__: { core: { invoke: async (name) => {
        switch (name) {
          case "get_runtime_platform": return "windows";
          case "get_autostart_enabled": return false;
          case "sidecar_status":
            return { phase: backend.phase, pid: backend.pid, restarts: backend.nativeRestarts,
              message: backend.message, lastExit: backend.exitReason, logPath: "supervisor.log" };
          case "stop_sidecar":
            Object.assign(backend, { online: false, phase: "stopped", pid: null, message: "本机服务已停止" });
            return;
          case "retry_sidecar":
            if (backend.pid) return backend.pid;
            if (backend.phase === "stopped") throw backend.message;
            // The native supervisor starts a missing child on explicit retry.
          case "restart_sidecar":
            backend.restarts += 1;
            if (backend.restartError) throw backend.restartError;
            backend.pid = 200 + backend.restarts;
            backend.phase = "starting";
            backend.nativeRestarts += 1;
            await backend.start();
            return 200 + backend.restarts;
          default: throw new Error(`Unexpected command ${name}`);
        }
      } } },
    },
    fetch: async (_url, { signal }) => {
      requestSignal = signal;
      if (!backend.online) throw new Error("connection refused");
      return { ok: true, json: async () => backend.data };
    },
  });
  app.runInContext(context);
  vm.runInContext("bindInteractions()", context);
  return {
    elements, backend,
    startup: () => vm.runInContext("bootstrap()", context),
    poll: () => poll(),
    hide: () => { context.document.hidden = true; },
    show: () => { context.document.hidden = false; },
    refresh: () => elements.refreshButton.click(),
    signal: () => requestSignal,
  };
}

{
  const { backend, elements, startup, poll, refresh } = desktop();
  Object.assign(backend, { online: false, phase: "backoff", pid: null, message: "Windows 安全防护已阻止内置服务（系统错误 226）" });
  await startup();
  await poll();
  assert.equal(backend.restarts, 0);
  assert.match(elements.railStatusMeta.textContent, /226/);
  assert.equal(elements.refreshButton["aria-label"], "重试连接并恢复服务");
  backend.restartError = "127.0.0.1:4545 已被其他进程占用";
  await refresh();
  assert.match(elements.toast.textContent, /4545/);
  assert.equal(elements.pairCodeButton.disabled, true);
  await poll();
  assert.equal(backend.restarts, 1);
  backend.restartError = "";
  await refresh();
  assert.equal(backend.restarts, 2);
  assert.equal(elements.toast.textContent, "本机服务已恢复");
  await refresh();
  assert.equal(backend.restarts, 2);
  assert.equal(elements.toast.textContent, "状态已刷新");
  console.log("PASS startup diagnostics and explicit retry");
}

{
  const { backend, elements, startup, poll, refresh, hide, show, signal } = desktop();
  await startup();
  backend.data = { unrelated: true };
  await refresh();
  assert.match(elements.railStatusMeta.textContent, /响应格式无效/);
  assert.ok(signal() instanceof AbortSignal);
  Object.assign(backend, { online: false, phase: "backoff", pid: null, exitReason: "受管服务 pid=100 意外退出", message: "4 秒后重试" });
  for (let i = 0; i < 5; i++) await poll();
  assert.equal(backend.restarts, 0);
  assert.match(elements.railStatusMeta.textContent, /4 秒/);
  hide();
  Object.assign(backend, { data: healthy, online: true, phase: "running", pid: 305, nativeRestarts: 3, message: "" });
  await poll();
  assert.match(elements.railStatusMeta.textContent, /4 秒/);
  show();
  await poll();
  assert.equal(elements.servicePid.textContent, 305);
  assert.equal(elements.restartCount.textContent, "3");
  assert.match(elements.diagnosticsPreview.textContent, /pid=100 意外退出/);
  assert.equal(elements.railStatusTitle.textContent, "服务运行中");
  await elements.stopServiceButton.click();
  assert.equal(elements.stopServiceButton.disabled, true);
  await refresh();
  assert.equal(backend.restarts, 0);
  assert.equal(elements.railStatusTitle.textContent, "服务已停止");
  console.log("PASS read-only polling, hidden recovery, invalid snapshot and user stop");
}

{
  const { backend, elements, startup, refresh } = desktop();
  await startup();
  let release;
  const gate = new Promise((resolve) => { release = resolve; });
  backend.start = async () => { await gate; backend.online = true; };
  const restart = elements.restartServiceButton.click();
  await refresh();
  await elements.restartServiceButton.click();
  release();
  await restart;
  assert.equal(backend.restarts, 1);
  assert.equal(elements.restartServiceButton.disabled, false);
  backend.online = false;
  backend.start = async () => {};
  await elements.restartServiceButton.click();
  assert.match(elements.toast.textContent, /启动超时/);
  backend.start = async () => Object.assign(backend, { pid: null, phase: "backoff", message: "受管服务意外退出" });
  await elements.restartServiceButton.click();
  assert.equal(elements.toast.textContent, backend.message);
  console.log("PASS overlapping manual operations, immediate exit and bounded startup");
}
