import assert from "node:assert/strict";
import { mkdir, writeFile } from "node:fs/promises";
import { resolve } from "node:path";
import { base, root, startFixtureServer, launchReviewBrowser } from "./lib/ui-fixture.mjs";

const { server, origin } = await startFixtureServer(() => base);
const browser = await launchReviewBrowser();
const output = resolve(root, "artifacts/theme-review");
await mkdir(output, { recursive: true });
const start = Date.now();
const results = [];
try {
  const context = await browser.newContext({ colorScheme: "light", serviceWorkers: "block" });
  const page = await context.newPage();
  const errors = [];
  page.on("pageerror", error => errors.push(error.message));
  for (const [name, route] of [["remote", "/remote"], ["host", "/host"], ["desktop", "/desktop"], ["cast", "/cast"], ["shell", "/shell/"]]) {
    for (const width of [375, 1440]) {
      await page.setViewportSize({ width, height: 900 });
      await page.goto(origin + route);
      await page.evaluate(() => localStorage.removeItem("caatv.theme"));
      await page.reload();
      assert.equal(await page.locator("html").getAttribute("data-theme"), "light");
      for (const theme of ["light", "dark"]) {
        if (theme === "dark") {
          const toggle = page.locator("[data-theme-toggle]:visible").first();
          await toggle.focus();
          await page.keyboard.press("Enter");
        }
        assert.equal(await page.locator("html").getAttribute("data-theme"), theme);
        // Let the 140–160ms control color transitions settle before pixel checks.
        await page.waitForTimeout(200);
        const colors = await page.evaluate(() => {
          const canvas = document.createElement("canvas"), ctx = canvas.getContext("2d");
          function luminance(color) {
            ctx.fillStyle = color;
            ctx.fillRect(0, 0, 1, 1);
            const rgb = [...ctx.getImageData(0, 0, 1, 1).data].slice(0, 3).map(value => {
              const v = value / 255;
              return v <= .04045 ? v / 12.92 : ((v + .055) / 1.055) ** 2.4;
            });
            return rgb[0] * .2126 + rgb[1] * .7152 + rgb[2] * .0722;
          }
          const css = getComputedStyle(document.body);
          const bg = luminance(css.backgroundColor), fg = luminance(css.color);
          const controls = [...document.querySelectorAll('.primary, .primary-button, .secondary, .secondary-button')]
            .filter(el => el.getClientRects().length && !el.disabled)
            .map(el => {
              const style = getComputedStyle(el), a = luminance(style.color), b = luminance(style.backgroundColor);
              return { label: el.textContent.trim(), contrast: (Math.max(a, b) + .05) / (Math.min(a, b) + .05) };
            });
          return { scheme: css.colorScheme, bg, contrast: (Math.max(bg, fg) + .05) / (Math.min(bg, fg) + .05), controls, overflow: document.documentElement.scrollWidth > innerWidth + 1 };
        });
        assert.equal(colors.scheme, theme);
        assert.ok(theme === "dark" ? colors.bg < .1 : colors.bg > .8);
        assert.ok(colors.contrast >= 4.5, `${name} ${theme} contrast ${colors.contrast}`);
        for (const control of colors.controls) assert.ok(control.contrast >= 4.5, `${name} ${theme} ${control.label} contrast ${control.contrast}`);
        assert.equal(colors.overflow, false, `${name} ${width} overflow`);
        await page.screenshot({ path: resolve(output, `${name}-${theme}-${width}.png`), fullPage: true });
        results.push({ name, width, theme, ...colors });
      }
      await page.reload();
      assert.equal(await page.locator("html").getAttribute("data-theme"), "dark");
    }
  }
  const other = await context.newPage();
  await other.goto(origin + "/host");
  await page.goto(origin + "/desktop");
  await page.locator("[data-theme-toggle]").click();
  await other.waitForFunction(() => document.documentElement.dataset.theme === "light");
  await other.evaluate(() => localStorage.removeItem("caatv.theme"));
  await page.waitForFunction(() => document.documentElement.dataset.theme === "light");
  await context.close();

  const blocked = await browser.newContext();
  await blocked.addInitScript(() => Object.defineProperty(window, "localStorage", { get() { throw new Error("Storage unavailable"); } }));
  const isolated = await blocked.newPage();
  await isolated.goto(origin + "/cast");
  assert.equal(await isolated.locator("html").getAttribute("data-theme"), "light");
  await isolated.locator("[data-theme-toggle]").click();
  assert.equal(await isolated.locator("html").getAttribute("data-theme"), "dark");
  isolated.on("pageerror", error => errors.push(error.message));
  await isolated.goto(origin + "/remote?panel=remote");
  await isolated.locator('[data-mode="keyboard"]').click();
  await isolated.locator("#keyboardText").fill("remote draft");
  await isolated.locator('[data-mode="touchpad"]').click();
  await isolated.locator('[data-mode="keyboard"]').click();
  assert.equal(await isolated.locator("#keyboardText").inputValue(), "remote draft");
  await blocked.close();

  const readOnly = await browser.newContext();
  await readOnly.addInitScript(() => {
    localStorage.setItem("caatv.v2.remoteMode", "retired-mode");
    Storage.prototype.setItem = () => { throw new DOMException("Quota exceeded", "QuotaExceededError"); };
  });
  const legacy = await readOnly.newPage();
  legacy.on("pageerror", error => errors.push(error.message));
  await legacy.goto(origin + "/remote?panel=remote");
  await legacy.locator('[data-mode="context"][aria-pressed="true"]').waitFor();
  await legacy.locator('[data-mode="dpad"]').click();
  await legacy.locator(".dpad-wrap").waitFor();
  await readOnly.close();
  assert.deepEqual(errors, []);
  console.log("PASS theme: 20 surface/size/theme checks, light default, matching dark palette, keyboard switching, persistence, cross-tab sync and blocked storage");
} finally {
  await writeFile(resolve(output, "results.json"), JSON.stringify({ elapsedMs: Date.now() - start, results }, null, 2));
  await browser.close();
  await new Promise(resolve => server.close(resolve));
}
