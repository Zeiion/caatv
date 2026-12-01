// Driven by TestBilibiliMobileViewport against its isolated Go HTTP receiver.
import assert from 'node:assert/strict';
import { mkdir } from 'node:fs/promises';
import { launchReviewBrowser } from './lib/ui-fixture.mjs';

const origin = new URL(process.argv[2]);
assert.equal(origin.hostname, '127.0.0.1');
assert.ok(process.env.CAATV_TEST_DEVICE);
const output = 'artifacts/bilibili-danmaku';
await mkdir(output, { recursive: true });
const browser = await launchReviewBrowser();
try {
  const context = await browser.newContext({ viewport: { width: 360, height: 800 }, isMobile: true, hasTouch: true, serviceWorkers: 'block' });
  // Keep the official navigation test offline, and serve local generated silence.
  const audio = Buffer.alloc(44 + 8000 * 2 * 120);
  audio.write('RIFF'); audio.writeUInt32LE(audio.length - 8, 4); audio.write('WAVEfmt ', 8);
  audio.writeUInt32LE(16, 16); audio.writeUInt16LE(1, 20); audio.writeUInt16LE(1, 22);
  audio.writeUInt32LE(8000, 24); audio.writeUInt32LE(16000, 28); audio.writeUInt16LE(2, 32);
  audio.writeUInt16LE(16, 34); audio.write('data', 36); audio.writeUInt32LE(audio.length - 44, 40);
  let official;
  await context.route('**/*', route => {
    const url = new URL(route.request().url());
    if (url.origin === origin.origin) {
      if (url.pathname === '/test-track.wav') {
        const range = /^bytes=(\d+)-(\d*)$/.exec(route.request().headers().range || '');
        if (!range) return route.fulfill({ contentType: 'audio/wav', headers: { 'Accept-Ranges': 'bytes' }, body: audio });
        const from = Number(range[1]), to = range[2] ? Math.min(Number(range[2]), audio.length - 1) : audio.length - 1;
        return route.fulfill({ status: 206, contentType: 'audio/wav', headers: { 'Accept-Ranges': 'bytes', 'Content-Range': `bytes ${from}-${to}/${audio.length}` }, body: audio.subarray(from, to + 1) });
      }
      return route.continue();
    }
    if (url.origin === 'https://www.bilibili.com' && route.request().isNavigationRequest()) {
      assert.equal(route.request().method(), 'GET');
      assert.equal(route.request().headers()['x-caatv-token'], undefined);
      official = url;
      return route.fulfill({ contentType: 'text/html', body: '<title>Offline official-page fixture</title>' });
    }
    return route.abort();
  });
  await context.addInitScript(({ token, site }) => {
    if (location.origin === site) localStorage.setItem('caatv.token', token);
  }, { token: process.env.CAATV_TEST_DEVICE, site: origin.origin });
  const receiver = await context.newPage();
  const phone = await context.newPage();
  phone.setDefaultTimeout(9000);
  receiver.setDefaultTimeout(9000);
  await receiver.goto(new URL('/cast', origin).href);
  await receiver.locator('#castVideo:not(.hidden)').waitFor();
  await receiver.locator('#castVideo').evaluate(async v => { v.muted = true; await v.play(); v.pause(); v.currentTime = 41; });
  await receiver.waitForFunction(() => {
    const v = document.querySelector('#castVideo');
    return v.paused && !v.seeking && Math.floor(v.currentTime) === 41;
  });
  await phone.goto(new URL('/remote', origin).href);
  await phone.getByRole('button', { name: 'B站弹幕', exact: true }).click();
  const dialog = phone.getByRole('dialog', { name: 'B站弹幕' });
  const draft = '第2分P <b>只到接收屏</b>';
  await dialog.getByLabel('接收屏弹幕').fill(draft);
  // A normal refresh while composing must preserve focus and input.
  await phone.evaluate(() => document.querySelector('#refreshButton').click());
  await phone.waitForFunction(expected => document.activeElement?.value === expected, draft);
  for (const width of [360, 390]) {
    await phone.setViewportSize({ width, height: 800 });
    assert.ok(await phone.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const box = await dialog.boundingBox();
    assert.ok(box.x >= 0 && box.x + box.width <= width + 1 && box.height <= 800);
    await phone.screenshot({ path: output + '/phone-' + width + '.png' });
  }
  await dialog.getByRole('button', { name: '仅发送到接收屏' }).click();
  const overlay = receiver.locator('#castDanmaku');
  await overlay.waitFor();
  assert.equal(await overlay.textContent(), draft);
  assert.equal(await overlay.locator('b').count(), 0);
  await receiver.screenshot({ path: output + '/receiver.png' });
  await overlay.waitFor({ state: 'hidden', timeout: 6000 });
  await dialog.getByRole('button', { name: '电脑打开 B 站官方播放器' }).click();
  await dialog.waitFor({ state: 'hidden' });
  const status = await (await context.request.get(new URL('/api/cast/status', origin).href)).json();
  assert.equal(status.mode, 'page');
  const target = new URL(status.url);
  assert.equal(target.origin, 'https://player.bilibili.com');
  assert.equal(target.searchParams.get('cid'), '22');
  assert.equal(target.searchParams.get('t'), '41');
  await phone.getByRole('button', { name: 'B站弹幕', exact: true }).click();
  assert.equal(await dialog.getByLabel('接收屏弹幕').isVisible(), false);
  await dialog.getByRole('button', { name: '去手机 B 站发弹幕' }).click();
  await phone.waitForURL('https://www.bilibili.com/video/**');
  assert.equal(official.pathname, '/video/av170001/');
  assert.equal(official.searchParams.get('p'), '2');
  assert.equal(official.searchParams.get('t'), '41');
  console.log('PASS 360/390px, paired remote → Go → HTML5 text overlay → expiry, official player CID/41s and intercepted mobile P2/41s link');
} finally {
  await browser.close();
}
