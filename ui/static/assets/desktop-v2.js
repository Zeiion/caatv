(() => {
  "use strict";

  const state = { data: null, view: "receive", initialViewResolved: false, online: true, timer: 0, renderKey: "", playbackSettingsOpen: false, episodePickerOpen: new Set(), playbackTimerOpen: false, playbackTimerEffect: "pause", playbackTimerCustomMinutes: "", refreshSeq: 0, queueRevisionReady: false, queueRevisionSeen: 0, queueNotice: null, queueNoticeTimer: 0, queueBatchSelected: new Set(), castRecoveryKey: "", applicationManagerOpen: false, applicationActionPending: false };
  let desktopPowerConfirmResolve = null;
  let desktopPowerConfirmTimer = 0;
  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];
  const escapeHTML = (value = "") => String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;",
  })[char]);
  const hostFromURL = (value = "") => {
    try { return new URL(value).hostname.replace(/^www\./, ""); } catch { return value || "未知来源"; }
  };
  const time = (value) => {
    const seconds = Math.max(0, Math.floor(Number(value) || 0));
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor((seconds % 3600) / 60);
    const rest = String(seconds % 60).padStart(2, "0");
    return hours ? `${hours}:${String(minutes).padStart(2, "0")}:${rest}` : `${minutes}:${rest}`;
  };
  const desktopHoldSeekAttributes = (kind, direction, position, duration, targetId = "") => {
    const label = direction < 0 ? "快退 10 秒" : "快进 10 秒";
    const upper = Math.max(0, Number(duration) || 0);
    if (!upper) return `aria-label="${label}"`;
    return `data-hold-seek data-hold-seek-kind="${kind}" data-hold-seek-direction="${direction}" data-hold-seek-position="${Math.max(0, Number(position) || 0)}" data-hold-seek-duration="${upper}"${targetId ? ` data-hold-seek-target="${escapeHTML(targetId)}"` : ""} aria-label="${label}，长按预览"`;
  };

  function foregroundVideoInfo(data = state.data) {
    const window = data?.currentPlayback?.window || data?.foregroundWindow || {};
    const text = `${window.processName || window.process || ""} ${window.title || ""}`.toLowerCase();
    if (/bilibili|哔哩哔哩/.test(text)) return { site: "Bilibili", bilibili: true, title: window.title || "Bilibili 当前播放" };
    if (/youtube/.test(text)) return { site: "YouTube", title: window.title || "YouTube 当前播放" };
    if (/douyin|抖音/.test(text)) return { site: "抖音", title: window.title || "抖音当前播放" };
    if (/netflix/.test(text)) return { site: "Netflix", title: window.title || "Netflix 当前播放" };
    return null;
  }

  function browserPlayerForForegroundVideo() {
    const windowTitle = String(state.data?.currentPlayback?.window?.title || state.data?.foregroundWindow?.title || "").toLowerCase();
    const source = freshBrowserSources().find((candidate) => {
      const title = String(candidate.title || "").toLowerCase();
      return title && windowTitle && (windowTitle.includes(title) || title.includes(windowTitle));
    }) || state.data?.browserSource;
    const player = source?.player;
    if (!source?.pageId || !player?.present) return null;
    const updatedAt = new Date(source.updatedAt || 0).getTime();
    if (!updatedAt || Date.now() - updatedAt > 25000) return null;
    const sourceTitle = String(source.title || "").toLowerCase();
    if (!windowTitle || !sourceTitle || (!windowTitle.includes(sourceTitle) && !sourceTitle.includes(windowTitle))) return null;
    return { source, player };
  }

  function freshBrowserSources() {
    const sources = state.data?.browserSources?.length ? state.data.browserSources : (state.data?.browserSource ? [state.data.browserSource] : []);
    return sources.filter((source) => source?.pageId && source.player?.present && Date.now() - new Date(source.updatedAt || 0).getTime() <= 25000);
  }

  function desktopBrowserCommandResultHTML(source = {}) {
    const result = source.commandResult;
    const at = new Date(result?.updatedAt || 0).getTime();
    if (!result || !at || Date.now() - at > 22000) return "";
    const label = ({
      play_pause: "播放状态已切换", pause: "已暂停", resume: "已播放", restart: "已从头播放",
      seek: "进度已更新", seek_back: "已快退 10 秒", seek_back_30: "已快退 30 秒",
      seek_forward: "已快进 10 秒", seek_forward_30: "已快进 30 秒",
      prev_episode: "已触发上一项", next_episode: "已触发下一项", select_episode: "已切换选集", select_chapter: "已跳转章节", fullscreen: "已触发播放器全屏",
      speed_down: "播放速度已降低", speed_reset: "播放速度已恢复", speed_up: "播放速度已提高",
      captions_toggle: "字幕状态已切换", quality_menu: "清晰度菜单已打开", mute: "静音状态已切换",
      set_volume: "网页音量已更新", volume_up: "网页音量已提高", volume_down: "网页音量已降低",
    })[result.action] || "网页动作已执行";
    const position = Number(result.positionSeconds) || 0;
    const detail = result.status === "failed"
      ? `未执行 · ${result.message || label}`
      : result.status === "fallback"
        ? `已发送网页快捷键 · ${result.message || label}`
        : `网页已确认 · ${label}${position > 0 && /seek|restart|chapter/.test(result.action) ? `，当前 ${time(position)}` : ""}`;
    const stateClass = result.status === "failed" ? "is-error" : result.status === "fallback" ? "is-fallback" : "is-applied";
    return `<p class="desktop-command-result ${stateClass}" aria-label="最近网页执行结果">${escapeHTML(detail)}</p>`;
  }

  function desktopBrowserEpisodesHTML(source = {}) {
    const episodes = Array.isArray(source.episodes) ? source.episodes.filter((episode) => episode?.url) : [];
    if (!source.pageId || episodes.length < 2) return "";
    const currentPosition = episodes.findIndex((episode) => episode.current);
    const current = currentPosition >= 0 ? episodes[currentPosition] : null;
    const type = String(episodes.find((episode) => episode.type)?.type || "选集");
    const heading = /分\s*P/i.test(type) ? "分 P" : /播放列表/i.test(type) ? "播放列表" : "选集";
    const currentLabel = current?.index ? `${heading === "分 P" ? "P" : "第 "}${current.index}${heading === "分 P" ? "" : " 项"}` : (currentPosition >= 0 ? `第 ${currentPosition + 1} 项` : "可选择");
    const items = episodes.map((episode, index) => {
      const ordinal = episode.index || index + 1;
      const prefix = heading === "分 P" ? `P${ordinal}` : `${ordinal}.`;
      const title = String(episode.title || `${heading} ${ordinal}`);
      const label = title.toLowerCase().startsWith(prefix.toLowerCase()) ? title : `${prefix} ${title}`;
      return `<button type="button" class="desktop-browser-episode ${episode.current ? "current" : ""}" data-desktop-browser-episode data-desktop-target-id="${escapeHTML(source.pageId)}" data-desktop-episode-url="${escapeHTML(episode.url)}" data-desktop-episode-label="${escapeHTML(label)}" aria-current="${episode.current ? "true" : "false"}" aria-label="${episode.current ? `当前播放 ${escapeHTML(label)}` : `切换到 ${escapeHTML(label)}`}" ${episode.current ? "disabled" : ""}><span><strong>${escapeHTML(label)}</strong><small>${episode.current ? "当前播放" : escapeHTML(type)}</small></span><em>${episode.current ? "当前" : "播放"}</em></button>`;
    }).join("");
    return `<details class="desktop-browser-episodes" data-desktop-browser-episodes="${escapeHTML(source.pageId)}" ${state.episodePickerOpen.has(source.pageId) ? "open" : ""}><summary><span>${escapeHTML(heading)}</span><em>${escapeHTML(currentLabel)} · ${episodes.length} 项</em></summary><div class="desktop-browser-episode-list">${items}</div></details>`;
  }

  function desktopBrowserChaptersHTML(source = {}) {
    const chapters = Array.isArray(source.chapters) ? source.chapters.filter((chapter) => chapter?.title && Number.isFinite(Number(chapter.startSeconds)) && Number(chapter.startSeconds) >= 0) : [];
    if (!source.pageId || chapters.length < 2) return "";
    const position = Math.max(0, Number(source.player?.positionSeconds) || 0);
    const currentIndex = desktopBrowserChapterIndex(chapters, position);
    const current = currentIndex >= 0 ? chapters[currentIndex] : null;
    const items = chapters.map((chapter, index) => {
      const start = Math.max(0, Number(chapter.startSeconds) || 0);
      const nextStart = Number(chapters[index + 1]?.startSeconds);
      const reportedEnd = Number(chapter.endSeconds);
      const end = Number.isFinite(nextStart) && nextStart > start
        ? nextStart
        : (Number.isFinite(reportedEnd) && reportedEnd > start ? reportedEnd : start);
      const isCurrent = index === currentIndex;
      const title = String(chapter.title);
      const range = end > start ? `${time(start)} – ${time(end)}` : time(start);
      return `<button type="button" class="desktop-browser-episode ${isCurrent ? "current" : ""}" data-desktop-browser-chapter data-desktop-target-id="${escapeHTML(source.pageId)}" data-desktop-chapter-start="${start}" data-desktop-chapter-label="${escapeHTML(title)}" aria-current="${isCurrent ? "true" : "false"}" aria-label="${isCurrent ? `当前章节 ${escapeHTML(title)}` : `跳到章节 ${escapeHTML(title)}`}，${time(start)}" ${isCurrent ? "disabled" : ""}><span><strong>${escapeHTML(title)}</strong><small>${range}</small></span><em>${isCurrent ? "当前" : "跳转"}</em></button>`;
    }).join("");
    const summary = current ? `${current.title} · ${currentIndex + 1}/${chapters.length}` : `${chapters.length} 章`;
    const key = `chapter:${source.pageId}`;
    return `<details class="desktop-browser-episodes desktop-browser-chapters" data-desktop-browser-episodes="${escapeHTML(key)}" ${state.episodePickerOpen.has(key) ? "open" : ""}><summary><span>章节</span><em>${escapeHTML(summary)}</em></summary><div class="desktop-browser-episode-list">${items}</div></details>`;
  }

  function desktopBrowserChapterIndex(chapters, position) {
    let current = -1;
    chapters.forEach((chapter, index) => {
      const start = Number(chapter.startSeconds);
      const next = Number(chapters[index + 1]?.startSeconds);
      const reportedEnd = Number(chapter.endSeconds);
      const end = Number.isFinite(next) && next > start ? next : (Number.isFinite(reportedEnd) && reportedEnd > start ? reportedEnd : Infinity);
      if (position >= start && position < end) current = index;
    });
    return current;
  }

  function desktopBrowserMiniModel(source = {}) {
    const player = source.player || {};
    const count = freshBrowserSources().length;
    return {
      kind: "browser",
      targetId: source.pageId || "",
      title: source.title || "网页播放器",
      meta: [browserSourceSite(source), count > 1 ? `${count} 个网页播放器` : "", statusLabel(player.status)].filter(Boolean).join(" · "),
      position: Number(player.positionSeconds) || 0,
      duration: Number(player.durationSeconds) || 0,
      playing: player.status === "playing",
      canToggle: Boolean(source.pageId),
      toggleAttributes: `data-desktop-action-type="video" data-desktop-action="space" data-desktop-target-id="${escapeHTML(source.pageId || "")}"`,
    };
  }

  function desktopMediaMiniModel(session = {}) {
    const sessions = state.data?.mediaSessions || [];
    const playing = session.status === "playing";
    return {
      kind: "media",
      targetId: session.id || "",
      title: session.title || "系统媒体",
      meta: [mediaSessionLabel(session), sessions.length > 1 ? `${sessions.length} 个播放来源` : "", statusLabel(session.status)].filter(Boolean).join(" · "),
      position: Number(session.positionSeconds) || 0,
      duration: Number(session.durationSeconds) || 0,
      playing,
      canToggle: Boolean(session.id) && Boolean(playing ? session.canPause : session.canPlay),
      toggleAttributes: `data-desktop-action-type="media_session" data-desktop-action="play_pause" data-desktop-target-id="${escapeHTML(session.id || "")}"`,
    };
  }

  function desktopMiniPlaybackModel() {
    const cast = state.data?.cast || {};
    if (cast.active) {
      const paused = cast.status === "paused";
      return {
        kind: "cast",
        targetId: cast.id || "",
        title: cast.title || "正在投屏",
        meta: [cast.source || hostFromURL(cast.url), statusLabel(cast.status)].filter(Boolean).join(" · "),
        position: Number(cast.positionSeconds) || 0,
        duration: Number(cast.durationSeconds) || 0,
        playing: !paused,
        canToggle: cast.status !== "error",
        toggleAttributes: `data-cast-control="${paused ? "resume" : "pause"}"`,
      };
    }

    const foregroundBrowser = browserPlayerForForegroundVideo();
    if (foregroundBrowser) return desktopBrowserMiniModel(foregroundBrowser.source);
    const video = foregroundVideoInfo();
    if (video) {
      return {
        kind: "video",
        title: video.title || "当前视频",
        meta: `${video.site || "视频"} · 前台播放`,
        position: 0,
        duration: 0,
        playing: null,
        canToggle: true,
        toggleAttributes: 'data-desktop-action-type="video" data-desktop-action="space"',
      };
    }

    const browsers = freshBrowserSources();
    const sessions = state.data?.mediaSessions || [];
    const playingBrowser = browsers.find((source) => source.player?.status === "playing");
    if (playingBrowser) return desktopBrowserMiniModel(playingBrowser);
    const playingSession = sessions.find((session) => session.status === "playing");
    if (playingSession) return desktopMediaMiniModel(playingSession);
    if (browsers[0]) return desktopBrowserMiniModel(browsers[0]);
    const session = sessions.find((item) => item.active) || sessions[0];
    return session ? desktopMediaMiniModel(session) : null;
  }

  function desktopTransportIcon(playing) {
    return playing
      ? '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7.5 5.5h3v13h-3zM13.5 5.5h3v13h-3z"/></svg>'
      : '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M8 5.5v13l10-6.5z"/></svg>';
  }

  function renderDesktopMiniPlayer() {
    const root = $("#desktopMiniPlayer");
    if (!root) return;
    const model = desktopMiniPlaybackModel();
    const fullControlVisible = state.view === "playing";
    const shouldShow = Boolean(model) && !fullControlVisible;
    root.classList.toggle("hidden", !shouldShow);
    if (!shouldShow) {
      root.replaceChildren();
      return;
    }
    const progress = model.duration > 0 ? Math.min(100, Math.max(0, (model.position / model.duration) * 100)) : 0;
    const timeMeta = model.duration > 0 ? `${time(model.position)} / ${time(model.duration)}` : "";
    const timerMeta = desktopPlaybackTimerMetaForModel(model);
    const toggleLabel = model.playing === null ? "播放或暂停" : (model.playing ? "暂停" : "播放");
    root.innerHTML = `
      <span class="desktop-mini-progress ${model.duration > 0 ? "" : "hidden"}" aria-hidden="true"><i style="width:${progress}%"></i></span>
      <button class="desktop-mini-copy" type="button" data-desktop-mini-open="${model.kind}" aria-label="打开完整控制：${escapeHTML(model.title)}">
        <span><strong>${escapeHTML(model.title)}</strong><small>${escapeHTML([model.meta, timeMeta, timerMeta].filter(Boolean).join(" · "))}</small></span>
        <em aria-hidden="true">打开控制</em>
      </button>
      <button class="desktop-mini-toggle" type="button" ${model.toggleAttributes} aria-label="${toggleLabel}" ${model.canToggle ? "" : "disabled"}>${desktopTransportIcon(model.playing)}</button>`;
  }

  function desktopPlaybackTimerMetaForModel(model = {}) {
    const timer = state.data?.playbackTimer || {};
    if (!timer.active) return "";
    const expectedType = { cast: "cast", browser: "browser", media: "media_session" }[model.kind];
    if (!expectedType || timer.targetType !== expectedType || (timer.targetId && model.targetId && timer.targetId !== model.targetId)) return "";
    if (timer.mode === "end") return "本集结束后停住";
    return `${Math.max(1, Math.ceil((Number(timer.remainingSeconds) || 0) / 60))} 分钟后${timer.effect === "stop" ? "停止" : "暂停"}`;
  }

  function desktopPlaybackTimerSupportsEnd(model = {}) {
    return (model.kind === "cast" || model.kind === "browser") && Boolean(model.targetId) && Number(model.duration) > 0;
  }

  function renderDesktopPlaybackTimerControl({ force = false } = {}) {
    const button = $("#desktopPlaybackTimerButton");
    const popover = $("#desktopPlaybackTimerPopover");
    if (!button || !popover) return;
    const timer = state.data?.playbackTimer || {};
    const timerFailed = timer.status === "error" && Boolean(timer.error);
    const model = desktopMiniPlaybackModel();
    const available = Boolean(model) || Boolean(timer.active) || timerFailed;
    if (!available) state.playbackTimerOpen = false;
    button.classList.toggle("hidden", !available);
    button.classList.toggle("active", Boolean(timer.active));
    button.classList.toggle("error", timerFailed);
    button.setAttribute("aria-expanded", state.playbackTimerOpen ? "true" : "false");
    const count = button.querySelector(".playback-timer-count");
    const endTimerActive = timer.active && timer.mode === "end";
    const remainingMinutes = timer.active && !endTimerActive ? Math.max(1, Math.ceil((Number(timer.remainingSeconds) || 0) / 60)) : 0;
    if (count) {
      count.textContent = timerFailed ? "!" : (endTimerActive ? "末" : (remainingMinutes > 99 ? "99+" : String(remainingMinutes || "")));
      count.classList.toggle("hidden", !timer.active && !timerFailed);
    }
    popover.classList.toggle("hidden", !state.playbackTimerOpen || !available);
    if (!state.playbackTimerOpen || !available) {
      popover.replaceChildren();
      return;
    }
    if (!force && popover.childElementCount > 0) return;
    const supportsEnd = endTimerActive || desktopPlaybackTimerSupportsEnd(model || {});
    const effect = state.playbackTimerEffect === "stop" ? "stop" : "pause";
    const activeEffectLabel = timer.effect === "stop" ? "停止播放" : "暂停播放";
    const title = timer.active ? (endTimerActive ? "本集结束后停住" : `${remainingMinutes} 分钟后${activeEffectLabel}`) : (timerFailed ? "定时未执行" : "播放定时");
    const detail = timer.active
      ? (endTimerActive ? `“${timer.targetTitle || "当前播放"}”结束时停住，不自动播放待播下一条` : `只${activeEffectLabel}“${timer.targetTitle || "当前播放"}”，不会影响新内容`)
      : (timerFailed ? timer.error : "选择动作和触发条件；新定时会覆盖旧定时");
    const endPreset = supportsEnd ? `<button class="playback-timer-end" type="button" data-desktop-playback-timer-end aria-pressed="${endTimerActive ? "true" : "false"}"><strong>本集结束</strong><span>播完停住，不自动连播</span></button>` : "";
    const restoreCustomFocus = document.activeElement?.id === "desktopPlaybackTimerCustomMinutes";
    popover.innerHTML = `<div class="playback-timer-head"><span><strong>${escapeHTML(title)}</strong><small>${escapeHTML(detail)}</small></span><button type="button" data-desktop-playback-timer-close aria-label="关闭播放定时弹层">×</button></div><p class="playback-timer-safety">只控制当前播放 · 不关机、不睡眠电脑</p><section class="playback-timer-section" aria-labelledby="desktopPlaybackTimerEffectLabel"><strong id="desktopPlaybackTimerEffectLabel">到时执行</strong><div class="playback-timer-effects" role="group" aria-labelledby="desktopPlaybackTimerEffectLabel"><button type="button" data-desktop-playback-timer-effect="pause" aria-pressed="${effect === "pause" ? "true" : "false"}"><strong>暂停播放</strong><span>保留当前位置</span></button><button type="button" data-desktop-playback-timer-effect="stop" aria-pressed="${effect === "stop" ? "true" : "false"}"><strong>停止播放</strong><span>结束当前内容</span></button></div></section><section class="playback-timer-section" aria-labelledby="desktopPlaybackTimerTriggerLabel"><strong id="desktopPlaybackTimerTriggerLabel">触发条件</strong><div class="playback-timer-presets">${[15, 30, 60].map((minutes) => `<button type="button" data-desktop-playback-timer-minutes="${minutes}" aria-pressed="${timer.active && !endTimerActive && Number(timer.durationMinutes) === minutes ? "true" : "false"}"><strong>${minutes}</strong><span>分钟</span></button>`).join("")}</div>${endPreset}<form class="playback-timer-custom" data-desktop-playback-timer-custom><label for="desktopPlaybackTimerCustomMinutes">自定义时长</label><span><input id="desktopPlaybackTimerCustomMinutes" name="minutes" type="number" inputmode="numeric" min="1" max="360" step="1" value="${escapeHTML(state.playbackTimerCustomMinutes)}" placeholder="1–360" aria-describedby="desktopPlaybackTimerCustomHint"><button type="submit">设置</button></span><small id="desktopPlaybackTimerCustomHint">分钟</small></form></section>${timer.active ? '<button class="playback-timer-cancel" type="button" data-desktop-playback-timer-cancel>取消当前定时</button>' : ""}`;
    if (restoreCustomFocus) popover.querySelector("#desktopPlaybackTimerCustomMinutes")?.focus({ preventScroll: true });
  }

  async function setDesktopPlaybackTimer(minutes, button) {
    const model = desktopMiniPlaybackModel() || {};
    const targetType = { cast: "cast", browser: "browser", media: "media_session" }[model.kind] || "";
    state.playbackTimerOpen = false;
    renderDesktopPlaybackTimerControl();
    button.disabled = true;
    try {
      const effect = state.playbackTimerEffect === "stop" ? "stop" : "pause";
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "playback_timer", action: "schedule", effect, value: minutes, targetId: model.targetId || "", text: targetType }) });
      toast(`已设置 ${minutes} 分钟后${effect === "stop" ? "停止播放" : "暂停播放"}`);
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
    }
  }

  async function setDesktopEndOfContentPlaybackTimer(button) {
    if (state.data?.playbackTimer?.active && state.data.playbackTimer.mode === "end") {
      state.playbackTimerOpen = false;
      renderDesktopPlaybackTimerControl();
      return;
    }
    const model = desktopMiniPlaybackModel() || {};
    const targetType = { cast: "cast", browser: "browser" }[model.kind] || "";
    state.playbackTimerOpen = false;
    renderDesktopPlaybackTimerControl();
    button.disabled = true;
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "playback_timer", action: "schedule_end", targetId: model.targetId || "", text: targetType }) });
      toast("已设置本集结束后停住");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
    }
  }

  async function cancelDesktopPlaybackTimer(button) {
    state.playbackTimerOpen = false;
    renderDesktopPlaybackTimerControl();
    button.disabled = true;
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "playback_timer", action: "cancel" }) });
      toast("播放定时已取消");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
    }
  }

  function browserSourceSite(source = {}) {
    const text = `${source.url || ""} ${source.title || ""}`.toLowerCase();
    if (/bilibili|哔哩哔哩/.test(text)) return "Bilibili";
    if (/youtube/.test(text)) return "YouTube";
    if (/douyin|抖音/.test(text)) return "抖音";
    if (/netflix/.test(text)) return "Netflix";
    return hostFromURL(source.url) || "网页";
  }

  function playbackSiteKey(source = {}) {
    let host = "";
    try { host = new URL(source.url || "").hostname.toLowerCase().replace(/^www\./, ""); } catch { return ""; }
    if (host === "bilibili.com" || host.endsWith(".bilibili.com")) return "bilibili.com";
    if (host === "youtube.com" || host.endsWith(".youtube.com") || host === "youtu.be") return "youtube.com";
    if (host === "douyin.com" || host.endsWith(".douyin.com")) return "douyin.com";
    if (host === "netflix.com" || host.endsWith(".netflix.com")) return "netflix.com";
    return host;
  }

  function playbackRuleForSource(source = {}) {
    const site = playbackSiteKey(source);
    return (state.data?.playbackRules || []).find((rule) => rule.site === site) || null;
  }

  function desktopAutomaticActionTime(value) {
    const date = new Date(value || 0);
    if (!Number.isFinite(date.getTime()) || date.getTime() <= 0) return "刚刚";
    return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  }

  function desktopAutomaticActionsForSource(source = {}) {
    const site = playbackSiteKey(source);
    return site ? (state.data?.automaticActions || []).filter((action) => action.site === site) : [];
  }

  function desktopRecentAutomaticActionHint(source = {}) {
    const action = desktopAutomaticActionsForSource(source)[0];
    const at = new Date(action?.at || 0).getTime();
    if (!at || Date.now() - at > 5 * 60 * 1000) return "";
    return action.error ? "自动设置未完成" : "刚刚自动调整";
  }

  function desktopPlaybackAutomaticActionsHTML(source = {}) {
    const actions = desktopAutomaticActionsForSource(source).slice(0, 2);
    if (!actions.length) return "";
    return `<section class="desktop-playback-automation" aria-label="最近自动操作"><div class="desktop-automation-head"><strong>最近自动操作</strong><small>${escapeHTML(desktopAutomaticActionTime(actions[0].at))}</small></div>${actions.map((action) => {
      const effects = Array.isArray(action.effects) ? action.effects.filter(Boolean) : [];
      const stateLabel = action.undone ? "已撤销" : action.error ? (effects.length ? "部分完成" : "未执行") : "已自动完成";
      const summary = effects.length ? effects.join(" · ") : action.error || "没有改变当前播放";
      const detail = [action.reason, action.error && effects.length ? action.error : ""].filter(Boolean).join(" · ");
      const undo = action.canUndo ? `<button type="button" data-desktop-automatic-action-undo="${escapeHTML(action.id)}">撤销这次音量调整</button>` : "";
      return `<div class="desktop-automation-item"><span>${escapeHTML(stateLabel)}</span><strong>${escapeHTML(summary)}</strong><small>${escapeHTML(detail)}</small>${undo}</div>`;
    }).join("")}</section>`;
  }

  function desktopPlaybackRuleSessionHTML(source = {}) {
    const rule = playbackRuleForSource(source);
    if (!rule || !source.playbackRuleOverridden || !source.pageId) return "";
    return `<div class="desktop-rule-session" aria-label="本次播放设置"><span><strong>本次播放使用手动设置</strong><small>倍速和字幕不会被本站默认改回</small></span><button type="button" data-desktop-playback-rule-resume="${escapeHTML(source.pageId)}">恢复本站默认</button></div>`;
  }

  function desktopPlaybackRuleEditorHTML(source = {}) {
    const rule = playbackRuleForSource(source);
    const player = source.player || {};
    const displays = state.data?.displays || [];
    const initialRate = rule ? Number(rule.playbackRate || 0) : Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
    const standardRates = [0, .75, 1, 1.25, 1.5, 1.75, 2];
    const rates = standardRates.includes(initialRate) ? standardRates : [...standardRates, initialRate].sort((a, b) => a - b);
    const captions = rule?.captions || (player.captionsAvailable ? (player.captionsEnabled ? "on" : "off") : "keep");
    const rateOptions = rates.map((rate) => `<option value="${rate}" ${Math.abs(rate - initialRate) < .01 ? "selected" : ""}>${rate ? `${Number(rate.toFixed(2))}×` : "不指定"}</option>`).join("");
    const displayOptions = [`<option value="">不自动移屏</option>`, ...displays.map((display) => `<option value="${escapeHTML(display.id)}" ${rule?.targetDisplayId === display.id ? "selected" : ""}>E${escapeHTML(display.index)} · ${escapeHTML(display.alias || display.name || "显示器")}</option>`)].join("");
    const summary = rule ? [rule.playbackRate ? `${Number(rule.playbackRate.toFixed(2))}×` : "", rule.captions === "on" ? "字幕开" : rule.captions === "off" ? "字幕关" : "", rule.targetDisplayId ? `E${escapeHTML(displays.find((display) => display.id === rule.targetDisplayId)?.index || "?")}` : "", rule.autoFullscreen ? "自动全屏" : "", rule.autoAudioFocus ? "声音聚焦" : ""].filter(Boolean).join(" · ") : "未设置";
    return `<form class="desktop-playback-rule-form" data-desktop-playback-rule-form data-url="${escapeHTML(source.url || "")}" data-label="${escapeHTML(browserSourceSite(source))}"><div class="desktop-rule-head"><strong>本站默认</strong><small>${escapeHTML(summary)}</small></div><div class="desktop-rule-fields"><label><span>倍速</span><select name="playbackRate">${rateOptions}</select></label><label><span>字幕</span><select name="captions"><option value="keep" ${captions === "keep" ? "selected" : ""}>不指定</option><option value="on" ${captions === "on" ? "selected" : ""}>自动开启</option><option value="off" ${captions === "off" ? "selected" : ""}>自动关闭</option></select></label><label><span>播放屏幕</span><select name="targetDisplayId">${displayOptions}</select></label><label class="desktop-rule-toggle"><input type="checkbox" name="autoFullscreen" ${rule?.autoFullscreen ? "checked" : ""}><span>播放时自动全屏</span></label><label class="desktop-rule-toggle"><input type="checkbox" name="autoAudioFocus" ${rule?.autoAudioFocus ? "checked" : ""}><span>播放时压低其他应用，停止后恢复</span></label></div><div class="desktop-rule-actions"><button class="primary-video-action" type="submit">保存本站默认</button>${rule ? `<button type="button" data-desktop-playback-rule-delete="${escapeHTML(rule.site)}">清除</button>` : ""}</div></form>`;
  }

  function desktopPlaybackSettingsHTML() {
    const info = browserPlayerForForegroundVideo();
    if (!info) return "";
    const { source, player } = info;
    const rate = Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
    const rateLabel = `${Number(rate.toFixed(2))}×`;
    const sessionHint = source.playbackRuleOverridden && playbackRuleForSource(source) ? "本次手动" : desktopRecentAutomaticActionHint(source);
    const meta = [rateLabel, player.captionsAvailable ? `字幕${player.captionsEnabled ? "开" : "关"}` : "", player.qualityLabel || "", sessionHint].filter(Boolean).join(" · ");
    const target = escapeHTML(source.pageId);
    const captions = player.captionsAvailable ? `<button data-desktop-action-type="video" data-desktop-action="video_captions_toggle" data-desktop-target-id="${target}">${player.captionsEnabled ? "关闭字幕" : "开启字幕"}</button>` : "";
    const quality = player.qualityAvailable ? `<button data-desktop-action-type="video" data-desktop-action="video_quality_menu" data-desktop-target-id="${target}">清晰度${player.qualityLabel ? ` · ${escapeHTML(player.qualityLabel)}` : ""}</button>` : "";
    return `<details class="desktop-playback-settings" ${state.playbackSettingsOpen ? "open" : ""}><summary><span>播放设置</span><em>${escapeHTML(meta || "网页播放器")}</em></summary><div class="desktop-playback-setting-actions"><button data-desktop-action-type="video" data-desktop-action="video_speed_down" data-desktop-target-id="${target}">速度 −</button><button data-desktop-action-type="video" data-desktop-action="video_speed_reset" data-desktop-target-id="${target}">恢复 1×</button><button data-desktop-action-type="video" data-desktop-action="video_speed_up" data-desktop-target-id="${target}">速度 +</button>${captions}${quality}</div>${desktopSourceVolumeHTML("browser", source.pageId, player.volume, player.muted, "当前网页音量")}${desktopPlaybackRuleSessionHTML(source)}${desktopPlaybackAutomaticActionsHTML(source)}${desktopPlaybackRuleEditorHTML(source)}</details>`;
  }

  function mediaSessionLabel(session = {}) {
    const id = String(session.appId || session.id || "");
    const text = id.toLowerCase();
    if (text.includes("playbridge")) return "PlayBridge";
    if (text.includes("spotify")) return "Spotify";
    if (text.includes("chrome")) return "Chrome";
    if (text.includes("edge")) return "Edge";
    return id.split(/[.!]/).filter(Boolean).pop() || "媒体应用";
  }

  function audioApplicationLabel(application = {}) {
    const process = String(application.processName || "").trim();
    const key = process.toLowerCase().replace(/\.exe$/, "");
    const known = { chrome: "Chrome", msedge: "Edge", firefox: "Firefox", playbridge_desktop: "PlayBridge", spotify: "Spotify", steam: "Steam", vlc: "VLC" };
    if (known[key]) return known[key];
    const display = String(application.displayName || "").trim();
    if (display && !/^(package:|@\{|\{)/i.test(display)) return display;
    return process || `进程 ${application.processId}`;
  }

  function volumePercent(value) {
    return Math.round(Math.max(0, Math.min(1, Number(value) || 0)) * 100);
  }

  function desktopAudioDevices() {
    return state.data?.audioRouting?.devices || [];
  }

  function desktopAudioOptionsHTML(selected = "") {
    return `<option value="" ${selected ? "" : "selected"}>跟随系统默认</option>${desktopAudioDevices().map((device) => `<option value="${escapeHTML(device.id)}" ${device.id === selected ? "selected" : ""}>${escapeHTML(device.name || "音频输出")}${device.default ? "（默认）" : ""}</option>`).join("")}`;
  }

  function desktopDefaultAudioOptionsHTML(selected = "") {
    return desktopAudioDevices().map((device) => `<option value="${escapeHTML(device.id)}" ${device.id === selected ? "selected" : ""}>${escapeHTML(device.name || "音频输出")}${device.default ? "（当前）" : ""}</option>`).join("");
  }

  function desktopCastAudioSelectorHTML(cast = {}) {
    const devices = desktopAudioDevices();
    const media = String(cast.mode || "").toLowerCase() === "media";
    const mpvAvailable = Boolean(state.data?.castCompatibility?.mpv?.available) || String(cast.backend || "").toLowerCase() === "mpv";
    const enabled = media && mpvAvailable && devices.length > 1;
    let status = `当前 ${cast.audioDeviceName || "跟随系统默认"}`;
    if (!media) status = "网页投屏由浏览器管理声音去向";
    else if (!devices.length) status = "暂未检测到可用扬声器";
    else if (!mpvAvailable) status = "需要可用的 mpv 才能为投屏指定扬声器";
    else if (devices.length < 2) status = `当前 ${cast.audioDeviceName || devices[0]?.name || "系统默认"} · 连接第二个扬声器后可切换`;
    else if (String(cast.backend || "").toLowerCase() !== "mpv") status += " · 选择后自动切到 mpv 并保持进度";
    const options = devices.length ? desktopAudioOptionsHTML(cast.audioDeviceId || "") : '<option value="">没有可用扬声器</option>';
    return `<label class="desktop-cast-output desktop-cast-audio"><span><strong>声音去向</strong><small>${escapeHTML(status)}</small></span><select aria-label="当前投屏声音去向" data-desktop-cast-audio data-current-device-id="${escapeHTML(cast.audioDeviceId || "")}" ${enabled ? "" : "disabled"}>${options}</select></label>`;
  }

  function desktopMediaSessionAudioApplication(session = {}) {
    const processNames = String(session.audioProcess || "")
      .split(",")
      .map((value) => value.trim().toLowerCase().replace(/\.exe$/, ""))
      .filter(Boolean);
    if (!processNames.length) return null;
    return (state.data?.audioRouting?.applications || []).find((application) => {
      const processName = String(application.processName || "").trim().toLowerCase().replace(/\.exe$/, "");
      return processNames.includes(processName);
    }) || null;
  }

  function desktopMediaSessionAudioRouteHTML(session = {}) {
    const devices = desktopAudioDevices();
    const application = desktopMediaSessionAudioApplication(session);
    const enabled = devices.length > 1 && Boolean(application?.processId);
    const status = devices.length < 2
      ? "连接第二个扬声器后可切换"
      : (application ? `当前从 ${application.deviceName || "系统默认"} 播放 · 按应用生效` : "开始播放后检测应用输出");
    const options = application
      ? desktopAudioOptionsHTML(application.routeDeviceId || "")
      : `<option value="">${escapeHTML(devices.length < 2 ? "需要至少两个输出设备" : "等待应用开始播放")}</option>`;
    return `<label class="desktop-source-output"><span><strong>声音去向</strong><small>${escapeHTML(status)}</small></span><select aria-label="${escapeHTML(mediaSessionLabel(session))} 声音去向" data-desktop-audio-route data-process-id="${Number(application?.processId) || 0}" data-current-device-id="${escapeHTML(application?.routeDeviceId || "")}" ${enabled ? "" : "disabled"}>${options}</select></label>`;
  }

  function desktopSourceVolumeHTML(kind, targetId, volume, muted, label = "内容音量") {
    const value = volumePercent(volume);
    const target = escapeHTML(targetId || "");
    const session = kind === "media_session";
    return `<div class="desktop-source-volume ${muted ? "is-muted" : ""}"><button type="button" aria-label="${muted ? "取消静音" : "静音"}" aria-pressed="${muted ? "true" : "false"}" data-desktop-action-type="${session ? "media_session" : "video"}" data-desktop-action="${session ? "toggle_mute" : "video_page_mute"}" data-desktop-target-id="${target}">${muted ? "已静音" : "静音"}</button><label><span>${escapeHTML(label)} <output data-desktop-volume-output>${value}%</output></span><input type="range" min="0" max="100" step="1" value="${value}" aria-label="${escapeHTML(label)}" data-desktop-source-volume="${session ? "media_session" : "browser"}" data-desktop-volume-target-id="${target}"></label></div>`;
  }

  function desktopMediaSessionTimelineHTML(session = {}) {
    const duration = Math.max(0, Math.floor(Number(session.durationSeconds) || 0));
    if (!session.canSeek || duration <= 0) return "";
    const position = Math.max(0, Math.min(duration, Math.floor(Number(session.positionSeconds) || 0)));
    return `<label class="desktop-session-timeline"><span><span>播放进度</span><output data-desktop-media-position-output>${time(position)} / ${time(duration)}</output></span><input type="range" min="0" max="${duration}" step="1" value="${position}" aria-label="${escapeHTML(mediaSessionLabel(session))} 播放进度" data-desktop-media-session-position data-desktop-target-id="${escapeHTML(session.id || "")}" data-current-position="${position}"></label>`;
  }

  function desktopMediaSessionAudioKey(session = {}) {
    return String(session.audioProcess || session.appId || session.id || "").toLowerCase().replace(/\.exe$/, "");
  }

  function desktopCanDuckOtherMedia(sessions, target) {
    if (!target || target.status !== "playing") return false;
    const targetKey = desktopMediaSessionAudioKey(target);
    return sessions.some((session) => session.id !== target.id
      && session.status === "playing"
      && session.volumeAvailable
      && !session.muted
      && Number(session.volume) > .18
      && desktopMediaSessionAudioKey(session) !== targetKey);
  }

  function desktopMediaGroupActionsHTML(sessions) {
    if (sessions.length < 2) return "";
    const playing = sessions.filter((session) => session.status === "playing").length;
    const restoreCount = Number(state.data?.mediaGroup?.restoreCount) || 0;
    const audioRestoreCount = Number(state.data?.mediaGroup?.audioRestoreCount) || 0;
    const restore = restoreCount > 0
      ? `<button data-desktop-action-type="media_group" data-desktop-action="resume_paused">恢复 ${restoreCount} 个</button>`
      : "";
    const restoreAudio = audioRestoreCount > 0
      ? `<button data-desktop-action-type="media_group" data-desktop-action="restore_ducked">恢复音量 ${audioRestoreCount}</button>`
      : "";
    return `<div class="desktop-media-group-actions" aria-label="多来源播放控制"><button data-desktop-action-type="media_group" data-desktop-action="pause_all" ${playing ? "" : "disabled"}>全部暂停</button>${restore}${restoreAudio}</div>`;
  }

  async function request(path, options = {}) {
    const headers = new Headers(options.headers || {});
    headers.set("X-CAATV-Client", "desktop");
    if (options.body) headers.set("Content-Type", "application/json");
    const response = await fetch(path, { ...options, headers, cache: "no-store" });
    const type = response.headers.get("content-type") || "";
    const body = type.includes("application/json") ? await response.json() : await response.text();
    if (!response.ok) throw new Error(body?.error || body || `请求失败 (${response.status})`);
    return body;
  }

  function toast(message) {
    const node = $("#desktopToast");
    node.textContent = message;
    node.classList.remove("hidden");
    clearTimeout(toast.timer);
    toast.timer = setTimeout(() => node.classList.add("hidden"), 2300);
  }

  function finishDesktopPowerConfirmation(confirmed) {
    clearTimeout(desktopPowerConfirmTimer);
    desktopPowerConfirmTimer = 0;
    const button = $("#desktopPowerConfirmHold");
    const fill = $("#desktopPowerConfirmFill");
    button?.classList.remove("is-holding");
    if (fill) { fill.style.transition = "none"; fill.style.transform = "scaleX(0)"; }
    const resolve = desktopPowerConfirmResolve;
    desktopPowerConfirmResolve = null;
    const dialog = $("#desktopPowerConfirmDialog");
    if (dialog?.open) dialog.close();
    resolve?.(confirmed);
  }

  function cancelDesktopPowerConfirmationHold() {
    if (!desktopPowerConfirmTimer) return;
    clearTimeout(desktopPowerConfirmTimer);
    desktopPowerConfirmTimer = 0;
    $("#desktopPowerConfirmHold")?.classList.remove("is-holding");
    const fill = $("#desktopPowerConfirmFill");
    if (fill) { fill.style.transition = "transform .14s ease-out"; fill.style.transform = "scaleX(0)"; }
  }

  function startDesktopPowerConfirmationHold(event) {
    if (event.type === "keydown" && !["Enter", " "].includes(event.key)) return;
    if (event.type === "keydown" && event.repeat) return;
    event.preventDefault();
    if (desktopPowerConfirmTimer) return;
    const button = $("#desktopPowerConfirmHold");
    const fill = $("#desktopPowerConfirmFill");
    if (!button || !fill) return;
    if (event.pointerId !== undefined) {
      try { button.setPointerCapture(event.pointerId); } catch { /* Pointer capture is optional. */ }
    }
    button.classList.add("is-holding");
    fill.style.transition = "none";
    fill.style.transform = "scaleX(0)";
    requestAnimationFrame(() => { fill.style.transition = "transform 1.2s linear"; fill.style.transform = "scaleX(1)"; });
    desktopPowerConfirmTimer = window.setTimeout(() => finishDesktopPowerConfirmation(true), 1200);
  }

  function confirmDesktopPowerAction(title, message) {
    if (desktopPowerConfirmResolve) finishDesktopPowerConfirmation(false);
    $("#desktopPowerConfirmTitle").textContent = title;
    $("#desktopPowerConfirmMessage").textContent = message;
    return new Promise((resolve) => {
      desktopPowerConfirmResolve = resolve;
      $("#desktopPowerConfirmDialog").showModal();
      $("#desktopPowerConfirmCancel").focus({ preventScroll: true });
    });
  }

  function setupDesktopPowerConfirmation() {
    const dialog = $("#desktopPowerConfirmDialog");
    const button = $("#desktopPowerConfirmHold");
    if (!dialog || !button) return;
    button.addEventListener("pointerdown", startDesktopPowerConfirmationHold);
    button.addEventListener("pointerup", cancelDesktopPowerConfirmationHold);
    button.addEventListener("pointercancel", cancelDesktopPowerConfirmationHold);
    button.addEventListener("lostpointercapture", cancelDesktopPowerConfirmationHold);
    button.addEventListener("keydown", startDesktopPowerConfirmationHold);
    button.addEventListener("keyup", cancelDesktopPowerConfirmationHold);
    button.addEventListener("click", (event) => event.preventDefault());
    $("#desktopPowerConfirmCancel").addEventListener("click", () => finishDesktopPowerConfirmation(false));
    dialog.addEventListener("cancel", (event) => { event.preventDefault(); finishDesktopPowerConfirmation(false); });
    dialog.addEventListener("close", () => {
      if (desktopPowerConfirmResolve) finishDesktopPowerConfirmation(false);
    });
  }

  async function refresh({ quiet = false } = {}) {
    const sequence = ++state.refreshSeq;
    try {
      const data = await request("/api/host");
      if (sequence !== state.refreshSeq) return;
      observeDesktopQueueRevision(data.castQueue);
      state.data = data;
      observeDesktopCastRecovery(data.cast);
      state.online = true;
      const playback = desktopMiniPlaybackModel();
      if (!state.initialViewResolved) {
        state.initialViewResolved = true;
        state.view = playback ? "playing" : "receive";
      } else if (state.view === "playing" && !playback) {
        state.view = "receive";
      }
      renderChrome();
      render();
      syncOpenDesktopQueueManager(data.castQueue);
      syncOpenDesktopQueueBatchManager(data.castQueue);
	  syncOpenDesktopQueuePlaybackMode(data.castQueue);
    } catch (error) {
      if (sequence !== state.refreshSeq) return;
      state.online = false;
      renderChrome();
      if (!quiet) toast(error.message);
    }
  }

  function observeDesktopQueueRevision(queue = {}) {
    const revision = Number(queue.revision) || 0;
    if (!state.queueRevisionReady) {
      state.queueRevisionReady = true;
      state.queueRevisionSeen = revision;
      return;
    }
    if (revision < state.queueRevisionSeen) {
      state.queueRevisionSeen = revision;
      clearDesktopQueueNotice();
      return;
    }
    if (revision === state.queueRevisionSeen) return;
    state.queueRevisionSeen = revision;
    const change = queue.lastChange;
    const actor = String(change?.actor || "").trim();
    if (!change || !actor || actor === "桌面端") {
      clearDesktopQueueNotice();
      return;
    }
    state.queueNotice = { revision, actor };
    clearTimeout(state.queueNoticeTimer);
    const message = [actor, change.action || "更新了队列", change.itemTitle || ""].filter(Boolean).join(" · ");
    const live = $("#desktopQueueSyncStatus");
    if (live) live.textContent = message;
    state.queueNoticeTimer = setTimeout(() => {
      if (state.queueNotice?.revision !== revision) return;
      clearDesktopQueueNotice();
      state.renderKey = "";
      render();
    }, 12000);
  }

  function clearDesktopQueueNotice() {
    clearTimeout(state.queueNoticeTimer);
    state.queueNoticeTimer = 0;
    state.queueNotice = null;
    const live = $("#desktopQueueSyncStatus");
    if (live) live.textContent = "";
  }

  function desktopQueueExternalNotice(queue = {}) {
    return state.queueNotice?.revision === (Number(queue.revision) || 0) ? state.queueNotice : null;
  }

  function setView(view) {
    if (view === "playing" && !desktopMiniPlaybackModel()) view = "receive";
    state.initialViewResolved = true;
    state.view = view;
    state.renderKey = "";
    renderChrome();
    render();
  }

  function renderChrome() {
    const meta = {
      receive: ["投屏接收", "接收"],
      playing: ["播放状态", "正在播放"],
      library: ["内容管理", "媒体库"],
      devices: ["连接管理", "设备"],
      settings: ["接收器选项", "设置"],
    }[state.view] || ["投屏接收", "接收"];
    $("#viewOverline").textContent = meta[0];
    $("#viewTitle").textContent = meta[1];
    $$("[data-view]", $("#desktopNav")).forEach((button) => {
      const active = button.dataset.view === state.view;
      button.classList.toggle("active", active);
      if (active) button.setAttribute("aria-current", "page");
      else button.removeAttribute("aria-current");
    });
    $("#nowPlayingNav").classList.toggle("hidden", !desktopMiniPlaybackModel());
    $("#serviceDot").classList.toggle("offline", !state.online);
    $("#serviceLabel").textContent = state.online ? "服务运行中" : "服务已断开";
    const protocols = state.data?.castCompatibility;
    $("#serviceMeta").textContent = state.online
      ? `DLNA ${protocols?.ssdpAvailable ? "✓" : "—"} · FCast ${protocols?.fcastAvailable ? "✓" : "—"}`
      : "正在重新连接";
    const controller = state.data?.activeController;
    const devices = (state.data?.pairedDevices || []).filter((item) => item.active);
    $("#controllerPill").textContent = controller || (devices.length ? `${devices.length} 台手机在线` : "暂无手机在线");
    renderDesktopMiniPlayer();
    renderDesktopPlaybackTimerControl();
  }

  function render() {
    const root = $("#desktopContent");
    if (!state.data) return;
    if (state.applicationActionPending && state.view === "receive") return;
    const renderKey = JSON.stringify([
      state.view,
      state.view === "playing" ? [state.data.cast, state.data.currentPlayback, state.data.foregroundWindow, state.data.browserSources, state.data.browserSource, state.data.mediaSessions, state.data.mediaGroup, state.data.audioRouting, state.data.playbackRules, state.data.automaticActions, state.data.displays] : null,
      state.data.castQueue,
      state.view === "library" ? [state.data.castHistory, state.data.castFavorites] : null,
      state.view === "devices" ? [state.data.pairCode, state.data.pairedDevices] : null,
      state.view === "receive" ? [state.data.pairCode, state.data.tvProfiles, state.data.launchers, state.data.foregroundWindow, state.data.currentPlayback, state.data.mediaSessions, state.data.mediaGroup, state.data.audioRouting, state.data.runningApplications, state.data.applicationError, state.data.browserSources, state.data.browserSource, state.data.playbackRules, state.data.automaticActions, state.data.displays] : null,
      state.view === "settings" ? [state.data.castCompatibility, state.data.discovery, state.data.scheduledShutdown] : null,
    ]);
    if (renderKey === state.renderKey) return;
    const currentManager = $("[data-desktop-application-manager]", root);
    if (currentManager) state.applicationManagerOpen = currentManager.open;
    const preserveApplicationViewport = state.view === "receive" && Boolean(currentManager);
    const activeApplicationButton = preserveApplicationViewport ? document.activeElement?.closest?.("[data-desktop-application-action]") : null;
    const focusState = activeApplicationButton ? {
      processId: activeApplicationButton.dataset.processId || "",
      action: activeApplicationButton.dataset.desktopApplicationAction || "",
    } : null;
    const scrollX = preserveApplicationViewport ? window.scrollX : 0;
    const scrollY = preserveApplicationViewport ? window.scrollY : 0;
    state.renderKey = renderKey;
    if (state.view === "playing") root.innerHTML = playingHTML();
    else if (state.view === "library") root.innerHTML = libraryHTML();
    else if (state.view === "devices") root.innerHTML = devicesHTML();
    else if (state.view === "settings") root.innerHTML = settingsHTML();
    else root.innerHTML = receiveHTML();
    const nextManager = $("[data-desktop-application-manager]", root);
    if (nextManager) nextManager.open = state.applicationManagerOpen;
    if (focusState) {
      const target = $$('[data-desktop-application-action]', root).find((button) => button.dataset.processId === focusState.processId && button.dataset.desktopApplicationAction === focusState.action);
      target?.focus({ preventScroll: true });
    }
    if (preserveApplicationViewport) window.scrollTo(scrollX, scrollY);
  }

  function receiveHTML() {
    const data = state.data;
    const profiles = data.tvProfiles || [];
    const launchers = data.launchers || [];
    return `
      <article class="receiver-hero">
        <div><p class="eyebrow">接收器已就绪</p><h2>随时可以投到这台电脑。</h2><p class="hero-sub">在 Bilibili、抖音或支持 DLNA 的应用中选择「${escapeHTML(data.deviceName)}」，也可以用手机 CAATV 直接发送链接。</p></div>
        <div class="hero-footer">
          <div class="pair-code"><small>新手机配对码</small><strong>${escapeHTML(data.pairCode || "------")}</strong></div>
          <div class="hero-buttons"><button class="primary" data-view-action="devices">连接手机</button><a class="secondary link-button" href="/remote">打开手机端</a></div>
        </div>
      </article>
      ${foregroundVideoHTML()}
      ${browserSourcesHTML()}
      ${mediaSessionsHTML()}
      ${audioRoutingHTML()}
      ${applicationsHTML()}
      ${profiles.length ? `<section class="section"><div class="section-heading"><div><h2>电视模式</h2><p>一键启动并进入全屏</p></div></div><div class="cards">${profiles.slice(0, 6).map((item) => `<button class="card" data-host-action="tv" data-target-id="${escapeHTML(item.id)}"><span class="card-icon">▶</span><h3>${escapeHTML(item.name)}</h3><p>全屏启动</p></button>`).join("")}</div></section>` : ""}
      ${!profiles.length && launchers.length ? `<section class="section"><div class="section-heading"><div><h2>快速打开</h2><p>从电脑继续</p></div></div><div class="cards">${launchers.slice(0, 5).map((item) => `<button class="card" data-host-action="launcher" data-target-id="${escapeHTML(item.id)}"><span class="card-icon">↗</span><h3>${escapeHTML(item.name)}</h3><p>${escapeHTML(item.description || item.category || "启动器")}</p></button>`).join("")}</div></section>` : ""}`;
  }

  function foregroundVideoHTML() {
    const video = foregroundVideoInfo();
    if (!video) return "";
    const foregroundPlayer = browserPlayerForForegroundVideo();
    const playerPosition = Number(foregroundPlayer?.player?.positionSeconds) || 0;
    const playerDuration = Number(foregroundPlayer?.player?.durationSeconds) || 0;
    const playerTarget = escapeHTML(foregroundPlayer?.source?.pageId || "");
    const preciseBack = foregroundPlayer ? `${desktopHoldSeekAttributes("video", -1, playerPosition, playerDuration, foregroundPlayer.source.pageId)} data-desktop-target-id="${playerTarget}"` : "";
    const preciseForward = foregroundPlayer ? `${desktopHoldSeekAttributes("video", 1, playerPosition, playerDuration, foregroundPlayer.source.pageId)} data-desktop-target-id="${playerTarget}"` : "";
    const common = `
      <button data-desktop-action-type="video" data-desktop-action="video_seek_back" ${preciseBack}>快退 10 秒</button>
      <button class="primary-video-action" data-desktop-action-type="video" data-desktop-action="space">播放 / 暂停</button>
      <button data-desktop-action-type="video" data-desktop-action="video_seek_forward" ${preciseForward}>快进 10 秒</button>
      <button data-desktop-action-type="video" data-desktop-action="video_player_fullscreen">播放器全屏</button>`;
    const thirtySecond = foregroundPlayer ? `
      <button data-desktop-action-type="video" data-desktop-action="video_seek" data-desktop-target-id="${playerTarget}" data-desktop-value="${Math.max(0, playerPosition - 30)}">快退 30 秒</button>
      <button data-desktop-action-type="video" data-desktop-action="video_seek" data-desktop-target-id="${playerTarget}" data-desktop-value="${playerDuration ? Math.min(playerDuration, playerPosition + 30) : playerPosition + 30}">快进 30 秒</button>` : `
      <button data-desktop-action-type="video" data-desktop-action="video_seek_back_30">快退 30 秒</button>
      <button data-desktop-action-type="video" data-desktop-action="video_seek_forward_30">快进 30 秒</button>`;
    const bilibili = video.bilibili ? `
      <button data-desktop-action-type="video" data-desktop-action="video_danmaku_toggle">弹幕</button>
      <button data-desktop-action-type="video" data-desktop-action="video_prev_episode">上一集</button>
      <button data-desktop-action-type="video" data-desktop-action="video_next_episode">下一集</button>
      <button data-desktop-action-type="video" data-desktop-action="video_web_fullscreen">网页全屏</button>` : "";
    const currentDisplayID = state.data?.currentPlayback?.window?.displayId || state.data?.foregroundWindow?.displayId || "";
    const destinations = (state.data?.displays || []).filter((display) => display.id !== currentDisplayID).map((display) => {
      return `<button class="primary-video-action" data-desktop-action-type="scene" data-desktop-action="present_display" data-desktop-target-id="${escapeHTML(display.id)}">投到 E${escapeHTML(display.index)} 全屏</button>`;
    }).join("");
    return `<section class="section"><div class="section-heading"><div><h2>当前播放</h2><p>${escapeHTML(video.site)} 前台视频</p></div></div><article class="desktop-video-card"><div class="desktop-video-copy"><strong>${escapeHTML(video.title)}</strong><span>${foregroundPlayer ? "浏览器助手精确控制" : "由当前前台窗口控制"}</span></div><div class="desktop-video-actions">${common}${thirtySecond}${bilibili}${destinations}</div>${desktopBrowserEpisodesHTML(foregroundPlayer?.source)}${desktopBrowserChaptersHTML(foregroundPlayer?.source)}${desktopPlaybackSettingsHTML()}</article></section>`;
  }

  function mediaSessionsHTML() {
    const sessions = state.data?.mediaSessions || [];
    if (!sessions.length || (sessions.length === 1 && foregroundVideoInfo())) return "";
    return `<section class="section"><div class="section-heading media-section-heading"><div><h2>系统媒体</h2><p>${sessions.length} 个播放来源</p></div>${desktopMediaGroupActionsHTML(sessions)}</div><div class="desktop-session-list">${sessions.map((session) => {
      const playing = session.status === "playing";
      const canToggle = playing ? session.canPause : session.canPlay;
      const meta = [session.artist, mediaSessionLabel(session), Number(session.durationSeconds) > 0 ? `${time(session.positionSeconds)} / ${time(session.durationSeconds)}` : ""].filter(Boolean).join(" · ");
      const timeline = desktopMediaSessionTimelineHTML(session);
      const volume = session.volumeAvailable ? desktopSourceVolumeHTML("media_session", session.id, session.volume, session.muted, `${mediaSessionLabel(session)} 应用音量`) : "";
      const focusUseful = !playing || sessions.some((candidate) => candidate.id !== session.id && candidate.status === "playing");
      const audioFocused = state.data?.mediaGroup?.audioFocusTargetId === session.id && Number(state.data?.mediaGroup?.audioRestoreCount) > 0;
      const duckUseful = desktopCanDuckOtherMedia(sessions, session);
      const duckLabel = audioFocused && !duckUseful ? "声音已突出" : "压低其他";
      const position = Math.max(0, Number(session.positionSeconds) || 0);
      const duration = Math.max(0, Number(session.durationSeconds) || 0);
      const seekable = Boolean(session.canSeek) && duration > 0;
      const seekActions = `<button data-desktop-action-type="media_session" data-desktop-action="set_position" data-desktop-target-id="${escapeHTML(session.id)}" data-desktop-value="${Math.max(0, position - 30)}" ${seekable ? "" : "disabled"}>快退 30s</button><button data-desktop-action-type="media_session" data-desktop-action="seek_back" data-desktop-target-id="${escapeHTML(session.id)}" ${desktopHoldSeekAttributes("media_session", -1, position, duration, session.id)} ${seekable ? "" : "disabled"}>快退 10s</button><button data-desktop-action-type="media_session" data-desktop-action="seek_forward" data-desktop-target-id="${escapeHTML(session.id)}" ${desktopHoldSeekAttributes("media_session", 1, position, duration, session.id)} ${seekable ? "" : "disabled"}>快进 10s</button><button data-desktop-action-type="media_session" data-desktop-action="set_position" data-desktop-target-id="${escapeHTML(session.id)}" data-desktop-value="${Math.min(duration, position + 30)}" ${seekable ? "" : "disabled"}>快进 30s</button>`;
      return `<article class="desktop-session-row ${session.active ? "active" : ""}"><span class="desktop-session-app">${escapeHTML(mediaSessionLabel(session).slice(0, 1).toUpperCase())}</span><span class="desktop-session-copy"><strong>${escapeHTML(session.title || "系统媒体")}</strong><small>${escapeHTML(meta)}</small></span><span class="desktop-session-actions"><button data-desktop-action-type="media_session" data-desktop-action="previous" data-desktop-target-id="${escapeHTML(session.id)}" ${session.canPrevious ? "" : "disabled"}>上一项</button>${seekActions}<button class="primary-video-action" data-desktop-action-type="media_session" data-desktop-action="play_pause" data-desktop-target-id="${escapeHTML(session.id)}" ${canToggle ? "" : "disabled"}>${playing ? "暂停" : "播放"}</button><button data-desktop-action-type="media_session" data-desktop-action="next" data-desktop-target-id="${escapeHTML(session.id)}" ${session.canNext ? "" : "disabled"}>下一项</button><button data-desktop-action-type="media_group" data-desktop-action="focus_session" data-desktop-target-id="${escapeHTML(session.id)}" ${focusUseful ? "" : "disabled"}>只播此项</button><button data-desktop-action-type="media_group" data-desktop-action="duck_others" data-desktop-target-id="${escapeHTML(session.id)}" aria-pressed="${audioFocused ? "true" : "false"}" ${duckUseful ? "" : "disabled"}>${duckLabel}</button></span>${timeline}${volume}${desktopMediaSessionAudioRouteHTML(session)}</article>`;
    }).join("")}</div></section>`;
  }

  function audioRoutingHTML() {
    const routing = state.data?.audioRouting || {};
    const applications = routing.applications || [];
    if (desktopAudioDevices().length <= 1) return "";
    const content = applications.length ? applications.map((application) => {
      const label = audioApplicationLabel(application);
      const selected = application.routeDeviceId || "";
      return `<article class="desktop-audio-route-row"><span class="desktop-session-app">${escapeHTML(label.slice(0, 1).toUpperCase())}</span><span class="desktop-session-copy"><strong>${escapeHTML(label)}</strong><small>当前从 ${escapeHTML(application.deviceName || "系统默认")} 播放 · ${volumePercent(application.volume)}%${application.muted ? " · 静音" : ""}</small></span><label><span>声音去向</span><select data-desktop-audio-route data-process-id="${Number(application.processId) || 0}" data-current-device-id="${escapeHTML(selected)}">${desktopAudioOptionsHTML(selected)}</select></label></article>`;
    }).join("") : `<div class="empty">打开一个正在播放声音的应用后，可在这里选择它的扬声器。</div>`;
    return `<section class="section"><div class="section-heading"><div><h2>应用声音</h2><p>${escapeHTML(routing.status || "给不同应用分配不同扬声器")}</p></div></div><div class="desktop-session-list">${content}</div></section>`;
  }

  function applicationsHTML() {
    const applications = state.data?.runningApplications || [];
    const error = state.data?.applicationError || "";
    if (!applications.length && !error) return "";
    const content = applications.length ? applications.map((application) => {
      const process = String(application.processName || "应用");
      const title = String(application.title || process);
      const meta = application.protectedReason || `${process} · PID ${Number(application.processId) || 0}${Number(application.windowCount) > 1 ? ` · ${Number(application.windowCount)} 个窗口` : ""}`;
      const actions = application.protected
        ? `<span class="desktop-task-protected">已保护</span>`
        : `<span class="desktop-task-actions"><button data-desktop-application-action="close" data-process-id="${Number(application.processId) || 0}" data-process-name="${escapeHTML(process)}" data-application-title="${escapeHTML(title)}">关闭</button><button class="force" data-desktop-application-action="force_kill" data-process-id="${Number(application.processId) || 0}" data-process-name="${escapeHTML(process)}" data-application-title="${escapeHTML(title)}">强制结束</button></span>`;
      return `<article class="desktop-task-row ${application.protected ? "protected" : ""}"><span class="desktop-session-app">${escapeHTML(title.slice(0, 1).toUpperCase())}</span><span class="desktop-session-copy"><strong>${escapeHTML(title)}</strong><small>${escapeHTML(meta)}</small></span>${actions}</article>`;
    }).join("") : `<div class="empty">${escapeHTML(error || "当前没有可管理的窗口应用")}</div>`;
    return `<section class="section"><details class="desktop-task-manager" data-desktop-application-manager><summary><span><strong>应用管理</strong><small>关闭无响应或暂时不用的电脑应用</small></span><em>${escapeHTML(error || `${applications.length} 个 · 自动更新`)}</em></summary><div class="desktop-task-manager-body"><div class="desktop-task-list">${content}</div><p class="desktop-task-warning">强制结束可能丢失未保存内容，仅在普通关闭无响应时使用。</p></div></details></section>`;
  }

  async function controlDesktopApplication(button) {
    const action = button.dataset.desktopApplicationAction;
    const title = button.dataset.applicationTitle || button.dataset.processName || "这个应用";
    const force = action === "force_kill";
    const message = force
      ? `强制结束“${title}”？\n\n未保存内容会丢失，仅在普通关闭无响应时使用。`
      : `确认关闭“${title}”？\n\n应用仍可询问是否保存未保存内容。`;
    if (!window.confirm(message)) return;
    const controls = button.closest(".desktop-task-row")?.querySelectorAll("button") || [button];
    state.applicationActionPending = true;
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({
        type: "application",
        action,
        targetId: button.dataset.processId || "",
        text: button.dataset.processName || "",
        confirm: true,
      }) });
      toast(force ? "应用已强制结束" : "已请求应用正常关闭");
      await new Promise((resolve) => window.setTimeout(resolve, 900));
      state.applicationActionPending = false;
      state.renderKey = "";
      button.blur();
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      state.applicationActionPending = false;
      button.removeAttribute("aria-busy");
      controls.forEach((control) => { if (control.isConnected) control.disabled = false; });
    }
  }

  function browserSourcesHTML() {
    const sources = freshBrowserSources();
    if (!sources.length || (sources.length === 1 && foregroundVideoInfo())) return "";
    return `<section class="section"><div class="section-heading"><div><h2>网页播放</h2><p>${sources.length} 个已连接标签</p></div></div><div class="desktop-session-list">${sources.map((source) => {
      const playing = source.player?.status === "playing";
      const rate = Math.max(.25, Math.min(4, Number(source.player?.playbackRate) || 1));
      const meta = [browserSourceSite(source), `${Number(rate.toFixed(2))}×`, source.player?.captionsAvailable ? `字幕${source.player.captionsEnabled ? "开" : "关"}` : "", source.player?.qualityLabel || ""].filter(Boolean).join(" · ");
      const target = escapeHTML(source.pageId);
      const position = Number(source.player?.positionSeconds) || 0;
      const duration = Number(source.player?.durationSeconds) || 0;
      const rule = playbackRuleForSource(source);
      const volume = desktopSourceVolumeHTML("browser", source.pageId, source.player?.volume, source.player?.muted, `${browserSourceSite(source)} 网页音量`);
      const sessionHint = source.playbackRuleOverridden && rule ? "本次手动" : desktopRecentAutomaticActionHint(source);
      return `<article class="desktop-session-row browser-source-row ${playing ? "active" : ""}"><span class="desktop-session-app">${escapeHTML(browserSourceSite(source).slice(0, 1).toUpperCase())}</span><span class="desktop-session-copy"><strong>${escapeHTML(source.title || hostFromURL(source.url))}</strong><small>${escapeHTML(meta)}</small></span><span class="desktop-session-actions"><button data-desktop-action-type="video" data-desktop-action="video_prev_episode" data-desktop-target-id="${target}">上一项</button><button data-desktop-action-type="video" data-desktop-action="video_seek" data-desktop-value="${Math.max(0, position - 30)}" data-desktop-target-id="${target}">快退 30s</button><button data-desktop-action-type="video" data-desktop-action="video_seek_back" data-desktop-target-id="${target}" ${desktopHoldSeekAttributes("video", -1, position, duration, source.pageId)}>快退 10s</button><button class="primary-video-action" data-desktop-action-type="video" data-desktop-action="space" data-desktop-target-id="${target}">${playing ? "暂停" : "播放"}</button><button data-desktop-action-type="video" data-desktop-action="video_seek_forward" data-desktop-target-id="${target}" ${desktopHoldSeekAttributes("video", 1, position, duration, source.pageId)}>快进 10s</button><button data-desktop-action-type="video" data-desktop-action="video_seek" data-desktop-value="${duration ? Math.min(duration, position + 30) : position + 30}" data-desktop-target-id="${target}">快进 30s</button><button data-desktop-action-type="video" data-desktop-action="video_next_episode" data-desktop-target-id="${target}">下一项</button><button data-desktop-action-type="video" data-desktop-action="video_helper_fullscreen" data-desktop-target-id="${target}">播放器全屏</button></span>${desktopBrowserCommandResultHTML(source)}${desktopBrowserEpisodesHTML(source)}${desktopBrowserChaptersHTML(source)}${volume}<details class="desktop-source-rule"><summary>本站默认${sessionHint ? ` · ${escapeHTML(sessionHint)}` : (rule ? " · 已启用" : "")}</summary>${desktopPlaybackRuleSessionHTML(source)}${desktopPlaybackAutomaticActionsHTML(source)}${desktopPlaybackRuleEditorHTML(source)}</details></article>`;
    }).join("")}</div></section>`;
  }

  function playingHTML() {
    const cast = state.data.cast || {};
    if (!cast.active) {
      const model = desktopMiniPlaybackModel();
      const content = model?.kind === "video"
        ? foregroundVideoHTML()
        : model?.kind === "browser"
          ? browserSourcesHTML()
          : model?.kind === "media"
            ? mediaSessionsHTML()
            : "";
      const replay = desktopQuickReplayHTML("", 4, true);
      return `${content || '<div class="empty">当前没有可控制的播放内容</div>'}${replay}`;
    }
    const queue = state.data.castQueue?.items || [];
    const position = Number(cast.positionSeconds) || 0;
    const duration = Number(cast.durationSeconds) || 0;
    const progress = duration ? Math.min(100, position / duration * 100) : 0;
    const paused = cast.status === "paused";
    const recoveryBusy = ["refreshing_source", "retrying"].includes(cast?.recovery?.state);
    const failed = cast.status === "error" || recoveryBusy;
    const audioSelector = desktopCastAudioSelectorHTML(cast);
	const qualitySelector = desktopCastQualitySelectorHTML(cast);
    return `
      <div class="playing-layout">
        <article class="now-card">
          <div class="playing-source"><span></span>电脑播放器 · ${escapeHTML(cast.backend || cast.mode || "CAATV")}</div>
          <h2>${escapeHTML(cast.title || "未命名内容")}</h2>
		  <div class="playing-meta">${escapeHTML([cast.source || hostFromURL(cast.url), cast.qualityLabel || "", cast.receiverDisplayName || "主显示器", statusLabel(cast.status)].filter(Boolean).join(" · "))}</div>
          ${desktopCastRecoveryHTML(cast, queue)}
		  ${qualitySelector}
          ${audioSelector}
          ${duration ? `<label class="desktop-cast-timeline"><span><output data-desktop-cast-position-output>${time(position)} / ${time(duration)}</output><em>拖动快进</em></span><input type="range" min="0" max="${Math.floor(duration)}" step="1" value="${Math.floor(position)}" data-desktop-cast-position data-current-position="${Math.floor(position)}" aria-label="电脑播放器进度"></label>` : `<div class="progress"><span style="width:${progress}%"></span></div><div class="time-row"><span>${time(position)}</span><span>直播 / 未知</span></div>`}
          <div class="transport">
            <button class="media-control" data-cast-control="previous" title="上一集" aria-label="上一集">↶</button>
            <button class="media-control" data-cast-control="seek_back" ${desktopHoldSeekAttributes("cast", -1, position, duration)} title="快退 10 秒">−10</button>
            <button class="media-control main" data-cast-control="${paused ? "resume" : "pause"}" aria-label="${recoveryBusy ? "正在恢复播放" : failed ? "播放失败，请先重试" : paused ? "播放" : "暂停"}" ${failed ? "disabled aria-busy=\"true\"" : ""}>${paused || failed ? "▶" : "Ⅱ"}</button>
            <button class="media-control" data-cast-control="seek_forward" ${desktopHoldSeekAttributes("cast", 1, position, duration)} title="快进 10 秒">+10</button>
            <button class="media-control" data-cast-control="queue_next" title="下一集" aria-label="下一集">→</button>
          </div>
		  <div class="desktop-native-actions" aria-label="电脑播放器选项"><button data-cast-control="previous">上一集</button><button data-cast-control="queue_next">下一集</button><button data-cast-control="seek" data-cast-value="${Math.max(0, position - 30)}">快退 30s</button><button data-cast-control="seek" data-cast-value="${duration ? Math.min(duration, position + 30) : position + 30}">快进 30s</button><button data-cast-control="set_speed" data-cast-value="1">1×</button><button data-cast-control="set_speed" data-cast-value="1.5">1.5×</button><button type="button" data-desktop-playback-mode-open aria-haspopup="dialog" aria-controls="desktopQueuePlaybackModeDialog">${escapeHTML(desktopQueuePlaybackModeLabel())}</button><button class="primary-native-action" data-cast-control="fullscreen">播放器全屏</button></div>
        </article>
        <aside class="side-stack">
          <section class="side-panel"><h3>播放选项</h3><div class="side-actions"><button data-cast-control="volume_down">音量 −</button><button data-cast-control="volume_up">音量 +</button><button data-cast-control="mute">静音</button><button data-cast-control="fullscreen">全屏</button><button data-cast-control="stop">停止</button><button data-save-favorite="1">收藏</button></div></section>
          ${desktopQuickReplayHTML(cast.url, 3)}
          <section class="side-panel"><div class="side-panel-heading"><h3>接下来</h3>${queue.length ? `<button class="queue-clear" type="button" data-desktop-queue-action="clear">清空队列</button>` : ""}</div>${desktopQueueChangeHTML()}${queue.length ? `<div class="list">${queue.slice(0,5).map((item, index) => rowHTML(item, index, "queue", queue.length)).join("")}</div>` : `<div class="empty">待播队列为空</div>`}</section>
        </aside>
      </div>`;
  }

  function statusLabel(status) {
    return ({ playing: "播放中", paused: "已暂停", loading: "正在加载", loaded: "已加载", error: "播放失败" })[status] || "已连接";
  }

  function desktopCastQualitySelectorHTML(cast = {}) {
	const options = Array.isArray(cast.qualityOptions) ? cast.qualityOptions : [];
	const current = Number(cast.qualityCode) || 0;
	if (!current || !options.length) return "";
	const optionHTML = options.map((option) => {
	  const code = Number(option.code) || 0;
	  return `<option value="${code}" ${code === current ? "selected" : ""}>${escapeHTML(option.label || `画质 ${code}`)}</option>`;
	}).join("");
	return `<label class="desktop-cast-output desktop-cast-quality"><span><strong>清晰度</strong><small>当前实际 ${escapeHTML(cast.qualityLabel || `画质 ${current}`)}</small></span><select data-desktop-cast-quality data-current-quality="${current}" aria-label="Bilibili 投屏清晰度" ${options.length < 2 ? "disabled" : ""}>${optionHTML}</select></label>`;
  }

  function desktopCastRecoveryModel(cast = state.data?.cast || {}, queue = state.data?.castQueue?.items || []) {
    const recovery = cast?.recovery || null;
    if (!recovery && cast?.status !== "error" && !cast?.error) return null;
    const stateName = recovery?.state || "failed";
    const attempt = Number(recovery?.attempt) || 0;
    const maxAttempts = Number(recovery?.maxAttempts) || 2;
    const refreshLabel = String(recovery?.sourceRefreshLabel || "").trim();
    const busy = ["refreshing_source", "retrying"].includes(stateName);
    const seconds = recovery?.nextAt
      ? Math.max(1, Math.ceil((new Date(recovery.nextAt).getTime() - Date.now()) / 1000))
      : 0;
    let message = recovery?.message || "播放失败，可重试当前内容";
    if (stateName === "waiting_retry" && seconds) message = refreshLabel
      ? `${refreshLabel} 地址可更新，${seconds} 秒后换新并重试（${attempt}/${maxAttempts}）`
      : `播放失败，${seconds} 秒后自动重试（${attempt}/${maxAttempts}）`;
    if (stateName === "waiting_skip" && seconds) message = `自动恢复仍失败，${seconds} 秒后播放下一条`;
    const terminal = ["failed", "cancelled"].includes(stateName);
    const positive = ["recovered", "skipped"].includes(stateName);
    return {
      state: stateName,
      message,
      reason: [recovery?.reason || cast?.error || "", recovery?.advice || ""].filter(Boolean).join(" · "),
      actor: recovery?.actor || "电脑播放器",
      canRetry: Boolean(!busy && (recovery?.canRetry || terminal || cast?.status === "error")),
      canSkip: Boolean(!busy && (recovery?.canSkip || ((terminal || cast?.status === "error") && queue.length))),
      canCancel: Boolean(recovery?.canCancel),
      terminal,
      busy,
      positive,
      updatedAt: recovery?.updatedAt || cast?.updatedAt || "",
    };
  }

  function desktopCastRecoveryHTML(cast = {}, queue = []) {
    const info = desktopCastRecoveryModel(cast, queue);
    if (!info) return "";
    const actions = [
      info.canRetry ? '<button type="button" data-cast-control="retry_failed">立即重试</button>' : "",
      info.canSkip ? '<button type="button" data-cast-control="skip_failed">跳过，播放下一条</button>' : "",
      info.canCancel ? '<button type="button" data-cast-control="cancel_recovery">停止自动处理</button>' : "",
    ].filter(Boolean).join("");
    const tone = info.positive ? " is-ok" : info.terminal ? " is-error" : " is-progress";
    const reason = info.reason ? `<em>${escapeHTML(info.reason)}</em>` : "";
    return `<section class="desktop-cast-recovery${tone}" aria-label="播放恢复"><span><small>${escapeHTML(info.actor)}</small><strong>${escapeHTML(info.message)}</strong>${reason}</span>${actions ? `<div>${actions}</div>` : ""}</section>`;
  }

  function observeDesktopCastRecovery(cast = {}) {
    const info = desktopCastRecoveryModel(cast, state.data?.castQueue?.items || []);
    const key = info ? [info.state, info.message, info.reason, info.updatedAt].join("|") : "";
    if (key === state.castRecoveryKey) return;
    state.castRecoveryKey = key;
    const live = $("#desktopCastRecoveryStatus");
    if (!live) return;
    live.setAttribute("role", info?.terminal ? "alert" : "status");
    live.textContent = info ? [info.message, info.reason].filter(Boolean).join("。") : "";
  }

  function rowHTML(item, index, kind, total = 0) {
    const resume = resumePoint(item);
    const source = item.source || hostFromURL(item.url);
    const meta = kind === "queue"
      ? [source, desktopQueueAdderMeta(item, source), resume ? `已看到 ${time(resume)}` : ""].filter(Boolean).join(" · ")
      : desktopLibraryMeta(item, kind);
    const actions = kind === "queue" ? desktopQueueActionsHTML(item, index, total) : desktopLibraryActionsHTML(item, kind, resume);
    return `<article class="list-row"><span>${String(index + 1).padStart(2, "0")}</span><span class="list-copy"><strong>${escapeHTML(item.title || hostFromURL(item.url))}</strong><small>${escapeHTML(meta)}</small></span>${actions}</article>`;
  }

  function desktopQueueAdderMeta(item = {}, source = "") {
    const actor = String(item.addedBy || "").trim();
    return actor && actor !== String(source || "").trim() ? `${actor} 添加` : "";
  }

  function resumePoint(item = {}) {
    const resume = Number(item.resumeSeconds) || 0;
    const duration = Number(item.durationSeconds) || 0;
    return duration >= 60 && resume >= 30 && duration - resume > 30 && resume / duration < .95 ? Math.floor(resume) : 0;
  }

  function desktopQueueActionsHTML(item, index, total) {
    const id = escapeHTML(item.id || "");
    const title = escapeHTML(item.title || hostFromURL(item.url));
    return `<span class="list-actions queue-primary-actions"><button class="list-button primary" data-library-kind="queue" data-item-id="${id}">播放</button><button class="list-button" type="button" data-desktop-queue-menu="${id}" aria-haspopup="dialog" aria-controls="desktopQueueManageDialog" aria-label="管理 ${title}">管理</button></span>`;
  }

  function desktopQueueChangeHTML() {
    const queue = state.data?.castQueue || {};
    const change = queue.lastChange;
    if (!change) return "";
    const notice = desktopQueueExternalNotice(queue);
    const title = change.itemTitle ? ` · ${escapeHTML(change.itemTitle)}` : "";
    const undo = change.undoAvailable ? `<button type="button" data-desktop-queue-undo="${Number(change.revision) || Number(queue.revision) || 0}">撤销</button>` : "";
    const label = notice ? `${escapeHTML(notice.actor)} 已更新队列` : "最近队列操作";
    return `<div class="queue-change${notice ? " is-external" : ""}"><span><small>${label}</small><strong>${escapeHTML(change.actor || "电脑")} · ${escapeHTML(change.action || "已更新")}${title}</strong></span>${undo}</div>`;
  }

	function desktopQueuePlaybackModeLabel(queue = state.data?.castQueue || {}) {
	  return queue.playbackModeLabel || ({ repeat_one: "单集循环", repeat_all: "列表循环" })[queue.playbackMode] || "顺序播放";
	}

	function desktopQueuePlaybackModeSummaryHTML() {
	  const queue = state.data?.castQueue || {};
	  const persistence = queue.persisted === false ? "暂未保存" : "重启后保留";
	  const actor = queue.playbackModeActor ? `${escapeHTML(queue.playbackModeActor)} 最近设置 · ${persistence}` : `多设备共享 · ${persistence}`;
	  return `<button class="queue-playback-mode-summary" type="button" data-desktop-playback-mode-open aria-haspopup="dialog" aria-controls="desktopQueuePlaybackModeDialog"><span><small>播放方式 · ${actor}</small><strong>${escapeHTML(desktopQueuePlaybackModeLabel(queue))}</strong></span><em>更改</em></button>`;
	}

	function desktopPlaybackModeOptions() {
	  return [
		["sequence", "顺序播放", "播完后继续队首；队列空时停止"],
		["repeat_one", "单集循环", "当前内容结束后从头播放"],
		["repeat_all", "列表循环", "播完放回队尾，持续循环"],
	  ];
	}

	function openDesktopQueuePlaybackMode() {
	  let dialog = $("#desktopQueuePlaybackModeDialog");
	  if (!dialog) {
		dialog = document.createElement("dialog");
		dialog.id = "desktopQueuePlaybackModeDialog";
		dialog.className = "queue-dialog desktop-queue-dialog playback-mode-dialog";
		document.body.append(dialog);
	  }
	  renderDesktopQueuePlaybackModeDialog(dialog, state.data?.castQueue || {});
	  dialog.showModal();
	  dialog.querySelector('[aria-pressed="true"]')?.focus();
	}

	function renderDesktopQueuePlaybackModeDialog(dialog, queue) {
	  const focusedMode = dialog.open ? document.activeElement?.dataset?.desktopPlaybackMode : "";
	  const activeMode = queue.playbackMode || "sequence";
	  const options = desktopPlaybackModeOptions().map(([mode, label, hint]) => `<button type="button" data-desktop-playback-mode="${mode}" aria-pressed="${mode === activeMode}"><span><strong>${label}</strong><small>${hint}</small></span><em>${mode === activeMode ? "已选" : ""}</em></button>`).join("");
	  const itemCount = Array.isArray(queue.items) ? queue.items.length : 0;
	  const shuffle = itemCount > 1 ? `<button class="playback-mode-shuffle" type="button" data-desktop-queue-shuffle><span><strong>打乱待播</strong><small>随机重排 ${itemCount} 条，不影响当前播放</small></span><em>可撤销</em></button>` : "";
	  const persistence = queue.persisted === false ? "当前运行可用 · 暂未保存" : "多设备共享 · 重启后保留";
	  dialog.innerHTML = `<div class="queue-sheet playback-mode-sheet" role="document" aria-labelledby="desktopQueuePlaybackModeTitle"><div class="queue-sheet-head"><span><small>${persistence}</small><strong id="desktopQueuePlaybackModeTitle">播放方式</strong></span><button type="button" data-desktop-playback-mode-close aria-label="关闭播放方式">关闭</button></div><div class="playback-mode-options" role="group" aria-labelledby="desktopQueuePlaybackModeTitle">${options}</div>${shuffle}<p class="playback-mode-note">“本集结束后暂停”仍是一次性设置，并优先于这里的循环方式。</p></div>`;
	  if (focusedMode) dialog.querySelector(`[data-desktop-playback-mode="${focusedMode}"]`)?.focus();
	}

	function syncOpenDesktopQueuePlaybackMode(queue) {
	  const dialog = $("#desktopQueuePlaybackModeDialog");
	  if (dialog?.open) renderDesktopQueuePlaybackModeDialog(dialog, queue || {});
	}

	async function setDesktopQueuePlaybackMode(button) {
	  const dialog = button.closest("#desktopQueuePlaybackModeDialog");
	  const controls = $$('button[data-desktop-playback-mode]', dialog);
	  controls.forEach((control) => { control.disabled = true; });
	  try {
		const queue = await request("/api/cast/queue/playback-mode", { method: "POST", body: JSON.stringify({ mode: button.dataset.desktopPlaybackMode }) });
		state.data.castQueue = queue;
		dialog.close();
		render();
		toast(`已设为${desktopQueuePlaybackModeLabel(queue)}`);
	  } catch (error) {
		toast(error.message);
		controls.forEach((control) => { control.disabled = false; });
	  }
	}

	async function shuffleDesktopQueue(button) {
	  const dialog = button.closest("#desktopQueuePlaybackModeDialog");
	  const controls = $$('button[data-desktop-playback-mode], button[data-desktop-queue-shuffle]', dialog);
	  controls.forEach((control) => { control.disabled = true; });
	  button.setAttribute("aria-busy", "true");
	  try {
		const queue = await request("/api/cast/queue/shuffle", { method: "POST" });
		state.data.castQueue = queue;
		dialog.close();
		render();
		toast(`已打乱 ${queue.items?.length || 0} 条待播，可从最近队列操作撤销`);
	  } catch (error) {
		toast(error.message);
		controls.forEach((control) => { control.disabled = false; });
		button.removeAttribute("aria-busy");
	  }
	}

  function desktopLibraryActionsHTML(item, kind, resume) {
    const id = escapeHTML(item.id || "");
    const url = escapeHTML(item.url || "");
    const title = escapeHTML(item.title || hostFromURL(item.url));
    const attrs = `data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}" data-cast-start-time="${resume}"`;
    return `<span class="list-actions library-primary-actions"><button class="list-button primary" ${attrs} aria-label="${resume ? `从 ${time(resume)} 继续播放` : "再次播放"}${title}">${resume ? "继续" : "再播"}</button><button class="list-button" type="button" data-desktop-library-menu="${id}" data-library-kind="${kind}" data-item-url="${url}" aria-haspopup="dialog" aria-controls="desktopLibraryDialog" aria-label="更多播放方式 ${title}">更多</button></span>`;
  }

  function desktopLibraryKey(item = {}) {
    return String(item.url || item.id || "").trim().toLowerCase();
  }

  function desktopLibraryMeta(item = {}, kind = "history") {
    const source = item.source || hostFromURL(item.url);
    const count = Number(item.count) > 1 ? `播放 ${Number(item.count)} 次` : "";
    const resume = resumePoint(item);
    return [kind === "favorite" ? "已收藏" : count, source, resume ? `看到 ${time(resume)}` : ""].filter(Boolean).join(" · ");
  }

  function desktopQuickReplayHTML(excludeURL = "", limit = 3, standalone = false) {
    const excluded = String(excludeURL || "").trim().toLowerCase();
    const seen = new Set();
    const entries = [
      ...(state.data.castFavorites || []).map((item) => ({ item, kind: "favorite" })),
      ...(state.data.castHistory || []).map((item) => ({ item, kind: "history" })),
    ].filter(({ item }) => {
      const key = desktopLibraryKey(item);
      if (!key || key === excluded || seen.has(key)) return false;
      seen.add(key);
      return true;
    }).slice(0, limit);
    if (!entries.length) return "";
    const rows = entries.map(({ item, kind }) => {
      const id = escapeHTML(item.id || "");
      const url = escapeHTML(item.url || "");
      const title = escapeHTML(item.title || hostFromURL(item.url));
      const resume = resumePoint(item);
      return `<article class="desktop-replay-row"><button type="button" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}" data-cast-start-time="${resume}" aria-label="${resume ? `继续播放 ${title}` : `再次播放 ${title}`}"><span class="desktop-replay-play" aria-hidden="true"></span><span><strong>${title}</strong><small>${escapeHTML(desktopLibraryMeta(item, kind))}</small></span></button><button type="button" data-desktop-library-menu="${id}" data-library-kind="${kind}" data-item-url="${url}" aria-haspopup="dialog" aria-controls="desktopLibraryDialog" aria-label="管理 ${title}">更多</button></article>`;
    }).join("");
    const outerClass = standalone ? "section desktop-quick-replay desktop-quick-replay-standalone" : "side-panel desktop-quick-replay";
    const headingClass = standalone ? "section-heading" : "side-panel-heading";
    const heading = standalone ? "h2" : "h3";
    return `<section class="${outerClass}"><div class="${headingClass}"><span><${heading}>快速重播</${heading}><small>从喜欢的内容继续</small></span><button type="button" data-view-action="library">全部</button></div><div class="desktop-replay-list">${rows}</div></section>`;
  }

  function libraryHTML() {
    const queue = state.data.castQueue?.items || [];
    const favorites = state.data.castFavorites || [];
    const history = state.data.castHistory || [];
    return `
	  <section class="section"><div class="section-heading"><div><h2>待播队列</h2><p>投屏结束后自动继续</p></div>${queue.length ? `<span class="queue-header-actions">${queue.length > 1 ? `<button class="queue-batch-open" type="button" data-desktop-queue-batch-open aria-haspopup="dialog" aria-controls="desktopQueueBatchDialog">批量</button>` : ""}<button class="queue-clear" type="button" data-desktop-queue-action="clear">清空队列</button></span>` : ""}</div>${desktopQueuePlaybackModeSummaryHTML()}${desktopQueueChangeHTML()}${queue.length ? `<div class="list">${queue.map((item, i) => rowHTML(item, i, "queue", queue.length)).join("")}</div>` : `<div class="empty">还没有待播内容</div>`}</section>
      <section class="section"><div class="section-heading"><div><h2>收藏</h2><p>随时重新播放</p></div>${favorites.length ? `<button class="queue-clear" type="button" data-desktop-library-clear="favorite">清空收藏</button>` : ""}</div>${favorites.length ? `<div class="list">${favorites.map((item, i) => rowHTML(item, i, "favorite")).join("")}</div>` : `<div class="empty">收藏过的内容会出现在这里</div>`}</section>
      <section class="section"><div class="section-heading"><div><h2>最近播放</h2><p>继续看上次的内容</p></div>${history.length ? `<button class="queue-clear" type="button" data-desktop-library-clear="history">清空记录</button>` : ""}</div>${history.length ? `<div class="list">${history.slice(0,15).map((item, i) => rowHTML(item, i, "history")).join("")}</div>` : `<div class="empty">还没有播放记录</div>`}</section>`;
  }

  function devicesHTML() {
    const data = state.data;
    const devices = data.pairedDevices || [];
    return `
      <div class="qr-layout">
        <article class="device-hero"><div><p class="eyebrow">PAIR A PHONE</p><h2>${escapeHTML(data.pairCode || "------")}</h2><p>手机与电脑连接同一个 Wi-Fi，扫描右侧二维码或打开 ${escapeHTML(data.primaryURL || data.pairURL || "")}。多个已配对手机可以同时控制，不会互相抢占。</p></div><button class="primary" data-refresh-code="1">换一个配对码</button></article>
        <article class="qr-card"><img src="/api/pair/qr.png?t=${Date.now()}" alt="CAATV 手机配对二维码"><strong>用手机相机扫描</strong></article>
      </div>
      <section class="section"><div class="section-heading"><div><h2>已连接设备</h2><p>${devices.length} 台手机已配对</p></div></div>${devices.length ? `<div class="list">${devices.map((item, i) => `<article class="list-row"><span>${item.active ? "●" : String(i+1).padStart(2,"0")}</span><span class="list-copy"><strong>${escapeHTML(item.label)}</strong><small>${item.active ? "当前在线" : "已配对 · 当前离线"}</small></span></article>`).join("")}</div>` : `<div class="empty">扫描二维码连接第一台手机</div>`}</section>`;
  }

  function settingsHTML() {
    const compat = state.data.castCompatibility || {};
    const discovery = state.data.discovery || {};
    return `
      <div class="settings-grid">
        ${desktopPowerSettingsHTML()}
        ${desktopDefaultAudioSettingsHTML()}
        <article class="settings-card"><h3>投屏接收</h3><p>DLNA ${compat.ssdpAvailable ? "已就绪" : "不可用"} · FCast ${compat.fcastAvailable ? `已就绪，端口 ${compat.fcastPort || 46899}` : "不可用"} · 播放内核 ${escapeHTML(compat.mpv?.available ? "mpv" : "HTML5 降级")}</p><a href="/cast">打开接收页</a></article>
        <article class="settings-card"><h3>局域网发现</h3><p>${escapeHTML(discovery.status || "正在检测")}。手机应用应能在同一网络中自动发现这台电脑。</p><button data-refresh-desktop="1">重新检查</button></article>
        <article class="settings-card"><h3>工具与维护</h3><p>管理常用操作、文件和连接。</p><div class="desktop-tool-links"><a href="/host?tool=launchers&from=desktop">启动器</a><a href="/host?tool=tv&from=desktop">电视模式</a><a href="/host?tool=macros&from=desktop">自定义宏</a><a href="/host?tool=files&from=desktop">文件传输</a><a href="/host?tool=browser&from=desktop">投屏助手</a><a href="/host?tool=displays&from=desktop">屏幕与显示</a><a href="/host?tool=wake&from=desktop">局域网唤醒</a><a href="/host?tool=discovery&from=desktop">局域网设备</a><a href="/host?tool=devices&from=desktop">配对设备</a><a href="/host?tool=diagnostics&from=desktop">连接诊断与配置</a><a href="/host?tool=events&from=desktop">最近事件</a><a href="/host?tool=logs&from=desktop">运行日志</a></div></article>
        <article class="settings-card"><h3>手机遥控</h3><p>用手机控制电脑、输入文字或发送视频链接。</p><a href="/remote">打开手机端</a></article>
      </div>`;
  }

  function desktopDefaultAudioSettingsHTML() {
    const devices = desktopAudioDevices();
    const current = devices.find((device) => device.default) || devices[0];
    const error = state.data?.audioRoutingError || "";
    const options = devices.length ? desktopDefaultAudioOptionsHTML(current?.id || "") : '<option value="">没有可用扬声器</option>';
    return `<article class="settings-card desktop-default-audio-card"><h3>系统默认扬声器</h3><p>${escapeHTML(error || "切换 Windows 全局声音去向，所有跟随系统默认的应用都会一起改变。")}</p><label class="desktop-default-audio"><span>当前输出</span><select data-desktop-default-audio-device data-current-device-id="${escapeHTML(current?.id || "")}" ${devices.length ? "" : "disabled"}>${options}</select></label></article>`;
  }

  function desktopScheduledPowerStatus(schedule = state.data?.scheduledShutdown || {}) {
    if (!schedule.active) return "未设置定时任务";
    const label = schedule.label || (schedule.action === "restart" ? "重启" : "关机");
    const at = new Date(schedule.shutdownAt || 0);
    const timeLabel = Number.isFinite(at.getTime()) ? at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : "稍后";
    return `已设置 ${timeLabel} ${label}`;
  }

  function desktopPowerSettingsHTML() {
    const schedule = state.data?.scheduledShutdown || {};
    return `<article class="settings-card settings-card-wide desktop-power-card"><div class="desktop-power-head"><div><h3>电脑与电源</h3><p>${escapeHTML(desktopScheduledPowerStatus(schedule))}</p></div><span>关屏后可在这里重新打开</span></div><div class="desktop-power-actions"><button type="button" class="wake" data-desktop-power="display_on">打开屏幕</button><button type="button" data-desktop-power="display_off">关闭屏幕</button><button type="button" data-desktop-power="lock">锁定</button><button type="button" data-desktop-power="sleep">睡眠</button><button type="button" data-desktop-power="restart">立即重启</button><button type="button" data-desktop-power="shutdown">立即关机</button></div><form class="desktop-power-schedule" data-desktop-power-schedule><label><span>自定义时间</span><span><input type="number" min="1" max="720" step="1" value="30" inputmode="numeric" data-desktop-power-minutes><em>分钟</em></span></label><button type="submit" data-desktop-power-schedule-action="shutdown">定时关机</button><button type="submit" data-desktop-power-schedule-action="restart">定时重启</button>${schedule.active ? '<button type="button" data-desktop-power="shutdown_cancel">取消定时</button>' : ""}</form><small class="desktop-power-note">关机、重启、睡眠与关屏需要持续按住 1.2 秒确认。</small></article>`;
  }

  async function controlDesktopPower(button) {
    const action = button.dataset.desktopPower || "";
    const copy = {
      display_on: ["打开屏幕", "", "已发送亮屏信号"],
      display_off: ["关闭屏幕", "屏幕将关闭；手机和桌面端仍可用“打开屏幕”恢复。", "屏幕已关闭"],
      lock: ["锁定电脑", "", "电脑已锁定"],
      sleep: ["让电脑睡眠", "睡眠后需要由电脑硬件或局域网唤醒能力恢复。", "电脑即将睡眠"],
      restart: ["立即重启", "所有应用将关闭，未保存内容可能丢失。", "电脑即将重启"],
      shutdown: ["立即关机", "所有应用将关闭，未保存内容可能丢失。", "电脑即将关机"],
      shutdown_cancel: ["取消定时", "", "已取消定时任务"],
    }[action];
    if (!copy) return;
    const dangerous = ["display_off", "sleep", "restart", "shutdown"].includes(action);
    if (dangerous && !await confirmDesktopPowerAction(copy[0], copy[1])) return;
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "system", action, confirm: dangerous }) });
      toast(copy[2] || copy[0]);
      if (!["shutdown", "restart", "sleep"].includes(action)) await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function scheduleDesktopPower(form, action) {
    const input = $("[data-desktop-power-minutes]", form);
    const minutes = Math.round(Number(input?.value));
    if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
      toast("请输入 1 到 720 分钟");
      input?.focus();
      return;
    }
    const label = action === "restart" ? "重启" : "关机";
    if (!await confirmDesktopPowerAction(`定时${label}`, `确认 ${minutes} 分钟后自动${label}？`)) return;
    const button = form.querySelector(`[data-desktop-power-schedule-action="${action}"]`);
    button.disabled = true;
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "system", action: `${action}_schedule_${minutes * 60}`, confirm: true }) });
      toast(`已设置 ${minutes} 分钟后${label}`);
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
    }
  }

  async function hostAction(type, targetId) {
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type, targetId }) });
      toast("已在电脑上执行");
    } catch (error) { toast(error.message); }
  }

  async function desktopAction(type, action, targetId = "", value = 0, control = null) {
    if (control) {
      control.disabled = true;
      control.setAttribute("aria-busy", "true");
    }
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({ type, action, targetId, value }) });
      const browserCommand = type === "video" && Boolean(targetId);
      const groupMessage = { pause_all: "已暂停全部播放来源", resume_paused: "已恢复本次暂停的来源", focus_session: "现在只播放所选来源", duck_others: "已压低其他播放应用", restore_ducked: "已恢复应用音量" }[action];
      toast(groupMessage || (browserCommand ? "已发送，等待网页确认" : "已执行"));
      if (type === "media_session" || type === "media_group" || browserCommand) {
        await new Promise((resolve) => window.setTimeout(resolve, 1100));
        await refresh({ quiet: true });
      }
      return true;
    } catch (error) {
      toast(error.message);
      return false;
    } finally {
      if (control) {
        control.disabled = false;
        control.removeAttribute("aria-busy");
      }
    }
  }

  async function selectDesktopBrowserEpisode(button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({
        type: "browser_episode",
        action: "select",
        targetId: button.dataset.desktopTargetId || "",
        text: button.dataset.desktopEpisodeUrl || "",
      }) });
      toast(`正在切换到 ${button.dataset.desktopEpisodeLabel || "所选内容"}`);
      await new Promise((resolve) => window.setTimeout(resolve, 1100));
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function selectDesktopBrowserChapter(button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/host/action", { method: "POST", body: JSON.stringify({
        type: "browser_chapter",
        action: "seek",
        targetId: button.dataset.desktopTargetId || "",
        value: Number(button.dataset.desktopChapterStart) || 0,
      }) });
      toast(`正在跳到 ${button.dataset.desktopChapterLabel || "所选章节"}`);
      await new Promise((resolve) => window.setTimeout(resolve, 1100));
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function saveDesktopPlaybackRule(form) {
    const submit = form.querySelector('[type="submit"]');
    submit.disabled = true;
    try {
      const values = new FormData(form);
      const result = await request("/api/playback/rules", { method: "POST", body: JSON.stringify({
        url: form.dataset.url,
        label: form.dataset.label,
        playbackRate: Number(values.get("playbackRate") || 0),
        captions: values.get("captions") || "keep",
        targetDisplayId: values.get("targetDisplayId") || "",
        autoFullscreen: values.get("autoFullscreen") === "on",
        autoAudioFocus: values.get("autoAudioFocus") === "on",
      }) });
      state.data.playbackRules = result.playbackRules || [];
      state.renderKey = "";
      toast("已保存本站播放习惯");
      render();
    } catch (error) { toast(error.message); }
    finally { submit.disabled = false; }
  }

  async function deleteDesktopPlaybackRule(site) {
    try {
      const result = await request(`/api/playback/rules?site=${encodeURIComponent(site)}`, { method: "DELETE" });
      state.data.playbackRules = result.playbackRules || [];
      state.renderKey = "";
      toast("已清除本站默认");
      render();
    } catch (error) { toast(error.message); }
  }

  async function resumeDesktopPlaybackRule(pageId, button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/playback/rules/session", { method: "POST", body: JSON.stringify({ pageId, overridden: false }) });
      toast("已恢复本站默认");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function undoDesktopAutomaticAction(actionId, button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      const result = await request("/api/playback/rules/automatic-action", { method: "POST", body: JSON.stringify({ id: actionId, action: "undo" }) });
      state.data.automaticActions = result.automaticActions || [];
      state.renderKey = "";
      toast("已恢复其他应用音量，本次播放不再自动压低");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function castControl(action, value = 0, button = null) {
    if (button) {
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
    }
    try {
      await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action, value }) });
      await refresh({ quiet: true });
      return true;
    } catch (error) { toast(error.message); return false; }
    finally {
      if (button) {
        button.disabled = false;
        button.removeAttribute("aria-busy");
      }
    }
  }

  function libraryItem(kind, id, url) {
    const source = kind === "favorite" ? state.data.castFavorites : state.data.castHistory;
    return (source || []).find((item) => item.id === id || item.url === url);
  }

  async function playLibrary(button) {
    const controls = button.closest(".list-actions") ? [...button.closest(".list-actions").querySelectorAll("button")] : [button];
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      if (button.dataset.libraryKind === "queue") {
        await request("/api/cast/queue/play", { method: "POST", body: JSON.stringify({ id: button.dataset.itemId }) });
      } else {
        const item = libraryItem(button.dataset.libraryKind, button.dataset.itemId, button.dataset.itemUrl);
        if (!item) throw new Error("播放记录已不存在");
        const payload = { ...item, startTime: Number(item.resumeSeconds) || 0 };
        if (button.dataset.castStartTime !== undefined) payload.startTime = Number(button.dataset.castStartTime) || 0;
        await request("/api/cast/start", { method: "POST", body: JSON.stringify(payload) });
      }
      await refresh({ quiet: true });
      setView("playing");
    } catch (error) { toast(error.message); }
    finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  function openDesktopLibraryMenu(button) {
    const kind = button.dataset.libraryKind || "history";
    const item = libraryItem(kind, button.dataset.desktopLibraryMenu, button.dataset.itemUrl);
    if (!item) return toast("播放记录已不存在");
    let dialog = $("#desktopLibraryDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "desktopLibraryDialog";
      dialog.className = "queue-dialog library-action-dialog";
      document.body.append(dialog);
    }
    const id = escapeHTML(item.id || "");
    const url = escapeHTML(item.url || "");
    const title = escapeHTML(item.title || hostFromURL(item.url));
    const resume = resumePoint(item);
    const fromStart = resume ? `<button type="button" data-desktop-library-action="play_start" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">从头播放</button>` : "";
    const collectionAction = kind === "favorite"
      ? `<button class="danger" type="button" data-desktop-library-action="remove" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">移除收藏</button>`
      : `<button type="button" data-desktop-library-action="favorite_save" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">加入收藏</button><button class="danger" type="button" data-desktop-library-action="remove" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">删除记录</button>`;
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="desktopLibraryDialogTitle"><div class="queue-sheet-head"><span><small>播放与管理</small><strong id="desktopLibraryDialogTitle">${title}</strong></span><button type="button" data-desktop-library-dialog-close aria-label="关闭播放与管理">关闭</button></div><div class="queue-sheet-actions">${fromStart}<button class="primary" type="button" data-desktop-library-action="queue_next" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">接着播放</button><button type="button" data-desktop-library-action="queue_end" data-library-kind="${kind}" data-item-id="${id}" data-item-url="${url}">加到队尾</button>${collectionAction}</div></div>`;
    dialog.showModal();
  }

  async function manageDesktopLibraryItem(button) {
    const kind = button.dataset.libraryKind || "history";
    const item = libraryItem(kind, button.dataset.itemId, button.dataset.itemUrl);
    if (!item) return toast("播放记录已不存在");
    const controls = $$('button[data-desktop-library-action]', button.closest("dialog") || document);
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      const action = button.dataset.desktopLibraryAction || "";
      const payload = { ...item, startTime: action === "play_start" ? 0 : resumePoint(item) };
      if (action === "favorite_save") {
        state.data.castFavorites = await request("/api/cast/favorites/save", { method: "POST", body: JSON.stringify(payload) });
        toast("已加入收藏");
        $("#desktopLibraryDialog")?.close();
        render();
        return;
      }
      if (action === "remove") {
        if (!window.confirm(kind === "favorite" ? "移除这条收藏？" : "删除这条播放记录？")) return;
        const path = kind === "favorite" ? "/api/cast/favorites/remove" : "/api/cast/history/remove";
        const result = await request(path, { method: "POST", body: JSON.stringify({ id: item.id, url: item.url }) });
        if (kind === "favorite") state.data.castFavorites = result;
        else state.data.castHistory = result;
        toast(kind === "favorite" ? "已移除收藏" : "播放记录已删除");
        $("#desktopLibraryDialog")?.close();
        render();
        return;
      }
      if (action === "play_start") {
        await request("/api/cast/start", { method: "POST", body: JSON.stringify(payload) });
        toast("已从头播放");
        $("#desktopLibraryDialog")?.close();
        await refresh({ quiet: true });
        setView("playing");
        return;
      }
      const queuePosition = action === "queue_next" ? "next" : "end";
      await request("/api/cast/queue", { method: "POST", body: JSON.stringify({ ...payload, queuePosition }) });
      toast(queuePosition === "next" ? "会在当前内容后播放" : "已加到队尾");
      $("#desktopLibraryDialog")?.close();
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
      await refresh({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  async function clearDesktopLibrary(button) {
    const kind = button.dataset.desktopLibraryClear;
    const favorite = kind === "favorite";
    if (!window.confirm(favorite ? "清空全部收藏？\n\n这不会删除播放历史。" : "清空全部播放记录？\n\n收藏内容会保留。")) return;
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      const path = favorite ? "/api/cast/favorites/clear" : "/api/cast/history/clear";
      const result = await request(path, { method: "POST" });
      if (favorite) state.data.castFavorites = result;
      else state.data.castHistory = result;
      toast(favorite ? "收藏已清空" : "播放记录已清空");
      render();
    } catch (error) {
      toast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function manageDesktopQueue(button) {
    const action = button.dataset.desktopQueueAction || "";
    if (action === "clear" && !window.confirm("清空全部待播内容？\n\n当前正在播放的内容不会停止。")) return;
    const positionSelect = action === "position" ? button.closest(".queue-position-control")?.querySelector("[data-desktop-queue-position-select]") : null;
    const requestedIndex = Number(positionSelect?.value);
    if (action === "position" && !Number.isInteger(requestedIndex)) return toast("请选择目标位置");
    const scope = button.closest(".section, .side-panel") || document;
    const controls = [...$$('button[data-desktop-queue-action], button[data-library-kind="queue"], select[data-desktop-queue-position-select]', scope)];
    const disabledStates = new Map(controls.map((control) => [control, control.disabled]));
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      const requestOptions = { method: "POST" };
      let path = "/api/cast/queue/move";
      if (action === "remove") path = "/api/cast/queue/remove";
      if (action === "clear") path = "/api/cast/queue/clear";
      if (action !== "clear") requestOptions.body = JSON.stringify(action === "remove"
        ? { id: button.dataset.queueId || "" }
        : { id: button.dataset.queueId || "", action, ...(action === "position" ? { index: requestedIndex } : {}) });
      await request(path, requestOptions);
      $("#desktopQueueManageDialog")?.close();
      toast(({ first: "已设为下一条", up: "已上移", down: "已下移", position: `已移到第 ${requestedIndex + 1} 条`, remove: "已移出队列", clear: "待播队列已清空" })[action] || "队列已更新");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
      await refresh({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = disabledStates.get(control) || false; });
      button.removeAttribute("aria-busy");
    }
  }

  async function undoDesktopQueueChange(button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/cast/queue/undo", { method: "POST", body: JSON.stringify({ revision: Number(button.dataset.desktopQueueUndo) || 0 }) });
      toast("已撤销最近一次队列操作");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
      await refresh({ quiet: true });
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  function openDesktopQueueManager(button) {
    const queue = state.data?.castQueue?.items || [];
    const index = queue.findIndex((item) => item.id === button.dataset.desktopQueueMenu);
    if (index < 0) return toast("待播内容已不存在");
    const item = queue[index];
    let dialog = $("#desktopQueueManageDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "desktopQueueManageDialog";
      dialog.className = "queue-dialog desktop-queue-dialog";
      document.body.append(dialog);
    }
    dialog.dataset.queueItemId = item.id || "";
    dialog.dataset.queueRevision = String(Number(state.data?.castQueue?.revision) || 0);
    renderDesktopQueueManagerDialog(dialog, item, index, queue.length, "调整播放顺序");
    dialog.showModal();
  }

  function renderDesktopQueueManagerDialog(dialog, item, index, total, caption) {
    const id = escapeHTML(item.id || "");
    const title = escapeHTML(item.title || hostFromURL(item.url));
    const firstDisabled = index === 0 ? "disabled aria-disabled=\"true\"" : "";
    const downDisabled = index + 1 >= total ? "disabled aria-disabled=\"true\"" : "";
    const selectDisabled = total <= 1 ? "disabled aria-disabled=\"true\"" : "";
    const positionOptions = Array.from({ length: total }, (_, optionIndex) => `<option value="${optionIndex}" ${optionIndex === index ? "selected" : ""}>第 ${optionIndex + 1} 条</option>`).join("");
    dialog.dataset.queueItemTitle = item.title || hostFromURL(item.url);
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="desktopQueueDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="desktopQueueDialogTitle">${title}</strong></span><button type="button" data-desktop-queue-dialog-close aria-label="关闭队列管理">关闭</button></div><div class="queue-position-control"><span><small>队列位置</small><strong id="desktopQueueDialogPosition">第 ${index + 1} / ${total} 条</strong></span><select data-desktop-queue-position-select data-current-index="${index}" aria-label="移动到队列位置" aria-describedby="desktopQueueDialogPosition" ${selectDisabled}>${positionOptions}</select><button type="button" data-desktop-queue-action="position" data-queue-id="${id}" disabled aria-disabled="true" aria-label="将 ${title} 移动到所选位置">移动</button></div><div class="queue-sheet-actions"><button type="button" data-desktop-queue-action="first" data-queue-id="${id}" ${firstDisabled}>设为下一条</button><button type="button" data-desktop-queue-action="up" data-queue-id="${id}" ${firstDisabled}>上移一位</button><button type="button" data-desktop-queue-action="down" data-queue-id="${id}" ${downDisabled}>下移一位</button><button type="button" class="danger" data-desktop-queue-action="remove" data-queue-id="${id}">移出队列</button></div></div>`;
  }

  function syncOpenDesktopQueueManager(queue = {}) {
    const dialog = $("#desktopQueueManageDialog");
    if (!dialog?.open || !dialog.dataset.queueItemId) return;
    const revision = Number(queue.revision) || 0;
    if (revision === (Number(dialog.dataset.queueRevision) || 0)) return;
    dialog.dataset.queueRevision = String(revision);
    const items = Array.isArray(queue.items) ? queue.items : [];
    const index = items.findIndex((item) => item.id === dialog.dataset.queueItemId);
    const notice = desktopQueueExternalNotice(queue);
    const caption = notice ? `${notice.actor} 已更新队列` : "队列顺序已刷新";
    if (index >= 0) {
      renderDesktopQueueManagerDialog(dialog, items[index], index, items.length, caption);
      return;
    }
    const title = escapeHTML(dialog.dataset.queueItemTitle || "这条内容");
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="desktopQueueDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="desktopQueueDialogTitle">${title}</strong></span><button type="button" data-desktop-queue-dialog-close aria-label="关闭队列管理">关闭</button></div><p class="queue-sheet-stale" role="status">这条内容已不在待播队列，列表已经刷新。</p></div>`;
  }

  function openDesktopQueueBatchManager() {
    const items = state.data?.castQueue?.items || [];
    if (items.length < 2) return toast("至少需要两条待播内容");
    state.queueBatchSelected = new Set();
    let dialog = $("#desktopQueueBatchDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "desktopQueueBatchDialog";
      dialog.className = "queue-dialog desktop-queue-dialog queue-batch-dialog";
      document.body.append(dialog);
    }
    renderDesktopQueueBatchDialog(dialog, items, "待播队列");
    dialog.showModal();
  }

  function closeDesktopQueueBatchManager() {
    state.queueBatchSelected.clear();
    $("#desktopQueueBatchDialog")?.close();
  }

  function renderDesktopQueueBatchDialog(dialog, items, caption) {
    const active = dialog.open && dialog.contains(document.activeElement) ? document.activeElement : null;
    const focusState = active ? {
      itemID: active.matches("[data-desktop-queue-batch-select]") ? active.value : "",
      itemIndex: active.matches("[data-desktop-queue-batch-select]") ? $$('[data-desktop-queue-batch-select]', dialog).indexOf(active) : -1,
      action: active.dataset.desktopQueueBatchAction || "",
      toggleAll: active.matches("[data-desktop-queue-batch-toggle-all]"),
      close: active.matches("[data-desktop-queue-batch-close]"),
    } : null;
    const itemIDs = new Set(items.map((item) => item.id));
    state.queueBatchSelected = new Set([...state.queueBatchSelected].filter((id) => itemIDs.has(id)));
    dialog.dataset.queueRevision = String(Number(state.data?.castQueue?.revision) || 0);
    const rows = items.map((item, index) => {
      const id = escapeHTML(item.id || "");
      const source = item.source || hostFromURL(item.url);
      const meta = [source, desktopQueueAdderMeta(item, source)].filter(Boolean).join(" · ");
      const checked = state.queueBatchSelected.has(item.id) ? "checked" : "";
      return `<label class="queue-batch-item"><input type="checkbox" value="${id}" data-desktop-queue-batch-select ${checked}><span class="list-index">${String(index + 1).padStart(2, "0")}</span><span class="list-copy"><strong>${escapeHTML(item.title || hostFromURL(item.url))}</strong><small>${escapeHTML(meta)}</small></span></label>`;
    }).join("");
    dialog.innerHTML = `<div class="queue-sheet queue-batch-sheet" role="document" aria-labelledby="desktopQueueBatchDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="desktopQueueBatchDialogTitle">批量管理</strong></span><button type="button" data-desktop-queue-batch-close aria-label="关闭批量管理">关闭</button></div><div class="queue-batch-tools"><p id="desktopQueueBatchHint">选择后一次调整，当前播放不会停止。</p><button type="button" data-desktop-queue-batch-toggle-all>全选</button></div><div class="queue-batch-list" role="group" aria-describedby="desktopQueueBatchHint">${rows}</div><div class="queue-batch-footer"><strong data-desktop-queue-batch-count>已选择 0 条</strong><div class="queue-batch-actions"><button type="button" data-desktop-queue-batch-action="next" disabled>放到接下来</button><button type="button" data-desktop-queue-batch-action="end" disabled>移到队尾</button><button type="button" class="danger" data-desktop-queue-batch-action="remove" disabled>移出队列</button></div></div></div>`;
    updateDesktopQueueBatchDialog(dialog);
    if (focusState) {
      const checkboxes = $$('[data-desktop-queue-batch-select]', dialog);
      let target = focusState.itemID ? checkboxes.find((checkbox) => checkbox.value === focusState.itemID) : null;
      if (!target && focusState.itemIndex >= 0) target = checkboxes[Math.min(focusState.itemIndex, checkboxes.length - 1)];
      if (!target && focusState.action) target = $$('[data-desktop-queue-batch-action]', dialog).find((button) => button.dataset.desktopQueueBatchAction === focusState.action);
      if (!target && focusState.toggleAll) target = $("[data-desktop-queue-batch-toggle-all]", dialog);
      if (!target && focusState.close) target = $("[data-desktop-queue-batch-close]", dialog);
      target?.focus({ preventScroll: true });
    }
  }

  function updateDesktopQueueBatchDialog(dialog) {
    if (!dialog) return;
    const selectedCount = state.queueBatchSelected.size;
    const itemCount = $$("[data-desktop-queue-batch-select]", dialog).length;
    const count = $("[data-desktop-queue-batch-count]", dialog);
    if (count) count.textContent = `已选择 ${selectedCount} 条`;
    const toggleAll = $("[data-desktop-queue-batch-toggle-all]", dialog);
    if (toggleAll) toggleAll.textContent = selectedCount === itemCount ? "清除选择" : "全选";
    $$('[data-desktop-queue-batch-action]', dialog).forEach((button) => {
      button.disabled = selectedCount === 0;
      button.setAttribute("aria-disabled", String(selectedCount === 0));
    });
  }

  function toggleDesktopQueueBatchAll(button) {
    const dialog = button.closest("#desktopQueueBatchDialog");
    const checkboxes = $$('[data-desktop-queue-batch-select]', dialog);
    const shouldSelect = state.queueBatchSelected.size !== checkboxes.length;
    state.queueBatchSelected = new Set(shouldSelect ? checkboxes.map((checkbox) => checkbox.value) : []);
    checkboxes.forEach((checkbox) => { checkbox.checked = shouldSelect; });
    updateDesktopQueueBatchDialog(dialog);
  }

  async function manageDesktopQueueBatch(button) {
    const action = button.dataset.desktopQueueBatchAction || "";
    const items = state.data?.castQueue?.items || [];
    const ids = items.map((item) => item.id).filter((id) => state.queueBatchSelected.has(id));
    if (!ids.length) return toast("请至少选择一条待播内容");
    if (action === "remove" && !window.confirm(`移出选中的 ${ids.length} 条待播内容？\n\n当前正在播放的内容不会停止。`)) return;
    const dialog = button.closest("#desktopQueueBatchDialog");
    const controls = $$('button, input', dialog);
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/cast/queue/batch", { method: "POST", body: JSON.stringify({ ids, action }) });
      closeDesktopQueueBatchManager();
      toast(({ next: `${ids.length} 条已放到接下来`, end: `${ids.length} 条已移到队尾`, remove: `已移出 ${ids.length} 条` })[action] || "队列已更新");
      await refresh({ quiet: true });
    } catch (error) {
      toast(error.message);
      await refresh({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  function syncOpenDesktopQueueBatchManager(queue = {}) {
    const dialog = $("#desktopQueueBatchDialog");
    if (!dialog?.open) return;
    const revision = Number(queue.revision) || 0;
    if (revision === (Number(dialog.dataset.queueRevision) || 0)) return;
    const items = Array.isArray(queue.items) ? queue.items : [];
    if (!items.length) {
      closeDesktopQueueBatchManager();
      toast("待播队列现在为空");
      return;
    }
    const notice = desktopQueueExternalNotice(queue);
    renderDesktopQueueBatchDialog(dialog, items, notice ? `${notice.actor} 已更新队列` : "队列已经刷新");
  }

  document.addEventListener("click", async (event) => {
    const powerButton = event.target.closest("[data-desktop-power]");
    if (powerButton) return controlDesktopPower(powerButton);
    const timerEffect = event.target.closest("[data-desktop-playback-timer-effect]");
    if (timerEffect) {
      state.playbackTimerEffect = timerEffect.dataset.desktopPlaybackTimerEffect === "stop" ? "stop" : "pause";
      return renderDesktopPlaybackTimerControl({ force: true });
    }
    const timerPreset = event.target.closest("[data-desktop-playback-timer-minutes]");
    if (timerPreset) return setDesktopPlaybackTimer(Number(timerPreset.dataset.desktopPlaybackTimerMinutes), timerPreset);
    const timerEnd = event.target.closest("[data-desktop-playback-timer-end]");
    if (timerEnd) return setDesktopEndOfContentPlaybackTimer(timerEnd);
    const timerCancel = event.target.closest("[data-desktop-playback-timer-cancel]");
    if (timerCancel) return cancelDesktopPlaybackTimer(timerCancel);
    if (event.target.closest("[data-desktop-playback-timer-close]")) {
      state.playbackTimerOpen = false;
      return renderDesktopPlaybackTimerControl({ force: true });
    }
    if (event.target.closest("#desktopPlaybackTimerButton")) {
      state.playbackTimerOpen = !state.playbackTimerOpen;
      if (state.playbackTimerOpen && state.data?.playbackTimer?.active && state.data.playbackTimer.mode !== "end") {
        state.playbackTimerEffect = state.data.playbackTimer.effect === "stop" ? "stop" : "pause";
      }
      return renderDesktopPlaybackTimerControl();
    }
    if (state.playbackTimerOpen && !event.target.closest("#desktopPlaybackTimerPopover")) {
      state.playbackTimerOpen = false;
      renderDesktopPlaybackTimerControl();
    }
    const miniPlayerButton = event.target.closest("[data-desktop-mini-open]");
    if (miniPlayerButton) return setView("playing");
    const viewButton = event.target.closest("[data-view], [data-view-action]");
    if (viewButton) return setView(viewButton.dataset.view || viewButton.dataset.viewAction);
    const actionButton = event.target.closest("[data-host-action]");
    if (actionButton) return hostAction(actionButton.dataset.hostAction, actionButton.dataset.targetId);
    const episodeButton = event.target.closest("[data-desktop-browser-episode]");
    if (episodeButton) return selectDesktopBrowserEpisode(episodeButton);
    const chapterButton = event.target.closest("[data-desktop-browser-chapter]");
    if (chapterButton) return selectDesktopBrowserChapter(chapterButton);
    const desktopActionButton = event.target.closest("[data-desktop-action-type]");
    if (desktopActionButton) return desktopAction(desktopActionButton.dataset.desktopActionType, desktopActionButton.dataset.desktopAction, desktopActionButton.dataset.desktopTargetId, Number(desktopActionButton.dataset.desktopValue) || 0, desktopActionButton);
    const applicationButton = event.target.closest("[data-desktop-application-action]");
    if (applicationButton) return controlDesktopApplication(applicationButton);
    const deleteRuleButton = event.target.closest("[data-desktop-playback-rule-delete]");
    if (deleteRuleButton) return deleteDesktopPlaybackRule(deleteRuleButton.dataset.desktopPlaybackRuleDelete);
    const resumeRuleButton = event.target.closest("[data-desktop-playback-rule-resume]");
    if (resumeRuleButton) return resumeDesktopPlaybackRule(resumeRuleButton.dataset.desktopPlaybackRuleResume, resumeRuleButton);
    const automaticUndoButton = event.target.closest("[data-desktop-automatic-action-undo]");
    if (automaticUndoButton) return undoDesktopAutomaticAction(automaticUndoButton.dataset.desktopAutomaticActionUndo, automaticUndoButton);
    const castButton = event.target.closest("[data-cast-control]");
    if (castButton) return castControl(castButton.dataset.castControl, Number(castButton.dataset.castValue) || 0, castButton);
	if (event.target.closest("[data-desktop-playback-mode-close]")) return $("#desktopQueuePlaybackModeDialog")?.close();
	const playbackModeOpen = event.target.closest("[data-desktop-playback-mode-open]");
	if (playbackModeOpen) return openDesktopQueuePlaybackMode();
	const playbackModeButton = event.target.closest("[data-desktop-playback-mode]");
	if (playbackModeButton) return setDesktopQueuePlaybackMode(playbackModeButton);
	const queueShuffleButton = event.target.closest("[data-desktop-queue-shuffle]");
	if (queueShuffleButton) return shuffleDesktopQueue(queueShuffleButton);
    if (event.target.closest("[data-desktop-queue-batch-close]")) return closeDesktopQueueBatchManager();
    const queueBatchOpen = event.target.closest("[data-desktop-queue-batch-open]");
    if (queueBatchOpen) return openDesktopQueueBatchManager();
    const queueBatchToggle = event.target.closest("[data-desktop-queue-batch-toggle-all]");
    if (queueBatchToggle) return toggleDesktopQueueBatchAll(queueBatchToggle);
    const queueBatchAction = event.target.closest("[data-desktop-queue-batch-action]");
    if (queueBatchAction) return manageDesktopQueueBatch(queueBatchAction);
    if (event.target.closest("[data-desktop-queue-dialog-close]")) return $("#desktopQueueManageDialog")?.close();
    if (event.target.closest("[data-desktop-library-dialog-close]")) return $("#desktopLibraryDialog")?.close();
    const libraryMenuButton = event.target.closest("[data-desktop-library-menu]");
    if (libraryMenuButton) return openDesktopLibraryMenu(libraryMenuButton);
    const libraryActionButton = event.target.closest("[data-desktop-library-action]");
    if (libraryActionButton) return manageDesktopLibraryItem(libraryActionButton);
    const libraryClearButton = event.target.closest("[data-desktop-library-clear]");
    if (libraryClearButton) return clearDesktopLibrary(libraryClearButton);
    const queueUndoButton = event.target.closest("[data-desktop-queue-undo]");
    if (queueUndoButton) return undoDesktopQueueChange(queueUndoButton);
    const queueMenuButton = event.target.closest("[data-desktop-queue-menu]");
    if (queueMenuButton) return openDesktopQueueManager(queueMenuButton);
    const queueButton = event.target.closest("[data-desktop-queue-action]");
    if (queueButton) return manageDesktopQueue(queueButton);
    const itemButton = event.target.closest("[data-library-kind]");
    if (itemButton) return playLibrary(itemButton);
    if (event.target.closest("[data-save-favorite]")) {
      const cast = state.data.cast;
      try {
        await request("/api/cast/favorites/save", { method: "POST", body: JSON.stringify(cast) });
        toast("已加入收藏");
        await refresh({ quiet: true });
      } catch (error) { toast(error.message); }
    }
    if (event.target.closest("[data-refresh-code]")) {
      try {
        await request("/api/pair/refresh", { method: "POST" });
        await refresh({ quiet: true });
      } catch (error) { toast(error.message); }
    }
    if (event.target.closest("[data-refresh-desktop]")) refresh();
  });

  document.addEventListener("input", (event) => {
    if (event.target.matches?.("#desktopPlaybackTimerCustomMinutes")) {
      state.playbackTimerCustomMinutes = event.target.value;
      return;
    }
    const castPosition = event.target.closest?.("[data-desktop-cast-position]");
    if (castPosition) {
      const output = castPosition.closest(".desktop-cast-timeline")?.querySelector("[data-desktop-cast-position-output]");
      if (output) output.textContent = `${time(castPosition.value)} / ${time(castPosition.max)}`;
      return;
    }
    const position = event.target.closest?.("[data-desktop-media-session-position]");
    if (position) {
      const output = position.closest(".desktop-session-timeline")?.querySelector("[data-desktop-media-position-output]");
      if (output) output.textContent = `${time(position.value)} / ${time(position.max)}`;
      return;
    }
    const slider = event.target.closest?.("[data-desktop-source-volume]");
    if (!slider) return;
    const output = slider.closest(".desktop-source-volume")?.querySelector("[data-desktop-volume-output]");
    if (output) output.textContent = `${slider.value}%`;
  });

  document.addEventListener("change", async (event) => {
    const defaultAudio = event.target.closest?.("[data-desktop-default-audio-device]");
    if (defaultAudio) {
      const previous = defaultAudio.dataset.currentDeviceId || "";
      defaultAudio.disabled = true;
      try {
        await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "audio_default", text: defaultAudio.value }) });
        await new Promise((resolve) => window.setTimeout(resolve, 700));
        await refresh({ quiet: true });
        toast("系统默认扬声器已切换");
      } catch (error) {
        defaultAudio.value = previous;
        toast(error.message);
      } finally {
        defaultAudio.disabled = false;
      }
      return;
    }
    const queueBatchSelect = event.target.closest?.("[data-desktop-queue-batch-select]");
    if (queueBatchSelect) {
      if (queueBatchSelect.checked) state.queueBatchSelected.add(queueBatchSelect.value);
      else state.queueBatchSelected.delete(queueBatchSelect.value);
      updateDesktopQueueBatchDialog(queueBatchSelect.closest("#desktopQueueBatchDialog"));
      return;
    }
    const queuePosition = event.target.closest?.("[data-desktop-queue-position-select]");
    if (queuePosition) {
      const moveButton = queuePosition.closest(".queue-position-control")?.querySelector('[data-desktop-queue-action="position"]');
      if (moveButton) {
        const unchanged = Number(queuePosition.value) === Number(queuePosition.dataset.currentIndex);
        moveButton.disabled = unchanged;
        moveButton.setAttribute("aria-disabled", String(unchanged));
      }
      return;
    }
    const castPosition = event.target.closest?.("[data-desktop-cast-position]");
    if (castPosition) {
      castPosition.disabled = true;
      await castControl("seek", Number(castPosition.value));
      castPosition.dataset.currentPosition = castPosition.value;
      castPosition.disabled = false;
      return;
    }
    const castAudio = event.target.closest?.("[data-desktop-cast-audio]");
    if (castAudio) {
      const previous = castAudio.dataset.currentDeviceId || "";
      castAudio.disabled = true;
      castAudio.setAttribute("aria-busy", "true");
      try {
        const result = await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action: "set_audio_device", targetId: castAudio.value }) });
        state.data.cast = result;
        await refresh({ quiet: true });
        toast(`声音已切换到 ${result?.audioDeviceName || "系统默认"}`);
      } catch (error) {
        castAudio.value = previous;
        toast(error.message);
      } finally {
        castAudio.disabled = false;
        castAudio.removeAttribute("aria-busy");
      }
      return;
    }
	const castQuality = event.target.closest?.("[data-desktop-cast-quality]");
	if (castQuality) {
	  const previous = castQuality.dataset.currentQuality || "";
	  const requestedLabel = castQuality.selectedOptions?.[0]?.textContent?.trim() || "所选画质";
	  castQuality.disabled = true;
	  castQuality.setAttribute("aria-busy", "true");
	  try {
		const result = await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action: "set_quality", value: Number(castQuality.value) }) });
		state.data.cast = result;
		const actual = result?.qualityLabel || requestedLabel;
		toast(actual === requestedLabel ? `已切换到 ${actual}` : `当前最高可用：${actual}`);
		await refresh({ quiet: true });
	  } catch (error) {
		castQuality.value = previous;
		toast(error.message);
	  } finally {
		castQuality.disabled = false;
		castQuality.removeAttribute("aria-busy");
	  }
	  return;
	}
    const route = event.target.closest?.("[data-desktop-audio-route]");
    if (route) {
      const previous = route.dataset.currentDeviceId || "";
      route.disabled = true;
      try {
        await request("/api/host/action", { method: "POST", body: JSON.stringify({ type: "audio_route", targetId: route.dataset.processId || "", text: route.value }) });
        await new Promise((resolve) => window.setTimeout(resolve, 900));
        await refresh({ quiet: true });
        toast("应用声音去向已更新");
      } catch (error) {
        route.value = previous;
        toast(error.message);
      } finally {
        route.disabled = false;
      }
      return;
    }
    const position = event.target.closest?.("[data-desktop-media-session-position]");
    if (position) {
      const previous = position.dataset.currentPosition || "0";
      position.disabled = true;
      const ok = await desktopAction("media_session", "set_position", position.dataset.desktopTargetId || "", Number(position.value));
      if (!ok) {
        position.value = previous;
        const output = position.closest(".desktop-session-timeline")?.querySelector("[data-desktop-media-position-output]");
        if (output) output.textContent = `${time(previous)} / ${time(position.max)}`;
      } else {
        position.dataset.currentPosition = position.value;
      }
      position.disabled = false;
      return;
    }
    const slider = event.target.closest?.("[data-desktop-source-volume]");
    if (!slider) return;
    const session = slider.dataset.desktopSourceVolume === "media_session";
    desktopAction(session ? "media_session" : "video", session ? "set_volume" : "video_set_volume", slider.dataset.desktopVolumeTargetId || "", Number(slider.value) / 100);
  });

  document.addEventListener("submit", (event) => {
    const powerForm = event.target.closest?.("[data-desktop-power-schedule]");
    if (powerForm) {
      event.preventDefault();
      return scheduleDesktopPower(powerForm, event.submitter?.dataset.desktopPowerScheduleAction || "shutdown");
    }
    const timerForm = event.target.closest?.("[data-desktop-playback-timer-custom]");
    if (timerForm) {
      event.preventDefault();
      const minutes = Number(new FormData(timerForm).get("minutes"));
      if (!Number.isInteger(minutes) || minutes < 1 || minutes > 360) {
        return toast("请输入 1–360 的整数分钟");
      }
      return setDesktopPlaybackTimer(minutes, event.submitter || timerForm.querySelector('button[type="submit"]'));
    }
    const form = event.target.closest?.("[data-desktop-playback-rule-form]");
    if (!form) return;
    event.preventDefault();
    saveDesktopPlaybackRule(form);
  });

  document.addEventListener("toggle", (event) => {
    if (event.target.matches?.(".desktop-playback-settings")) {
      state.playbackSettingsOpen = event.target.open;
    }
    if (event.target.matches?.(".desktop-browser-episodes")) {
      const pageID = event.target.dataset.desktopBrowserEpisodes;
      if (event.target.open) state.episodePickerOpen.add(pageID);
      else state.episodePickerOpen.delete(pageID);
    }
  }, true);

  $("#refreshDesktop").addEventListener("click", () => refresh());
  setupDesktopPowerConfirmation();
  window.CAATVHoldSeek?.install({
    formatSeconds: time,
    commit: async ({ kind, targetId, value, label }) => {
      toast(`正在跳到 ${label}`);
      if (kind === "cast") {
        const ok = await castControl("seek", value);
        if (ok) toast(`已跳到 ${label}`);
        return;
      }
      const browser = kind === "video";
      await desktopAction(browser ? "video" : "media_session", browser ? "video_seek" : "set_position", targetId, value);
    },
    error: (error) => toast(error?.message || "跳转失败，请重试"),
  });
  document.addEventListener("visibilitychange", () => { if (!document.hidden) refresh({ quiet: true }); });
  state.timer = setInterval(() => { if (!document.hidden) refresh({ quiet: true }); }, 3000);
  refresh();
})();
