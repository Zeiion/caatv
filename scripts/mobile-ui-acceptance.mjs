#!/usr/bin/env node

import assert from "node:assert/strict";
import { createRequire } from "node:module";
import { existsSync, mkdirSync, readFileSync } from "node:fs";
import process from "node:process";
import { join } from "node:path";

const require = createRequire(import.meta.url);

function loadPlaywright() {
  let coreError;
  try {
    return { module: require("playwright-core"), source: "playwright-core" };
  } catch (error) {
    coreError = error;
  }
  try {
    return { module: require("playwright"), source: "playwright" };
  } catch (error) {
    throw new Error(
      `无法加载 playwright-core 或 playwright。playwright-core: ${coreError?.message || coreError}; playwright: ${error?.message || error}`,
    );
  }
}

function normalizeBaseURL(value) {
  const url = new URL(value || "http://127.0.0.1:8788");
  if (url.protocol !== "http:" && url.protocol !== "https:") {
    throw new Error(`CAATV_BASE_URL 必须是 http(s) URL，当前为 ${url.href}`);
  }
  url.pathname = url.pathname.replace(/\/+$/, "");
  url.search = "";
  url.hash = "";
  return url.href.replace(/\/$/, "");
}

function resolveChromePath(explicitPath) {
  if (explicitPath) {
    if (!existsSync(explicitPath)) {
      throw new Error(`CAATV_CHROME_PATH 不存在：${explicitPath}`);
    }
    return explicitPath;
  }

  const candidates = process.platform === "darwin"
    ? [
      "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
      "/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
      "/Applications/Chromium.app/Contents/MacOS/Chromium",
    ]
    : process.platform === "win32"
      ? [
        `${process.env.PROGRAMFILES || "C:\\Program Files"}\\Google\\Chrome\\Application\\chrome.exe`,
        `${process.env["PROGRAMFILES(X86)"] || "C:\\Program Files (x86)"}\\Google\\Chrome\\Application\\chrome.exe`,
        `${process.env.PROGRAMFILES || "C:\\Program Files"}\\Microsoft\\Edge\\Application\\msedge.exe`,
      ]
      : [
        "/usr/bin/google-chrome",
        "/usr/bin/google-chrome-stable",
        "/usr/bin/chromium",
        "/usr/bin/chromium-browser",
      ];
  return candidates.find((candidate) => existsSync(candidate));
}

const BASE_URL = normalizeBaseURL(process.env.CAATV_BASE_URL);
const CHROME_PATH = resolveChromePath(process.env.CAATV_CHROME_PATH);
const { module: playwright, source: PLAYWRIGHT_SOURCE } = loadPlaywright();
const { chromium } = playwright;

const VIEWPORTS = [
  { width: 345, height: 734 },
  { width: 390, height: 844 },
];
const COARSE_POINTER_VIEWPORT = { width: 820, height: 900 };
const SERVICE_WORKER_PATH = new URL("../ui/static/sw.js", import.meta.url);
const VISUAL_ARTIFACT_DIR = String(process.env.CAATV_UI_ARTIFACT_DIR || "").trim();

if (VISUAL_ARTIFACT_DIR) {
  mkdirSync(VISUAL_ARTIFACT_DIR, { recursive: true });
}

const QA_FILES = [
  {
    id: "mobile-ui-file-1",
    name: "验收文件.txt",
    relativePath: "验收文件.txt",
    size: 128,
    contentType: "text/plain",
    uploadedAt: "2026-07-16T00:00:00Z",
    uploadedBy: "Mobile UI Acceptance",
    downloadUrl: "/api/files/download?id=mobile-ui-file-1",
    castable: false,
  },
  {
    id: "mobile-ui-file-2",
    name: "演示片段.mp4",
    relativePath: "媒体/演示片段.mp4",
    size: 2048,
    contentType: "video/mp4",
    uploadedAt: "2026-07-16T00:01:00Z",
    uploadedBy: "Mobile UI Acceptance",
    downloadUrl: "/api/files/download?id=mobile-ui-file-2",
    streamUrl: "/api/files/stream?id=mobile-ui-file-2",
    castable: true,
  },
];

const results = [];

function delay(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

async function captureVisualArtifact(page, name) {
  if (!VISUAL_ARTIFACT_DIR) {
    return;
  }
  const artifactPath = join(VISUAL_ARTIFACT_DIR, `${name}.png`);
  await page.screenshot({
    path: artifactPath,
    type: "png",
    animations: "disabled",
  });
  console.log(`ARTIFACT ${artifactPath}`);
}

async function waitForCondition(predicate, message, timeoutMs = 3000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    if (await predicate()) {
      return;
    }
    await delay(25);
  }
  throw new Error(message);
}

async function runCase(name, fn) {
  const startedAt = Date.now();
  try {
    await fn();
    results.push({ name, ok: true });
    console.log(`PASS ${name} (${Date.now() - startedAt}ms)`);
  } catch (error) {
    results.push({ name, ok: false, error });
    console.error(`FAIL ${name}`);
    console.error(error?.stack || error);
  }
}

async function fetchBootstrapTemplate() {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), 5000);
  try {
    const response = await fetch(`${BASE_URL}/api/bootstrap`, {
      headers: { Accept: "application/json" },
      signal: controller.signal,
    });
    if (!response.ok) {
      throw new Error(`GET /api/bootstrap 返回 HTTP ${response.status}`);
    }
    return await response.json();
  } finally {
    clearTimeout(timer);
  }
}

function assertServiceWorkerV25(source, label) {
  assert.match(
    source,
    /const CACHE_NAME = ["']caatv-shell-v25["'];/,
    `${label} 未使用 caatv-shell-v25`,
  );
  assert.doesNotMatch(source, /caatv-shell-v24/, `${label} 仍引用旧缓存 caatv-shell-v24`);
}

async function assertServiceWorkerCacheVersion() {
  assertServiceWorkerV25(readFileSync(SERVICE_WORKER_PATH, "utf8"), "工作树 Service Worker");
  const response = await fetch(`${BASE_URL}/sw.js`, {
    cache: "no-store",
    headers: { "Cache-Control": "no-cache" },
  });
  assert.equal(response.ok, true, `GET /sw.js 返回 HTTP ${response.status}`);
  assertServiceWorkerV25(await response.text(), "服务端 Service Worker");
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

async function createHarness(browser, bootstrapTemplate, viewport, options = {}) {
  const control = {
    files: clone(options.files || []),
    cast: options.cast ? clone(options.cast) : clone(bootstrapTemplate.cast || null),
    castQueue: options.castQueue ? clone(options.castQueue) : clone(bootstrapTemplate.castQueue || { items: [], max: 64 }),
    stopCastResponse: options.stopCastResponse ? clone(options.stopCastResponse) : null,
    offline: false,
  };
  const actions = [];
  const castRequests = [];
  const bootstrapRequests = [];
  const castStatusRequests = [];
  const pageErrors = [];
  const context = await browser.newContext({
    viewport,
    isMobile: true,
    hasTouch: true,
    locale: "zh-CN",
    deviceScaleFactor: 1,
  });

  await context.addInitScript(() => {
    localStorage.setItem("caatv.token", "mobile-ui-acceptance-token");
    localStorage.setItem("caatv.deviceLabel", "Mobile UI Acceptance");
    localStorage.setItem("caatv.activeTab", "control");
    localStorage.setItem("caatv.controlMode", "button");
    localStorage.setItem("caatv.tapToClick", "true");
    localStorage.setItem("caatv.threeFingerDrag", "true");
    localStorage.setItem("caatv.hapticFeedback", "false");
    window.__caatvSentFrames = [];

    class AcceptanceWebSocket extends EventTarget {
      constructor(url) {
        super();
        this.url = String(url);
        this.readyState = AcceptanceWebSocket.CONNECTING;
        this.protocol = "";
        this.extensions = "";
        this.binaryType = "blob";
        setTimeout(() => {
          if (this.readyState !== AcceptanceWebSocket.CONNECTING) {
            return;
          }
          this.readyState = AcceptanceWebSocket.OPEN;
          this.dispatchEvent(new Event("open"));
        }, 0);
      }

      send(data) {
        if (this.readyState !== AcceptanceWebSocket.OPEN) {
          throw new DOMException("WebSocket is not open", "InvalidStateError");
        }
        let parsed = data;
        try {
          parsed = JSON.parse(String(data));
        } catch {
          // Keep non-JSON frames visible to the acceptance runner.
        }
        window.__caatvSentFrames.push(parsed);
        if (parsed?.type === "ping") {
          setTimeout(() => {
            if (this.readyState === AcceptanceWebSocket.OPEN) {
              this.dispatchEvent(new MessageEvent("message", { data: JSON.stringify({ type: "pong" }) }));
            }
          }, 0);
        }
      }

      close() {
        if (this.readyState === AcceptanceWebSocket.CLOSING || this.readyState === AcceptanceWebSocket.CLOSED) {
          return;
        }
        this.readyState = AcceptanceWebSocket.CLOSING;
        setTimeout(() => {
          this.readyState = AcceptanceWebSocket.CLOSED;
          this.dispatchEvent(new CloseEvent("close", { code: 1000, reason: "acceptance cleanup", wasClean: true }));
        }, 0);
      }
    }

    AcceptanceWebSocket.CONNECTING = 0;
    AcceptanceWebSocket.OPEN = 1;
    AcceptanceWebSocket.CLOSING = 2;
    AcceptanceWebSocket.CLOSED = 3;
    Object.defineProperty(window, "WebSocket", {
      configurable: true,
      writable: true,
      value: AcceptanceWebSocket,
    });
  });

  await context.route("**/api/bootstrap*", async (route) => {
    bootstrapRequests.push(route.request().url());
    if (control.offline) {
      await route.abort("failed");
      return;
    }
    const payload = {
      ...clone(bootstrapTemplate),
      paired: true,
      canControl: true,
      trustedLAN: false,
      requiresPairCode: true,
      deviceLabel: "Mobile UI Acceptance",
      controllerLabel: "Mobile UI Acceptance",
      files: clone(control.files),
      cast: clone(control.cast),
      castQueue: clone(control.castQueue),
      defaultTouchMode: "button",
    };
    await route.fulfill({
      status: 200,
      headers: {
        "cache-control": "no-store",
        "content-type": "application/json; charset=utf-8",
      },
      body: JSON.stringify(payload),
    });
  });

  await context.route("**/api/cast/status*", async (route) => {
    castStatusRequests.push(route.request().url());
    if (control.offline) {
      await route.abort("failed");
      return;
    }
    await route.fulfill({
      status: 200,
      headers: {
        "cache-control": "no-store",
        "content-type": "application/json; charset=utf-8",
      },
      body: JSON.stringify(clone(control.cast)),
    });
  });

  await context.route("**/api/action", async (route) => {
    let body = null;
    try {
      body = route.request().postDataJSON();
    } catch {
      body = route.request().postData();
    }
    actions.push(body);
    await route.fulfill({
      status: 200,
      headers: { "content-type": "application/json; charset=utf-8" },
      body: JSON.stringify({ ok: true }),
    });
  });

  await context.route("**/api/cast/control", async (route) => {
    const body = route.request().postDataJSON();
    castRequests.push({ path: "/api/cast/control", body });
    control.cast = { ...clone(control.cast), command: body.action, commandValue: body.value || 0 };
    await route.fulfill({
      status: 200,
      headers: { "content-type": "application/json; charset=utf-8" },
      body: JSON.stringify(control.cast),
    });
  });

  await context.route("**/api/cast/stop", async (route) => {
    const body = route.request().postDataJSON();
    castRequests.push({ path: "/api/cast/stop", body });
    control.cast = control.stopCastResponse
      ? clone(control.stopCastResponse)
      : {
        ...clone(control.cast || {}),
        active: false,
        cleanupPending: false,
        error: "",
        status: "stopped",
        presentationStatus: "stopped",
      };
    await route.fulfill({
      status: 200,
      headers: { "content-type": "application/json; charset=utf-8" },
      body: JSON.stringify(control.cast),
    });
  });

  const page = await context.newPage();
  page.on("pageerror", (error) => pageErrors.push(error));
  await page.goto(`${BASE_URL}/?panel=control`, { waitUntil: "domcontentloaded" });
  await page.waitForSelector("#remoteScreen:not(.hidden)", { timeout: 10000 });
  await page.waitForFunction(() => document.getElementById("controllerState")?.textContent?.includes("已配对"), null, {
    timeout: 10000,
  });
  const cdp = await context.newCDPSession(page);

  return {
    context,
    page,
    cdp,
    actions,
    castRequests,
    bootstrapRequests,
    castStatusRequests,
    control,
    pageErrors,
    async close() {
      await context.close();
    },
  };
}

async function withHarness(browser, bootstrapTemplate, viewport, options, fn) {
  const harness = await createHarness(browser, bootstrapTemplate, viewport, options);
  try {
    const result = await fn(harness);
    await harness.page.waitForTimeout(0);
    assert.deepEqual(
      harness.pageErrors.map((error) => error?.stack || error?.message || String(error)),
      [],
      "页面出现未处理的运行时异常",
    );
    return result;
  } finally {
    await harness.close();
  }
}

async function resetSignals(harness) {
  harness.actions.length = 0;
  await harness.page.evaluate(() => {
    window.__caatvSentFrames.length = 0;
  });
}

async function sentFrames(harness) {
  return await harness.page.evaluate(() => [...window.__caatvSentFrames]);
}

function pointerFrames(frames, type) {
  return frames.filter((frame) => frame && typeof frame === "object" && frame.type === type);
}

function matchingKeyActions(actions, key) {
  return actions.filter((action) => action?.type === "key" && action.key === key);
}

async function elementCenter(page, selector) {
  const box = await page.locator(selector).boundingBox();
  assert.ok(box, `${selector} 不可见或没有边界框`);
  return {
    x: Math.round(box.x + box.width / 2),
    y: Math.round(box.y + box.height / 2),
  };
}

function touchPoint(x, y, id = 1) {
  return {
    x: Math.round(x),
    y: Math.round(y),
    id,
    radiusX: 1,
    radiusY: 1,
    force: 1,
  };
}

async function touchStart(cdp, point, id = 1) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchStart",
    touchPoints: [touchPoint(point.x, point.y, id)],
  });
}

async function touchMove(cdp, point, id = 1) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchMove",
    touchPoints: [touchPoint(point.x, point.y, id)],
  });
}

async function touchStartMany(cdp, points) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchStart",
    touchPoints: points,
  });
}

async function touchMoveMany(cdp, points) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchMove",
    touchPoints: points,
  });
}

async function touchEnd(cdp) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchEnd",
    touchPoints: [],
  });
}

async function touchEndMany(cdp, remainingPoints) {
  await cdp.send("Input.dispatchTouchEvent", {
    type: "touchEnd",
    touchPoints: remainingPoints,
  });
}

async function tap(cdp, point, holdMs = 70) {
  await touchStart(cdp, point);
  await delay(holdMs);
  await touchEnd(cdp);
}

async function drag(cdp, start, end, moveWaitMs = 70) {
  await touchStart(cdp, start);
  await delay(35);
  await touchMove(cdp, end);
  await delay(moveWaitMs);
  await touchEnd(cdp);
}

async function showControlMode(page, mode) {
  const button = mode === "touch" ? "#touchModeButton" : "#buttonModeButton";
  const panel = mode === "touch" ? "#modePanelTouch" : "#modePanelButton";
  await page.locator(button).click();
  await page.waitForFunction((selector) => {
    const element = document.querySelector(selector);
    return element && !element.classList.contains("hidden");
  }, panel);
}

async function assertViewportAndTouchCopy(harness, viewport) {
  await captureVisualArtifact(harness.page, `mobile-${viewport.width}x${viewport.height}-buttons`);
  await showControlMode(harness.page, "touch");
  await captureVisualArtifact(harness.page, `mobile-${viewport.width}x${viewport.height}-touchpad`);
  const report = await harness.page.evaluate(() => {
    const isVisible = (element) => {
      const style = getComputedStyle(element);
      const rect = element.getBoundingClientRect();
      return !element.classList.contains("hidden") &&
        style.display !== "none" &&
        style.visibility !== "hidden" &&
        Number(style.opacity || 1) > 0 &&
        rect.width > 0 &&
        rect.height > 0;
    };
    const toRect = (element) => {
      const rect = element.getBoundingClientRect();
      return {
        name: element.id ? `#${element.id}` : `.${element.className}`,
        left: rect.left,
        right: rect.right,
        top: rect.top,
        bottom: rect.bottom,
      };
    };
    const labels = [
      document.getElementById("gestureHint"),
      document.querySelector(".touchpad-copy"),
      ...document.querySelectorAll(".touchpad-edge"),
    ].filter(Boolean).filter(isVisible).map(toRect);
    const overlaps = [];
    for (let leftIndex = 0; leftIndex < labels.length; leftIndex += 1) {
      for (let rightIndex = leftIndex + 1; rightIndex < labels.length; rightIndex += 1) {
        const left = labels[leftIndex];
        const right = labels[rightIndex];
        const intersects = left.left < right.right - 0.5 &&
          left.right > right.left + 0.5 &&
          left.top < right.bottom - 0.5 &&
          left.bottom > right.top + 0.5;
        if (intersects) {
          overlaps.push(`${left.name} ↔ ${right.name}`);
        }
      }
    }
    const root = document.documentElement;
    const body = document.body;
    const touchpad = document.getElementById("touchpad").getBoundingClientRect();
    return {
      rootScrollWidth: root.scrollWidth,
      rootClientWidth: root.clientWidth,
      bodyScrollWidth: body.scrollWidth,
      innerWidth: window.innerWidth,
      touchpadLeft: touchpad.left,
      touchpadRight: touchpad.right,
      labels,
      overlaps,
    };
  });
  assert.ok(report.rootScrollWidth <= report.rootClientWidth + 1, `${viewport.width}px document 横向溢出：${JSON.stringify(report)}`);
  assert.ok(report.bodyScrollWidth <= report.innerWidth + 1, `${viewport.width}px body 横向溢出：${JSON.stringify(report)}`);
  assert.ok(report.touchpadLeft >= -1 && report.touchpadRight <= report.innerWidth + 1, `${viewport.width}px 触控板超出视口`);
  assert.deepEqual(report.overlaps, [], `${viewport.width}px 触控板文案相交：${report.overlaps.join(", ")}`);
}

async function assertTouchpadEdgesStayPointerMoves(harness, environmentLabel) {
  await showControlMode(harness.page, "touch");
  await harness.page.locator("#touchpad").scrollIntoViewIfNeeded();
  await harness.page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));

  const environment = await harness.page.evaluate(() => ({
    phone: window.matchMedia("(max-width: 760px)").matches,
    coarse: window.matchMedia("(pointer: coarse)").matches,
    anyCoarse: window.matchMedia("(any-pointer: coarse)").matches,
    maxTouchPoints: navigator.maxTouchPoints,
    edgeGesturesDisabled: window.matchMedia("(max-width: 760px), (pointer: coarse), (any-pointer: coarse)").matches || navigator.maxTouchPoints > 0,
    visibleEdgeLabels: [...document.querySelectorAll(".touchpad-edge")].filter((element) => {
      const style = getComputedStyle(element);
      const rect = element.getBoundingClientRect();
      return style.display !== "none" && style.visibility !== "hidden" && Number(style.opacity || 1) > 0 && rect.width > 0 && rect.height > 0;
    }).map((element) => element.textContent.trim()),
  }));
  assert.equal(environment.edgeGesturesDisabled, true, `${environmentLabel} 未命中手机/粗指针手势保护：${JSON.stringify(environment)}`);
  assert.deepEqual(environment.visibleEdgeLabels, [], `${environmentLabel} 仍展示已禁用的边缘快捷标签：${JSON.stringify(environment)}`);

  const box = await harness.page.locator("#touchpad").boundingBox();
  assert.ok(box, `${environmentLabel} 触控板不可见`);
  const inset = 10;
  const horizontalTravel = Math.min(100, Math.floor(box.width * 0.34));
  const verticalTravel = Math.min(100, Math.floor(box.height * 0.46));
  assert.ok(horizontalTravel > 72, `${environmentLabel} 触控板过窄，无法覆盖边缘横向触发阈值`);
  assert.ok(verticalTravel > 84, `${environmentLabel} 触控板过矮，无法覆盖边缘纵向触发阈值`);

  const gestures = [
    {
      edge: "左边",
      start: { x: box.x + inset, y: box.y + box.height / 2 },
      end: { x: box.x + inset + horizontalTravel, y: box.y + box.height / 2 },
    },
    {
      edge: "右边",
      start: { x: box.x + box.width - inset, y: box.y + box.height / 2 },
      end: { x: box.x + box.width - inset - horizontalTravel, y: box.y + box.height / 2 },
    },
    {
      edge: "上边",
      start: { x: box.x + box.width / 2, y: box.y + inset },
      end: { x: box.x + box.width / 2, y: box.y + inset + verticalTravel },
    },
    {
      edge: "下边",
      start: { x: box.x + box.width / 2, y: box.y + box.height - inset },
      end: { x: box.x + box.width / 2, y: box.y + box.height - inset - verticalTravel },
    },
  ];

  for (const gesture of gestures) {
    await resetSignals(harness);
    await touchStart(harness.cdp, gesture.start);
    await delay(40);
    assert.equal(
      await harness.page.evaluate(() => state.touch.edge),
      "",
      `${environmentLabel} ${gesture.edge}起手仍进入边缘手势`,
    );
    await touchMove(harness.cdp, gesture.end);
    await delay(100);
    await touchEnd(harness.cdp);
    await delay(180);

    const frames = await sentFrames(harness);
    const moves = pointerFrames(frames, "pointer.move");
    const shortcuts = harness.actions.filter((action) => action?.type === "shortcut");
    assert.ok(
      moves.some((frame) => Math.abs(Number(frame.dx) || 0) + Math.abs(Number(frame.dy) || 0) > 0),
      `${environmentLabel} ${gesture.edge}拖动没有保持为普通 pointer.move：${JSON.stringify(frames)}`,
    );
    assert.deepEqual(shortcuts, [], `${environmentLabel} ${gesture.edge}拖动误触 shortcut：${JSON.stringify(shortcuts)}`);
    assert.equal(pointerFrames(frames, "pointer.click").length, 0, `${environmentLabel} ${gesture.edge}拖动误发 click`);
    assert.equal(pointerFrames(frames, "pointer.double_click").length, 0, `${environmentLabel} ${gesture.edge}拖动误发 double click`);
    assert.equal(
      await harness.page.evaluate(() => document.getElementById("commandSearchPanel")?.classList.contains("hidden")),
      true,
      `${environmentLabel} ${gesture.edge}拖动误打开找功能`,
    );
  }
}

async function startOKDrag(harness) {
  await showControlMode(harness.page, "button");
  await resetSignals(harness);
  const center = await elementCenter(harness.page, "#okButton");
  await harness.page.mouse.move(center.x, center.y);
  await harness.page.mouse.down();
  await delay(35);
  await harness.page.mouse.move(center.x + 18, center.y, { steps: 2 });
  await waitForCondition(async () => pointerFrames(await sentFrames(harness), "pointer.down").length === 1, "OK 拖动没有发出 pointer.down");
  return center;
}

async function assertSingleDownUp(harness, label) {
  await delay(100);
  const frames = await sentFrames(harness);
  const downs = pointerFrames(frames, "pointer.down");
  const ups = pointerFrames(frames, "pointer.up");
  assert.equal(downs.length, 1, `${label} 应只有一个 pointer.down，实际 ${downs.length}`);
  assert.equal(ups.length, 1, `${label} 应只有一个 pointer.up，实际 ${ups.length}`);
  assert.equal(downs[0].button, "left", `${label} pointer.down 不是左键`);
  assert.equal(ups[0].button, "left", `${label} pointer.up 不是左键`);
}

async function openConfirmation(page, triggerSelector) {
  await page.evaluate((selector) => {
    document.querySelector(selector)?.focus();
    void executeAction({
      type: "system",
      action: "shutdown",
      label: "移动端验收",
      confirm: "确认键盘按住与焦点行为。",
    });
  }, triggerSelector);
  await page.waitForSelector("#confirmSheet:not(.hidden)");
}

async function navigateToFiles(page) {
  await page.locator('[data-primary="files"]').click();
  await page.waitForSelector("#panel-files:not(.hidden)");
}

async function navigateToCastControl(page) {
  await page.evaluate(() => {
    setActiveTab("cast", { openDrawer: true, silent: true });
    setActiveSubcategory("cast", "control", true);
  });
  await page.waitForSelector("#castControlCard:not(.hidden)");
}

async function main() {
  await runCase("Service Worker：缓存升级到 v25 且不再引用 v24", assertServiceWorkerCacheVersion);
  const bootstrapTemplate = await fetchBootstrapTemplate();
  const launchOptions = {
    headless: true,
    args: ["--disable-background-networking", "--no-first-run", "--no-default-browser-check"],
    ...(CHROME_PATH ? { executablePath: CHROME_PATH } : {}),
  };
  const browser = await chromium.launch(launchOptions);
  console.log(`CAATV mobile UI acceptance: ${BASE_URL}`);
  console.log(`Playwright: ${PLAYWRIGHT_SOURCE}; Chrome: ${CHROME_PATH || "Playwright bundled Chromium"}`);

  try {
    for (const viewport of VIEWPORTS) {
      await runCase(`viewport ${viewport.width}x${viewport.height}: 无横向溢出且触控板文案不相交`, async () => {
        await withHarness(browser, bootstrapTemplate, viewport, {}, async (harness) => {
          await assertViewportAndTouchCopy(harness, viewport);
        });
      });
    }

    await runCase("手机一级入口：固定为控制 / 投屏 / 启动 / 文件四项", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        const items = await harness.page.locator("#bottomNav [data-primary]").evaluateAll((buttons) => buttons.map((button) => ({
          primary: button.dataset.primary,
          label: button.querySelector(":scope > span:nth-of-type(2)")?.textContent?.trim() || "",
        })));
        assert.deepEqual(items, [
          { primary: "control", label: "控制" },
          { primary: "cast", label: "投屏" },
          { primary: "launch", label: "启动" },
          { primary: "files", label: "文件" },
        ], "手机一级入口数量、顺序或命名发生回退");
      });
    });

    await runCase("触控板：拖动不 click，轻点恰好一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await showControlMode(harness.page, "touch");
        const box = await harness.page.locator("#touchpad").boundingBox();
        assert.ok(box, "触控板不可见");
        const point = { x: Math.round(box.x + box.width * 0.56), y: Math.round(box.y + box.height * 0.56) };

        await resetSignals(harness);
        await drag(harness.cdp, point, { x: point.x + 22, y: point.y });
        await delay(160);
        let frames = await sentFrames(harness);
        assert.equal(pointerFrames(frames, "pointer.click").length, 0, "触控板拖动误发 click");
        assert.equal(pointerFrames(frames, "pointer.double_click").length, 0, "触控板拖动误发 double click");

        await resetSignals(harness);
        await tap(harness.cdp, point);
        await delay(180);
        frames = await sentFrames(harness);
        const clicks = pointerFrames(frames, "pointer.click").filter((frame) => frame.button === "left");
        assert.equal(clicks.length, 1, `触控板轻点应发一次左键，实际 ${clicks.length}`);
      });
    });

    await runCase("触控板：单指移动后加入第二指不误发右键，两指轻点仍恰好一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await showControlMode(harness.page, "touch");
        const box = await harness.page.locator("#touchpad").boundingBox();
        assert.ok(box, "触控板不可见");
        const first = touchPoint(box.x + box.width * 0.42, box.y + box.height * 0.5, 1);
        const movedFirst = touchPoint(first.x + 24, first.y, 1);
        const second = touchPoint(first.x + 72, first.y + 10, 2);

        await resetSignals(harness);
        await touchStart(harness.cdp, first, 1);
        await delay(35);
        await touchMove(harness.cdp, movedFirst, 1);
        await delay(35);
        await touchStartMany(harness.cdp, [movedFirst, second]);
        await delay(45);
        await touchEndMany(harness.cdp, [movedFirst]);
        await delay(45);
        await touchEnd(harness.cdp);
        await delay(160);
        let frames = await sentFrames(harness);
        assert.equal(pointerFrames(frames, "pointer.click").filter((frame) => frame.button === "right").length, 0, "1→2→1 触点转换误发右键");

        await resetSignals(harness);
        await touchStart(harness.cdp, first, 1);
        await delay(35);
        await touchStartMany(harness.cdp, [first, second]);
        await delay(55);
        await touchEndMany(harness.cdp, [first]);
        await delay(35);
        await touchEnd(harness.cdp);
        await delay(160);
        frames = await sentFrames(harness);
        assert.equal(pointerFrames(frames, "pointer.click").filter((frame) => frame.button === "right").length, 1, "两指轻点未恰好发送一次右键");
      });
    });

    await runCase("手机触控板：四边拖动保持 pointer.move 且不触发 shortcut", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        assert.equal(
          await harness.page.evaluate(() => window.matchMedia("(max-width: 760px)").matches),
          true,
          "手机边缘验收未处于窄屏环境",
        );
        await assertTouchpadEdgesStayPointerMoves(harness, "390px 手机");
      });
    });

    await runCase("粗指针触控板：宽屏四边拖动保持 pointer.move 且不触发 shortcut", async () => {
      await withHarness(browser, bootstrapTemplate, COARSE_POINTER_VIEWPORT, {}, async (harness) => {
        const environment = await harness.page.evaluate(() => ({
          phone: window.matchMedia("(max-width: 760px)").matches,
          coarse: window.matchMedia("(pointer: coarse)").matches,
        }));
        assert.deepEqual(environment, { phone: false, coarse: true }, `粗指针边缘验收环境错误：${JSON.stringify(environment)}`);
        await assertTouchpadEdgesStayPointerMoves(harness, "820px 粗指针");
      });
    });

    await runCase("OK：按钮文案明确轻点确认与上下滑动页面", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        await showControlMode(harness.page, "button");
        assert.equal(
          (await harness.page.locator("#okButton > span").textContent()).trim(),
          "轻点确认 / 上下滑动页面",
          "OK 按钮文案仍暗示触摸拖动远端指针",
        );
      });
    });

    await runCase("OK：触摸纵向滚动页面零远端动作，轻点仍恰好一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        await showControlMode(harness.page, "button");
        await harness.page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
        await delay(80);
        let point = await elementCenter(harness.page, "#okButton");
        const beforeScroll = await harness.page.evaluate(() => window.scrollY);

        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(60);
        await touchMove(harness.cdp, { x: point.x, y: point.y - 36 });
        await delay(45);
        await touchMove(harness.cdp, { x: point.x, y: point.y - 112 });
        await delay(120);
        await touchEnd(harness.cdp);
        await waitForCondition(
          async () => await harness.page.evaluate((startY) => window.scrollY > startY + 20, beforeScroll),
          "从 OK 起手纵向滑动没有滚动手机页面",
        );
        let frames = await sentFrames(harness);
        assert.deepEqual(
          frames.filter((frame) => String(frame?.type || "").startsWith("pointer.")),
          [],
          "从 OK 起手滚动误发了远端 pointer 动作",
        );

        await harness.page.evaluate(() => window.scrollTo({ top: 0, behavior: "instant" }));
        await delay(80);
        point = await elementCenter(harness.page, "#okButton");
        await resetSignals(harness);
        await tap(harness.cdp, point);
        await delay(180);
        frames = await sentFrames(harness);
        assert.equal(
          pointerFrames(frames, "pointer.click").filter((frame) => frame.button === "left").length,
          1,
          "OK 触摸轻点没有恰好发送一次确认",
        );
      });
    });

    await runCase("方向键：滚动手势不执行、轻点一次、长按连发", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await showControlMode(harness.page, "button");
        let point = await elementCenter(harness.page, "#dpadUp");

        await resetSignals(harness);
        await drag(harness.cdp, point, { x: point.x, y: point.y - 64 }, 90);
        await delay(180);
        assert.equal(matchingKeyActions(harness.actions, "up").length, 0, "方向键上的滚动手势误执行了向上动作");

        await harness.page.locator("#dpadUp").scrollIntoViewIfNeeded();
        point = await elementCenter(harness.page, "#dpadUp");
        await resetSignals(harness);
        await tap(harness.cdp, point);
        await waitForCondition(() => matchingKeyActions(harness.actions, "up").length >= 1, "方向键轻点未执行");
        await delay(160);
        assert.equal(matchingKeyActions(harness.actions, "up").length, 1, "方向键轻点执行次数不是 1");

        point = await elementCenter(harness.page, "#dpadUp");
        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(940);
        await touchEnd(harness.cdp);
        await delay(180);
        const repeatCount = matchingKeyActions(harness.actions, "up").length;
        assert.ok(repeatCount >= 3, `方向键长按没有连发，实际 ${repeatCount} 次`);
        await delay(220);
        assert.equal(matchingKeyActions(harness.actions, "up").length, repeatCount, "方向键松手后仍在连发");
      });
    });

    await runCase("慢滚动：480ms 停顿后方向键与普通连发按钮均保持零动作", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        const touchIntentDelay = await harness.page.evaluate(() => TOUCH_REPEAT_INTENT_DELAY_MS);
        assert.ok(Number.isFinite(touchIntentDelay) && touchIntentDelay >= 500, `触摸连发意图门槛必须至少 500ms，实际 ${touchIntentDelay}ms`);

        await showControlMode(harness.page, "button");
        let point = await elementCenter(harness.page, "#dpadUp");
        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(480);
        await touchMove(harness.cdp, { x: point.x, y: point.y - 64 });
        await delay(120);
        await touchEnd(harness.cdp);
        await delay(180);
        assert.equal(matchingKeyActions(harness.actions, "up").length, 0, "方向键停顿 480ms 后滚动仍误执行了向上动作");

        await harness.page.evaluate(() => {
          setActiveTab("media", { silent: true });
          setActiveSubcategory("media", "volume", true);
        });
        const volumeUp = '#mediaGrid button[data-action-type="media"][data-action="volume_up"]';
        await harness.page.waitForSelector(volumeUp);
        await harness.page.locator(volumeUp).scrollIntoViewIfNeeded();
        point = await elementCenter(harness.page, volumeUp);
        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(480);
        await touchMove(harness.cdp, { x: point.x, y: point.y - 64 });
        await delay(120);
        await touchEnd(harness.cdp);
        await delay(180);
        const volumeActions = harness.actions.filter((action) => action?.type === "media" && action.action === "volume_up");
        assert.equal(volumeActions.length, 0, "普通连发动作按钮停顿 480ms 后滚动仍误执行了音量增加");
      });
    });

    await runCase("普通连发按钮：次级触点不能覆盖主 pointer 或恢复计时器", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await harness.page.evaluate(() => {
          setActiveTab("media", { silent: true });
          setActiveSubcategory("media", "volume", true);
        });
        const volumeUp = '#mediaGrid button[data-action-type="media"][data-action="volume_up"]';
        await harness.page.waitForSelector(volumeUp);
        await harness.page.locator(volumeUp).scrollIntoViewIfNeeded();
        const point = await elementCenter(harness.page, volumeUp);
        const first = touchPoint(point.x, point.y, 1);
        const second = touchPoint(point.x + 3, point.y + 3, 2);

        await resetSignals(harness);
        await touchStartMany(harness.cdp, [first]);
        await delay(30);
        await touchStartMany(harness.cdp, [first, second]);
        await delay(80);
        await touchMoveMany(harness.cdp, [touchPoint(point.x + 12, point.y, 1), second]);
        await delay(650);
        const volumeActions = harness.actions.filter((action) => action?.type === "media" && action.action === "volume_up");
        assert.equal(volumeActions.length, 0, "次级触点覆盖后，主触点移动仍误执行了音量增加");
        await touchEnd(harness.cdp);
        await delay(180);
        assert.equal(
          harness.actions.filter((action) => action?.type === "media" && action.action === "volume_up").length,
          0,
          "多触点全部松开后又补发了音量增加",
        );
      });
    });

    await runCase("长按连发：切页会停止方向键与动作按钮计时器", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await showControlMode(harness.page, "button");
        let point = await elementCenter(harness.page, "#dpadUp");
        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(100);
        await harness.page.evaluate(() => setActiveTab("files", { silent: true }));
        await delay(620);
        assert.equal(matchingKeyActions(harness.actions, "up").length, 0, "切页后方向键仍在连发");
        await touchEnd(harness.cdp);

        await harness.page.evaluate(() => {
          setActiveTab("media", { silent: true });
          setActiveSubcategory("media", "volume", true);
        });
        const volumeUp = '#mediaGrid button[data-action-type="media"][data-action="volume_up"]';
        await harness.page.waitForSelector(volumeUp);
        point = await elementCenter(harness.page, volumeUp);
        await resetSignals(harness);
        await touchStart(harness.cdp, point);
        await delay(100);
        await harness.page.evaluate(() => setActiveTab("files", { silent: true }));
        await delay(620);
        const volumeActions = harness.actions.filter((action) => action?.type === "media" && action.action === "volume_up");
        assert.equal(volumeActions.length, 0, "切页后动作按钮仍在连发");
        await touchEnd(harness.cdp);
      });
    });

    await runCase("投屏连发：同构响应保留按住，真实重绘清理旧计时器", async () => {
      const mediaCast = {
        active: true,
        id: "mobile-repeat-cast",
        url: "https://example.com/video.mp4",
        title: "投屏连发验收",
        source: "Mobile UI Acceptance",
        mode: "media",
        status: "playing",
        presentationStatus: "presented",
        receiverKind: "browser",
        positionSeconds: 30,
        durationSeconds: 300,
      };
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], { cast: mediaCast }, async (harness) => {
        await navigateToCastControl(harness.page);
        const selector = '#castControlGrid button[data-action="volume_up"]';
        await harness.page.waitForSelector(selector);
        await harness.page.evaluate((buttonSelector) => {
          document.querySelector(buttonSelector)?.scrollIntoView({ block: "center", inline: "nearest" });
        }, selector);
        await harness.page.evaluate(() => new Promise((resolve) => requestAnimationFrame(() => requestAnimationFrame(resolve))));
        const point = await elementCenter(harness.page, selector);
        assert.equal(
          await harness.page.evaluate(({ x, y }) => document.elementFromPoint(x, y)?.closest?.("button")?.dataset?.action || "", point),
          "volume_up",
          "投屏连发验收目标被固定底栏遮挡",
        );
        harness.castRequests.length = 0;

        await touchStart(harness.cdp, point);
        await delay(1120);
        const duringHold = await harness.page.evaluate(({ buttonSelector, x, y }) => {
          const hit = document.elementFromPoint(x, y);
          const button = document.querySelector(buttonSelector);
          return {
            activeTab: state.activeTab,
            hitAction: hit?.closest?.("button")?.dataset?.action || "",
            hitPrimary: hit?.closest?.("button")?.dataset?.primary || "",
            buttonConnected: Boolean(button?.isConnected),
          };
        }, { buttonSelector: selector, x: point.x, y: point.y });
        assert.equal(duringHold.activeTab, "cast", `投屏长按尚未抬手已离开投屏页：${JSON.stringify(duringHold)}`);
        assert.equal(duringHold.hitAction, "volume_up", `同构投屏响应让长按目标离开手指：${JSON.stringify(duringHold)}`);
        await touchEnd(harness.cdp);
        const repeatedCount = harness.castRequests.length;
        assert.ok(repeatedCount >= 3, `同构投屏响应破坏了长按连发，实际 ${repeatedCount} 次`);
        await delay(280);
        assert.equal(harness.castRequests.length, repeatedCount, "投屏按钮松手后仍继续连发");

        const beforeReplacement = await harness.page.evaluate((buttonSelector) => {
          const button = document.querySelector(buttonSelector);
          const card = document.getElementById("castControlCard");
          const grid = document.getElementById("castControlGrid");
          const rect = button?.getBoundingClientRect();
          const centerHit = rect ? document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2) : null;
          const navRect = document.getElementById("bottomNav")?.getBoundingClientRect();
          return {
            activeTab: state.activeTab,
            activeGroup: getActiveGroup("cast").id,
            cast: state.cast,
            cardHidden: card?.classList.contains("hidden"),
            gridHidden: grid?.classList.contains("hidden"),
            actions: Array.from(grid?.querySelectorAll("button") || []).map((item) => item.dataset.action),
            buttonDisplay: button ? getComputedStyle(button).display : "missing",
            buttonRect: rect ? { x: rect.x, y: rect.y, width: rect.width, height: rect.height } : null,
            centerHitAction: centerHit?.closest?.("button")?.dataset?.action || "",
            centerHitPrimary: centerHit?.closest?.("button")?.dataset?.primary || "",
            navRect: navRect ? { x: navRect.x, y: navRect.y, width: navRect.width, height: navRect.height } : null,
          };
        }, selector);
        assert.ok(beforeReplacement.buttonRect?.width > 0 && beforeReplacement.buttonRect?.height > 0 && beforeReplacement.centerHitAction === "volume_up",
          `同构响应后投屏按钮不可用：${JSON.stringify(beforeReplacement)}`);
        const replacementPoint = await elementCenter(harness.page, selector);
        harness.castRequests.length = 0;
        await touchStart(harness.cdp, replacementPoint);
        await delay(700);
        const secondHoldState = await harness.page.evaluate(({ buttonSelector, x, y }) => {
          const button = document.querySelector(buttonSelector);
          const hit = document.elementFromPoint(x, y);
          return {
            activeTab: state.activeTab,
            activeCancels: state.activeInteractionCancels.size,
            pressed: button?.classList.contains("is-pressed"),
            hitAction: hit?.closest?.("button")?.dataset?.action || "",
            hitPrimary: hit?.closest?.("button")?.dataset?.primary || "",
          };
        }, { buttonSelector: selector, x: replacementPoint.x, y: replacementPoint.y });
        assert.ok(harness.castRequests.length >= 1, `真实重绘前投屏长按没有发出请求：${JSON.stringify(secondHoldState)}`);
        await harness.page.evaluate(() => renderActionGrid(document.getElementById("castControlGrid"), []));
        const countAtReplacement = harness.castRequests.length;
        await delay(700);
        assert.equal(harness.castRequests.length, countAtReplacement, "投屏按钮真实替换后旧计时器仍继续连发");
        assert.equal(await harness.page.evaluate(() => state.activeInteractionCancels.size), 0, "投屏按钮真实替换后仍保留活跃交互取消器");
        await touchEnd(harness.cdp);
      });
    });

    await runCase("临时 pointer.down：切模式恰好释放一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await startOKDrag(harness);
        await harness.page.evaluate(() => document.getElementById("touchModeButton")?.click());
        await waitForCondition(async () => pointerFrames(await sentFrames(harness), "pointer.up").length === 1, "切模式没有释放临时 pointer.down");
        await harness.page.mouse.up();
        await assertSingleDownUp(harness, "切模式");
      });
    });

    await runCase("临时 pointer.down：切页恰好释放一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await startOKDrag(harness);
        await harness.page.evaluate(() => document.querySelector('[data-primary="files"]')?.click());
        await waitForCondition(async () => pointerFrames(await sentFrames(harness), "pointer.up").length === 1, "切页没有释放临时 pointer.down");
        await harness.page.mouse.up();
        await assertSingleDownUp(harness, "切页");
      });
    });

    await runCase("OK：键盘 Enter 恰好发送一次", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await showControlMode(harness.page, "button");
        await resetSignals(harness);
        await harness.page.locator("#okButton").focus();
        await harness.page.keyboard.press("Enter");
        await delay(180);
        const frames = await sentFrames(harness);
        const clicks = pointerFrames(frames, "pointer.click").filter((frame) => frame.button === "left");
        assert.equal(clicks.length, 1, `OK Enter 应发送一次左键，实际 ${clicks.length}`);
      });
    });

    await runCase("搜索层：模态语义、焦点循环、关闭恢复与 44px 目标", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        await harness.page.locator("#headerSearchButton").focus();
        await harness.page.keyboard.press("Enter");
        await harness.page.waitForSelector("#commandSearchPanel:not(.hidden)");
        await harness.page.waitForFunction(() => document.activeElement?.id === "commandSearchInput");

        let searchState = await harness.page.evaluate(() => {
          const panel = document.getElementById("commandSearchPanel");
          const close = document.getElementById("commandSearchCloseButton").getBoundingClientRect();
          return {
            role: panel.getAttribute("role"),
            modal: panel.getAttribute("aria-modal"),
            hidden: panel.getAttribute("aria-hidden"),
            underlyingInert: Boolean(document.getElementById("headerSearchButton").closest("[inert]")),
            closeWidth: close.width,
            closeHeight: close.height,
          };
        });
        assert.deepEqual({ role: searchState.role, modal: searchState.modal, hidden: searchState.hidden, underlyingInert: searchState.underlyingInert }, {
          role: "dialog",
          modal: "true",
          hidden: "false",
          underlyingInert: true,
        }, "搜索层的模态语义或底层 inert 状态错误");
        assert.ok(searchState.closeWidth + 0.01 >= 44 && searchState.closeHeight + 0.01 >= 44, `搜索关闭按钮小于 44px：${searchState.closeWidth}x${searchState.closeHeight}`);

        await harness.page.keyboard.press("Shift+Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "commandSearchCloseButton", "Shift+Tab 未从首项循环到末项");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "commandSearchInput", "Tab 未从末项循环到首项");
        await harness.page.keyboard.press("Escape");
        await harness.page.waitForSelector("#commandSearchPanel", { state: "hidden" });
        searchState = await harness.page.evaluate(() => ({
          focus: document.activeElement?.id,
          underlyingInert: Boolean(document.getElementById("headerSearchButton").closest("[inert]")),
        }));
        assert.deepEqual(searchState, { focus: "headerSearchButton", underlyingInert: false }, "Escape 后未恢复焦点或底层 inert 状态");

        await harness.page.keyboard.press("Enter");
        await harness.page.waitForFunction(() => document.activeElement?.id === "commandSearchInput");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "commandSearchCloseButton", "关闭按钮无法通过 Tab 到达");
        await harness.page.keyboard.press("Enter");
        await harness.page.waitForSelector("#commandSearchPanel", { state: "hidden" });
        assert.deepEqual(await harness.page.evaluate(() => ({
          focus: document.activeElement?.id,
          underlyingInert: Boolean(document.getElementById("headerSearchButton").closest("[inert]")),
        })), { focus: "headerSearchButton", underlyingInert: false }, "关闭按钮未恢复焦点或 inert 状态");
      });
    });

    await runCase("确认框：Tab 循环、Escape、键盘按住与焦点恢复", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await resetSignals(harness);
        await openConfirmation(harness.page, "#headerSearchButton");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmCancel", "确认框初始焦点不在取消按钮");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmHoldButton", "Tab 未移动到按住确认");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmCancel", "Tab 未在确认框内循环");
        await harness.page.keyboard.press("Escape");
        await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "headerSearchButton", "Escape 后未恢复触发点焦点");
        assert.equal(harness.actions.length, 0, "Escape 取消仍执行了系统动作");

        await openConfirmation(harness.page, "#headerAdvancedButton");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmHoldButton", "换焦取消测试前焦点不在确认按钮");
        await harness.page.keyboard.down("Space");
        await delay(260);
        await harness.page.keyboard.press("Tab");
        await harness.page.keyboard.up("Space");
        await delay(860);
        assert.deepEqual(await harness.page.evaluate(() => ({
          focus: document.activeElement?.id,
          hidden: document.getElementById("confirmSheet").classList.contains("hidden"),
          holdTimer: state.confirmHoldTimer,
          progressTimer: state.confirmProgressTimer,
        })), {
          focus: "confirmCancel",
          hidden: false,
          holdTimer: 0,
          progressTimer: 0,
        }, "键盘按住期间 Tab 换焦后未取消确认");
        assert.equal(harness.actions.length, 0, "键盘按住期间换焦仍执行了高风险动作");
        await harness.page.keyboard.press("Escape");
        await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });

        await openConfirmation(harness.page, "#headerAdvancedButton");
        await harness.page.keyboard.press("Tab");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmHoldButton", "键盘按住前焦点不在确认按钮");
        await harness.page.keyboard.down("Space");
        await delay(1120);
        await harness.page.keyboard.up("Space");
        await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });
        await waitForCondition(() => harness.actions.length === 1, "键盘按住完成后没有执行动作");
        assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "headerAdvancedButton", "键盘确认后未恢复触发点焦点");
        assert.deepEqual(harness.actions[0], { type: "system", action: "shutdown", confirm: true }, "键盘按住执行了错误动作");
      });
    });

    await runCase("确认框：后台化、pagehide 与导航切换会取消按住计时", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        await resetSignals(harness);

        const beginHold = async (triggerSelector) => {
          await openConfirmation(harness.page, triggerSelector);
          await harness.page.keyboard.press("Tab");
          assert.equal(await harness.page.evaluate(() => document.activeElement?.id), "confirmHoldButton", "中断测试前焦点不在按住确认按钮");
          await harness.page.keyboard.down("Space");
          await delay(350);
        };
        const finishInterruptedHold = async (label) => {
          await delay(820);
          await harness.page.keyboard.up("Space");
          assert.deepEqual(await harness.page.evaluate(() => ({
            holdTimer: state.confirmHoldTimer,
            progressTimer: state.confirmProgressTimer,
          })), { holdTimer: 0, progressTimer: 0 }, `${label} 后确认计时器未清零`);
          assert.equal(harness.actions.length, 0, `${label} 后仍执行了高风险动作`);
          await harness.page.keyboard.press("Escape");
          await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });
        };

        await beginHold("#headerSearchButton");
        await harness.page.evaluate(() => {
          Object.defineProperty(document, "hidden", { configurable: true, value: true });
          document.dispatchEvent(new Event("visibilitychange"));
          delete document.hidden;
        });
        await finishInterruptedHold("页面后台化");

        await beginHold("#headerAdvancedButton");
        await harness.page.evaluate(() => window.dispatchEvent(new Event("pagehide")));
        await finishInterruptedHold("pagehide");

        await beginHold("#headerSearchButton");
        await harness.page.evaluate(() => setActiveTab("files", { silent: true }));
        await finishInterruptedHold("导航切换");
      });
    });

    await runCase("确认框：移出、次级触点、lost capture 与失焦均取消执行", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], {}, async (harness) => {
        const beginPointerHold = async (triggerSelector) => {
          await resetSignals(harness);
          await openConfirmation(harness.page, triggerSelector);
          const point = await elementCenter(harness.page, "#confirmHoldButton");
          await touchStart(harness.cdp, point);
          await delay(250);
          return point;
        };
        const assertCanceled = async (label) => {
          await delay(880);
          const snapshot = await harness.page.evaluate(() => ({
            hidden: document.getElementById("confirmSheet").classList.contains("hidden"),
            holdTimer: state.confirmHoldTimer,
            progressTimer: state.confirmProgressTimer,
            pointerId: state.confirmPointerId,
          }));
          assert.deepEqual(snapshot, {
            hidden: false,
            holdTimer: 0,
            progressTimer: 0,
            pointerId: null,
          }, `${label} 后确认框或 pointer 状态错误`);
          assert.equal(harness.actions.length, 0, `${label} 后仍执行了高风险动作`);
        };
        const endAndClose = async () => {
          await touchEnd(harness.cdp);
          if (!await harness.page.locator("#confirmSheet").evaluate((element) => element.classList.contains("hidden"))) {
            await harness.page.keyboard.press("Escape");
          }
          await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });
        };

        await resetSignals(harness);
        await openConfirmation(harness.page, "#headerSearchButton");
        let point = await elementCenter(harness.page, "#confirmHoldButton");
        await harness.page.mouse.move(point.x, point.y);
        await harness.page.mouse.down({ button: "right" });
        await delay(1080);
        await harness.page.mouse.up({ button: "right" });
        assert.deepEqual(await harness.page.evaluate(() => ({
          holdTimer: state.confirmHoldTimer,
          progressTimer: state.confirmProgressTimer,
        })), { holdTimer: 0, progressTimer: 0 }, "右键启动了高风险确认计时器");
        assert.equal(harness.actions.length, 0, "右键长按执行了高风险动作");
        await harness.page.keyboard.press("Escape");
        await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });

        await resetSignals(harness);
        await openConfirmation(harness.page, "#headerAdvancedButton");
        await harness.page.evaluate(() => {
          const button = document.getElementById("confirmHoldButton");
          const rect = button.getBoundingClientRect();
          button.dispatchEvent(new PointerEvent("pointerdown", {
            bubbles: true,
            cancelable: true,
            pointerId: 77,
            pointerType: "touch",
            isPrimary: false,
            button: 0,
            clientX: rect.left + rect.width / 2,
            clientY: rect.top + rect.height / 2,
          }));
        });
        await delay(1080);
        assert.deepEqual(await harness.page.evaluate(() => ({
          holdTimer: state.confirmHoldTimer,
          progressTimer: state.confirmProgressTimer,
          pointerId: state.confirmPointerId,
        })), { holdTimer: 0, progressTimer: 0, pointerId: null }, "非 primary 触点启动了高风险确认计时器");
        assert.equal(harness.actions.length, 0, "非 primary 触点执行了高风险动作");
        await harness.page.keyboard.press("Escape");
        await harness.page.waitForSelector("#confirmSheet", { state: "hidden" });

        point = await beginPointerHold("#headerSearchButton");
        await touchMove(harness.cdp, { x: 10, y: Math.max(12, point.y - 180) });
        await assertCanceled("手指移出确认按钮");
        await endAndClose();

        point = await beginPointerHold("#headerAdvancedButton");
        await touchStartMany(harness.cdp, [
          touchPoint(point.x, point.y, 1),
          touchPoint(12, 120, 2),
        ]);
        await assertCanceled("加入次级触点");
        await endAndClose();

        await beginPointerHold("#headerSearchButton");
        const captureState = await harness.page.evaluate(() => {
          const pointerId = state.confirmPointerId;
          const button = document.getElementById("confirmHoldButton");
          const held = Number.isFinite(pointerId) && button.hasPointerCapture(pointerId);
          if (held) {
            button.releasePointerCapture(pointerId);
          }
          return { pointerId, held };
        });
        assert.ok(Number.isFinite(captureState.pointerId) && captureState.held, "确认按钮没有建立可验证的 pointer capture");
        await assertCanceled("丢失 pointer capture");
        await endAndClose();

        await beginPointerHold("#headerAdvancedButton");
        await harness.page.evaluate(() => window.dispatchEvent(new Event("blur")));
        await assertCanceled("窗口失焦");
        await endAndClose();
      });
    });

    await runCase("文件页：空态、待上传、文件态与选择态渐进披露", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[1], { files: [] }, async (harness) => {
        await navigateToFiles(harness.page);
        let state = await harness.page.evaluate(() => ({
          manageHidden: document.getElementById("fileManageDetails").classList.contains("hidden"),
          libraryHidden: document.getElementById("fileLibraryTools").classList.contains("hidden"),
          bulkHidden: document.getElementById("fileBulkActions").classList.contains("hidden"),
          commitHidden: document.getElementById("fileUploadCommitActions").classList.contains("hidden"),
          summaryHidden: document.getElementById("fileSelectionSummary").classList.contains("hidden"),
        }));
        assert.deepEqual(state, {
          manageHidden: true,
          libraryHidden: true,
          bulkHidden: true,
          commitHidden: true,
          summaryHidden: true,
        }, "文件空态暴露了管理或批量按钮");

        await harness.page.locator("#fileInput").setInputFiles({
          name: "待上传.txt",
          mimeType: "text/plain",
          buffer: Buffer.from("mobile-ui-acceptance"),
        });
        await harness.page.waitForFunction(() => !document.getElementById("fileUploadCommitActions").classList.contains("hidden"));
        state = await harness.page.evaluate(() => ({
          commitVisible: !document.getElementById("fileUploadCommitActions").classList.contains("hidden"),
          summaryVisible: !document.getElementById("fileSelectionSummary").classList.contains("hidden"),
          uploadText: document.getElementById("fileUploadButton").textContent,
        }));
        assert.equal(state.commitVisible, true, "选择本地文件后未显示上传确认区");
        assert.equal(state.summaryVisible, true, "选择本地文件后未显示摘要");
        assert.match(state.uploadText, /上传 1 个文件/, "上传按钮没有明确文件数量");

        await harness.page.locator("#fileInput").setInputFiles([]);
        await harness.page.waitForFunction(() => document.getElementById("fileUploadCommitActions").classList.contains("hidden"));
        harness.control.files = clone(QA_FILES);
        await harness.page.reload({ waitUntil: "domcontentloaded" });
        await harness.page.waitForSelector("#remoteScreen:not(.hidden)");
        await navigateToFiles(harness.page);
        state = await harness.page.evaluate(() => {
          const details = document.getElementById("fileManageDetails");
          const firstCard = document.querySelector(".file-card");
          return {
            manageVisible: !details.classList.contains("hidden"),
            manageOpen: details.open,
            libraryVisible: !document.getElementById("fileLibraryTools").classList.contains("hidden"),
            bulkHidden: document.getElementById("fileBulkActions").classList.contains("hidden"),
            selection: document.getElementById("fileManageSelection").textContent,
            fileMoreOpen: firstCard?.querySelector(".file-card-more")?.open,
            primaryActions: [...(firstCard?.querySelectorAll(".file-card-primary-actions > *") || [])].map((item) => item.textContent.trim()),
            secondaryActions: firstCard?.querySelectorAll(".file-card-secondary-actions > *").length || 0,
          };
        });
        assert.deepEqual(state, {
          manageVisible: true,
          manageOpen: false,
          libraryVisible: true,
          bulkHidden: true,
          selection: "选择与批量",
          fileMoreOpen: false,
          primaryActions: ["下载", "投屏"],
          secondaryActions: 7,
        }, "有文件但未选择时 disclosure 状态错误");

        await harness.page.locator(".file-card-more summary").first().click();
        assert.equal(await harness.page.evaluate(() => document.querySelector(".file-card-more")?.open), true, "单文件低频操作无法展开");
        await harness.page.locator(".file-card-more summary").first().click();

        await harness.page.locator('#fileList input[type="checkbox"]').first().click();
        await harness.page.waitForFunction(() => document.getElementById("fileManageDetails").open);
        state = await harness.page.evaluate(() => ({
          manageOpen: document.getElementById("fileManageDetails").open,
          bulkVisible: !document.getElementById("fileBulkActions").classList.contains("hidden"),
          clearVisible: !document.getElementById("fileClearSelectionButton").classList.contains("hidden"),
          selection: document.getElementById("fileManageSelection").textContent,
          bulkButtons: document.querySelectorAll("#fileBulkActions button").length,
        }));
        assert.equal(state.manageOpen, true, "选择文件后管理区没有自动展开");
        assert.equal(state.bulkVisible, true, "选择文件后批量入口没有出现");
        assert.equal(state.clearVisible, true, "选择文件后取消选择入口没有出现");
        assert.equal(state.selection, "已选 1", "选择数量不明确");
        assert.equal(state.bulkButtons, 7, "批量功能入口数量发生丢失");

        await harness.page.locator("#fileClearSelectionButton").click();
        await harness.page.waitForFunction(() => !document.getElementById("fileManageDetails").open);
        assert.equal(await harness.page.evaluate(() => document.getElementById("fileBulkActions").classList.contains("hidden")), true, "取消选择后批量入口仍可见");
      });
    });

    await runCase("网页投屏：仅展示真实窗口操作并引导触控板", async () => {
      const pageCast = {
        active: true,
        id: "mobile-page-cast",
        url: "https://example.com/watch",
        title: "网页投屏验收",
        source: "Mobile UI Acceptance",
        mode: "page",
        status: "playing",
        presentationStatus: "presented",
        positionSeconds: 42,
        durationSeconds: 360,
        playbackRate: 1.5,
        canPrevious: false,
        receiverDisplayId: "display-1",
        receiverDisplayName: "E1 客厅屏",
      };
      const queue = {
        max: 64,
        items: [{ id: "queued-1", url: "https://example.com/next.mp4", title: "下一条", mode: "media" }],
      };
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], { cast: pageCast, castQueue: queue }, async (harness) => {
        await navigateToCastControl(harness.page);
        const pageState = await harness.page.evaluate(() => ({
          progressHidden: document.getElementById("castProgressPanel").classList.contains("hidden"),
          guideVisible: !document.getElementById("castPageControlGuide").classList.contains("hidden"),
          advancedHidden: document.getElementById("castAdvancedControls").classList.contains("hidden"),
          meta: document.getElementById("castStatusMeta").textContent,
          actions: [...document.querySelectorAll("#castControlGrid button")].map((button) => button.dataset.action),
          overflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
        }));
        assert.equal(pageState.progressHidden, true, "网页投屏仍显示虚假的播放器进度");
        assert.equal(pageState.guideVisible, true, "网页投屏没有触控板引导");
        assert.equal(pageState.advancedHidden, true, "网页投屏仍显示更多精确播控");
        assert.deepEqual(pageState.actions, ["open_external", "queue_next"], "网页投屏暴露了不可靠动作");
        assert.doesNotMatch(pageState.meta, /播放中|已暂停|1\.5x/i, "网页投屏元信息伪装成精确播放器状态");
        assert.ok(pageState.overflow <= 1, `345px 网页投屏横向溢出 ${pageState.overflow}px`);

        const guarded = await harness.page.evaluate(() => controlRemoteCast("play_pause"));
        assert.equal(guarded, false, "网页播放动作未被前端守卫拒绝");
        assert.equal(harness.castRequests.length, 0, "被拒绝的网页播控仍发送了 API 请求");

        harness.castRequests.length = 0;
        await resetSignals(harness);
        const preparingState = await harness.page.evaluate(async () => {
          state.displayError = "";
          if (!state.displays?.length) {
            state.displays = [{
              id: "display-1",
              index: 1,
              name: "移动端验收显示器",
              primary: true,
              x: 0,
              y: 0,
              width: 1920,
              height: 1080,
            }];
          }
          state.cast = {
            ...state.cast,
            canPrevious: true,
            presentationStatus: "preparing",
          };
          renderRemoteCast(state.cast);
          const conflictActions = new Set(["open_external", "previous", "queue_next", "handoff_display"]);
          const macroActions = macroCastActionLibrary().map((item) => item.step?.action || "");
          const displayButtons = [...document.querySelectorAll("#castDisplayList button")];
          const directResults = {
            reopen: await controlRemoteCast("open_external"),
            next: await playNextCast(),
            handoff: await handoffRemoteCast(state.displays?.[0] || { id: "display-1", index: 1 }, null),
            macro: await executeMacro({
              id: "legacy-page-transition-macro",
              steps: [{ type: "cast", action: "queue_next" }],
            }, null),
          };
          return {
            actions: [...document.querySelectorAll("#castControlGrid button")].map((button) => ({
              action: button.dataset.action,
              disabled: button.disabled,
            })),
            allDisplayButtonsDisabled: displayButtons.length > 0 && displayButtons.every((button) => button.disabled),
            conflictingMacroActions: macroActions.filter((action) => conflictActions.has(action)),
            directResults,
          };
        });
        assert.deepEqual(preparingState.actions, [
          { action: "open_external", disabled: true },
          { action: "previous", disabled: true },
          { action: "queue_next", disabled: true },
        ], "preparing 网页投屏仍暴露可执行的竞争动作");
        assert.equal(preparingState.allDisplayButtonsDisabled, true, "preparing 网页投屏仍允许移屏");
        assert.deepEqual(preparingState.conflictingMacroActions, [], "宏动作库仍暴露网页窗口竞争动作");
        assert.deepEqual(preparingState.directResults, {
          reopen: false,
          next: false,
          handoff: false,
          macro: false,
        }, "preparing 网页投屏的直接调用守卫失效");
        assert.equal(harness.castRequests.length, 0, "preparing 网页投屏仍发送了 Cast API 请求");
        assert.equal(harness.actions.length, 0, "旧宏在 preparing 网页投屏期间仍提交执行");

        await harness.page.locator("#castTouchpadButton").click();
        await harness.page.waitForSelector("#modePanelTouch:not(.hidden)");
        assert.equal(await harness.page.evaluate(() => document.documentElement.scrollWidth <= document.documentElement.clientWidth + 1), true, "打开触控板后出现横向溢出");

        await navigateToCastControl(harness.page);
        const mediaState = await harness.page.evaluate(() => {
          state.cast = { ...state.cast, mode: "media", status: "playing", presentationStatus: "presented" };
          renderRemoteCast(state.cast);
          return {
            progressVisible: !document.getElementById("castProgressPanel").classList.contains("hidden"),
            playVisible: Boolean(document.querySelector('#castControlGrid button[data-action="play_pause"]')),
          };
        });
        assert.deepEqual(mediaState, { progressVisible: true, playVisible: true }, "媒体投屏精确播控回归失败");
      });
    });

    await runCase("动态状态：连接与投屏使用原子 live status 且相同状态不重复播报", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        const report = await harness.page.evaluate(async () => {
          const controller = document.getElementById("controllerState");
          const castAnnouncement = document.getElementById("castStatusAnnouncement");
          let controllerMutations = 0;
          let castMutations = 0;
          const controllerObserver = new MutationObserver((records) => {
            controllerMutations += records.length;
          });
          const castObserver = new MutationObserver((records) => {
            castMutations += records.length;
          });
          controllerObserver.observe(controller, { childList: true, characterData: true, subtree: true });
          castObserver.observe(castAnnouncement, { childList: true, characterData: true, subtree: true });

          state.wsReady = false;
          const pendingBootstrap = {
            ...state.bootstrap,
            paired: true,
            canControl: true,
            deviceLabel: "语义验收手机",
          };
          renderBootstrap(pendingBootstrap);
          renderBootstrap({ ...pendingBootstrap });
          await new Promise((resolve) => window.setTimeout(resolve, 0));
          const pendingController = {
            text: controller.textContent,
            mutations: controllerMutations,
          };
          controllerMutations = 0;

          const occupiedBootstrap = {
            ...pendingBootstrap,
            canControl: false,
            controllerLabel: "家庭平板",
          };
          renderBootstrap(occupiedBootstrap);
          renderBootstrap({ ...occupiedBootstrap });
          const castStatus = {
            active: true,
            id: "live-status-cast",
            mode: "media",
            status: "loading",
            title: "状态语义验收",
            source: "Mobile UI Acceptance",
            receiverDisplayName: "E1 客厅屏",
          };
          state.cast = castStatus;
          renderRemoteCast(castStatus);
          renderRemoteCast({ ...castStatus });
          await new Promise((resolve) => window.setTimeout(resolve, 0));
          const occupiedController = {
            text: controller.textContent,
            mutations: controllerMutations,
          };
          controllerObserver.disconnect();
          castObserver.disconnect();
          return {
            controller: {
              role: controller.getAttribute("role"),
              live: controller.getAttribute("aria-live"),
              atomic: controller.getAttribute("aria-atomic"),
              pending: pendingController,
              occupied: occupiedController,
            },
            cast: {
              role: castAnnouncement.getAttribute("role"),
              live: castAnnouncement.getAttribute("aria-live"),
              atomic: castAnnouncement.getAttribute("aria-atomic"),
              text: castAnnouncement.textContent,
              mutations: castMutations,
            },
          };
        });
        assert.deepEqual(report.controller, {
          role: "status",
          live: "polite",
          atomic: "true",
          pending: {
            text: "等待主控连接",
            mutations: 1,
          },
          occupied: {
            text: "主控被 家庭平板 占用",
            mutations: 1,
          },
        }, "主控动态状态语义或去重行为错误");
        assert.deepEqual(report.cast, {
          role: "status",
          live: "polite",
          atomic: "true",
          text: "投屏状态：状态语义验收。Mobile UI Acceptance · 正在唤起电脑 · E1 客厅屏",
          mutations: 1,
        }, "投屏动态状态语义或去重行为错误");
      });
    });

    await runCase("投屏清理失败：异常卡保留重试入口并可完成第二次 Stop", async () => {
      const failedCast = {
        active: false,
        id: "mobile-cleanup-retry-cast",
        url: "https://example.com/video.mp4",
        title: "清理失败验收",
        source: "Mobile UI Acceptance",
        mode: "media",
        status: "error",
        presentationStatus: "error",
        cleanupPending: true,
        error: "投屏窗口仍未关闭",
        receiverKind: "browser",
      };
      const cleanedCast = {
        ...failedCast,
        active: false,
        status: "stopped",
        presentationStatus: "stopped",
        cleanupPending: false,
        error: "",
      };
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], { cast: failedCast, stopCastResponse: cleanedCast }, async (harness) => {
        await harness.page.locator('[data-primary="cast"]').click();
        await harness.page.waitForSelector("#castControlCard:not(.hidden)");
        const before = await harness.page.evaluate(() => ({
          title: document.getElementById("castStatusTitle")?.textContent?.trim(),
          error: document.getElementById("castErrorText")?.textContent?.trim(),
          stopLabel: document.getElementById("castStopButton")?.textContent?.trim(),
          navLabel: document.querySelector('[data-primary="cast"]')?.getAttribute("aria-label"),
          startHidden: document.getElementById("castStartCard")?.classList.contains("hidden"),
        }));
        assert.deepEqual(before, {
          title: "清理失败验收",
          error: "投屏窗口仍未关闭",
          stopLabel: "重试清理",
          navLabel: "投屏，异常",
          startHidden: true,
        }, "active=false 清理失败没有把错误与恢复入口前置");

        await harness.page.locator("#castStopButton").click();
        await waitForCondition(() => harness.castRequests.some((request) => request.path === "/api/cast/stop"), "重试清理没有发送 Stop 请求");
        await harness.page.waitForFunction(() => document.getElementById("bottomNavCastStatus")?.classList.contains("hidden"));
        assert.deepEqual(
          harness.castRequests.filter((request) => request.path === "/api/cast/stop"),
          [{ path: "/api/cast/stop", body: { id: failedCast.id } }],
          "重试清理 Stop 请求不精确",
        );
        assert.equal(await harness.page.locator('[data-primary="cast"]').getAttribute("aria-label"), "投屏", "清理完成后底栏可访问名称仍残留异常");
      });
    });

    await runCase("投屏状态链：回前台立即刷新，离线旧状态改为可访问的“离线”", async () => {
      const mediaCast = {
        active: true,
        id: "mobile-live-cast",
        url: "https://example.com/video.mp4",
        title: "跨页状态验收",
        source: "Mobile UI Acceptance",
        mode: "media",
        status: "playing",
        presentationStatus: "presented",
        receiverKind: "browser",
      };
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], { cast: mediaCast }, async (harness) => {
        const bootstrapCount = harness.bootstrapRequests.length;
        await harness.page.evaluate(() => handleVisibilityChange());
        await waitForCondition(() => harness.bootstrapRequests.length > bootstrapCount, "页面回前台没有立即请求 bootstrap");

        harness.control.offline = true;
        await harness.page.evaluate(() => refreshCastStatus(true));
        const offline = await harness.page.evaluate(() => {
          const badge = document.getElementById("bottomNavCastStatus");
          const button = badge?.closest('[data-primary="cast"]');
          return {
            text: badge?.textContent?.trim(),
            state: badge?.dataset?.state,
            navLabel: button?.getAttribute("aria-label"),
            meta: document.getElementById("castStatusMeta")?.textContent?.trim(),
          };
        });
        assert.deepEqual(offline, {
          text: "离线",
          state: "offline",
          navLabel: "投屏，离线",
          meta: "服务离线 · 状态待确认",
        }, "服务离线后仍把旧投屏状态显示为进行中");

        harness.control.offline = false;
        await harness.page.evaluate(() => refreshCastStatus(true));
        assert.deepEqual(await harness.page.evaluate(() => ({
          text: document.getElementById("bottomNavCastStatus")?.textContent?.trim(),
          state: document.getElementById("bottomNavCastStatus")?.dataset?.state,
          navLabel: document.querySelector('[data-primary="cast"]')?.getAttribute("aria-label"),
        })), {
          text: "进行中",
          state: "active",
          navLabel: "投屏，进行中",
        }, "服务恢复后投屏状态没有恢复可感知语义");
      });
    });

    await runCase("投屏异常：离开投屏页后底栏仍显示非纯颜色“异常”徽标", async () => {
      const mediaCast = {
        active: true,
        id: "mobile-nav-error-cast",
        url: "https://example.com/video.mp4",
        title: "底栏异常验收",
        source: "Mobile UI Acceptance",
        mode: "media",
        status: "playing",
        presentationStatus: "presented",
        receiverKind: "browser",
      };
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], { cast: mediaCast }, async (harness) => {
        await navigateToCastControl(harness.page);
        await harness.page.locator('[data-primary="control"]').click();
        await harness.page.waitForFunction(() => state.activeTab === "control");
        const report = await harness.page.evaluate(() => {
          state.cast = {
            ...state.cast,
            status: "error",
            presentationStatus: "error",
            error: "接收窗口不可见",
          };
          renderRemoteCast(state.cast);
          const badge = document.getElementById("bottomNavCastStatus");
          const castButton = badge?.closest('[data-primary="cast"]');
          const style = badge ? getComputedStyle(badge) : null;
          const rect = badge?.getBoundingClientRect();
          return {
            activeTab: state.activeTab,
            castButtonActive: castButton?.classList.contains("is-active") || false,
            text: badge?.textContent?.trim() || "",
            dataState: badge?.dataset?.state || "",
            hidden: badge?.classList.contains("hidden") ?? true,
            visible: Boolean(
              badge &&
              style &&
              style.display !== "none" &&
              style.visibility !== "hidden" &&
              Number(style.opacity || 1) > 0 &&
              rect &&
              rect.width > 0 &&
              rect.height > 0
            ),
          };
        });
        assert.deepEqual(report, {
          activeTab: "control",
          castButtonActive: false,
          text: "异常",
          dataState: "error",
          hidden: false,
          visible: true,
        }, "离开投屏控制页后，底栏没有以可见文字持续提示投屏异常");
        await captureVisualArtifact(harness.page, `mobile-${VIEWPORTS[0].width}x${VIEWPORTS[0].height}-cast-error-badge`);
      });
    });

    await runCase("服务不可达：controllerState 在短屏可见", async () => {
      await withHarness(browser, bootstrapTemplate, VIEWPORTS[0], {}, async (harness) => {
        harness.control.offline = true;
        await harness.page.evaluate(() => refreshBootstrap(false));
        await harness.page.waitForFunction(() => document.getElementById("controllerState")?.textContent === "服务不可达");
        const state = await harness.page.evaluate(() => {
          const element = document.getElementById("controllerState");
          const style = getComputedStyle(element);
          const rect = element.getBoundingClientRect();
          return {
            text: element.textContent,
            danger: element.classList.contains("status-danger"),
            visible: !element.classList.contains("hidden") && style.display !== "none" && style.visibility !== "hidden" && rect.width > 0 && rect.height > 0,
          };
        });
        assert.deepEqual(state, { text: "服务不可达", danger: true, visible: true }, "服务不可达状态未在 controllerState 明确可见");
      });
    });
  } finally {
    await browser.close();
  }

  const failed = results.filter((result) => !result.ok);
  if (failed.length) {
    console.error(`FAIL mobile UI acceptance: ${results.length - failed.length}/${results.length} passed, ${failed.length} failed`);
    process.exitCode = 1;
    return;
  }
  console.log(`PASS mobile UI acceptance: ${results.length}/${results.length} passed`);
}

main().catch((error) => {
  console.error("FAIL mobile UI acceptance: fatal error");
  console.error(error?.stack || error);
  process.exitCode = 1;
});
