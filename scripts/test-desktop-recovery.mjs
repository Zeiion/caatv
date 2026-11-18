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
    setAttribute(name, value) { this[name] = value; },
    removeAttribute(name) { delete this[name]; },
    replaceChildren() {},
    append() {},
  };
}

function desktop() {
  const elements = Object.fromEntries(Array.from(html.matchAll(/\bid="([^"]+)"/g), ([, id]) => [id, { ...element(), id }]));
  const backend = {
    online: false,
    ensureError: "",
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
          case "ensure_sidecar":
            if (backend.ensureError) throw backend.ensureError;
            backend.online = true;
            return 100;
          case "restart_sidecar":
            backend.restarts += 1;
            if (backend.restartError) throw backend.restartError;
            await backend.start();
            return 200 + backend.restarts;
          case "service_ready": return backend.online;
          case "sidecar_exit_reason": return backend.exitReason;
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
    refresh: () => elements.refreshButton.click(),
    signal: () => requestSignal,
  };
}

{
  const { backend, elements, startup, poll, refresh } = desktop();
  backend.ensureError = "Windows 安全防护已阻止内置服务（系统错误 226）";
  await startup();
  await poll();
  assert.equal(backend.restarts, 0);
  assert.match(elements.railStatusMeta.textContent, /226/);
  assert.equal(elements.refreshButton["aria-label"], "重试连接并恢复服务");

  backend.restartError = "127.0.0.1:4545 已被其他进程占用";
  await refresh();
  assert.equal(backend.restarts, 1);
  assert.match(elements.toast.textContent, /端口|4545/);
  assert.equal(elements.pairCodeButton.disabled, true);
  await poll();
  assert.equal(backend.restarts, 1);

  backend.restartError = "";
  await refresh();
  assert.equal(backend.restarts, 2);
  assert.equal(elements.toast.textContent, "本机服务已恢复");
  assert.equal(elements.railStatusTitle.textContent, "服务运行中");
  assert.equal(elements.pairCodeButton.disabled, false);
  await refresh();
  assert.equal(backend.restarts, 2);
  assert.equal(elements.toast.textContent, "状态已刷新");
  console.log("PASS startup failure, explicit retries, fresh errors and healthy refresh");
}

{
  const { backend, elements, startup, poll, refresh } = desktop();
  await startup();
  backend.online = false;
  await poll();
  assert.equal(backend.restarts, 0);
  let releaseRestart;
  const restartGate = new Promise((resolve) => { releaseRestart = resolve; });
  backend.start = async () => { await restartGate; backend.online = true; };
  const recovery = poll();
  const refreshDuringRecovery = refresh();
  await Promise.resolve();
  assert.equal(elements.restartServiceButton.disabled, true);
  await elements.restartServiceButton.click();
  releaseRestart();
  await Promise.all([recovery, refreshDuringRecovery]);
  assert.equal(backend.restarts, 1);
  assert.equal(elements.railStatusTitle.textContent, "服务运行中");
  assert.equal(elements.restartServiceButton.disabled, false);
  console.log("PASS automatic recovery and overlapping refresh/restart");
}

{
  const { backend, elements, startup, poll, refresh, signal } = desktop();
  await startup();
  backend.data = { unrelated: true };
  await refresh();
  assert.equal(backend.restarts, 0);
  assert.match(elements.railStatusMeta.textContent, /响应格式无效/);
  assert.ok(signal() instanceof AbortSignal);
  backend.data = healthy;
  await poll();
  assert.equal(elements.railStatusTitle.textContent, "服务运行中");
  backend.online = false;
  backend.start = async () => {};
  backend.exitReason = "内置服务启动后立即退出";
  await refresh();
  assert.equal(elements.toast.textContent, backend.exitReason);
  backend.exitReason = "";
  await refresh();
  assert.match(elements.toast.textContent, /启动超时/);
  console.log("PASS invalid snapshot, passive recovery, immediate exit and bounded startup");
}
