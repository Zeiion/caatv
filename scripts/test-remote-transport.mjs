// Run with node scripts/test-remote-transport.mjs (optional CAATV_CHROME).
// The real mobile page talks only to a loopback fixture. Browser-side fault
// injection gives deterministic deadlines and permits otherwise rare late events.
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import { base, launchReviewBrowser, startFixtureServer } from "./lib/ui-fixture.mjs";

let snapshot = base;
const { server, origin } = await startFixtureServer(() => snapshot);
let browser;
const errors = [];

async function phone({ holdFetch = false, legacy = false, path = "/remote?panel=remote" } = {}) {
  const context = await browser.newContext({
    isMobile: true, hasTouch: true, viewport: { width: 375, height: 812 }, serviceWorkers: "block",
  });
  const page = await context.newPage();
  page.on("pageerror", error => errors.push(error.message));
  await page.clock.install({ time: new Date("2026-01-01T01:00:00Z") });
  await page.clock.pauseAt(new Date("2026-01-01T01:00:01Z"));
  await page.addInitScript(({ holdFetch, legacy }) => {
    localStorage.setItem("caatv.token", "fixture-token");
    localStorage.setItem("caatv.v2.remoteMode", "touchpad");
    window.sockets = [];
    window.WebSocket = class extends EventTarget {
      static OPEN = 1;
      readyState = 0;
      sent = [];
      constructor(url) { super(); this.url = url; window.sockets.push(this); }
      open() { this.readyState = 1; this.dispatchEvent(new Event("open")); }
      send(value) {
        if (this.readyState !== 1) throw new Error("closed");
        const { type } = JSON.parse(value);
        this.sent.push(type);
        if (this.autoPong && type === "ping") queueMicrotask(() => this.receive("pong"));
      }
      receive(type) { this.dispatchEvent(new MessageEvent("message", { data: JSON.stringify({ type }) })); }
      close() { this.readyState = 3; this.dispatchEvent(new Event("close")); }
    };
    window.snapshots = [];
    if (legacy) window.AbortController = undefined;
    if (holdFetch) {
      const fetch = window.fetch.bind(window);
      window.fetch = (url, options) => {
        if (url !== "/api/bootstrap") return fetch(url, options);
        return new Promise(resolve => window.snapshots.push(data => {
          resolve(new Response(JSON.stringify(data), { headers: { "Content-Type": "application/json" } }));
        }));
      };
    }
  }, { holdFetch, legacy });
  await page.goto(origin + path);
  return { page, context };
}

const count = page => page.evaluate(() => sockets.length);
const inputs = (page, index) => page.evaluate(i => sockets[i].sent.filter(t => t.startsWith("pointer.")), index);
const status = page => page.locator("#connectionStatus").textContent();
const refresh = page => page.locator("#refreshButton").evaluate(button => button.click());
const acknowledge = page => page.evaluate(() => {
  const socket = sockets.at(-1);
  socket.open();
  socket.receive("pong");
});
const fire = (page, type) => page.evaluate(name => window.dispatchEvent(new Event(name)), type);
const waitSocket = page => page.waitForFunction(() => sockets.length > 0, null, { polling: 10 });
const reply = (page, index, data) => page.evaluate(([i, data]) => snapshots[i](data), [index, data]);

try {
  browser = await launchReviewBrowser();
  {
    const { page, context } = await phone();
    await waitSocket(page);
    await acknowledge(page);
    assert.equal(await status(page), "正在控制");
    await page.clock.runFor(6000);
    assert.deepEqual(await page.evaluate(() => sockets[0].sent), ["ping", "ping"]);
    await page.clock.runFor(4000); // HTTP continues to succeed, the silent socket stays OPEN.
    assert.equal(await status(page), "鼠标重连中");
    assert.equal(await count(page), 1);
    for (const [i, delay] of [750, 1500, 3000, 6000, 12000, 12000].entries()) {
      await refresh(page);
      await page.clock.runFor(delay - 1);
      assert.equal(await count(page), i + 1, "poll/manual refresh must respect the current backoff");
      await page.clock.runFor(1);
      assert.equal(await count(page), i + 2);
      if (i === 5) break;
      if (i === 0) {
        // An upgrade that never opens must time out as well.
        await page.clock.runFor(4000);
      } else {
        await page.evaluate(() => {
          const socket = sockets.at(-1);
          socket.open();
          socket.dispatchEvent(new Event("error"));
          socket.close();
        });
      }
    }
    await acknowledge(page);
    // The virtual clock can advance 12 seconds before a real loopback GET
    // completes. Let HTTP re-establish its independent status before the race.
    await refresh(page);
    await page.locator("#connectionStatus").filter({ hasText: "正在控制" }).waitFor();
    await page.evaluate(() => {
      const old = sockets[0];
      old.open(); old.receive("pong"); old.receive("device_removed"); old.close();
    });
    assert.equal(await status(page), "正在控制");
    assert.equal(await page.evaluate(() => localStorage.getItem("caatv.token")), "fixture-token");
    await page.clock.runFor(750);
    assert.equal(await count(page), 7);
    await context.close();
    console.log("PASS half-open and stalled upgrade deadlines, capped single retry, late old-socket events");
  }

  {
    const { page, context } = await phone();
    await waitSocket(page);
    await acknowledge(page);
    const box = await page.locator("#touchpad").boundingBox();
    const x = box.x + box.width / 2, y = box.y + box.height / 2;
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.clock.runFor(521);
    assert.deepEqual(await inputs(page, 0), ["pointer.down"]);
    await page.evaluate(() => {
      Object.defineProperty(document, "hidden", { configurable: true, value: true });
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await fire(page, "pagehide");
    await page.clock.runFor(30000);
    assert.deepEqual(await inputs(page, 0), ["pointer.down", "pointer.up"]);
    assert.equal(await count(page), 1);
    await page.mouse.up();
    await fire(page, "pageshow"); // Still hidden until the visibility event.
    await page.evaluate(() => {
      delete document.hidden;
      document.dispatchEvent(new Event("visibilitychange"));
    });
    await fire(page, "pageshow");
    assert.equal(await count(page), 2);
    // A finger goes down during the handshake. Its eventual up/long press
    // cannot become the first command on the recovered socket.
    await page.mouse.down();
    await acknowledge(page);
    await page.clock.runFor(550);
    await page.mouse.up();
    await page.clock.runFor(301);
    assert.deepEqual(await inputs(page, 1), []);
    // Disconnect during the double-tap recognition window.
    await page.touchscreen.tap(x, y);
    await context.setOffline(true);
    await page.waitForFunction(() => document.querySelector("#connectionStatus").textContent === "网络已断开");
    await page.clock.runFor(20000);
    assert.equal(await count(page), 2);
    assert.deepEqual(await inputs(page, 1), []);
    await context.setOffline(false);
    await page.waitForFunction(() => sockets.length === 3);
    await acknowledge(page);
    await page.clock.runFor(350);
    assert.deepEqual(await inputs(page, 2), []);
    await page.touchscreen.tap(x, y);
    await page.clock.runFor(301);
    assert.deepEqual(await inputs(page, 2), ["pointer.click"]);
    await page.mouse.move(x, y);
    await page.mouse.down();
    await page.evaluate(() => { sockets[2].bufferedAmount = 128; });
    await page.mouse.move(x + 12, y);
    await page.evaluate(() => { sockets[2].bufferedAmount = 0; });
    await page.mouse.move(x + 18, y);
    await page.mouse.up();
    assert.deepEqual(await inputs(page, 2), ["pointer.click", "pointer.move"]);
    await context.close();
    console.log("PASS background drag release, foreground and network recovery, no deferred clicks, drags or congested moves");
  }

  {
    const { page, context } = await phone({ holdFetch: true, legacy: true });
    await page.clock.runFor(8000);
    assert.equal(await page.evaluate(() => snapshots.length), 1, "slow HTTP poll must not overlap itself");
    await reply(page, 0, { ...base, deviceName: "慢速接收器" });
    await waitSocket(page);
    await acknowledge(page);
    assert.equal(await page.locator("#receiverName").innerText(), "慢速接收器");
    await page.evaluate(() => { sockets[0].autoPong = true; });
    await page.clock.runFor(3500 + 12000);
    assert.equal(await status(page), "状态待刷新");
    // The simulated WebView cannot abort a stuck GET. A new poll still proceeds.
    await page.clock.runFor(3500);
    assert.equal(await page.evaluate(() => snapshots.length), 3);
    await reply(page, 2, { ...base, deviceName: "刷新成功" });
    await reply(page, 1, { ...base, deviceName: "旧响应", paired: false });
    assert.equal(await page.locator("#receiverName").innerText(), "刷新成功");
    assert.equal(await status(page), "正在控制");
    assert.equal(await page.evaluate(() => localStorage.getItem("caatv.token")), "fixture-token");
    await context.close();
    console.log("PASS 8-second snapshot, hung request without AbortController, late HTTP reply isolation");
  }

  for (const [query, expected] of [["pairCode=001234&code=999999", "001234"], ["code=002345", "002345"], ["", "333333"]]) {
    snapshot = { ...base, paired: false, pairCode: "333333" };
    const { page, context } = await phone({ path: "/remote?" + query });
    const input = page.locator("#pairCodeInput");
    await input.waitFor({ state: "visible" });
    assert.equal(await input.inputValue(), expected);
    await input.fill("321");
    await page.clock.runFor(3500);
    assert.equal(await input.inputValue(), "321");
    assert.equal(await count(page), 0);
    await input.fill(expected);
    await page.route("**/api/pair", route => {
      assert.equal(route.request().postDataJSON().code, expected);
      snapshot = base;
      return route.fulfill({ json: { token: "new-pair" } });
    });
    await page.locator("#pairForm").evaluate(form => form.requestSubmit());
    await waitSocket(page);
    assert.equal(await page.evaluate(() => new URL(sockets[0].url).searchParams.get("token")), "new-pair");
    await context.close();
  }
  console.log("PASS QR pairCode, legacy code, server fallback and manual editing on the pairing screen");

  {
    // Install a previous shell with a recognisable cached script, then serve
    // the current release on the same origin, like an upgraded receiver.
    const worker = await readFile(new URL("../ui/static/sw.js", import.meta.url), "utf8");
    const previousWorker = worker.replace(/caatv-shell-v\d+/, "caatv-shell-v132")
      .replace(/remote-v2\.js\?v=\d+/, "remote-v2.js?v=132");
    const [serveFixture] = server.listeners("request");
    server.removeListener("request", serveFixture);
    let legacyRelease = true;
    server.on("request", (req, res) => {
      if (legacyRelease && req.url === "/sw.js") {
        res.setHeader("Content-Type", "application/javascript");
        return res.end(previousWorker);
      }
      if (legacyRelease && req.url === "/remote") {
        res.setHeader("Content-Type", "text/html");
        return res.end('<script src="/assets/remote-v2.js?v=132"></script>');
      }
      if (req.url === "/assets/remote-v2.js?v=132") {
        res.setHeader("Content-Type", "application/javascript");
        return res.end('window.oldRemote = true; navigator.serviceWorker.register("/sw.js");');
      }
      return serveFixture(req, res);
    });
    const context = await browser.newContext({ viewport: { width: 375, height: 812 }, isMobile: true });
    const page = await context.newPage();
    page.on("pageerror", error => errors.push(error.message));
    await page.goto(origin + "/remote");
    await page.waitForFunction(() => navigator.serviceWorker.controller && window.oldRemote);
    assert.equal(await page.evaluate(() => caches.has("caatv-shell-v132")), true);
    legacyRelease = false;
    await page.reload();
    await page.waitForFunction(() => document.querySelector("#receiverName")?.textContent === "客厅电脑");
    await page.evaluate(async () => (await navigator.serviceWorker.ready).update());
    // Activation can deliver controllerchange before waitUntil finishes cache deletion.
    const deadline = Date.now() + 10000;
    while (await page.evaluate(() => caches.has("caatv-shell-v132"))) {
      assert.ok(Date.now() < deadline, "activation must remove the previous remote cache");
      await new Promise(resolve => setTimeout(resolve, 50));
    }
    assert.equal(await page.evaluate(() => window.oldRemote), undefined);
    const script = await page.locator('script[src*="remote-v2.js"]').getAttribute("src");
    assert.notEqual(script, "/assets/remote-v2.js?v=132");
    const cachedScript = await page.evaluate(async key => (await caches.match(key))?.text(), script);
    assert.ok(cachedScript, "the installed shell must cache the versioned remote script");
    assert.equal(cachedScript, await readFile(new URL("../ui/static/assets/remote-v2.js", import.meta.url), "utf8"));
    await context.setOffline(true);
    await page.reload();
    await page.waitForFunction(() => document.querySelector("#loadingScreen p")?.textContent.includes("网络已断开"));
    assert.equal(await page.evaluate(() => window.oldRemote), undefined);
    await context.close();
    console.log("PASS installed v132 service worker upgrades on the same origin and starts the new remote offline");
  }
  assert.deepEqual(errors, []);
} finally {
  await browser?.close();
  await new Promise(resolve => server.close(resolve));
}
