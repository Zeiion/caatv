import assert from 'node:assert/strict';
import { mkdir, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { base, root, startFixtureServer, launchReviewBrowser } from './lib/ui-fixture.mjs';
const { server, origin } = await startFixtureServer(() => base);
const browser = await launchReviewBrowser();
const output = resolve(root, 'exp/green-icon-2026-11-12/cast-overlay');
await mkdir(output, { recursive: true });
const start = Date.now(), results = [];
try {
  const page = await browser.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  await page.route('**/api/cast/status', route => route.fulfill({ json: { active: true, id: 'fixture', mode: 'page', title: '哔哩哔哩投屏', source: '哔哩必连', url: origin + '/fixture-media' } }));
  for (const width of [375, 1440]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto(origin + '/cast');
    await page.locator('#castStage:not(.hidden)').waitFor();
    const toggle = page.locator('#castOverlayToggle'), panel = page.locator('#castOverlayPanel');
    assert.equal(await panel.isVisible(), false);
    assert.ok((await toggle.boundingBox()).width <= 120);
    await toggle.click();
    assert.equal(await panel.isVisible(), true);
    assert.ok((await panel.boundingBox()).width <= 310);
    const ys = await page.locator('.cast-controls button').evaluateAll(nodes => nodes.map(node => node.getBoundingClientRect().y));
    assert.ok(Math.max(...ys) - Math.min(...ys) < 1, 'controls must remain in one row');
    await page.locator('#castPlayButton').focus();
    await page.mouse.move(width - 5, 500);
    await page.waitForTimeout(2700);
    assert.equal(await panel.isVisible(), true, 'focused controls must remain accessible');
    await page.keyboard.press('Escape');
    assert.equal(await panel.isVisible(), false);
    await toggle.click();
    await page.mouse.move(width - 5, 500);
    await panel.waitFor({ state: 'hidden', timeout: 4000 });
    await page.evaluate(() => showCastOsd('音量调整', '50%', { title: '音量', meta: '50%', percent: 50 }));
    const osd = page.locator('#castOsd');
    assert.ok((await osd.boundingBox()).width <= 220);
    await page.screenshot({ path: resolve(output, `compact-${width}.png`) });
    await osd.waitFor({ state: 'hidden', timeout: 2500 });
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    results.push({ width, collapsed: true, autoHide: true, keyboard: true, compactOsd: true });
  }
  assert.deepEqual(errors, []);
  console.log('PASS compact cast: collapsed default, single-row controls, auto-hide, keyboard focus/Escape, compact timed OSD, 375/1440px');
} finally {
  await writeFile(resolve(output, 'results.json'), JSON.stringify({ elapsedMs: Date.now() - start, results }, null, 2));
  await browser.close();
  await new Promise(resolve => server.close(resolve));
}
