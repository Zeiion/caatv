import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import vm from "node:vm";

class FakeEvents {
  constructor() {
    this.listeners = new Map();
  }

  addEventListener(type, listener, capture = false) {
    const entries = this.listeners.get(type) || [];
    entries.push({ listener, capture: capture === true });
    this.listeners.set(type, entries);
  }

  removeEventListener(type, listener, capture = false) {
    const entries = this.listeners.get(type) || [];
    this.listeners.set(type, entries.filter((entry) => entry.listener !== listener || entry.capture !== (capture === true)));
  }

  dispatch(type, properties = {}) {
    const event = {
      type,
      defaultPrevented: false,
      immediateStopped: false,
      preventDefault() { this.defaultPrevented = true; },
      stopImmediatePropagation() { this.immediateStopped = true; },
      ...properties,
    };
    const entries = this.listeners.get(type) || [];
    for (const entry of [...entries.filter((item) => item.capture), ...entries.filter((item) => !item.capture)]) {
      entry.listener(event);
      if (event.immediateStopped) break;
    }
    return event;
  }
}

class FakeButton {
  constructor(dataset, text = "快进 10 秒") {
    this.dataset = { ...dataset };
    this.textContent = text;
    this.disabled = false;
    this.isConnected = true;
    this.attributes = new Map([["aria-label", `${text}，长按预览`]]);
    this.capturedPointer = null;
  }

  closest(selector) { return selector === "[data-hold-seek]" ? this : null; }
  getAttribute(name) { return this.attributes.has(name) ? this.attributes.get(name) : null; }
  setAttribute(name, value) { this.attributes.set(name, String(value)); }
  removeAttribute(name) { this.attributes.delete(name); }
  setPointerCapture(pointerId) { this.capturedPointer = pointerId; }
  releasePointerCapture(pointerId) { if (this.capturedPointer === pointerId) this.capturedPointer = null; }
}

const wait = (milliseconds) => new Promise((resolve) => setTimeout(resolve, milliseconds));
const root = new FakeEvents();
const documentEvents = new FakeEvents();
documentEvents.hidden = false;
const browserWindow = {
  setTimeout,
  clearTimeout,
  setInterval,
  clearInterval,
};
const context = vm.createContext({
  window: browserWindow,
  document: documentEvents,
  performance,
  console,
  Math,
  Number,
  String,
  Promise,
});
const source = await readFile(new URL("../ui/static/assets/hold-seek.js", import.meta.url), "utf8");
vm.runInContext(source, context, { filename: "hold-seek.js" });

const commits = [];
browserWindow.CAATVHoldSeek.install({
  root,
  formatSeconds: (value) => `${Math.floor(value / 60)}:${String(Math.floor(value % 60)).padStart(2, "0")}`,
  commit: (detail) => commits.push(detail),
});

const shortButton = new FakeButton({
  holdSeek: "",
  holdSeekKind: "video",
  holdSeekDirection: "1",
  holdSeekPosition: "120",
  holdSeekDuration: "600",
  holdSeekTarget: "page-short",
});
root.dispatch("pointerdown", { target: shortButton, pointerId: 1, clientX: 20, clientY: 20, button: 0, isPrimary: true });
await wait(40);
root.dispatch("pointerup", { target: shortButton, pointerId: 1, clientX: 20, clientY: 20 });
const shortClick = root.dispatch("click", { target: shortButton });
assert.equal(commits.length, 0, "short press must remain the existing click action");
assert.equal(shortClick.defaultPrevented, false, "short click must not be suppressed");

const longButton = new FakeButton({
  holdSeek: "",
  holdSeekKind: "video",
  holdSeekDirection: "1",
  holdSeekPosition: "120",
  holdSeekDuration: "600",
  holdSeekTarget: "page-long",
});
root.dispatch("pointerdown", { target: longButton, pointerId: 2, clientX: 20, clientY: 20, button: 0, isPrimary: true });
await wait(710);
assert.equal(longButton.dataset.holdSeekActive, "true", "long press must show an in-place preview");
assert.match(longButton.getAttribute("aria-label"), /^松手跳到 /, "preview must expose its target to assistive technology");
root.dispatch("pointerup", { target: longButton, pointerId: 2, clientX: 20, clientY: 20 });
const longClick = root.dispatch("click", { target: longButton });
assert.equal(commits.length, 1, "long press must submit exactly one final seek");
assert.equal(commits[0].kind, "video");
assert.equal(commits[0].targetId, "page-long");
assert.ok(commits[0].value >= 140 && commits[0].value <= 600, "long press target must advance from the original position");
assert.equal(longClick.defaultPrevented, true, "synthetic click after long press must be suppressed");
assert.equal(longButton.textContent, "快进 10 秒", "button label must be restored after release");
assert.equal(longButton.getAttribute("aria-label"), "快进 10 秒，长按预览", "accessible label must be restored after release");

const movedButton = new FakeButton({
  holdSeek: "",
  holdSeekKind: "media_session",
  holdSeekDirection: "-1",
  holdSeekPosition: "120",
  holdSeekDuration: "600",
  holdSeekTarget: "session-moved",
}, "快退 10 秒");
root.dispatch("pointerdown", { target: movedButton, pointerId: 3, clientX: 20, clientY: 20, button: 0, isPrimary: true });
root.dispatch("pointermove", { target: movedButton, pointerId: 3, clientX: 50, clientY: 20 });
root.dispatch("pointerup", { target: movedButton, pointerId: 3, clientX: 50, clientY: 20 });
const movedClick = root.dispatch("click", { target: movedButton });
assert.equal(commits.length, 1, "movement cancellation must not seek");
assert.equal(movedClick.defaultPrevented, true, "movement cancellation must not fall through to the short click");

const boundaryButton = new FakeButton({
  holdSeek: "",
  holdSeekKind: "media_session",
  holdSeekDirection: "1",
  holdSeekPosition: "595",
  holdSeekDuration: "600",
  holdSeekTarget: "session-boundary",
});
root.dispatch("pointerdown", { target: boundaryButton, pointerId: 4, clientX: 20, clientY: 20, button: 0, isPrimary: true });
await wait(460);
root.dispatch("pointerup", { target: boundaryButton, pointerId: 4, clientX: 20, clientY: 20 });
assert.equal(commits.length, 2);
assert.equal(commits[1].value, 600, "preview must clamp to the media duration");

console.log("Hold seek interaction tests passed (short, long, movement cancel, boundary clamp).");
