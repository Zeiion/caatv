(function () {
  const script = document.currentScript;
  const params = new URL(script?.src || location.href).searchParams;
  const endpointCandidates = buildEndpointCandidates(
    params.get("endpoint"),
    window.CAATVCastHelperEndpoint,
    window.CAATVCastHelperEndpoints,
    window.CAATVCastHelperTargets,
  );
  let endpointIndex = 0;
  let endpoint = endpointCandidates[endpointIndex] || "";
  const stateReportMs = 5000;
  const timers = [];

  if (!endpoint) {
    notify("CAATV 缺少上报地址");
    return;
  }

  if (typeof window.CAATVCastHelperStop === "function") {
    window.CAATVCastHelperStop();
  }
  window.CAATVCastHelperStop = () => timers.splice(0).forEach((timer) => window.clearInterval(timer));

  const seen = new Set();
  const candidates = [];
  const maxCandidates = 32;
  const mediaURLPattern = /\.(mp4|m4v|mov|webm|ogv|mp3|m4a|aac|wav|flac|m3u8|mpd)(\?|#|$)/i;
  let candidateSnapshotCount = 0;

  const add = (rawURL, element, hint = {}) => {
    try {
      const raw = String(rawURL || "").trim();
      if (!raw) {
        return;
      }
      const absolute = new URL(raw, location.href).toString();
      if (!/^https?:/i.test(absolute) || seen.has(absolute) || candidates.length >= maxCandidates) {
        return;
      }
      seen.add(absolute);
      const contentType = cleanText(hint.contentType || element?.type || element?.getAttribute?.("type") || "");
      candidates.push({
        url: absolute,
        title: cleanText(hint.title || element?.title || element?.getAttribute?.("aria-label") || element?.textContent || document.title),
        type: cleanText(hint.type || element?.tagName || "media").toLowerCase(),
        contentType,
        mode: cleanText(hint.mode || inferMode(absolute, contentType)),
      });
    } catch {
      // Ignore malformed page-provided URLs.
    }
  };

  startHelperLoops();
  reportSource(true)
    .catch((error) => notify(`CAATV 上报失败，将继续重试：${error.message}`));

  async function reportSource(announce) {
    collectCandidateSnapshot();
    const body = JSON.stringify({
      url: location.href,
      title: document.title,
      source: "CAATV Helper",
      player: getPlayerState(),
      candidates,
    });
    await requestWithEndpointFallback((target) => fetch(target, {
      method: "POST",
      mode: "cors",
      headers: { "Content-Type": "application/json" },
      body,
    }));
    if (announce) {
      notify(`CAATV 已上报：${candidates.length} 个候选`);
    }
  }

  function startHelperLoops() {
    timers.push(window.setInterval(() => reportSource(false).catch(() => {}), stateReportMs));
  }

  function collectCandidateSnapshot() {
    const includeHistoricalResources = candidateSnapshotCount === 0;
    seen.clear();
    candidates.splice(0, candidates.length);

    const mediaElements = Array.from(document.querySelectorAll("video,audio"));
    mediaElements.forEach((element) => {
      add(element.currentSrc || element.src, element, { type: element.tagName });
      element.querySelectorAll("source").forEach((source) => add(source.src, source, {
        title: element.title || element.getAttribute("aria-label") || document.title,
        type: element.tagName,
        contentType: source.type,
      }));
    });

    document.querySelectorAll("source[src]").forEach((element) => add(element.src, element));
    document.querySelectorAll("meta[property],meta[name],meta[itemprop]").forEach((element) => {
      const key = (element.getAttribute("property") || element.getAttribute("name") || element.getAttribute("itemprop") || "").toLowerCase();
      if (["og:video", "og:video:url", "og:video:secure_url", "twitter:player:stream", "video", "video:src", "contenturl", "embedurl"].includes(key)) {
        add(element.content, element, { title: document.title, type: "meta" });
      }
    });

    document.querySelectorAll("link[href]").forEach((element) => {
      const rel = (element.rel || "").toLowerCase();
      const as = (element.as || "").toLowerCase();
      const type = (element.type || "").toLowerCase();
      const mediaHint = ["video", "audio"].includes(as) || mediaURLPattern.test(element.href) || /mpegurl|dash|video|audio/i.test(type);
      if (mediaHint) {
        add(element.href, element, { title: document.title, type: rel || "link", contentType: type });
      }
    });

    document.querySelectorAll("a[href]").forEach((element) => {
      if (mediaURLPattern.test(element.href)) {
        add(element.href, element, { type: "link" });
      }
    });

    collectJSONLD();
    collectInlineMediaURLs();
    collectSitePageCandidates();
    collectPerformanceResources(includeHistoricalResources);
    candidateSnapshotCount += 1;
  }

  async function requestWithEndpointFallback(run) {
    let lastError = null;
    for (let offset = 0; offset < endpointCandidates.length; offset += 1) {
      const candidateIndex = (endpointIndex + offset) % endpointCandidates.length;
      const candidate = endpointCandidates[candidateIndex];
      try {
        const response = await run(candidate);
        if (response.ok) {
          activateEndpoint(candidateIndex);
          return response;
        }
        lastError = new Error(`request failed: ${response.status}`);
      } catch (error) {
        lastError = error;
      }
    }
    throw lastError || new Error("request failed");
  }

  function activateEndpoint(nextIndex) {
    if (nextIndex === endpointIndex) {
      return;
    }
    endpointIndex = nextIndex;
    endpoint = endpointCandidates[endpointIndex] || endpoint;
    window.CAATVCastHelperEndpoint = endpoint;
    notify("CAATV 已切换可用 Host 地址");
  }

  function buildEndpointCandidates(...sources) {
    const values = [];
    const add = (value) => {
      if (!value) {
        return;
      }
      if (Array.isArray(value)) {
        value.forEach(add);
        return;
      }
      if (typeof value === "object") {
        add(value.endpoint);
        return;
      }
      try {
        const normalized = new URL(String(value).trim(), location.href).toString();
        if (/^https?:/i.test(normalized) && !values.includes(normalized)) {
          values.push(normalized);
        }
      } catch {
        // Ignore malformed helper endpoints.
      }
    };
    sources.forEach(add);
    return values;
  }

  function cleanText(value) {
    return String(value || "").replace(/\s+/g, " ").trim().slice(0, 120);
  }

  function inferMode(url, contentType) {
    if (/mpegurl|dash|video|audio/i.test(contentType) || mediaURLPattern.test(url)) {
      return "media";
    }
    return "";
  }

  function getPlayerState() {
    const element = bestMediaElement();
    if (!element) {
      return null;
    }
    const duration = finiteSeconds(element.duration);
    const position = finiteSeconds(element.currentTime);
    return {
      present: true,
      status: playerStatus(element),
      positionSeconds: duration ? Math.min(position, duration) : position,
      durationSeconds: duration,
      muted: Boolean(element.muted),
      volume: finiteVolume(element.volume),
      playbackRate: finitePlaybackRate(element.playbackRate),
      poster: absoluteHTTPURL(element.poster || ""),
      element: String(element.tagName || "").toLowerCase(),
    };
  }

  function bestMediaElement() {
    return Array.from(document.querySelectorAll("video,audio"))
      .map((item) => ({ item, score: mediaElementScore(item) }))
      .sort((a, b) => b.score - a.score)[0]?.item || null;
  }

  function mediaElementScore(element) {
    const rect = element.getBoundingClientRect?.();
    const visible = rect && rect.width > 24 && rect.height > 24 ? 40 : 0;
    const playing = element.paused ? 0 : 100;
    const current = finiteSeconds(element.currentTime) > 0 ? 20 : 0;
    const duration = Math.min(30, finiteSeconds(element.duration) / 60);
    const kind = String(element.tagName || "").toLowerCase() === "video" ? 10 : 0;
    return playing + visible + current + duration + kind;
  }

  function playerStatus(element) {
    if (element.ended) {
      return "ended";
    }
    if (element.seeking) {
      return "seeking";
    }
    if (!element.paused) {
      return element.readyState < 2 ? "loading" : "playing";
    }
    if (element.readyState < 2) {
      return "loading";
    }
    return "paused";
  }

  function finiteSeconds(value) {
    const number = Number(value);
    return Number.isFinite(number) && number > 0 ? number : 0;
  }

  function finiteVolume(value) {
    const number = Number(value);
    if (!Number.isFinite(number)) {
      return 0;
    }
    return Math.max(0, Math.min(1, number));
  }

  function finitePlaybackRate(value) {
    const number = Number(value);
    if (!Number.isFinite(number) || number <= 0) {
      return 1;
    }
    return Math.max(0.25, Math.min(4, number));
  }

  function absoluteHTTPURL(rawURL) {
    try {
      const raw = String(rawURL || "").trim();
      if (!raw) {
        return "";
      }
      const absolute = new URL(raw, location.href).toString();
      return /^https?:/i.test(absolute) ? absolute : "";
    } catch {
      return "";
    }
  }

  function collectJSONLD() {
    let visits = 0;
    document.querySelectorAll('script[type="application/ld+json"]').forEach((script) => {
      try {
        visitStructuredData(JSON.parse(script.textContent || ""), null);
      } catch {
        // Ignore page-provided structured data that is not valid JSON.
      }
    });

    function visitStructuredData(value, inheritedTitle) {
      if (visits > 120 || !value) {
        return;
      }
      visits += 1;
      if (Array.isArray(value)) {
        value.forEach((item) => visitStructuredData(item, inheritedTitle));
        return;
      }
      if (typeof value !== "object") {
        return;
      }
      const title = cleanText(value.name || value.headline || inheritedTitle || document.title);
      const types = Array.isArray(value["@type"]) ? value["@type"] : [value["@type"]];
      const typeText = types.join(" ").toLowerCase();
      if (/(videoobject|audioobject|mediaobject)/i.test(typeText)) {
        addStructuredURL(value.contentUrl, title, "json-ld");
        addStructuredURL(value.embedUrl, title, "json-ld");
        addStructuredURL(value.url, title, "json-ld");
      }
      visitStructuredData(value["@graph"], title);
      visitStructuredData(value.associatedMedia, title);
      visitStructuredData(value.encoding, title);
      visitStructuredData(value.hasPart, title);
    }

    function addStructuredURL(value, title, type) {
      if (Array.isArray(value)) {
        value.forEach((item) => addStructuredURL(item, title, type));
        return;
      }
      if (value && typeof value === "object") {
        addStructuredURL(value.url || value.contentUrl || value.embedUrl, title, type);
        return;
      }
      add(value, null, { title, type });
    }
  }

  function collectPerformanceResources(includeHistoricalResources) {
    const entries = performance.getEntriesByType?.("resource") || [];
    const recentCutoff = performance.now?.() ? performance.now() - Math.max(15000, stateReportMs * 2) : 0;
    entries.slice(-240).forEach((entry) => {
      if (!includeHistoricalResources && Number(entry.startTime || 0) < recentCutoff) {
        return;
      }
      if (mediaURLPattern.test(entry.name || "")) {
        add(entry.name, null, { title: document.title, type: `resource:${entry.initiatorType || "media"}` });
      }
    });
  }

  function collectInlineMediaURLs() {
    const pattern = /https?:\\?\/\\?\/[^"' <>()]+/gi;
    let visits = 0;
    document.querySelectorAll("script:not([src])").forEach((script) => {
      if (visits > 240 || candidates.length >= maxCandidates) {
        return;
      }
      const text = script.textContent || "";
      let match;
      while ((match = pattern.exec(text)) && visits <= 240 && candidates.length < maxCandidates) {
        visits += 1;
        const url = normalizeScriptMediaURL(match[0]);
        if (mediaURLPattern.test(url)) {
          add(url, null, { title: document.title, type: "script" });
        }
      }
    });
  }

  function collectSitePageCandidates() {
    const host = location.hostname.toLowerCase();
    if (host.endsWith("bilibili.com")) {
      collectBilibiliPageCandidates();
    }
    if (host === "youtu.be" || host === "youtube.com" || host.endsWith(".youtube.com")) {
      collectYouTubePlaylistCandidates();
    }
    collectGenericEpisodeCandidates(host);
  }

  function collectBilibiliPageCandidates() {
    const currentID = bilibiliVideoID(location.href);
    if (!currentID) {
      return;
    }
    const seenPages = new Set();
    document.querySelectorAll('a[href*="/video/"]').forEach((element) => {
      let parsed;
      try {
        parsed = new URL(element.href, location.href);
      } catch {
        return;
      }
      if (bilibiliVideoID(parsed.toString()) !== currentID) {
        return;
      }
      const page = bilibiliPageNumber(parsed, element);
      if (!page || seenPages.has(page)) {
        return;
      }
      seenPages.add(page);
      ["spm_id_from", "vd_source", "share_source", "share_medium", "bbid", "ts"].forEach((key) => parsed.searchParams.delete(key));
      parsed.searchParams.set("p", String(page));
      add(parsed.toString(), element, {
        title: bilibiliPageTitle(page, element),
        type: "Bilibili 分 P",
        mode: "page",
      });
    });
  }

  function bilibiliVideoID(rawURL) {
    try {
      const parsed = new URL(rawURL, location.href);
      const match = parsed.pathname.match(/\/video\/([^/?#]+)/i);
      return match ? decodeURIComponent(match[1]).toLowerCase() : "";
    } catch {
      return "";
    }
  }

  function bilibiliPageNumber(parsed, element) {
    const fromURL = Number(parsed.searchParams.get("p") || 0);
    if (Number.isInteger(fromURL) && fromURL > 0) {
      return fromURL;
    }
    const fromData = Number(element.dataset?.page || element.getAttribute("data-page") || 0);
    if (Number.isInteger(fromData) && fromData > 0) {
      return fromData;
    }
    const text = cleanText(element.textContent || element.getAttribute("aria-label") || element.title || "");
    const match = text.match(/(?:^|\b)P\s*([1-9]\d{0,2})(?:\b|$)/i) || text.match(/第\s*([1-9]\d{0,2})\s*[集话]/);
    return match ? Number(match[1]) : 0;
  }

  function bilibiliPageTitle(page, element) {
    const label = `P${page}`;
    const text = cleanText(element.getAttribute("title") || element.getAttribute("aria-label") || element.textContent || "");
    return text ? `${label} ${text}` : `${cleanText(document.title) || "Bilibili"} · ${label}`;
  }

  function collectYouTubePlaylistCandidates() {
    const seen = new Set();
    const scope = document.querySelector("ytd-playlist-panel-renderer, ytd-playlist-video-list-renderer, #playlist, #contents") || document;
    scope.querySelectorAll('a[href*="/watch"],a[href*="youtu.be/"]').forEach((element) => {
      let parsed;
      try {
        parsed = new URL(element.href, location.href);
      } catch {
        return;
      }
      const videoID = youtubeVideoID(parsed);
      if (!videoID || seen.has(videoID)) {
        return;
      }
      const listID = parsed.searchParams.get("list") || new URL(location.href).searchParams.get("list") || "";
      if (!listID && !element.closest?.("ytd-playlist-panel-video-renderer,ytd-playlist-video-renderer")) {
        return;
      }
      seen.add(videoID);
      const watchURL = new URL("https://www.youtube.com/watch");
      watchURL.searchParams.set("v", videoID);
      if (listID) {
        watchURL.searchParams.set("list", listID);
      }
      const index = youtubePlaylistIndex(parsed, element);
      if (index) {
        watchURL.searchParams.set("index", String(index));
      }
      add(watchURL.toString(), element, {
        title: youtubePlaylistTitle(index, element),
        type: "YouTube 播放列表",
        mode: "page",
      });
    });
  }

  function youtubeVideoID(parsed) {
    if (parsed.hostname === "youtu.be") {
      return sanitizeYouTubeVideoID(parsed.pathname.replace(/^\/+/, "").split("/")[0]);
    }
    if (parsed.pathname === "/watch") {
      return sanitizeYouTubeVideoID(parsed.searchParams.get("v") || "");
    }
    const shorts = parsed.pathname.match(/^\/shorts\/([^/?#]+)/i);
    return shorts ? sanitizeYouTubeVideoID(shorts[1]) : "";
  }

  function sanitizeYouTubeVideoID(value) {
    const text = String(value || "").trim();
    return /^[A-Za-z0-9_-]{4,32}$/.test(text) ? text : "";
  }

  function youtubePlaylistIndex(parsed, element) {
    const fromURL = Number(parsed.searchParams.get("index") || 0);
    if (Number.isInteger(fromURL) && fromURL > 0) {
      return fromURL;
    }
    const fromData = Number(element.dataset?.index || element.getAttribute("data-index") || 0);
    if (Number.isInteger(fromData) && fromData > 0) {
      return fromData;
    }
    const text = cleanText(element.textContent || element.getAttribute("aria-label") || element.title || "");
    const match = text.match(/(?:^|\b)([1-9]\d{0,2})[.、\s]/);
    return match ? Number(match[1]) : 0;
  }

  function youtubePlaylistTitle(index, element) {
    const text = cleanText(
      element.getAttribute("title")
      || element.getAttribute("aria-label")
      || element.querySelector?.("#video-title,.yt-lockup-metadata-view-model__title")?.textContent
      || element.textContent
      || "",
    );
    if (index && text) {
      return `${index}. ${text}`;
    }
    return text || (index ? `第 ${index} 个视频` : "YouTube 视频");
  }

  function collectGenericEpisodeCandidates(host) {
    if (!isGenericVideoHost(host) || host.endsWith("bilibili.com") || host === "youtu.be" || host === "youtube.com" || host.endsWith(".youtube.com")) {
      return;
    }
    const seen = new Set();
    document.querySelectorAll("a[href]").forEach((element) => {
      let parsed;
      try {
        parsed = new URL(element.href, location.href);
      } catch {
        return;
      }
      if (parsed.hostname.toLowerCase() !== host || seen.has(parsed.toString()) || mediaURLPattern.test(parsed.href)) {
        return;
      }
      const title = genericEpisodeTitle(element);
      if (!looksLikeEpisodeCandidate(parsed, title)) {
        return;
      }
      seen.add(parsed.toString());
      add(parsed.toString(), element, {
        title: title || document.title,
        type: "剧集链接",
        mode: "page",
      });
    });
  }

  function isGenericVideoHost(host) {
    return [
      "iqiyi.com",
      "youku.com",
      "v.qq.com",
      "mgtv.com",
      "acfun.cn",
      "ixigua.com",
    ].some((suffix) => host === suffix || host.endsWith(`.${suffix}`));
  }

  function genericEpisodeTitle(element) {
    return cleanText(
      element.getAttribute("title")
      || element.getAttribute("aria-label")
      || element.getAttribute("data-title")
      || element.textContent
      || "",
    );
  }

  function looksLikeEpisodeCandidate(parsed, title) {
    const text = `${parsed.pathname} ${parsed.search} ${title}`.toLowerCase();
    return /(第\s*\d{1,4}\s*[集话期]|(?:^|[^a-z])ep(?:isode)?\.?\s*\d{1,4}|(?:^|[^a-z])s\d{1,2}e\d{1,4}|\/play\/|\/video\/|\/watch\/|\/x\/cover\/|\/album\/|\/v_|episode|playlist)/i.test(text);
  }

  function normalizeScriptMediaURL(rawURL) {
    return String(rawURL || "")
      .replace(/\\\//g, "/")
      .replace(/\\u0026/gi, "&")
      .replace(/\\u002f/gi, "/")
      .replace(/\\u003d/gi, "=")
      .replace(/\\u003f/gi, "?")
      .replace(/\\u003a/gi, ":")
      .replace(/^["']|["'\\]+$/g, "");
  }

  function notify(message) {
    if (window.CAATVCastHelperSilent) {
      return;
    }
    window.alert(message);
  }
})();
