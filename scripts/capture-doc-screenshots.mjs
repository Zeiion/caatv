// Render real application source using the same isolated fixture as UI regression.
// No real receiver, credentials, media, phone or native IPC is involved.
import { mkdir, readFile, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';
import { createHash } from 'node:crypto';
import assert from 'node:assert/strict';
import { root, base, startFixtureServer, launchReviewBrowser } from './lib/ui-fixture.mjs';

const out = resolve(root, 'docs/images');
await mkdir(out, { recursive: true });
let data = structuredClone(base), browser;
const { server, origin } = await startFixtureServer(() => data);
const started = Date.now(), captures = [], errors = [];
try {
  browser = await launchReviewBrowser();
  const context = await browser.newContext({ locale: 'zh-CN', timezoneId: 'Asia/Shanghai', deviceScaleFactor: 1, serviceWorkers: 'block', reducedMotion: 'reduce', colorScheme: 'light' });
  await context.addInitScript(() => localStorage.setItem('caatv.theme', 'light'));
  // A documentation screenshot must not load third-party content or touch a live host.
  await context.route('**/*', route => new URL(route.request().url()).origin === origin ? route.continue() : route.abort());
  const page = await context.newPage();
  page.on('pageerror', error => errors.push(error.message));
  page.on('response', response => { if (response.status() >= 400) errors.push(`${response.status()} ${response.url()}`); });
  await page.clock.setFixedTime(new Date('2026-10-05T02:00:00Z'));
  const scenes = [
    { name: 'remote-home', path: '/remote?panel=home', width: 390, height: 844, ready: '.hero.idle' },
    { name: 'remote-controls', path: '/remote?panel=remote', width: 390, height: 844, ready: '#remoteStage', mode: 'touchpad' },
    { name: 'remote-pairing', path: '/remote', width: 390, height: 844, ready: '#pairScreen', unpaired: true },
    { name: 'receiver-desktop', path: '/desktop', width: 1440, height: 960, ready: '#desktopNav' },
    { name: 'host-console', path: '/host', width: 1440, height: 960, ready: '.host-grid' },
  ];
  for (const scene of scenes) {
    data = { ...structuredClone(base), ...(scene.unpaired ? { paired: false, trustedLAN: false, pairCode: '', deviceLabel: '' } : {}) };
    await page.setViewportSize({ width: scene.width, height: scene.height });
    await page.goto(origin + scene.path);
    await page.locator(scene.ready).waitFor({ state: 'visible' });
    if (scene.mode) await page.locator(`[data-mode="${scene.mode}"]`).click();
    await page.evaluate(() => document.fonts.ready);
    await page.waitForFunction(() => [...document.images].every(image => image.complete));
    assert.deepEqual(await page.locator('img').evaluateAll(images => images.filter(image => image.getAttribute('src') && !image.naturalWidth).map(image => image.src)), [], `${scene.name}: broken image`);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth + 1), `${scene.name}: horizontal overflow`);
    const file = `${scene.name}.png`;
    await page.screenshot({ path: resolve(out, file), fullPage: true, animations: 'disabled' });
    const bytes = await readFile(resolve(out, file));
    captures.push({ file, page: scene.path, viewport: { width: scene.width, height: scene.height }, image: { width: bytes.readUInt32BE(16), height: bytes.readUInt32BE(20) }, bytes: bytes.length, sha256: createHash('sha256').update(bytes).digest('hex') });
    console.log(`Captured ${file} (${captures.at(-1).image.width}×${captures.at(-1).image.height})`);
  }
  assert.deepEqual(errors, []);
  await writeFile(resolve(out, 'screenshots.json'), JSON.stringify({
    capturedAt: new Date().toISOString(), fixtureTime: '2026-10-05T10:00:00+08:00',
    source: 'scripts/lib/ui-fixture.mjs', script: 'scripts/capture-doc-screenshots.mjs',
    command: 'npm run docs:screenshots', environment: { node: process.version, browser: browser.version(), platform: process.platform },
    elapsedMs: Date.now() - started, captures, errors,
    scope: 'Real Web UI with synthetic data. No native or hardware validation. Font rasterization may vary by platform.',
  }, null, 2) + '\n');
} finally {
  try { await browser?.close(); }
  finally { await new Promise(resolve => server.close(resolve)); }
}
