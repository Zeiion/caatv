(function () {
  const script = document.currentScript;
  const helperToken = String(window.CAATVCastHelperToken || "");
  const params = new URL(script?.src || location.href).searchParams;
  const endpointCandidates = buildEndpointCandidates(
    params.get("endpoint"),
    window.CAATVCastHelperEndpoint,
    window.CAATVCastHelperEndpoints,
    window.CAATVCastHelperTargets,
  );
  let endpointIndex = 0;
  let endpoint = endpointCandidates[endpointIndex] || "";
  let lastCommandSeq = Number(window.CAATVCastHelperCommandSeq || 0) || 0;
  const pageID = stablePageID();
  const commandPollMs = 1000;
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

  // A media element can have only one Web Audio source, even after helper reloads.
  const audioGraphs = window.CAATVAudioGraphs ||= new WeakMap();

  const seen = new Set();
  const candidates = [];
  const episodeSeen = new Set();
  const episodes = [];
  const chapterSeen = new Set();
  const chapters = [];
  const maxCandidates = 32;
  const maxEpisodes = 48;
  const maxChapters = 64;
  const mediaURLPattern = /\.(mp4|m4v|mov|webm|ogv|mp3|m4a|aac|wav|flac|m3u8|mpd)(\?|#|$)/i;
  let candidateSnapshotCount = 0;
  let pendingRuleApplication = null;
  let pendingCommandResult = null;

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

  const addEpisode = (rawURL, element, hint = {}) => {
    try {
      const raw = String(rawURL || "").trim();
      if (!raw) return;
      const absolute = new URL(raw, location.href).toString();
      if (!/^https?:/i.test(absolute) || episodeSeen.has(absolute) || episodes.length >= maxEpisodes) return;
      episodeSeen.add(absolute);
      const index = Number(hint.index || 0);
      episodes.push({
        url: absolute,
        title: cleanText(hint.title || element?.title || element?.getAttribute?.("aria-label") || element?.textContent || document.title),
        type: cleanText(hint.type || "选集"),
        index: Number.isInteger(index) && index > 0 ? index : 0,
        current: Boolean(hint.current) || samePageURL(absolute, location.href),
      });
    } catch {
      // Ignore malformed page-provided episode URLs.
    }
  };

  const addChapter = (cue) => {
    try {
      const start = finiteNonNegativeSeconds(cue?.startTime);
      if (start === null) return;
      const title = chapterCueTitle(cue);
      const key = Math.round(start * 1000);
      if (!title || chapterSeen.has(key) || chapters.length >= maxChapters) return;
      const end = finiteNonNegativeSeconds(cue?.endTime);
      chapterSeen.add(key);
      chapters.push({
        title,
        startSeconds: start,
        endSeconds: end !== null && end > start ? end : 0,
      });
    } catch {
      // Ignore malformed page-provided timed cues.
    }
  };

  startHelperLoops();
  reportSource(true)
    .catch((error) => notify(`CAATV 上报失败，将继续重试：${error.message}`));

  async function reportSource(announce) {
    collectCandidateSnapshot();
    const reportedRuleApplication = pendingRuleApplication;
    const reportedCommandResult = pendingCommandResult;
    const body = JSON.stringify({
      url: location.href,
      pageId: pageID,
      title: document.title,
      source: "CAATV Helper",
      player: getPlayerState(),
      candidates,
      episodes,
      chapters,
      ...(reportedRuleApplication ? { ruleApplication: reportedRuleApplication } : {}),
      ...(reportedCommandResult ? { commandResult: reportedCommandResult } : {}),
    });
    const response = await requestWithEndpointFallback((target) => fetch(target, {
      method: "POST",
      mode: "cors",
      headers: { "Content-Type": "application/json", "X-CAATV-Browser-Token": helperToken },
      body,
    }));
    const data = await response.json().catch(() => ({}));
    if (reportedRuleApplication && pendingRuleApplication === reportedRuleApplication) {
      pendingRuleApplication = null;
    }
    if (reportedCommandResult && pendingCommandResult === reportedCommandResult) {
      pendingCommandResult = null;
    }
    if (data?.playbackRule) {
      const application = applyPlaybackRule(data.playbackRule);
      if (application) pendingRuleApplication = application;
    }
    if (announce) {
      notify(`CAATV 已上报：${candidates.length} 个候选`);
    }
  }

  function startHelperLoops() {
    if (!window.CAATVCastHelperNoCommandBridge) {
      pollCommand();
      timers.push(window.setInterval(pollCommand, commandPollMs));
    }
    timers.push(window.setInterval(() => reportSource(false).catch(() => {}), stateReportMs));
  }

  function collectCandidateSnapshot() {
    const includeHistoricalResources = candidateSnapshotCount === 0;
    seen.clear();
    candidates.splice(0, candidates.length);
    episodeSeen.clear();
    episodes.splice(0, episodes.length);
    chapterSeen.clear();
    chapters.splice(0, chapters.length);

    const mediaElements = Array.from(document.querySelectorAll("video,audio"));
    mediaElements.forEach((element) => {
      add(element.currentSrc || element.src, element, { type: element.tagName });
      element.querySelectorAll("source").forEach((source) => add(source.src, source, {
        title: element.title || element.getAttribute("aria-label") || document.title,
        type: element.tagName,
        contentType: source.type,
      }));
    });
    collectChapterCues(bestMediaElement());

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
    episodes.sort((left, right) => {
      if (left.index && right.index) return left.index - right.index;
      if (left.index) return -1;
      if (right.index) return 1;
      return 0;
    });
    chapters.sort((left, right) => left.startSeconds - right.startSeconds);
    collectPerformanceResources(includeHistoricalResources);
    candidateSnapshotCount += 1;
  }

  async function pollCommand() {
    try {
      const response = await requestWithEndpointFallback((target) => {
        const requestURL = new URL(target, location.href);
        requestURL.searchParams.set("since", String(lastCommandSeq));
        return fetch(requestURL.toString(), { method: "GET", mode: "cors", headers: { "X-CAATV-Browser-Token": helperToken } });
      });
      const data = await response.json();
      if (data?.browserCommand) {
        await applyCommand(data.browserCommand);
      }
    } catch {
      // Command polling is best effort; the source report remains useful without it.
    }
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

  function stablePageID() {
    const key = "caatv.cast-helper.page-id";
    try {
      let value = window.sessionStorage.getItem(key);
      if (!value) {
        value = typeof window.crypto?.randomUUID === "function"
          ? window.crypto.randomUUID()
          : `page-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;
        window.sessionStorage.setItem(key, value);
      }
      return value;
    } catch {
      return `page-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 12)}`;
    }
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
    const captions = captionState(element);
    const quality = qualityState(element);
    return {
      present: true,
      status: playerStatus(element),
      positionSeconds: duration ? Math.min(position, duration) : position,
      durationSeconds: duration,
      gainAvailable: canAmplify(element),
      audioGain: audioGraphs.get(element)?.gain.value ?? 1,
      muted: Boolean(element.muted),
      volume: finiteVolume(element.volume),
      playbackRate: finitePlaybackRate(element.playbackRate),
      captionsAvailable: captions.available,
      captionsEnabled: captions.enabled,
      qualityAvailable: quality.available,
      qualityLabel: quality.label,
      poster: absoluteHTTPURL(element.poster || ""),
      element: String(element.tagName || "").toLowerCase(),
    };
  }

  function captionState(element) {
    const tracks = Array.from(element?.textTracks || []);
    const control = findPlayerControl(element, [
      ".bpx-player-ctrl-subtitle",
      ".bilibili-player-video-btn-subtitle",
      ".ytp-subtitles-button",
      "[aria-label*='字幕']",
      "[aria-label*='Captions']",
      "[aria-label*='Subtitles']",
      "[title*='字幕']",
      "[title*='Captions']",
      "[title*='Subtitles']",
    ], ["字幕", "captions", "subtitles", "cc"]);
    const pressed = String(control?.getAttribute?.("aria-pressed") || "").toLowerCase() === "true";
    const controlText = cleanText(`${control?.className || ""} ${control?.getAttribute?.("aria-label") || ""} ${control?.getAttribute?.("title") || ""}`).toLowerCase();
    const enabled = tracks.some((track) => track.mode === "showing") || pressed || /关闭字幕|caption.*on|subtitle.*on|active|enabled/.test(controlText);
    return { available: tracks.length > 0 || Boolean(control), enabled };
  }

  function qualityState(element) {
    const control = findPlayerControl(element, [
      ".bpx-player-ctrl-quality",
      ".bilibili-player-video-btn-quality",
      ".vjs-quality-selector",
      "[aria-label*='清晰度']",
      "[aria-label*='画质']",
      "[aria-label*='Quality']",
      "[aria-label*='Resolution']",
      "[title*='清晰度']",
      "[title*='画质']",
      "[title*='Quality']",
      "[title*='Resolution']",
    ], ["清晰度", "画质", "quality", "resolution"]);
    if (!control) {
      return { available: false, label: "" };
    }
    const raw = cleanText(control.querySelector?.(".bpx-player-ctrl-quality-result, .quality-label, [data-quality]")?.textContent || control.textContent || control.getAttribute?.("aria-label") || "");
    const label = raw.match(/(?:4K|2K|1080P?|720P?|480P?|360P?|高清|超清|蓝光|自动)/i)?.[0] || "";
    return { available: true, label };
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

  function finiteNonNegativeSeconds(value) {
    const number = Number(value);
    return Number.isFinite(number) && number >= 0 && number <= 24 * 60 * 60 ? number : null;
  }

  function collectChapterCues(element) {
    if (!element) return;
    Array.from(element.textTracks || []).forEach((track) => {
      if (cleanText(track?.kind).toLowerCase() !== "chapters") return;
      let cues = [];
      try { cues = Array.from(track.cues || []); } catch { return; }
      cues.forEach(addChapter);
    });
  }

  function chapterCueTitle(cue) {
    try {
      const fragment = typeof cue?.getCueAsHTML === "function" ? cue.getCueAsHTML() : null;
      return cleanText(fragment?.textContent || cue?.text || cue?.id || "");
    } catch {
      return cleanText(cue?.text || cue?.id || "");
    }
  }

  function canAmplify(element) {
    if (!window.AudioContext || element.mediaKeys || !element.currentSrc) return false;
    if (element.sinkId && element.sinkId !== "default") return false;
    const url = new URL(element.currentSrc, location.href);
    return url.origin === location.origin || element.crossOrigin != null;
  }

  async function setAudioGain(element, value) {
    if (!(value >= 1 && value <= 2)) throw new Error("声音放大范围为 100% 到 200%");
    let node = audioGraphs.get(element);
    if (value === 1 && !node) return;
    if (!canAmplify(element)) throw new Error("当前媒体不允许网页处理音频");
    const src = element.currentSrc;
    const context = window.CAATVAudioContext ||= new window.AudioContext();
    if (context.state !== "running") {
      // resume() may stay pending indefinitely before a local user gesture.
      void context.resume().catch(() => {});
      if (context.state !== "running") {
        await new Promise(resolve => window.setTimeout(resolve, 150));
      }
      if (context.state !== "running") throw new Error("请先在电脑网页点一下播放，再设置声音放大");
    }
    if (element !== bestMediaElement() || element.currentSrc !== src) throw new Error("播放器已切换，请重试");
    node = audioGraphs.get(element);
    if (!node) {
      node = context.createGain();
      node.connect(context.destination);
      try {
        context.createMediaElementSource(element).connect(node);
      } catch {
        node.disconnect();
        throw new Error("网页播放器已接管音频，无法设置声音放大");
      }
      audioGraphs.set(element, node);
      element.addEventListener("emptied", () => { node.gain.value = 1; });
      element.addEventListener("loadstart", () => { node.gain.value = 1; });
    }
    node.gain.value = value;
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

  async function applyCommand(command) {
    const seq = Number(command.seq || 0);
    if (!Number.isFinite(seq) || seq <= lastCommandSeq) {
      return;
    }
    if (command.pageId && String(command.pageId) !== pageID) {
      return;
    }
    if (!command.pageId && command.url && !samePageURL(command.url, location.href)) {
      return;
    }
    lastCommandSeq = seq;
    window.CAATVCastHelperCommandSeq = seq;
    const action = cleanText(command.action).toLowerCase();
    const element = bestMediaElement();
    if (action === "select_episode") {
      const targetURL = absoluteHTTPURL(command.targetUrl);
      const target = targetURL
        ? Array.from(document.querySelectorAll("a[href]")).find((candidate) => sameEpisodeURL(candidate.href, targetURL))
        : null;
      if (!target) {
        await reportCommandResult(command, action, "failed", "选集已变化，请刷新后重试", element);
        return;
      }
      await reportCommandResult(command, action, "applied", `正在切换到 ${cleanText(target.textContent || target.getAttribute("aria-label") || "所选内容")}`, element);
      target.click();
      return;
    }
    if (action === "select_chapter") {
      const target = finiteNonNegativeSeconds(command.value);
      if (!element || target === null) {
        await reportCommandResult(command, action, "failed", "章节已变化，请刷新后重试", element);
        return;
      }
      try {
        setElementTime(element, target);
        await reportCommandResult(command, action, "applied", `已跳到 ${cleanText(command.label || "所选章节")}`, element);
      } catch {
        await reportCommandResult(command, action, "failed", "播放器拒绝章节跳转", element);
      }
      return;
    }
    if (action === "prev_episode" || action === "next_episode") {
      const status = triggerEpisodeNavigation(action === "next_episode" ? 1 : -1, element);
      await reportCommandResult(command, action, status, "", element);
      return;
    }
    if (action === "quality_menu") {
      const applied = toggleQualityMenu(element);
      await reportCommandResult(command, action, applied ? "applied" : "failed", applied ? "" : "未找到清晰度控件", element);
      return;
    }
    if (!element) {
      if (applyKeyboardFallback(action)) {
        await reportCommandResult(command, action, "fallback", "未找到媒体元素，已发送网页快捷键", null);
      } else {
        await reportCommandResult(command, action, "failed", "未找到可控制的播放器", null);
      }
      return;
    }
    let resultStatus = "applied";
    let resultMessage = "";
    switch (action) {
      case "play_pause":
        if (element.paused) {
          if (!await playElement(element)) {
            applyKeyboardFallback(action);
            resultStatus = "fallback";
            resultMessage = "网页拒绝直接播放，已发送播放快捷键";
          }
        } else {
          element.pause();
        }
        break;
      case "pause":
        element.pause();
        break;
      case "stop":
        element.pause();
        setElementTime(element, 0);
        break;
      case "resume":
        if (!await playElement(element)) {
          applyKeyboardFallback(action);
          resultStatus = "fallback";
          resultMessage = "网页拒绝直接播放，已发送播放快捷键";
        }
        break;
      case "restart":
        setElementTime(element, 0);
        if (!await playElement(element)) {
          applyKeyboardFallback("resume");
          resultStatus = "fallback";
          resultMessage = "已回到开头，并发送播放快捷键";
        }
        break;
      case "seek":
        setElementTime(element, Number(command.value || 0));
        break;
      case "seek_back":
        setElementTime(element, finiteSeconds(element.currentTime) - 10);
        break;
      case "seek_back_30":
        setElementTime(element, finiteSeconds(element.currentTime) - 30);
        break;
      case "seek_forward":
        setElementTime(element, finiteSeconds(element.currentTime) + 10);
        break;
      case "seek_forward_30":
        setElementTime(element, finiteSeconds(element.currentTime) + 30);
        break;
      case "mute":
        element.muted = !element.muted;
        break;
      case "set_gain":
        try {
          await setAudioGain(element, Number(command.value));
          resultMessage = "声音放大 " + Math.round(command.value * 100) + "%";
        } catch (error) {
          resultStatus = "failed";
          resultMessage = error.message;
        }
        break;
      case "set_volume":
        element.volume = Math.max(0, Math.min(1, Number(command.value || 0)));
        break;
      case "volume_up":
        element.volume = Math.min(1, finiteVolume(element.volume) + 0.1);
        element.muted = false;
        break;
      case "volume_down":
        element.volume = Math.max(0, finiteVolume(element.volume) - 0.1);
        break;
      case "fullscreen":
        if (!await requestPlayerFullscreen(element)) {
          applyKeyboardFallback(action);
          resultStatus = "fallback";
          resultMessage = "网页拒绝直接全屏，已发送全屏快捷键";
        }
        break;
      case "speed_down":
        setPlaybackRate(element, finitePlaybackRate(element.playbackRate) - 0.25);
        break;
      case "speed_reset":
        setPlaybackRate(element, 1);
        break;
      case "speed_up":
        setPlaybackRate(element, finitePlaybackRate(element.playbackRate) + 0.25);
        break;
      case "captions_toggle":
        if (!toggleCaptions(element)) {
          resultStatus = "failed";
          resultMessage = "当前播放器没有可用字幕控件";
        }
        break;
      default:
        if (applyKeyboardFallback(action)) {
          resultStatus = "fallback";
          resultMessage = "已发送网页快捷键";
        } else {
          resultStatus = "failed";
          resultMessage = "当前页面不支持这个动作";
        }
    }
    await reportCommandResult(command, action, resultStatus, resultMessage, element);
  }

  async function reportCommandResult(command, action, status, message, element) {
    pendingCommandResult = {
      seq: Number(command.seq || 0),
      action,
      status,
      positionSeconds: finiteSeconds(element?.currentTime),
      message: cleanText(message),
    };
    try {
      await reportSource(false);
    } catch {
      // Keep the acknowledgement queued; the periodic source report will retry it.
    }
  }

  async function playElement(element) {
    try {
      const result = element.play?.();
      if (result && typeof result.then === "function") {
        await result;
      }
      return true;
    } catch {
      // Some pages require a user gesture; the keyboard fallback still exists in CAATV.
      return false;
    }
  }

  function setElementTime(element, seconds) {
    const duration = finiteSeconds(element.duration);
    const value = Number(seconds);
    if (!Number.isFinite(value)) {
      return;
    }
    const upper = duration || Math.max(value, finiteSeconds(element.currentTime));
    element.currentTime = Math.max(0, Math.min(value, upper));
  }

  async function requestPlayerFullscreen(element) {
    const target = element.closest?.(".bpx-player-container, .html5-video-player, .player, .video-player, [data-player]") || element;
    const request = target.requestFullscreen || target.webkitRequestFullscreen || target.msRequestFullscreen;
    if (typeof request === "function") {
      try {
        await request.call(target);
        return true;
      } catch {
        return false;
      }
    }
    return false;
  }

  function setPlaybackRate(element, rate) {
    element.playbackRate = Math.max(0.25, Math.min(4, Number(rate) || 1));
  }

  function applyPlaybackRule(rule) {
    const element = bestMediaElement();
    if (!element) {
      return null;
    }
    const application = {
      site: cleanText(rule.site).toLowerCase(),
      ruleUpdatedAt: rule.updatedAt,
    };
    let changed = false;
    const rate = Number(rule.playbackRate || 0);
    if (Number.isFinite(rate) && rate >= 0.25 && rate <= 4 && Math.abs(finitePlaybackRate(element.playbackRate) - rate) > 0.01) {
      setPlaybackRate(element, rate);
      application.playbackRate = rate;
      changed = true;
    }
    const desiredCaptions = cleanText(rule.captions).toLowerCase();
    if (desiredCaptions !== "on" && desiredCaptions !== "off") {
      return changed && application.site && application.ruleUpdatedAt ? application : null;
    }
    const captions = captionState(element);
    const shouldEnable = desiredCaptions === "on";
    if (captions.available && captions.enabled !== shouldEnable && toggleCaptions(element)) {
      application.captions = desiredCaptions;
      changed = true;
    }
    return changed && application.site && application.ruleUpdatedAt ? application : null;
  }

  function samePageURL(left, right) {
    try {
      const a = new URL(String(left), location.href);
      const b = new URL(String(right), location.href);
      a.hash = "";
      b.hash = "";
      return a.toString() === b.toString();
    } catch {
      return false;
    }
  }

  function sameEpisodeURL(left, right) {
    try {
      const a = new URL(String(left), location.href);
      const b = new URL(String(right), location.href);
      const aHost = a.hostname.toLowerCase();
      const bHost = b.hostname.toLowerCase();
      if (aHost.endsWith("bilibili.com") && bHost.endsWith("bilibili.com")) {
        return bilibiliVideoID(a.toString()) === bilibiliVideoID(b.toString())
          && Math.max(1, Number(a.searchParams.get("p") || 1) || 1) === Math.max(1, Number(b.searchParams.get("p") || 1) || 1);
      }
      if ((aHost === "youtu.be" || aHost.endsWith("youtube.com")) && (bHost === "youtu.be" || bHost.endsWith("youtube.com"))) {
        const aVideo = youtubeVideoID(a);
        const bVideo = youtubeVideoID(b);
        const aList = a.searchParams.get("list") || "";
        const bList = b.searchParams.get("list") || "";
        return Boolean(aVideo) && aVideo === bVideo && (!aList || !bList || aList === bList);
      }
      const ignored = /^(utm_|spm|spm_id_from$|vd_source$|share_|bbid$|ts$|feature$|si$|pp$)/i;
      for (const parsed of [a, b]) {
        parsed.hash = "";
        [...parsed.searchParams.keys()].forEach((key) => { if (ignored.test(key)) parsed.searchParams.delete(key); });
        parsed.searchParams.sort();
      }
      return a.toString() === b.toString();
    } catch {
      return false;
    }
  }

  function toggleCaptions(element) {
    const control = findPlayerControl(element, [
      ".bpx-player-ctrl-subtitle",
      ".bilibili-player-video-btn-subtitle",
      ".ytp-subtitles-button",
      "[aria-label*='字幕']",
      "[aria-label*='Captions']",
      "[aria-label*='Subtitles']",
      "[title*='字幕']",
      "[title*='Captions']",
      "[title*='Subtitles']",
    ], ["字幕", "captions", "subtitles", "cc"]);
    if (control) {
      control.click();
      return true;
    }
    const tracks = Array.from(element?.textTracks || []);
    if (!tracks.length) {
      return false;
    }
    const shouldEnable = !tracks.some((track) => track.mode === "showing");
    tracks.forEach((track, index) => {
      track.mode = shouldEnable && index === 0 ? "showing" : "disabled";
    });
    return true;
  }

  function toggleQualityMenu(element) {
    const target = findPlayerControl(element, [
      ".bpx-player-ctrl-quality",
      ".bpx-player-ctrl-setting",
      ".bilibili-player-video-btn-quality",
      ".ytp-settings-button",
      ".vjs-quality-selector",
      "[aria-label*='清晰度']",
      "[aria-label*='画质']",
      "[aria-label*='Quality']",
      "[aria-label*='Resolution']",
      "[title*='清晰度']",
      "[title*='画质']",
      "[title*='Quality']",
      "[title*='Resolution']",
    ], ["清晰度", "画质", "quality", "resolution"]);
    if (!target) {
      return false;
    }
    target.click();
    return true;
  }

  function triggerEpisodeNavigation(direction, element) {
    const target = findEpisodeControl(direction, element);
    if (target) {
      target.click();
      return "applied";
    }
    dispatchEpisodeKey(direction);
    return "fallback";
  }

  function findEpisodeControl(direction, element) {
    const scope = episodeSearchScope(element);
    const selectors = direction > 0
      ? [
        ".ytp-next-button",
        ".bpx-player-ctrl-next",
        ".bilibili-player-video-btn-next",
        "[aria-label*='下一集']",
        "[aria-label*='下一话']",
        "[title*='下一集']",
        "[title*='下一话']",
      ]
      : [
        ".ytp-prev-button",
        ".bpx-player-ctrl-prev",
        ".bilibili-player-video-btn-prev",
        "[aria-label*='上一集']",
        "[aria-label*='上一话']",
        "[title*='上一集']",
        "[title*='上一话']",
      ];
    for (const selector of selectors) {
      const match = firstVisibleControl(scope.querySelectorAll(selector));
      if (match) {
        return match;
      }
    }

    const labels = direction > 0
      ? ["下一集", "下一话", "下一个视频", "下个视频", "next episode", "next video", "next up"]
      : ["上一集", "上一话", "上一个视频", "上个视频", "previous episode", "prev episode", "previous video"];
    if (scope !== document) {
      if (direction > 0) {
        labels.push("next");
      } else {
        labels.push("previous", "prev");
      }
    }
    return Array.from(scope.querySelectorAll("button,a,[role='button'],[aria-label],[title],[data-title]"))
      .find((candidate) => isEpisodeControl(candidate, labels)) || null;
  }

  function findPlayerControl(element, selectors, labels) {
    const scope = episodeSearchScope(element);
    for (const selector of selectors) {
      const match = firstVisibleControl(scope.querySelectorAll(selector));
      if (match) {
        return match;
      }
    }
    return Array.from(scope.querySelectorAll("button,a,[role='button'],[aria-label],[title],[data-title]"))
      .find((candidate) => isEpisodeControl(candidate, labels)) || null;
  }

  function episodeSearchScope(element) {
    return element?.closest?.(".bpx-player-container, .html5-video-player, .player, .video-player, [data-player]") || document;
  }

  function firstVisibleControl(items) {
    return Array.from(items).find((item) => isUsableControl(item)) || null;
  }

  function isEpisodeControl(element, labels) {
    if (!isUsableControl(element)) {
      return false;
    }
    const text = cleanText([
      element.getAttribute("aria-label"),
      element.getAttribute("title"),
      element.getAttribute("data-title"),
      element.textContent,
    ].filter(Boolean).join(" ")).toLowerCase();
    return Boolean(text && labels.some((label) => text.includes(label)));
  }

  function isUsableControl(element) {
    if (!element || element.disabled || element.getAttribute("aria-disabled") === "true") {
      return false;
    }
    const style = window.getComputedStyle?.(element);
    if (style && (style.display === "none" || style.visibility === "hidden" || style.pointerEvents === "none")) {
      return false;
    }
    const rect = element.getBoundingClientRect?.();
    return !rect || (rect.width > 0 && rect.height > 0);
  }

  function dispatchEpisodeKey(direction) {
    const detail = direction > 0
      ? { key: "]", code: "BracketRight", keyCode: 221 }
      : { key: "[", code: "BracketLeft", keyCode: 219 };
    dispatchKeyboardShortcut(detail, bestKeyboardScope());
  }

  function applyKeyboardFallback(action) {
    const detail = keyboardFallbackForAction(action);
    if (!detail) {
      return false;
    }
    dispatchKeyboardShortcut(detail, bestKeyboardScope());
    return true;
  }

  function keyboardFallbackForAction(action) {
    switch (action) {
      case "play_pause":
      case "pause":
      case "resume":
        return { key: " ", code: "Space", keyCode: 32 };
      case "seek_back":
        return { key: "ArrowLeft", code: "ArrowLeft", keyCode: 37 };
      case "seek_back_30":
        return { key: "ArrowLeft", code: "ArrowLeft", keyCode: 37, repeat: 3 };
      case "seek_forward":
        return { key: "ArrowRight", code: "ArrowRight", keyCode: 39 };
      case "seek_forward_30":
        return { key: "ArrowRight", code: "ArrowRight", keyCode: 39, repeat: 3 };
      case "volume_up":
        return { key: "ArrowUp", code: "ArrowUp", keyCode: 38 };
      case "volume_down":
        return { key: "ArrowDown", code: "ArrowDown", keyCode: 40 };
      case "mute":
        return { key: "m", code: "KeyM", keyCode: 77 };
      case "fullscreen":
        return { key: "f", code: "KeyF", keyCode: 70 };
      case "speed_down":
        return { key: "<", code: "Comma", keyCode: 188, shiftKey: true };
      case "speed_up":
        return { key: ">", code: "Period", keyCode: 190, shiftKey: true };
      default:
        return null;
    }
  }

  function dispatchKeyboardShortcut(detail, preferredTarget) {
    const targets = keyboardShortcutTargets(preferredTarget);
    const repeat = Math.max(1, Math.min(3, Number(detail.repeat) || 1));
    for (let index = 0; index < repeat; index += 1) {
      ["keydown", "keyup"].forEach((type) => {
        const options = {
          key: detail.key,
          code: detail.code,
          keyCode: detail.keyCode,
          which: detail.keyCode,
          bubbles: true,
          cancelable: true,
          composed: true,
          altKey: Boolean(detail.altKey),
          ctrlKey: Boolean(detail.ctrlKey),
          metaKey: Boolean(detail.metaKey),
          shiftKey: Boolean(detail.shiftKey),
        };
        targets.forEach((target) => target.dispatchEvent(new KeyboardEvent(type, options)));
      });
    }
  }

  function keyboardShortcutTargets(preferredTarget) {
    const targets = [];
    const push = (target) => {
      if (target && !targets.includes(target)) {
        targets.push(target);
      }
    };
    push(preferredTarget);
    push(document);
    push(window);
    return targets;
  }

  function bestKeyboardScope() {
    const active = document.activeElement;
    if (active && active !== document.body && !isEditableTarget(active)) {
      return active;
    }
    const media = bestMediaElement();
    const mediaScope = episodeSearchScope(media);
    if (mediaScope && mediaScope !== document) {
      return mediaScope;
    }
    const player = firstVisibleControl(document.querySelectorAll(
      ".bpx-player-container, .html5-video-player, .player, .video-player, [data-player], video, audio",
    ));
    return player || document;
  }

  function isEditableTarget(element) {
    if (!element) {
      return false;
    }
    const tag = String(element.tagName || "").toLowerCase();
    return element.isContentEditable || tag === "input" || tag === "textarea" || tag === "select";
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
    const currentURL = new URL(location.href);
    const currentPage = Math.max(1, Number(currentURL.searchParams.get("p") || 1) || 1);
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
      addEpisode(parsed.toString(), element, {
        title: bilibiliPageTitle(page, element),
        type: "Bilibili 分 P",
        index: page,
        current: page === currentPage,
      });
    });
    if (episodes.length && !episodes.some((episode) => episode.current)) {
      ["spm_id_from", "vd_source", "share_source", "share_medium", "bbid", "ts"].forEach((key) => currentURL.searchParams.delete(key));
      currentURL.searchParams.set("p", String(currentPage));
      addEpisode(currentURL.toString(), null, {
        title: `${cleanText(document.title) || "Bilibili"} · P${currentPage}`,
        type: "Bilibili 分 P",
        index: currentPage,
        current: true,
      });
    }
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
    // A media element can have only one Web Audio source, even after helper reloads.
  const audioGraphs = window.CAATVAudioGraphs ||= new WeakMap();

  const seen = new Set();
    const currentVideoID = youtubeVideoID(new URL(location.href));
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
      addEpisode(watchURL.toString(), element, {
        title: youtubePlaylistTitle(index, element),
        type: "YouTube 播放列表",
        index,
        current: videoID === currentVideoID,
      });
    });
    if (episodes.length && currentVideoID && !episodes.some((episode) => episode.current)) {
      addEpisode(location.href, null, {
        title: cleanText(document.title) || "YouTube 视频",
        type: "YouTube 播放列表",
        index: youtubePlaylistIndex(new URL(location.href), document.documentElement),
        current: true,
      });
    }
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
    // A media element can have only one Web Audio source, even after helper reloads.
  const audioGraphs = window.CAATVAudioGraphs ||= new WeakMap();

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
      addEpisode(parsed.toString(), element, {
        title: title || document.title,
        type: "剧集链接",
        current: samePageURL(parsed.toString(), location.href),
      });
    });
    if (episodes.length && !episodes.some((episode) => episode.current)) {
      addEpisode(location.href, null, {
        title: cleanText(document.title),
        type: "剧集链接",
        current: true,
      });
    }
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
