import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import vm from "node:vm";

const helperSource = await readFile(new URL("../ui/static/assets/cast-helper.js", import.meta.url), "utf8");

function anchor(href, text, page) {
  return {
    href,
    title: text,
    textContent: text,
    tagName: "A",
    dataset: { page: String(page) },
    clicks: 0,
    getAttribute(name) {
      if (name === "title") return this.title;
      if (name === "data-page") return this.dataset.page;
      if (name === "href") return this.href;
      return "";
    },
    closest() { return null; },
    click() { this.clicks += 1; },
  };
}

function createFixture({ command = null } = {}) {
  const location = {
    href: "https://www.bilibili.com/video/BV1TEST?p=2",
    hostname: "www.bilibili.com",
  };
  const anchors = [
    anchor("https://www.bilibili.com/video/BV1TEST?p=1", "P1 开始", 1),
    anchor("https://www.bilibili.com/video/BV1TEST?p=2", "P2 当前", 2),
    anchor("https://www.bilibili.com/video/BV1TEST?p=3&spm_id_from=333.788&vd_source=test", "P3 继续", 3),
  ];
  const video = {
    tagName: "VIDEO",
    paused: false,
    ended: false,
    seeking: false,
    readyState: 4,
    currentTime: 120,
    duration: 600,
    muted: false,
    volume: 0.75,
    playbackRate: 1,
    poster: "",
    textTracks: [{
      kind: "chapters",
      cues: [
        { startTime: 0, endTime: 90, text: "开场" },
        { startTime: 90, endTime: 240, text: "准备" },
        { startTime: 240, endTime: 600, text: "深入" },
      ],
    }],
    getBoundingClientRect: () => ({ width: 960, height: 540 }),
    querySelectorAll: () => [],
    querySelector: () => null,
    getAttribute: () => "",
    closest: () => null,
  };
  const document = {
    title: "测试视频_哔哩哔哩",
    currentScript: { src: "https://fixture.invalid/cast-helper.js?endpoint=http://127.0.0.1:4555/api/cast/browser-source" },
    documentElement: {},
    body: {},
    activeElement: null,
    querySelector: () => null,
    querySelectorAll(selector) {
      if (selector === "video,audio") return [video];
      if (selector === 'a[href*="/video/"]' || selector === "a[href]") return anchors;
      return [];
    },
  };
  const storage = new Map([["caatv.cast-helper.page-id", "page-fixture"]]);
  const posts = [];
  let commandDelivered = false;
  const fetch = async (_url, options = {}) => {
    assert.equal(options.headers?.["X-CAATV-Browser-Token"], "fixture-helper-token", "helper must authenticate reports and polling");
    if ((options.method || "GET") === "GET") {
      const browserCommand = !commandDelivered ? command : null;
      commandDelivered = true;
      return { ok: true, status: 200, json: async () => ({ browserCommand }) };
    }
    posts.push(JSON.parse(options.body));
    return { ok: true, status: 200, json: async () => ({}) };
  };
  const browserWindow = {
    location,
    CAATVCastHelperSilent: true,
    CAATVCastHelperToken: "fixture-helper-token",
    CAATVCastHelperNoCommandBridge: !command,
    sessionStorage: {
      getItem: (key) => storage.get(key) || null,
      setItem: (key, value) => storage.set(key, value),
    },
    crypto: { randomUUID: () => "page-random" },
    setInterval: () => 1,
    clearInterval: () => {},
    alert: () => {},
  };
  const context = vm.createContext({
    window: browserWindow,
    document,
    location,
    performance: { now: () => 1000, getEntriesByType: () => [] },
    fetch,
    URL,
    KeyboardEvent: class {},
    console,
    Math,
    Number,
    String,
    Promise,
    Array,
    Set,
  });
  return { context, anchors, posts, video };
}

async function runFixture(options) {
  const fixture = createFixture(options);
  vm.runInContext(helperSource, fixture.context, { filename: "cast-helper.js" });
  for (let attempt = 0; attempt < 20; attempt += 1) {
    await new Promise((resolve) => setTimeout(resolve, 5));
    if (fixture.posts.length >= (options.command ? 2 : 1)) break;
  }
  return fixture;
}

const reportFixture = await runFixture({});
assert.ok(reportFixture.posts.length >= 1, "helper must report its source");
const report = reportFixture.posts.at(-1);
assert.equal(report.episodes.length, 3, "Bilibili multipart links must be separate episode items");
assert.deepEqual(Array.from(report.episodes, (episode) => episode.index), [1, 2, 3]);
assert.equal(report.episodes.filter((episode) => episode.current).length, 1, "exactly one reported episode must be current");
assert.equal(report.episodes.find((episode) => episode.current).index, 2);
assert.ok(report.candidates.every((candidate) => candidate.type !== "Bilibili 分 P"), "episodes must not remain mixed with direct media candidates");
assert.deepEqual(Array.from(report.chapters, (chapter) => [chapter.title, chapter.startSeconds]), [["开场", 0], ["准备", 90], ["深入", 240]], "real chapter cues must be reported in timeline order");

const selectFixture = await runFixture({
  command: {
    seq: 1,
    action: "select_episode",
    pageId: "page-fixture",
    url: "https://www.bilibili.com/video/BV1TEST?p=2",
    targetUrl: "https://www.bilibili.com/video/BV1TEST?p=3",
  },
});
assert.equal(selectFixture.anchors[2].clicks, 1, "selection must click the exact reported page control");
assert.equal(selectFixture.anchors[0].clicks + selectFixture.anchors[1].clicks, 0, "selection must not click another episode");
assert.ok(selectFixture.posts.some((entry) => entry.commandResult?.action === "select_episode" && entry.commandResult.status === "applied"), "selection must report an applied receipt before navigation");

const chapterFixture = await runFixture({
  command: {
    seq: 1,
    action: "select_chapter",
    pageId: "page-fixture",
    url: "https://www.bilibili.com/video/BV1TEST?p=2",
    value: 240,
    label: "深入",
  },
});
assert.equal(chapterFixture.video.currentTime, 240, "chapter selection must seek the targeted media element exactly");
assert.ok(chapterFixture.posts.some((entry) => entry.commandResult?.action === "select_chapter" && entry.commandResult.status === "applied" && entry.commandResult.positionSeconds === 240), "chapter selection must report an applied receipt with the resulting position");

console.log("Browser episode/chapter tests passed (Bilibili selection and exact timed-cue seek receipt).");
