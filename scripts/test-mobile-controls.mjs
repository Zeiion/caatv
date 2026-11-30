import assert from "node:assert/strict";
import { base, startFixtureServer, launchReviewBrowser } from "./lib/ui-fixture.mjs";

const data = structuredClone(base);
const { server, origin } = await startFixtureServer(() => data);
const browser = await launchReviewBrowser();
const errors = [];
try {
  const phone = await browser.newContext({ isMobile: true, hasTouch: true, viewport: { width: 375, height: 812 } });
  const controls = await phone.newPage();
  controls.on("pageerror", error => errors.push(error.message));
  const touch = await phone.newCDPSession(controls);
  for (const [route, dialogID, buttonID] of [
    ["/remote?panel=more", "powerConfirmDialog", "powerConfirmHold"],
    ["/host", "hostPowerConfirmDialog", "hostPowerConfirmHold"],
    ["/desktop", "desktopPowerConfirmDialog", "desktopPowerConfirmHold"],
  ]) {
    await controls.goto(origin + route);
    const dialog = controls.locator("#" + dialogID);
    // Exercise the actual page listeners against the fixture, with no system power operation.
    await dialog.evaluate(element => element.showModal());
    const button = controls.locator("#" + buttonID);
    const { x, y, width, height } = await button.boundingBox();
    const point = { x: x + width / 2, y: y + height / 2 };
    await touch.send("Input.dispatchTouchEvent", { type: "touchStart", touchPoints: [point] });
    await controls.waitForTimeout(800);
    assert.equal(await button.evaluate(el => el.classList.contains("is-holding")), true, route);
    assert.equal(await controls.evaluate(() => String(getSelection())), "", route);
    assert.equal(await button.evaluate(el => getComputedStyle(el).userSelect), "none", route);
    await touch.send("Input.dispatchTouchEvent", { type: "touchMove", touchPoints: [{ ...point, y: y - 12 }] });
    await controls.waitForTimeout(550);
    assert.equal(await dialog.isVisible(), true, route);
    assert.equal(await button.evaluate(el => el.classList.contains("is-holding")), false, route);
    await touch.send("Input.dispatchTouchEvent", { type: "touchEnd", touchPoints: [] });
    await button.focus();
    await controls.keyboard.down("Space");
    await dialog.waitFor({ state: "hidden", timeout: 3000 });
    await controls.keyboard.up("Space");
  }
  await controls.goto(origin + "/remote?panel=home");
  await controls.locator(".hero.idle").waitFor();
  assert.equal(await controls.locator('.home-section a[href="/host?tool=tv"]').count(), 0);
  data.tvProfiles = Array.from({ length: 5 }, (_, i) => ({ id: String(i), name: "TV " + i }));
  await controls.reload();
  await controls.getByRole("link", { name: "查看全部" }).click();
  assert.equal(new URL(controls.url()).searchParams.get("tool"), "tv");
  await controls.goto(origin + "/remote?panel=cast");
  const textarea = controls.locator("#castUrl");
  await textarea.fill("test selection");
  assert.equal(await textarea.evaluate(el => {
    el.select();
    return el.selectionEnd - el.selectionStart === el.value.length &&
      el.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true }));
  }), true);
  await phone.addInitScript(() => {
    Object.defineProperty(navigator, "vibrate", { value: undefined });
    window.CAATVNative = { setMotionSensorEnabled: () => true };
  });
  await controls.goto(origin + "/remote?panel=more");
  const shake = controls.locator("#shakeLocateToggle");
  await shake.click();
  assert.equal(await controls.locator("#hapticToggle").count(), 0);
  await controls.evaluate(() => window.CAATVNativeMotion({ x: null, y: null, z: null }));
  await controls.waitForFunction(() => document.querySelector("#shakeLocateToggle")?.getAttribute("aria-pressed") === "false");
  await phone.addInitScript(() => Object.defineProperty(window, "localStorage", {
    get() { throw new DOMException("Storage unavailable", "SecurityError"); },
  }));
  await controls.goto(origin + "/host?tool=files");
  await controls.locator("#hostFilesEmpty").waitFor();
  assert.equal(await controls.locator("#toolLoadError").isVisible(), false);
  assert.deepEqual(errors, []);
  await phone.close();
  console.log("PASS touch hold, slide-out cancellation, keyboard confirmation and editable text");

} finally {
  await browser.close();
  await new Promise(resolve => server.close(resolve));
}
