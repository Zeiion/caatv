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
