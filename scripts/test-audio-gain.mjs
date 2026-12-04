import assert from "node:assert/strict";
import { base, launchReviewBrowser, startFixtureServer } from "./lib/ui-fixture.mjs";

const cast = { active: true, backend: "mpv", id: "quiet-cast", mode: "media", status: "playing" };
const actions = [];
const { origin, server } = await startFixtureServer(() => ({ ...base, cast }), actions);
const browser = await launchReviewBrowser();
try {
  const phone = await browser.newPage({ viewport: { width: 360, height: 800 } });
  await phone.goto(origin + "/remote");
  await Promise.all([
    phone.waitForResponse(response => response.url().endsWith("/api/cast/control")),
    phone.locator("[data-audio-gain=cast]:visible").first().selectOption("2"),
  ]);
  assert.ok(actions.some(({ path, body }) => path === "/api/cast/control" &&
    body.action === "set_gain" && body.value === 2 && body.targetId === cast.id));

  const page = await browser.newPage();
  const wav = Buffer.alloc(44 + 16000 * 2);
  wav.write("RIFF"); wav.writeUInt32LE(wav.length - 8, 4); wav.write("WAVEfmt ", 8);
  wav.writeUInt32LE(16, 16); wav.writeUInt16LE(1, 20); wav.writeUInt16LE(1, 22);
  wav.writeUInt32LE(8000, 24); wav.writeUInt32LE(16000, 28); wav.writeUInt16LE(2, 32);
  wav.writeUInt16LE(16, 34); wav.write("data", 36); wav.writeUInt32LE(wav.length - 44, 40);
  for (let i = 44; i < wav.length; i += 2) wav.writeInt16LE(Math.round(1000 * Math.sin((i - 44) * Math.PI / 16)), i);
  await page.route("**/tone.wav*", route => route.fulfill({ contentType: "audio/wav", body: wav }));
  await page.route("**/test-player", route => route.fulfill({ contentType: "text/html", body: '<audio loop src="/tone.wav"></audio><button onclick="document.querySelector(\'audio\').play()">Play</button>' }));
  let command;
  await page.route("**/api/cast/browser-source*", route => route.fulfill({ json: { browserCommand: command } }));
  await page.goto(origin + "/test-player");
  await page.getByRole("button", { name: "Play" }).click();
  await page.waitForFunction(() => document.querySelector("audio").currentTime > 0);
  await page.evaluate(() => { window.CAATVCastHelperSilent = true; });
  await page.addScriptTag({ url: origin + "/assets/cast-helper.js?endpoint=" + encodeURIComponent(origin + "/api/cast/browser-source") });
  let seq = 0;
  async function applyGain(value) {
    const receipt = page.waitForRequest(request => request.method() === "POST" &&
      request.url().includes("/api/cast/browser-source") && request.postDataJSON().commandResult?.seq === seq);
    command = { action: "set_gain", value, seq: ++seq };
    const report = (await receipt).postDataJSON();
    assert.equal(report.commandResult.status, "applied", report.commandResult.message);
    assert.equal(report.player.audioGain, value);
    assert.equal(report.player.gainAvailable, true);
  }
  await applyGain(1.25);
  await page.evaluate(() => {
    const node = window.CAATVAudioGraphs.get(document.querySelector("audio"));
    const analyser = window.CAATVAudioContext.createAnalyser();
    node.connect(analyser);
    window.samplePeak = () => {
      const samples = new Float32Array(analyser.fftSize);
      analyser.getFloatTimeDomainData(samples);
      return Math.max(...samples);
    };
  });
  await applyGain(1);
  await page.waitForFunction(() => window.samplePeak() > 0.028 && window.samplePeak() < 0.033);
  await applyGain(2);
  await page.waitForFunction(() => window.samplePeak() > 0.056 && window.samplePeak() < 0.066);
  await page.locator("audio").evaluate(element => { element.src = "/tone.wav?next"; });
  await page.waitForFunction(() => window.CAATVAudioGraphs.get(document.querySelector("audio")).gain.value === 1);
  console.log("Phone cast control and browser 100% / 200% waveform peaks and track reset passed.");
} finally {
  await browser.close();
  server.close();
}
