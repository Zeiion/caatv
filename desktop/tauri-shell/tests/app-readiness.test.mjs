import assert from "node:assert/strict";
import fs from "node:fs";
import test from "node:test";
import vm from "node:vm";

function mockElement() {
  return {
    addEventListener() {},
    classList: {
      add() {},
      contains() { return false; },
      remove() {},
      toggle() {},
    },
    dataset: {},
    setAttribute() {},
    textContent: "",
    disabled: false,
    contentWindow: {},
    src: "",
  };
}

function loadDesktopAppTestAPI() {
  const elements = new Map();
  const document = {
    addEventListener() {},
    getElementById(id) {
      if (!elements.has(id)) {
        elements.set(id, mockElement());
      }
      return elements.get(id);
    },
    querySelectorAll() { return []; },
  };
  const window = {
    __TAURI__: {},
    addEventListener() {},
    clearInterval() {},
    clearTimeout() {},
    open() {},
    setInterval() { return 1; },
    setTimeout() { return 1; },
  };
  const context = vm.createContext({
    __CAATV_DESKTOP_TEST__: true,
    console,
    crypto: { randomUUID: () => "test-uuid" },
    document,
    globalThis: null,
    Math,
    URL,
    URLSearchParams,
    window,
  });
  context.globalThis = context;
  const source = fs.readFileSync(new URL("../ui/app.js", import.meta.url), "utf8");
  vm.runInContext(source, context, { filename: "desktop/tauri-shell/ui/app.js" });
  return context.__castDesktopTest;
}

const api = loadDesktopAppTestAPI();

test("only an active pending or presented Tauri media target is routable", () => {
  const base = {
    active: true,
    id: "cast-a",
    mode: "media",
    presentationStatus: "pending",
    presentationSeq: 7,
    receiverKind: "",
  };
  assert.deepEqual(
    JSON.parse(JSON.stringify(api.castPresentationTargetFromStatus(base))),
    { castId: "cast-a", presentationSeq: 7, awaitingContentReady: true },
  );
  assert.equal(
    api.castPresentationTargetFromStatus({ ...base, presentationStatus: "presented" }).awaitingContentReady,
    false,
  );
  for (const stale of [
    { ...base, active: false },
    { ...base, mode: "page" },
    { ...base, receiverKind: "browser" },
    { ...base, presentationStatus: "error" },
    { ...base, id: "" },
    { ...base, presentationSeq: 0 },
  ]) {
    assert.equal(api.castPresentationTargetFromStatus(stale), null);
  }
});

test("cast iframe URL carries the exact cast identity and presentation sequence", () => {
  const query = api.castRouteQuery({ castId: "cast/a b", presentationSeq: 7 });
  const params = new URLSearchParams(query);
  assert.equal(params.get("receiver"), "tauri");
  assert.equal(params.get("caatvCast"), "cast/a b");
  assert.equal(params.get("caatvPresentationSeq"), "7");
});

test("content ready requires exact iframe source, origin, heartbeat, target and probe", () => {
  const frameWindow = {};
  const target = { castId: "cast-a", presentationSeq: 7, awaitingContentReady: true };
  const probe = { key: api.castPresentationKey(target), probeId: "probe-a" };
  const exact = {
    source: frameWindow,
    origin: "http://127.0.0.1:4545",
    data: {
      type: "caatv:cast-content-ready:v1",
      castId: "cast-a",
      presentationSeq: 7,
      probeId: "probe-a",
      heartbeat: true,
    },
  };
  assert.equal(api.castContentReadyMessageMatchesTarget(exact, target, probe, frameWindow), true);

  const mutations = [
    { ...exact, source: {} },
    { ...exact, origin: "http://localhost:4545" },
    { ...exact, data: { ...exact.data, heartbeat: false } },
    { ...exact, data: { ...exact.data, castId: "cast-b" } },
    { ...exact, data: { ...exact.data, presentationSeq: 8 } },
    { ...exact, data: { ...exact.data, probeId: "old-probe" } },
  ];
  for (const stale of mutations) {
    assert.equal(api.castContentReadyMessageMatchesTarget(stale, target, probe, frameWindow), false);
  }
});

test("Stop or presented state rejects a late ready response", () => {
  const frameWindow = {};
  const pending = { castId: "cast-a", presentationSeq: 7, awaitingContentReady: true };
  const presented = { ...pending, awaitingContentReady: false };
  const probe = { key: api.castPresentationKey(pending), probeId: "probe-a" };
  const event = {
    source: frameWindow,
    origin: "http://127.0.0.1:4545",
    data: {
      type: "caatv:cast-content-ready:v1",
      castId: "cast-a",
      presentationSeq: 7,
      probeId: "probe-a",
      heartbeat: true,
    },
  };

  assert.equal(api.castContentReadyMessageMatchesTarget(event, null, probe, frameWindow), false);
  assert.equal(api.castContentReadyMessageMatchesTarget(event, presented, probe, frameWindow), false);
});

test("Windows native presentation verifies the exact HWND visibility and target coverage", () => {
  const source = fs.readFileSync(new URL("../src-tauri/src/main.rs", import.meta.url), "utf8");
  const start = source.indexOf("fn verify_cast_window_presentation(");
  const end = source.indexOf("fn restore_cast_window(", start);
  assert.ok(start >= 0 && end > start, "native presentation verifier must exist");
  const body = source.slice(start, end);
  for (const contract of [
    "window.hwnd()",
    "is_window_visible(hwnd)",
    "is_iconic(hwnd)",
    "get_window_rect(hwnd",
    "get_window_long_w(hwnd, -20)",
    "(foreground || topmost)",
    "cast_window_rect_matches_bounds(rect, bounds)",
    "intersection_area.saturating_mul(100) >= target_area.saturating_mul(90)",
    "intersection_area.saturating_mul(100) >= window_area.saturating_mul(90)",
  ]) {
    assert.ok(body.includes(contract), `native presentation verifier missing: ${contract}`);
  }
  assert.match(
    body,
    /get_foreground_window\(\)\s*}\s*==\s*hwnd/,
    "native presentation verifier must compare the actual foreground HWND",
  );
  const presentStart = source.indexOf("fn present_cast_window_impl(");
  const presentEnd = source.indexOf("fn verify_cast_window_presentation(", presentStart);
  const presentBody = source.slice(presentStart, presentEnd);
  assert.ok(presentBody.includes("verify_cast_window_presentation(&window, target_bounds)?"));
  const presentOrder = [
    "is_maximized()",
    "is_always_on_top()",
    "set_fullscreen(false)",
    "unmaximize()",
    "set_position(",
    "set_size(",
    "set_always_on_top(true)",
    "set_fullscreen(true)",
    "set_focus()",
    "verify_cast_window_presentation(&window, target_bounds)?",
  ];
  let cursor = -1;
  for (const contract of presentOrder) {
    const next = presentBody.indexOf(contract, cursor + 1);
    assert.ok(next > cursor, `native presentation order missing or invalid: ${contract}`);
    cursor = next;
  }

  const restoreStart = source.indexOf("fn restore_cast_window_impl(");
  const restoreEnd = source.indexOf("fn show_main_window_impl(", restoreStart);
  assert.ok(restoreStart >= 0 && restoreEnd > restoreStart, "native window restore implementation must exist");
  const restoreBody = source.slice(restoreStart, restoreEnd);
  const restoreOrder = [
    "set_fullscreen(false)",
    "set_always_on_top(false)",
    "unmaximize()",
    "set_position(state.position)",
    "set_size(state.size)",
    "if state.fullscreen",
    "else if state.maximized",
    ".maximize()",
    "set_always_on_top(state.always_on_top)",
  ];
  cursor = -1;
  for (const contract of restoreOrder) {
    const next = restoreBody.indexOf(contract, cursor + 1);
    assert.ok(next > cursor, `native restore order missing or invalid: ${contract}`);
    cursor = next;
  }
});

test("presented Tauri media is continuously revalidated and fails visibly", () => {
  const source = fs.readFileSync(new URL("../src-tauri/src/main.rs", import.meta.url), "utf8");
  const helperStart = source.indexOf("fn maintain_presented_cast_window_from_monitor(");
  const helperEnd = source.indexOf("fn mark_cast_window_presented(", helperStart);
  assert.ok(helperStart >= 0 && helperEnd > helperStart, "presented-window monitor helper must exist");
  const helper = source.slice(helperStart, helperEnd);
  assert.ok(helper.includes("verify_cast_window_presentation(&window, bounds)"));
  assert.ok(helper.includes("present_cast_window_impl(&app_for_check, bounds)"));

  const monitorStart = source.indexOf("fn setup_cast_monitor(");
  const monitorEnd = source.indexOf("fn setup_tray(", monitorStart);
  const monitor = source.slice(monitorStart, monitorEnd);
  for (const contract of [
    'status.presentation_status == "presented"',
    "maintain_presented_cast_window_from_monitor(",
    "local_cast_presentation_error(&status, &error)",
    "restore_cast_window_from_monitor(&app)",
  ]) {
    assert.ok(monitor.includes(contract), `presented Tauri watchdog missing: ${contract}`);
  }
});
