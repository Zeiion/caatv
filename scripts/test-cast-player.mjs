import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { dirname, join } from "node:path";
import vm from "node:vm";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const castSource = readFileSync(join(root, "ui/static/assets/cast.js"), "utf8");
const castHTML = readFileSync(join(root, "ui/static/cast.html"), "utf8");
const hlsVendor = readFileSync(join(root, "ui/static/assets/vendor/hls.min.js"), "utf8");
const dashVendor = readFileSync(join(root, "ui/static/assets/vendor/dash.mediaplayer.min.js"), "utf8");

assert.ok(castHTML.indexOf("/assets/vendor/hls.min.js") < castHTML.indexOf("/assets/cast.js"), "HLS engine must load before cast.js");
assert.ok(castHTML.indexOf("/assets/vendor/dash.mediaplayer.min.js") < castHTML.indexOf("/assets/cast.js"), "DASH engine must load before cast.js");
new vm.Script(hlsVendor, { filename: "hls.min.js" });
new vm.Script(dashVendor, { filename: "dash.mediaplayer.min.js" });
const vendorGlobals = {
  Blob,
  URL,
  console,
  navigator: { userAgent: "CAATV cast player verification" },
  location: { protocol: "http:" },
  getComputedStyle() {
    return { getPropertyValue() { return ""; } };
  },
  document: {
    createElement() {
      return { canPlayType() { return ""; } };
    },
  },
  setTimeout,
  clearTimeout,
};
vendorGlobals.self = vendorGlobals;
vendorGlobals.window = vendorGlobals;
const vendorContext = vm.createContext(vendorGlobals);
new vm.Script(hlsVendor, { filename: "hls.min.js" }).runInContext(vendorContext);
try {
  new vm.Script(dashVendor, { filename: "dash.mediaplayer.min.js" }).runInContext(vendorContext);
} catch (error) {
  assert.fail(`vendored dashjs failed to initialize: ${error?.message || error}`);
}
assert.equal(typeof vendorContext.Hls, "function", "vendored hls.js must expose the Hls browser global");
assert.equal(typeof vendorContext.dashjs?.MediaPlayer, "function", "vendored dashjs must expose the MediaPlayer browser global");
assert.ok(vendorContext.Hls.Events?.MEDIA_ATTACHED && vendorContext.Hls.Events?.MANIFEST_PARSED && vendorContext.Hls.Events?.ERROR);
assert.ok(vendorContext.dashjs.MediaPlayer.events?.ERROR);
assert.ok(vendorContext.dashjs.MediaPlayer.events?.STREAM_INITIALIZED || vendorContext.dashjs.MediaPlayer.events?.PLAYBACK_METADATA_LOADED);

class FakeClassList {
  constructor() {
    this.values = new Set();
  }

  add(...values) {
    values.forEach((value) => this.values.add(value));
  }

  remove(...values) {
    values.forEach((value) => this.values.delete(value));
  }

  contains(value) {
    return this.values.has(value);
  }

  toggle(value, force) {
    const enabled = force === undefined ? !this.values.has(value) : Boolean(force);
    if (enabled) {
      this.values.add(value);
    } else {
      this.values.delete(value);
    }
    return enabled;
  }
}

function fakeElement() {
  return {
    classList: new FakeClassList(),
    style: { setProperty() {} },
    addEventListener() {},
    removeAttribute(name) {
      if (name === "src") {
        this.src = "";
      }
    },
    requestFullscreen() {
      return Promise.resolve();
    },
    textContent: "",
    href: "",
  };
}

function fakeVideo() {
  const video = fakeElement();
  const listeners = new Map();
  Object.assign(video, {
    paused: true,
    ended: false,
    error: null,
    readyState: 0,
    currentTime: 0,
    duration: 180,
    playbackRate: 1,
    volume: 0.5,
    muted: false,
    src: "",
    loadCount: 0,
    playCount: 0,
    pauseCount: 0,
    canPlayType() {
      return "";
    },
    addEventListener(type, handler) {
      const handlers = listeners.get(type) || [];
      handlers.push(handler);
      listeners.set(type, handlers);
    },
    dispatch(type) {
      for (const handler of listeners.get(type) || []) {
        handler({ type, target: this });
      }
    },
    load() {
      this.loadCount += 1;
    },
    play() {
      this.playCount += 1;
      this.paused = false;
      this.readyState = 3;
      return Promise.resolve();
    },
    pause() {
      this.pauseCount += 1;
      this.paused = true;
    },
  });
  return video;
}

const hlsInstances = [];
class FakeHls {
  static Events = {
    MEDIA_ATTACHED: "mediaAttached",
    MANIFEST_PARSED: "manifestParsed",
    ERROR: "error",
  };

  static isSupported() {
    return true;
  }

  constructor() {
    this.handlers = new Map();
    this.destroyed = false;
    hlsInstances.push(this);
  }

  on(event, handler) {
    this.handlers.set(event, handler);
  }

  attachMedia(video) {
    this.video = video;
    this.handlers.get(FakeHls.Events.MEDIA_ATTACHED)?.();
  }

  loadSource(url) {
    this.url = url;
    this.handlers.get(FakeHls.Events.MANIFEST_PARSED)?.();
  }

  destroy() {
    this.destroyed = true;
    this.handlers.clear();
  }
}

const dashInstances = [];
function DashMediaPlayer() {
  return {
    create() {
      const player = {
        handlers: new Map(),
        resetCalled: false,
        on(event, handler) {
          this.handlers.set(event, handler);
        },
        initialize(video, url, autoplay) {
          this.video = video;
          this.url = url;
          this.autoplay = autoplay;
          this.handlers.get(DashMediaPlayer.events.STREAM_INITIALIZED)?.();
        },
        reset() {
          this.resetCalled = true;
          this.handlers.clear();
        },
      };
      dashInstances.push(player);
      return player;
    },
  };
}
DashMediaPlayer.events = {
  STREAM_INITIALIZED: "streamInitialized",
  ERROR: "error",
};

const receiverReports = [];
const parentMessages = [];
let probeStatus = null;
let probeFetchFails = false;
let probeHeartbeatStatus = null;
let probeHeartbeatFails = false;
let timerSequence = 0;
const pendingTimeouts = new Map();
function runTimeouts(delay) {
  const due = [...pendingTimeouts.entries()].filter(([, timeout]) => timeout.delay === delay);
  for (const [id, timeout] of due) {
    pendingTimeouts.delete(id);
    timeout.callback();
  }
}
const document = {
  fullscreenElement: null,
  addEventListener() {},
};
const parentWindow = {
  postMessage(message, origin) {
    parentMessages.push({ message, origin });
  },
};
const window = {
  location: { href: "http://127.0.0.1/cast?receiver=tauri&caatvCast=cast-1&caatvPresentationSeq=7" },
  parent: parentWindow,
  Hls: FakeHls,
  dashjs: { MediaPlayer: DashMediaPlayer },
  MediaSource: class MediaSource {},
  addEventListener() {},
  clearTimeout(id) {
    pendingTimeouts.delete(id);
  },
  close() {},
  setInterval() {
    return 0;
  },
  setTimeout(callback, delay = 0) {
    timerSequence += 1;
    pendingTimeouts.set(timerSequence, { callback, delay });
    return timerSequence;
  },
};

const context = vm.createContext({
  Blob,
  URL,
  console,
  document,
  navigator: {},
  self: window,
  window,
  fetch: async (url, options = {}) => {
    if (url === "/api/cast/status") {
      if (probeFetchFails) {
        throw new Error("status unavailable");
      }
      return { ok: true, async json() { return probeStatus || {}; } };
    }
    if (url === "/api/cast/receiver" && options.body) {
      const report = JSON.parse(options.body);
      receiverReports.push(report);
      if (report.id && report.status === "loading" && report.contentReadyHeartbeat) {
        if (probeHeartbeatFails) {
          throw new Error("heartbeat unavailable");
        }
        return { ok: true, async json() { return probeHeartbeatStatus || {}; } };
      }
    }
    return { ok: true, async json() { return {}; } };
  },
});

const instrumentedSource = `${castSource}\n;globalThis.__castTest = {
  configure(ui) { Object.assign(castUI, ui); },
  bindEvents() { bindReceiverStateEvents(); },
  render(status) { renderCastStatus(status); },
  report(status, force = true) { reportReceiverState(status, force); },
  probe(event) { return handleTauriContentProbe(event); },
  kind() { return castAdaptiveKind; },
  guardTimer() { return castSoundProgressGuardTimer; },
  currentStatus() { return currentReceiverStatus(); },
  soundBlocked() { return castSoundBlocked; },
  timeline(now) { return observeCastMediaTimeline(now); },
  resetTimeline() { resetCastMediaTimelineWatchdog(); },
  timelineFrozen() { return castMediaTimelineFrozen; },
  retry() { return castMediaRetry; },
  retryTimer() { return castMediaRetryTimer; }
};`;
new vm.Script(instrumentedSource, { filename: "cast.js" }).runInContext(context);

const video = fakeVideo();
const ui = {
  idle: fakeElement(),
  stage: fakeElement(),
  video,
  frame: fakeElement(),
  externalPanel: fakeElement(),
  title: fakeElement(),
  source: fakeElement(),
  openLink: fakeElement(),
  gate: fakeElement(),
};
ui.gate.classList.add("hidden");
context.__castTest.configure(ui);
context.__castTest.bindEvents();

context.__castTest.render({
  active: true,
  id: "cast-1",
  url: "https://media.example.test/live?id=1",
  title: "HLS Live",
  mode: "media",
  contentType: "application/x-mpegURL",
  receiverKind: "tauri",
  commandSeq: 1,
  command: "load",
});
await Promise.resolve();
assert.equal(context.__castTest.kind(), "hls");
assert.equal(hlsInstances.length, 1);
assert.equal(hlsInstances[0].url, "https://media.example.test/live?id=1");
assert.ok(context.__castTest.guardTimer(), "sound-on play resolution must arm the progress guard");
context.__castTest.report("playing");
let playbackEvidence = receiverReports.at(-1).receiverMediaEvidence;
assert.deepEqual({
  engine: playbackEvidence.playbackEngine,
  muted: playbackEvidence.muted,
  volume: playbackEvidence.volume,
  soundBlocked: playbackEvidence.soundBlocked,
}, { engine: "hls", muted: false, volume: 0.5, soundBlocked: false }, "HLS heartbeat must expose the exact engine and audio state");
const stalledPlayCount = video.playCount;
runTimeouts(1800);
await Promise.resolve();
assert.equal(video.muted, true, "resolved sound-on playback without progress must retry muted");
assert.equal(video.playCount, stalledPlayCount + 1, "the stalled guard must retry playback exactly once");
assert.equal(ui.gate.classList.contains("hidden"), false, "muted recovery must expose the restore-sound gate");
context.__castTest.report("playing");
playbackEvidence = receiverReports.at(-1).receiverMediaEvidence;
assert.equal(playbackEvidence.muted, true, "muted recovery heartbeat must remain observable to the Host");
assert.equal(playbackEvidence.soundBlocked, true, "policy-muted recovery must be distinguishable from a user mute");
assert.equal(context.__castTest.soundBlocked(), true);
runTimeouts(1800);
assert.equal(video.playCount, stalledPlayCount + 1, "the stalled guard must not loop");

hlsInstances[0].handlers.get(FakeHls.Events.ERROR)?.("error", { fatal: true, details: "fatal test" });
assert.equal(hlsInstances[0].destroyed, true, "fatal playback failure must destroy the HLS engine");
assert.equal(context.__castTest.kind(), "");
assert.equal(receiverReports.at(-1).clearReceiverMediaEvidence, true, "fatal teardown must explicitly clear Host playback evidence");
assert.equal(receiverReports.at(-1).receiverMediaEvidence, undefined, "fatal teardown must not retain a prior engine snapshot");

context.__castTest.render({
  active: true,
  id: "cast-1-retry",
  url: "https://media.example.test/live?id=1",
  title: "HLS Live",
  mode: "media",
  contentType: "application/vnd.apple.mpegurl",
  receiverKind: "tauri",
  commandSeq: 2,
  command: "load",
});
await Promise.resolve();
assert.equal(hlsInstances.length, 2);
const progressingPlayCount = video.playCount;
video.currentTime += 1;
runTimeouts(1800);
await Promise.resolve();
assert.equal(video.muted, false, "normally advancing playback must remain sound-on");
assert.equal(video.playCount, progressingPlayCount, "normally advancing playback must not retry");

context.__castTest.resetTimeline();
const freezeReportsBefore = receiverReports.length;
assert.equal(context.__castTest.timeline(1000), false, "timeline watchdog must establish a baseline first");
assert.equal(context.__castTest.timeline(36001), true, "a fixed finite timeline beyond 35 seconds must freeze");
assert.equal(context.__castTest.timelineFrozen(), true);
assert.equal(context.__castTest.currentStatus(), "error", "a silent decoder freeze must stop reporting playing");
assert.equal(receiverReports.length, freezeReportsBefore + 1, "timeline freeze must report exactly once");
assert.match(receiverReports.at(-1).error, /35 秒未推进/);

video.currentTime += 1;
assert.equal(context.__castTest.timeline(37000), false, "real progress must clear the frozen state");
assert.equal(context.__castTest.timelineFrozen(), false);
video.muted = true;
video.volume = 0;
assert.equal(context.__castTest.timeline(73001), true, "muted volume=0 playback must use the same freeze watchdog");
assert.equal(context.__castTest.currentStatus(), "error");
video.muted = false;
video.volume = 0.5;

context.__castTest.render({
  active: true,
  id: "cast-buffering",
  url: "https://media.example.test/live?id=buffering",
  title: "HLS Buffering",
  mode: "media",
  contentType: "application/vnd.apple.mpegurl",
  receiverKind: "tauri",
  commandSeq: 3,
  command: "load",
});
await Promise.resolve();
assert.equal(hlsInstances[1].destroyed, true, "a new stream must destroy the prior HLS generation");
assert.ok(context.__castTest.guardTimer(), "buffering scenario must begin with an armed guard");
const bufferingPlayCount = video.playCount;
video.dispatch("waiting");
assert.equal(context.__castTest.guardTimer(), 0, "a real buffering event must cancel the sound-output guard");
assert.equal(context.__castTest.currentStatus(), "loading", "buffering must remain unhealthy even when readyState is still high");
video.dispatch("timeupdate");
assert.equal(context.__castTest.currentStatus(), "loading", "a same-position timeupdate must not hide a stall");
video.currentTime += 0.1;
video.dispatch("timeupdate");
assert.equal(context.__castTest.currentStatus(), "playing", "actual media progress must clear the stall state");
runTimeouts(1800);
assert.equal(video.muted, false, "ordinary buffering must not force muted playback");
assert.equal(video.playCount, bufferingPlayCount, "ordinary buffering must not retry playback");

context.__castTest.render({
  active: true,
  id: "cast-2",
  url: "https://media.example.test/manifest?id=2",
  title: "DASH Feature",
  mode: "media",
  contentType: "application/dash+xml",
  receiverKind: "tauri",
  commandSeq: 4,
  command: "load",
});
await Promise.resolve();
assert.equal(hlsInstances[2].destroyed, true, "switching protocols must destroy the HLS engine");
assert.equal(context.__castTest.kind(), "dash");
assert.equal(dashInstances.length, 1);
assert.equal(dashInstances[0].url, "https://media.example.test/manifest?id=2");
assert.equal(dashInstances[0].autoplay, false);
assert.ok(context.__castTest.guardTimer(), "each new player generation may arm one guard");
context.__castTest.report("playing");
playbackEvidence = receiverReports.at(-1).receiverMediaEvidence;
assert.equal(playbackEvidence.playbackEngine, "dash", "DASH heartbeat must expose the dash engine");

const stoppedPlayCount = video.playCount;
context.__castTest.render({ active: false });
assert.equal(dashInstances[0].resetCalled, true, "stopping cast must reset the DASH engine");
assert.equal(context.__castTest.kind(), "");
assert.equal(video.src, "");
assert.equal(context.__castTest.guardTimer(), 0, "Stop must clear the pending progress guard");
runTimeouts(1800);
assert.equal(video.playCount, stoppedPlayCount, "a cleared guard must not fire after Stop");

context.__castTest.render({
  active: true,
  id: "cast-stable-recovery",
  url: "https://media.example.test/live?id=stable-recovery",
  title: "HLS Stable Recovery",
  mode: "media",
  contentType: "application/vnd.apple.mpegurl",
  receiverKind: "tauri",
  commandSeq: 5,
  command: "load",
});
await Promise.resolve();
let activeHls = hlsInstances.at(-1);
activeHls.handlers.get(FakeHls.Events.ERROR)?.("error", { fatal: true, details: "recoverable fatal" });
assert.equal(context.__castTest.retry(), 1, "the first adaptive fatal error must consume one retry");
runTimeouts(1000);
await Promise.resolve();
activeHls = hlsInstances.at(-1);
video.dispatch("canplay");
video.dispatch("play");
assert.equal(context.__castTest.retry(), 1, "canplay/play alone must not reset the adaptive retry budget");
video.currentTime = 20;
video.dispatch("timeupdate");
video.currentTime = 20.45;
video.dispatch("timeupdate");
assert.equal(context.__castTest.retry(), 1, "one short progress sample is not stable playback");
video.currentTime = 21.1;
video.dispatch("timeupdate");
assert.equal(context.__castTest.retry(), 0, "multiple advancing samples in the same generation must reset the retry budget");
activeHls.handlers.get(FakeHls.Events.ERROR)?.("error", { fatal: true, details: "fatal after stable progress" });
assert.equal(context.__castTest.retry(), 1, "a fatal error after stable playback must begin a fresh retry budget");

async function verifyBoundedPostPlayFatalRetries({ id, url, contentType, instances, emitFatal, wasDestroyed, commandSeq }) {
  const initialInstanceCount = instances.length;
  context.__castTest.render({
    active: true,
    id,
    url,
    title: `${id} Retry Bound`,
    mode: "media",
    contentType,
    receiverKind: "tauri",
    commandSeq,
    command: "load",
  });
  await Promise.resolve();

  for (let retry = 1; retry <= 3; retry += 1) {
    const player = instances.at(-1);
    video.dispatch("canplay");
    video.dispatch("play");
    assert.equal(context.__castTest.retry(), retry - 1, `${id}: play events must preserve retry ${retry - 1}`);
    emitFatal(player, retry);
    assert.equal(wasDestroyed(player), true, `${id}: fatal ${retry} must tear down its player generation`);
    assert.equal(context.__castTest.retry(), retry, `${id}: fatal ${retry} must consume retry ${retry}`);
    assert.ok(context.__castTest.retryTimer(), `${id}: retry ${retry} must be scheduled`);
    runTimeouts(1000 * 2 ** (retry - 1));
    await Promise.resolve();
  }

  const exhaustedPlayer = instances.at(-1);
  video.dispatch("canplay");
  video.dispatch("play");
  assert.equal(context.__castTest.retry(), 3, `${id}: post-play events must not replenish an exhausted retry budget`);
  emitFatal(exhaustedPlayer, 4);
  assert.equal(wasDestroyed(exhaustedPlayer), true, `${id}: the exhausted generation must be torn down`);
  assert.equal(context.__castTest.retryTimer(), 0, `${id}: exhaustion must not schedule a fourth retry`);
  assert.equal(instances.length, initialInstanceCount + 4, `${id}: at most three replacement players may be created`);
  assert.ok(receiverReports.some((report) => report.id === id && report.status === "error"), `${id}: exhaustion must report receiver error`);
}

await verifyBoundedPostPlayFatalRetries({
  id: "cast-hls-fatal-loop",
  url: "https://media.example.test/live?id=hls-fatal-loop",
  contentType: "application/vnd.apple.mpegurl",
  instances: hlsInstances,
  emitFatal(player, attempt) {
    player.handlers.get(FakeHls.Events.ERROR)?.("error", { fatal: true, details: `post-play fatal ${attempt}` });
  },
  wasDestroyed(player) {
    return player.destroyed;
  },
  commandSeq: 6,
});

await verifyBoundedPostPlayFatalRetries({
  id: "cast-dash-fatal-loop",
  url: "https://media.example.test/manifest?id=dash-fatal-loop",
  contentType: "application/dash+xml",
  instances: dashInstances,
  emitFatal(player, attempt) {
    player.handlers.get(DashMediaPlayer.events.ERROR)?.({ message: `post-play fatal ${attempt}` });
  },
  wasDestroyed(player) {
    return player.resetCalled;
  },
  commandSeq: 7,
});

FakeHls.isSupported = () => false;
context.__castTest.render({
  active: true,
  id: "cast-3",
  url: "https://media.example.test/live?id=unsupported",
  title: "Unsupported HLS",
  mode: "media",
  contentType: "application/vnd.apple.mpegurl",
  receiverKind: "tauri",
  commandSeq: 8,
  command: "load",
});
assert.ok(receiverReports.some((report) => report.id === "cast-3" && report.status === "error" && report.error.includes("不支持 HLS")));

context.__castTest.render({
  active: true,
  id: "cast-native",
  url: "https://media.example.test/movie.mp4",
  title: "Native MP4",
  mode: "media",
  contentType: "video/mp4",
  receiverKind: "tauri",
  commandSeq: 9,
  command: "load",
});
await Promise.resolve();
assert.equal(context.__castTest.kind(), "native");
context.__castTest.report("playing");
playbackEvidence = receiverReports.at(-1).receiverMediaEvidence;
assert.equal(playbackEvidence.playbackEngine, "native", "MP4 heartbeat must expose the native engine");
context.__castTest.render({ active: false });

const probeEvent = (data) => ({ source: parentWindow, origin: "tauri://localhost", data });
const exactProbe = {
  type: "caatv:cast-content-probe:v1",
  castId: "cast-1",
  presentationSeq: 7,
  probeId: "probe-exact",
};
probeStatus = { active: true, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 7 };

await context.__castTest.probe(probeEvent({ ...exactProbe, castId: "wrong-cast" }));
await context.__castTest.probe(probeEvent({ ...exactProbe, presentationSeq: 8 }));
assert.equal(parentMessages.length, 0, "wrong cast identity must not acknowledge content readiness");

probeStatus = { active: true, id: "other-cast", mode: "media", presentationStatus: "pending", presentationSeq: 7 };
await context.__castTest.probe(probeEvent(exactProbe));
probeStatus = { active: true, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 8 };
await context.__castTest.probe(probeEvent(exactProbe));
assert.equal(parentMessages.length, 0, "mismatched host status must not acknowledge content readiness");

probeStatus = { active: false, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 7 };
await context.__castTest.probe(probeEvent(exactProbe));
assert.equal(parentMessages.length, 0, "inactive/Stop state must not acknowledge content readiness");

probeStatus = { active: true, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 7 };
probeFetchFails = true;
await context.__castTest.probe(probeEvent(exactProbe));
probeFetchFails = false;
assert.equal(parentMessages.length, 0, "failed status verification must not acknowledge content readiness");

probeHeartbeatFails = true;
await context.__castTest.probe(probeEvent(exactProbe));
probeHeartbeatFails = false;
assert.equal(parentMessages.length, 0, "failed host heartbeat must not acknowledge content readiness");

probeHeartbeatStatus = { active: false, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 7 };
await context.__castTest.probe(probeEvent(exactProbe));
probeHeartbeatStatus = { active: true, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 8 };
await context.__castTest.probe(probeEvent(exactProbe));
assert.equal(parentMessages.length, 0, "inactive or superseded heartbeat responses must not acknowledge content readiness");

probeHeartbeatStatus = { active: true, id: "cast-1", mode: "media", presentationStatus: "pending", presentationSeq: 7 };
await context.__castTest.probe(probeEvent(exactProbe));
assert.deepEqual(JSON.parse(JSON.stringify(parentMessages)), [{
  message: {
    type: "caatv:cast-content-ready:v1",
    castId: "cast-1",
    presentationSeq: 7,
    probeId: "probe-exact",
    heartbeat: true,
  },
  origin: "tauri://localhost",
}]);
const contentReadyHeartbeats = receiverReports.filter((report) => report.id === "cast-1" && report.status === "loading" && report.contentReadyHeartbeat);
assert.ok(contentReadyHeartbeats.length >= 1, "content readiness must be preceded by a host heartbeat");
assert.deepEqual(JSON.parse(JSON.stringify(contentReadyHeartbeats.at(-1))), {
  id: "cast-1",
  receiverKind: "tauri",
  presentationSeq: 7,
  status: "loading",
  contentReadyHeartbeat: true,
}, "content-ready heartbeat must bind identity without carrying playback evidence");

console.log("cast adaptive player lifecycle: ok");
