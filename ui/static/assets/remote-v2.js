(() => {
  "use strict";

  const TOKEN_KEY = "caatv.token";
  const LABEL_KEY = "caatv.deviceLabel";
  const TAB_KEY = "caatv.v2.tab";
  const MODE_KEY = "caatv.v2.remoteMode";
  const HAPTIC_KEY = "caatv.v2.haptics";
  const CAST_AUDIO_KEY = "caatv.v2.castAudioDevice";
  const SHAKE_LOCATE_KEY = "caatv.v2.shakeLocate";

  // Some WebViews allow reads but reject writes. Keep the latest choice for this page.
  const temporarySettings = new Map();
  function readSetting(key) {
    if (temporarySettings.has(key)) return temporarySettings.get(key);
    try { return localStorage.getItem(key); } catch { return null; }
  }

  function writeSetting(key, value) {
    try {
      if (value === null) localStorage.removeItem(key);
      else localStorage.setItem(key, value);
      temporarySettings.delete(key);
    } catch {
      temporarySettings.set(key, value);
    }
  }

  const savedMode = readSetting(MODE_KEY);
  const initialParams = new URLSearchParams(location.search);
  const state = {
    data: null,
    token: readSetting(TOKEN_KEY) || "",
    tab: initialParams.get("panel") === "cast" || initialParams.get("cast") || initialParams.get("url")
      ? "cast"
      : (["home", "remote", "more"].includes(initialParams.get("panel")) ? initialParams.get("panel") : (readSetting(TAB_KEY) || "home")),
    mode: ["context", "dpad", "touchpad", "keyboard"].includes(savedMode) ? savedMode : "context",
    httpOnline: false,
    wasCasting: false,
    haptics: readSetting(HAPTIC_KEY) !== "off",
    refreshTimer: 0,
    initialIntentConsumed: false,
    mediaSessionId: "",
    browserSourcePageId: "",
    playbackSettingsOpen: false,
    episodePickerOpen: new Set(),
    playbackTimerOpen: false,
    playbackTimerEffect: "pause",
    playbackTimerCustomMinutes: "",
    shakeLocate: readSetting(SHAKE_LOCATE_KEY) === "on",
    bootstrapSeq: 0,
    queueRevisionReady: false,
    queueRevisionSeen: 0,
    queueNotice: null,
    queueNoticeTimer: 0,
    queueBatchSelected: new Set(),
    castRecoveryKey: "",
    nativeMediaSessionActive: false,
    moreRenderKey: "",
    applicationManagerOpen: false,
    applicationActionPending: false,
    keyboardDraft: "",
    keyboardDraftRevision: 0,
    keyboardSending: false,
    keyboardFeedback: "",
  };
  const POLL_INTERVAL = 3500;
  const BOOTSTRAP_TIMEOUT = 12000;
  const PING_INTERVAL = 6000;
  const SOCKET_TIMEOUT = 4000;
  const FIRST_RETRY = 750;
  const MAX_RETRY = 12000;
  let session = null;
  let retryTimer = 0;
  let retryDelay = FIRST_RETRY;
  let cancelBootstrap = null;
  let transportActive = false;
  let pageHidden = false;
  let networkAvailable = navigator.onLine !== false;

  let powerConfirmResolve = null;
  let powerConfirmTimer = 0;

  const $ = (selector, root = document) => root.querySelector(selector);
  const $$ = (selector, root = document) => [...root.querySelectorAll(selector)];
  const escapeHTML = (value = "") => String(value).replace(/[&<>"']/g, (char) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#039;",
  })[char]);
  const shortURL = (value = "") => {
    try { return new URL(value).hostname.replace(/^www\./, ""); } catch { return value || "未知来源"; }
  };
  const formatTime = (seconds) => {
    if (!Number.isFinite(Number(seconds)) || seconds < 0) return "0:00";
    const total = Math.floor(seconds);
    const hours = Math.floor(total / 3600);
    const minutes = Math.floor((total % 3600) / 60);
    const secs = String(total % 60).padStart(2, "0");
    return hours ? `${hours}:${String(minutes).padStart(2, "0")}:${secs}` : `${minutes}:${secs}`;
  };
  const holdSeekAttributes = (kind, direction, position, duration, targetId = "") => {
    const label = direction < 0 ? "快退 10 秒" : "快进 10 秒";
    const upper = Math.max(0, Number(duration) || 0);
    if (!upper) return `aria-label="${label}"`;
    return `data-hold-seek data-hold-seek-kind="${kind}" data-hold-seek-direction="${direction}" data-hold-seek-position="${Math.max(0, Number(position) || 0)}" data-hold-seek-duration="${upper}"${targetId ? ` data-hold-seek-target="${escapeHTML(targetId)}"` : ""} aria-label="${label}，长按预览"`;
  };
  const seekControlHTML = (direction, seconds, attributes = "") => {
    const backward = direction < 0;
    const label = `${backward ? "快退" : "快进"} ${seconds} 秒`;
    const accessibleName = attributes.includes("aria-label=") ? "" : `aria-label="${label}"`;
    return `<button type="button" class="seek-control-button" data-seek-direction="${backward ? "backward" : "forward"}" ${attributes} ${accessibleName}><span class="seek-control-icon" aria-hidden="true">${iconSVG(backward ? "seek-backward" : "seek-forward")}<span>${seconds}</span></span></button>`;
  };
  const playbackTransportControlHTML = (icon, label, attributes = "", primary = false) => `<button type="button" class="playback-transport-button${primary ? " main" : ""}" ${attributes} aria-label="${escapeHTML(label)}">${iconSVG(icon)}</button>`;
  const iconLabelControlHTML = (icon, label, attributes = "", className = "") => `<button type="button" class="icon-label-button${className ? ` ${className}` : ""}" ${attributes}><span class="icon-label-glyph" aria-hidden="true">${iconSVG(icon)}</span><span>${escapeHTML(label)}</span></button>`;
  const vibrate = (pattern = 8) => {
    if (state.haptics && navigator.vibrate) navigator.vibrate(pattern);
  };

  async function request(path, options = {}, allowUnauthed = false) {
    const headers = new Headers(options.headers || {});
    if (options.body && !(options.body instanceof FormData)) headers.set("Content-Type", "application/json");
    if (state.token && !allowUnauthed) headers.set("X-CAATV-Token", state.token);
    const response = await fetch(path, { ...options, headers, cache: "no-store" });
    const type = response.headers.get("content-type") || "";
    const body = type.includes("application/json") ? await response.json() : await response.text();
    if (!response.ok) {
      const error = new Error(body?.error || body || `请求失败 (${response.status})`);
      error.status = response.status;
      throw error;
    }
    return body;
  }

  function showToast(message) {
    const toast = $("#toast");
    toast.textContent = message;
    toast.classList.remove("hidden");
    clearTimeout(showToast.timer);
    showToast.timer = setTimeout(() => toast.classList.add("hidden"), 2200);
  }

  function finishPowerConfirmation(confirmed) {
    clearTimeout(powerConfirmTimer);
    powerConfirmTimer = 0;
    const button = $("#powerConfirmHold");
    const fill = $("#powerConfirmFill");
    button?.classList.remove("is-holding");
    if (fill) {
      fill.style.transition = "none";
      fill.style.transform = "scaleX(0)";
    }
    const resolve = powerConfirmResolve;
    powerConfirmResolve = null;
    const dialog = $("#powerConfirmDialog");
    if (dialog?.open) dialog.close();
    resolve?.(confirmed);
  }

  function cancelPowerConfirmationHold() {
    if (!powerConfirmTimer) return;
    clearTimeout(powerConfirmTimer);
    powerConfirmTimer = 0;
    const button = $("#powerConfirmHold");
    const fill = $("#powerConfirmFill");
    button?.classList.remove("is-holding");
    if (fill) {
      fill.style.transition = "transform .14s ease-out";
      fill.style.transform = "scaleX(0)";
    }
  }

  function startPowerConfirmationHold() {
    if (powerConfirmTimer) return;
    const button = $("#powerConfirmHold");
    const fill = $("#powerConfirmFill");
    if (!button || !fill) return;
    button.classList.add("is-holding");
    fill.style.transition = "none";
    fill.style.transform = "scaleX(0)";
    requestAnimationFrame(() => {
      if (!powerConfirmTimer) return;
      fill.style.transition = "transform 1.2s linear";
      fill.style.transform = "scaleX(1)";
    });
    vibrate(12);
    powerConfirmTimer = window.setTimeout(() => {
      vibrate([16, 35, 16]);
      finishPowerConfirmation(true);
    }, 1200);
  }

  function confirmPowerAction(title, message) {
    if (powerConfirmResolve) finishPowerConfirmation(false);
    const dialog = $("#powerConfirmDialog");
    $("#powerConfirmTitle").textContent = title;
    $("#powerConfirmMessage").textContent = message;
    return new Promise((resolve) => {
      powerConfirmResolve = resolve;
      dialog.showModal();
      $("#powerConfirmCancel").focus({ preventScroll: true });
    });
  }

  function setupPowerConfirmation() {
    const dialog = $("#powerConfirmDialog");
    const button = $("#powerConfirmHold");
    if (!dialog || !button) return;
    window.CAATVPressControls.bindConfirmation(button, startPowerConfirmationHold, cancelPowerConfirmationHold);
    $("#powerConfirmCancel").addEventListener("click", () => finishPowerConfirmation(false));
    dialog.addEventListener("cancel", (event) => { event.preventDefault(); finishPowerConfirmation(false); });
    dialog.addEventListener("close", () => {
      if (powerConfirmResolve) finishPowerConfirmation(false);
    });
  }

  function showPair(data = {}) {
    syncNativeMediaSession({ clear: true });
    $("#loadingScreen").classList.add("hidden");
    $("#remoteScreen").classList.add("hidden");
    $("#pairScreen").classList.remove("hidden");
    $("#pairReceiverName").textContent = data.deviceName || "附近的电脑";
    const params = new URLSearchParams(location.search);
    const code = params.get("pairCode") || params.get("code") || data.pairCode || "";
    if (code && !$("#pairCodeInput").value) $("#pairCodeInput").value = code;
    if (!$("#deviceLabelInput").value) {
      $("#deviceLabelInput").value = readSetting(LABEL_KEY) || defaultDeviceLabel();
    }
  }

  function defaultDeviceLabel() {
    const platform = navigator.userAgent.match(/iPhone|iPad|Android/i)?.[0] || "手机";
    return `我的 ${platform}`;
  }

  async function bootstrap({ quiet = false } = {}) {
    if (!transportActive) return;
    clearTimeout(state.refreshTimer);
    cancelBootstrap?.();
    const sequence = ++state.bootstrapSeq;
    const controller = typeof AbortController === "function" ? new AbortController() : null;
    // Some WebViews cannot abort fetch. Settle the logical request even there.
    const cancelled = new Promise((_, reject) => {
      cancelBootstrap = () => {
        controller?.abort();
        reject(new Error("接收器状态请求已结束"));
      };
    });
    const timeout = setTimeout(cancelBootstrap, BOOTSTRAP_TIMEOUT);
    try {
      const data = await Promise.race([
        request("/api/bootstrap", controller ? { signal: controller.signal } : {}),
        cancelled,
      ]);
      if (sequence !== state.bootstrapSeq) return;
      state.httpOnline = true;
      if (!data.paired) {
        stopSocket();
        if (state.token) {
          state.token = "";
          writeSetting(TOKEN_KEY, null);
        }
        state.data = data;
        showPair(data);
        return;
      }
      observeQueueRevision(data.castQueue);
      const risingCast = Boolean(state.data) && Boolean(data.cast?.active) && !state.wasCasting;
      state.wasCasting = Boolean(data.cast?.active);
      state.data = data;
      observeCastRecovery(data.cast);
      if (risingCast) setTab("home", { scroll: false, render: false });
      showRemote();
      render();
      syncOpenQueueManager(data.castQueue);
      syncOpenQueueBatchManager(data.castQueue);
	  syncOpenQueuePlaybackMode(data.castQueue);
      connectWS();
      consumeInitialIntent();
    } catch (error) {
      if (sequence !== state.bootstrapSeq) return;
      state.httpOnline = false;
      updateConnection();
      if (!quiet && !state.data) {
        $("#loadingScreen p").textContent = "暂时找不到接收器，请确认电脑端已启动";
      }
    } finally {
      clearTimeout(timeout);
      if (sequence === state.bootstrapSeq) {
        cancelBootstrap = null;
        // Start the next poll after completion so a slow snapshot can still render.
        state.refreshTimer = setTimeout(() => bootstrap({ quiet: true }), POLL_INTERVAL);
      }
    }
  }

  function showRemote() {
    $("#loadingScreen").classList.add("hidden");
    $("#pairScreen").classList.add("hidden");
    $("#remoteScreen").classList.remove("hidden");
  }

  function observeQueueRevision(queue = {}) {
    const revision = Number(queue.revision) || 0;
    if (!state.queueRevisionReady) {
      state.queueRevisionReady = true;
      state.queueRevisionSeen = revision;
      return;
    }
    if (revision < state.queueRevisionSeen) {
      state.queueRevisionSeen = revision;
      clearQueueNotice();
      return;
    }
    if (revision === state.queueRevisionSeen) return;
    state.queueRevisionSeen = revision;
    const change = queue.lastChange;
    const actor = String(change?.actor || "").trim();
    const localActor = String(readSetting(LABEL_KEY) || "").trim();
    if (!change || !actor || actor === localActor) {
      clearQueueNotice();
      return;
    }
    state.queueNotice = { revision, actor };
    clearTimeout(state.queueNoticeTimer);
    const message = [actor, change.action || "更新了队列", change.itemTitle || ""].filter(Boolean).join(" · ");
    const live = $("#queueSyncStatus");
    if (live) live.textContent = message;
    state.queueNoticeTimer = setTimeout(() => {
      if (state.queueNotice?.revision !== revision) return;
      clearQueueNotice();
      renderHome();
      renderCast();
    }, 12000);
  }

  function clearQueueNotice() {
    clearTimeout(state.queueNoticeTimer);
    state.queueNoticeTimer = 0;
    state.queueNotice = null;
    const live = $("#queueSyncStatus");
    if (live) live.textContent = "";
  }

  function queueExternalNotice(queue = {}) {
    return state.queueNotice?.revision === (Number(queue.revision) || 0) ? state.queueNotice : null;
  }

  function updateConnection() {
    const dot = $("#connectionDot");
    if (!dot) return;
    const ready = Boolean(session?.ready);
    const status = !networkAvailable ? "网络已断开"
      : !ready ? "鼠标重连中"
      : !state.httpOnline ? "状态待刷新" : "正在控制";
    dot.classList.toggle("offline", !ready || !state.httpOnline);
    const label = $("#connectionStatus");
    if (label.textContent !== status) label.textContent = status;
    $("#receiverName").textContent = state.data?.deviceName || "CAATV";
  }

  function setTab(tab, options = {}) {
    if (!["home", "remote", "cast", "more"].includes(tab)) tab = "home";
    if (state.tab !== tab) cancelTouchpads();
    state.tab = tab;
    writeSetting(TAB_KEY, tab);
    $$(".tab-panel").forEach((panel) => panel.classList.toggle("hidden", panel.dataset.tab !== tab));
    $$("[data-tab-target]", $("#bottomNav")).forEach((button) => { button.classList.toggle("active", button.dataset.tabTarget === tab); button.setAttribute("aria-current", button.dataset.tabTarget === tab ? "page" : "false"); });
    if (options.scroll !== false) scrollTo({ top: 0, behavior: "smooth" });
    if (options.render !== false) {
      renderCurrentTab();
      renderMiniPlayer();
    }
  }

  function render() {
    updateConnection();
    setTab(state.tab, { scroll: false, render: false });
    renderHome();
    // Each mode preserves its interaction surface while status keeps updating.
    renderRemote();
    renderCast();
    renderMore();
    renderMiniPlayer();
    renderPlaybackTimerControl();
    syncNativeMediaSession();
  }

  function renderCurrentTab() {
    if (state.tab === "home") renderHome();
    if (state.tab === "remote") renderRemote();
    if (state.tab === "cast") renderCast();
    if (state.tab === "more") renderMore();
  }

  function renderHome() {
    const root = $("#tab-home");
    const cast = state.data?.cast || {};
    const queue = state.data?.castQueue?.items || [];
    const recent = state.data?.castHistory || [];
    const danmakuDialog = $("#bilibiliDialog");
    if (danmakuDialog?.open && (!cast.active || danmakuDialog.dataset.castId !== cast.id)) danmakuDialog.close();
    if (cast.active) {
      const duration = Number(cast.durationSeconds) || 0;
      const position = Number(cast.positionSeconds) || 0;
      const progress = duration > 0 ? Math.min(100, (position / duration) * 100) : 0;
      const paused = cast.status === "paused";
      const recoveryBusy = ["refreshing_source", "retrying"].includes(cast?.recovery?.state);
      const failed = cast.status === "error" || recoveryBusy;
	  const audioSelector = castAudioSelectorHTML(cast);
	  const qualitySelector = castQualitySelectorHTML(cast);
      root.innerHTML = `
        <div class="section-heading"><h1>正在播放</h1><span class="soft-badge">${escapeHTML(statusLabel(cast.status))}</span></div>
        <article class="hero now-playing">
          <div class="source-line"><span class="live-dot"></span>投屏播放</div>
          <h2 class="now-title">${escapeHTML(cast.title || "未命名内容")}</h2>
		  <p class="now-meta">${escapeHTML([cast.source || shortURL(cast.url), cast.qualityLabel || "", cast.receiverDisplayName || "电脑主显示器", statusLabel(cast.status)].filter(Boolean).join(" · "))}</p>
          ${castRecoveryHTML(cast, queue)}
		  ${qualitySelector}
          ${audioSelector}
          ${cast.backend === "mpv" ? audioGainHTML("cast", cast.id, cast.audioGain) : ""}
          ${cast.bilibili || (cast.source === "哔哩必连" && cast.mode === "media") ? '<button type="button" class="secondary wide" data-bilibili-open aria-haspopup="dialog" aria-controls="bilibiliDialog">B站弹幕</button>' : ""}
          ${duration ? `<label class="cast-timeline"><span><output data-cast-position-output>${formatTime(position)} / ${formatTime(duration)}</output><em>拖动快进</em></span><input type="range" min="0" max="${Math.floor(duration)}" step="1" value="${Math.floor(position)}" data-cast-position data-current-position="${Math.floor(position)}" aria-label="电脑播放器进度"></label>` : `<div class="progress"><span style="width:${progress}%"></span></div><div class="time-row"><span>${formatTime(position)}</span><span>直播 / 未知</span></div>`}
          <div class="transport">
            <button class="media-button" data-cast-control="previous" aria-label="上一条">${iconSVG("previous")}</button>
            <button class="media-button main" data-cast-control="${paused ? "resume" : "pause"}" aria-label="${recoveryBusy ? "正在恢复播放" : failed ? "播放失败，请先重试" : paused ? "播放" : "暂停"}" ${failed ? "disabled aria-busy=\"true\"" : ""}>${iconSVG(paused || failed ? "play" : "pause")}</button>
            <button class="media-button" data-cast-control="queue_next" aria-label="下一条">${iconSVG("next")}</button>
          </div>
          <div class="seek-control-row" aria-label="时间跳转">
            ${seekControlHTML(-1, 30, `data-cast-control="seek" data-cast-value="${Math.max(0, position - 30)}"`)}
            ${seekControlHTML(-1, 10, `data-cast-control="seek_back" ${holdSeekAttributes("cast", -1, position, duration)}`)}
            ${seekControlHTML(1, 10, `data-cast-control="seek_forward" ${holdSeekAttributes("cast", 1, position, duration)}`)}
            ${seekControlHTML(1, 30, `data-cast-control="seek" data-cast-value="${duration ? Math.min(duration, position + 30) : position + 30}"`)}
          </div>
          <div class="native-player-actions" aria-label="电脑播放器选项">
            ${iconLabelControlHTML("speed", "1×", 'data-cast-control="set_speed" data-cast-value="1"')}
            ${iconLabelControlHTML("speed", "1.5×", 'data-cast-control="set_speed" data-cast-value="1.5"')}
            ${iconLabelControlHTML("queue", queuePlaybackModeLabel(), 'data-playback-mode-open aria-haspopup="dialog" aria-controls="queuePlaybackModeDialog"')}
            ${iconLabelControlHTML("fullscreen", "播放器全屏", 'data-cast-control="fullscreen" aria-label="切换电脑播放器全屏"', "primary-native-action")}
          </div>
        </article>
        <section class="home-section">
          <div class="section-row"><h2>播放控制</h2><button data-tab-target="remote">完整遥控</button></div>
          <div class="quick-grid playback-quick-grid">
            ${actionTile("音量 −", "降低电脑音量", "volume-down", "cast", "volume_down")}
            ${actionTile("音量 +", "提高电脑音量", "volume-up", "cast", "volume_up")}
            ${actionTile("停止", "结束本次播放", "stop", "cast", "stop")}
          </div>
        </section>
        ${queue.length || state.data?.castQueue?.lastChange ? collectionHTML("接下来", queue.slice(0, 3), "queue") : ""}
        ${quickReplayHTML({ excludeURL: cast.url, limit: 4 })}`;
    } else if (miniPlaybackModel()) {
      const context = contextKind();
      root.innerHTML = `
        <div class="section-heading"><h1>正在播放</h1><span class="soft-badge">${escapeHTML(context.label || "当前内容")}</span></div>
        ${contextHTML(context)}
        ${quickReplayHTML({ limit: 4 })}`;
    } else {
      const launcherTiles = (state.data?.tvProfiles || []).slice(0, 4).map((item) =>
        actionTile(item.name, "全屏启动", "play", "tv", item.id)
      ).join("");
      root.innerHTML = `
        <div class="section-heading"><h1>首页</h1></div>
        <article class="hero idle">
          <div class="idle-device"><span class="idle-device-icon" aria-hidden="true">${iconSVG("fullscreen")}</span><span><p class="overline">已连接</p><h2>${escapeHTML(state.data?.deviceName || "电脑已就绪")}</h2></span></div>
          <div class="hero-actions">
            <button class="primary" data-tab-target="remote">打开遥控</button>
            <button class="secondary" data-tab-target="cast">投到电脑</button>
          </div>
        </article>
        ${launcherTiles ? `<section class="home-section"><div class="section-row"><h2>电视模式</h2>${state.data.tvProfiles.length > 4 ? '<a href="/host?tool=tv">查看全部</a>' : ""}</div><div class="quick-grid">${launcherTiles}</div></section>` : ""}
        ${recent.length ? quickReplayHTML({ limit: 4 }) : ""}`;
    }
  }

  function statusLabel(value = "") {
    return ({ playing: "播放中", paused: "已暂停", loading: "正在加载", loaded: "已加载", error: "播放失败" })[value] || "已连接";
  }

  async function bilibiliAction(action, button) {
    const dialog = $("#bilibiliDialog");
    const id = dialog.dataset.castId;
    const feedback = $("#bilibiliFeedback");
    const text = action === "show" ? $("#bilibiliText").value.trim() : undefined;
    if (action === "show" && (!text || [...text].length > 120)) {
      feedback.textContent = "请输入 1 至 120 个字";
      return;
    }
    button.disabled = true;
    feedback.textContent = action === "phone" ? "正在定位当前分P…" : "";
    try {
      const result = await request("/api/cast/bilibili", { method: "POST", body: JSON.stringify({ action, id, text }) });
      if (!dialog.open || dialog.dataset.castId !== id) return;
      if (action === "phone") {
        const url = new URL(result.url);
        if (!["https://www.bilibili.com", "https://live.bilibili.com"].includes(url.origin)) throw new Error("无法打开 B 站页面");
        location.assign(url.href);
      } else if (action === "show") {
        $("#bilibiliText").value = "";
        feedback.textContent = "已投送到接收端";
      } else {
        dialog.close();
        showToast("已在电脑打开 B 站播放器");
        await bootstrap({ quiet: true });
      }
    } catch (error) {
      feedback.textContent = error.message;
    } finally {
      button.disabled = false;
    }
  }

  function castQualitySelectorHTML(cast = {}) {
	const options = Array.isArray(cast.qualityOptions) ? cast.qualityOptions : [];
	const current = Number(cast.qualityCode) || 0;
	if (!current || !options.length) return "";
	const optionHTML = options.map((option) => {
	  const code = Number(option.code) || 0;
	  return `<option value="${code}" ${code === current ? "selected" : ""}>${escapeHTML(option.label || `画质 ${code}`)}</option>`;
	}).join("");
	return `<label class="now-output now-quality"><span><strong>清晰度</strong><small>当前实际 ${escapeHTML(cast.qualityLabel || `画质 ${current}`)}</small></span><select data-cast-quality data-current-quality="${current}" aria-label="Bilibili 投屏清晰度" ${options.length < 2 ? "disabled" : ""}>${optionHTML}</select></label>`;
  }

  function castRecoveryModel(cast = state.data?.cast || {}, queue = state.data?.castQueue?.items || []) {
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

  function castRecoveryHTML(cast = {}, queue = []) {
    const info = castRecoveryModel(cast, queue);
    if (!info) return "";
    const actions = [
      info.canRetry ? '<button type="button" data-cast-control="retry_failed">立即重试</button>' : "",
      info.canSkip ? '<button type="button" data-cast-control="skip_failed">跳过，播放下一条</button>' : "",
      info.canCancel ? '<button type="button" data-cast-control="cancel_recovery">停止自动处理</button>' : "",
    ].filter(Boolean).join("");
    const tone = info.positive ? " is-ok" : info.terminal ? " is-error" : " is-progress";
    const reason = info.reason ? `<em>${escapeHTML(info.reason)}</em>` : "";
    return `<section class="cast-recovery${tone}" aria-label="播放恢复"><span><small>${escapeHTML(info.actor)}</small><strong>${escapeHTML(info.message)}</strong>${reason}</span>${actions ? `<div>${actions}</div>` : ""}</section>`;
  }

  function observeCastRecovery(cast = {}) {
    const info = castRecoveryModel(cast, state.data?.castQueue?.items || []);
    const key = info ? [info.state, info.message, info.reason, info.updatedAt].join("|") : "";
    if (key === state.castRecoveryKey) return;
    state.castRecoveryKey = key;
    const live = $("#castRecoveryStatus");
    if (!live) return;
    live.setAttribute("role", info?.terminal ? "alert" : "status");
    live.textContent = info ? [info.message, info.reason].filter(Boolean).join("。") : "";
  }

  function actionTile(title, subtitle, icon, type, action) {
    const attr = ["launcher", "tv", "macro"].includes(type)
      ? `data-action-type="${type}" data-target-id="${escapeHTML(action)}"`
      : type === "cast" ? `data-cast-control="${action}"` : `data-action-type="${type}" data-action="${action}"`;
    return `<button class="action-tile" ${attr}><span class="tile-icon">${iconSVG(icon)}</span><span><strong>${escapeHTML(title)}</strong><br><small>${escapeHTML(subtitle)}</small></span></button>`;
  }

  function iconSVG(name) {
    const paths = {
      play: '<path d="M8 5.5v13l10-6.5z" fill="currentColor" stroke="none"/>',
      'play-pause': '<path d="M4 5v14l9-7z" fill="currentColor" stroke="none"/><path d="M16 6v12M20 6v12"/>',
      pause: '<path d="M7.5 5.5h3v13h-3zM13.5 5.5h3v13h-3z" fill="currentColor" stroke="none"/>',
      previous: '<path d="M7 6v12M17 6l-8 6 8 6z"/>',
      next: '<path d="M17 6v12M7 6l8 6-8 6z"/>',
      "seek-backward": '<path d="M9 7H5V3"/><path d="M5.6 7.1A8 8 0 1 1 4 13"/>',
      "seek-forward": '<path d="M15 7h4V3"/><path d="M18.4 7.1A8 8 0 1 0 20 13"/>',
      speed: '<path d="M5 17a8 8 0 1 1 14 0"/><path d="m12 13 4-4"/><path d="M8 17h8"/>',
      queue: '<path d="M9 7h10M9 12h10M9 17h10"/><path d="M5 7h.01M5 12h.01M5 17h.01"/>',
      captions: '<rect x="3.5" y="6" width="17" height="12" rx="2"/><path d="M10 10H8.5a2 2 0 0 0 0 4H10M17 10h-1.5a2 2 0 0 0 0 4H17"/>',
      "volume-off": '<path d="M4 10v4h3l4 3V7l-4 3H4zM15 10l5 5M20 10l-5 5"/>',
      "volume-down": '<path d="M5 10v4h3l4 3V7l-4 3H5zM15 10.5a3 3 0 0 1 0 3"/>',
      "volume-up": '<path d="M4 10v4h3l4 3V7l-4 3H4zM14 9a4 4 0 0 1 0 6M16.5 6.5a7.5 7.5 0 0 1 0 11"/>',
      fullscreen: '<path d="M8 4H4v4M16 4h4v4M20 16v4h-4M4 16v4h4"/>',
      stop: '<rect x="6.5" y="6.5" width="11" height="11" rx="1" fill="currentColor" stroke="none"/>',
      "chevron-up": '<path d="m7 14 5-5 5 5"/>',
      "chevron-down": '<path d="m7 10 5 5 5-5"/>',
      "chevron-left": '<path d="m14 7-5 5 5 5"/>',
      "chevron-right": '<path d="m10 7 5 5-5 5"/>',
    };
    return `<svg viewBox="0 0 24 24" aria-hidden="true">${paths[name] || paths.play}</svg>`;
  }

  function renderRemote() {
    if (state.mode !== "touchpad") touchpadCleanups.get($("#touchpad"))?.();
    const context = contextKind();
    $("#remoteContextLabel").textContent = context.label;
    $$("[data-mode]", $("#remoteModeTabs")).forEach((button) => { button.classList.toggle("active", button.dataset.mode === state.mode); button.setAttribute("aria-pressed", String(button.dataset.mode === state.mode)); });
    const fullscreenHTML = fullscreenControlsHTML(context);
    if (state.fullscreenRenderKey !== fullscreenHTML) {
      $("#remoteFullscreenControls").innerHTML = fullscreenHTML;
      state.fullscreenRenderKey = fullscreenHTML;
    }
    const stage = $("#remoteStage");
    if (state.mode === "dpad") {
      if (!$(".dpad-wrap", stage)) stage.innerHTML = dpadHTML();
    }
    else if (state.mode === "touchpad") {
      if ($("#touchpad", stage)) return;
      stage.innerHTML = `<div id="touchpad" class="touchpad"><div class="touchpad-hint">单指移动 · 轻点单击 · 双指滚动 · 长按拖动</div></div>`;
      setupTouchpad($("#touchpad"));
    } else if (state.mode === "keyboard") {
      if (!$("#keyboardText", stage)) stage.innerHTML = keyboardHTML();
    }
    else {
      // Keep an in-progress seek, volume adjustment or settings edit intact.
      if (stage.contains(document.activeElement) && document.activeElement.matches("input, select, textarea")) return;
      stage.innerHTML = `${contextBodyHTML(context)}${commonControlsHTML(context.kind)}`;
    }
  }

  function renderPlaybackSelectionSurfaces() {
    renderRemote();
    renderHome();
    renderMiniPlayer();
    renderPlaybackTimerControl();
    syncNativeMediaSession();
  }

  function foregroundVideoContext() {
    const window = state.data?.currentPlayback?.window || state.data?.foregroundWindow || {};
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

  function selectedBrowserSource() {
    const sources = freshBrowserSources();
    const selected = sources.find((source) => source.pageId === state.browserSourcePageId);
    const windowTitle = String(state.data?.currentPlayback?.window?.title || state.data?.foregroundWindow?.title || "").toLowerCase();
    const foreground = sources.find((source) => {
      const title = String(source.title || "").toLowerCase();
      return title && windowTitle && (windowTitle.includes(title) || title.includes(windowTitle));
    });
    return selected || foreground || sources.find((source) => source.player?.status === "playing") || sources[0] || null;
  }

  function browserSourceSite(source = {}) {
    const text = `${source.url || ""} ${source.title || ""}`.toLowerCase();
    if (/bilibili|哔哩哔哩/.test(text)) return { label: "Bilibili", bilibili: true };
    if (/youtube/.test(text)) return { label: "YouTube" };
    if (/douyin|抖音/.test(text)) return { label: "抖音" };
    if (/netflix/.test(text)) return { label: "Netflix" };
    return { label: shortURL(source.url) || "网页播放器" };
  }

  function browserCommandLabel(action = "") {
    return ({
      play_pause: "播放状态已切换", pause: "已暂停", resume: "已播放", restart: "已从头播放",
      seek: "进度已更新", seek_back: "已快退 10 秒", seek_back_30: "已快退 30 秒",
      seek_forward: "已快进 10 秒", seek_forward_30: "已快进 30 秒",
      prev_episode: "已触发上一项", next_episode: "已触发下一项", select_episode: "已切换选集", select_chapter: "已跳转章节", fullscreen: "已触发播放器全屏",
      speed_down: "播放速度已降低", speed_reset: "播放速度已恢复", speed_up: "播放速度已提高",
      captions_toggle: "字幕状态已切换", quality_menu: "清晰度菜单已打开", mute: "静音状态已切换",
      set_gain: "网页声音放大已更新", set_volume: "网页音量已更新", volume_up: "网页音量已提高", volume_down: "网页音量已降低",
    })[action] || "网页动作已执行";
  }

  function browserEpisodePickerHTML(source = {}) {
    const episodes = Array.isArray(source.episodes) ? source.episodes.filter((episode) => episode?.url) : [];
    if (!source.pageId || episodes.length < 2) return "";
    const currentPosition = episodes.findIndex((episode) => episode.current);
    const current = currentPosition >= 0 ? episodes[currentPosition] : null;
    const type = String(episodes.find((episode) => episode.type)?.type || "选集");
    const heading = /分\s*P/i.test(type) ? "分 P" : /播放列表/i.test(type) ? "播放列表" : "选集";
    const currentLabel = current?.index ? `${heading === "分 P" ? "P" : "第 "}${current.index}${heading === "分 P" ? "" : " 项"}` : (currentPosition >= 0 ? `第 ${currentPosition + 1} 项` : "可选择");
    const target = escapeHTML(source.pageId);
    const items = episodes.map((episode, index) => {
      const ordinal = episode.index || index + 1;
      const prefix = heading === "分 P" ? `P${ordinal}` : `${ordinal}.`;
      const title = String(episode.title || `${heading} ${ordinal}`);
      const label = title.toLowerCase().startsWith(prefix.toLowerCase()) ? title : `${prefix} ${title}`;
      return `<button type="button" class="browser-episode-item ${episode.current ? "current" : ""}" data-action-type="browser_episode" data-action="select" data-target-id="${target}" data-text="${escapeHTML(episode.url)}" data-success="正在切换到 ${escapeHTML(label)}" data-refresh="true" aria-current="${episode.current ? "true" : "false"}" aria-label="${episode.current ? `当前播放 ${escapeHTML(label)}` : `切换到 ${escapeHTML(label)}`}" ${episode.current ? "disabled" : ""}><span><strong>${escapeHTML(label)}</strong><small>${episode.current ? "当前播放" : escapeHTML(type)}</small></span><em>${episode.current ? "当前" : "播放"}</em></button>`;
    }).join("");
    return `<details class="browser-episodes" data-browser-episodes="${target}" ${state.episodePickerOpen.has(source.pageId) ? "open" : ""}><summary><span>${escapeHTML(heading)}</span><em>${escapeHTML(currentLabel)} · ${episodes.length} 项</em></summary><div class="browser-episode-list">${items}</div></details>`;
  }

  function browserChapterPickerHTML(source = {}) {
    const chapters = Array.isArray(source.chapters) ? source.chapters.filter((chapter) => chapter?.title && Number.isFinite(Number(chapter.startSeconds)) && Number(chapter.startSeconds) >= 0) : [];
    if (!source.pageId || chapters.length < 2) return "";
    const position = Math.max(0, Number(source.player?.positionSeconds) || 0);
    const currentIndex = browserChapterIndex(chapters, position);
    const current = currentIndex >= 0 ? chapters[currentIndex] : null;
    const target = escapeHTML(source.pageId);
    const items = chapters.map((chapter, index) => {
      const start = Math.max(0, Number(chapter.startSeconds) || 0);
      const nextStart = Number(chapters[index + 1]?.startSeconds);
      const reportedEnd = Number(chapter.endSeconds);
      const end = Number.isFinite(nextStart) && nextStart > start
        ? nextStart
        : (Number.isFinite(reportedEnd) && reportedEnd > start ? reportedEnd : start);
      const isCurrent = index === currentIndex;
      const title = String(chapter.title);
      const range = end > start ? `${formatTime(start)} – ${formatTime(end)}` : formatTime(start);
      return `<button type="button" class="browser-episode-item ${isCurrent ? "current" : ""}" data-action-type="browser_chapter" data-action="seek" data-target-id="${target}" data-value="${start}" data-success="正在跳到 ${escapeHTML(title)}" data-refresh="true" aria-current="${isCurrent ? "true" : "false"}" aria-label="${isCurrent ? `当前章节 ${escapeHTML(title)}` : `跳到章节 ${escapeHTML(title)}`}，${formatTime(start)}" ${isCurrent ? "disabled" : ""}><span><strong>${escapeHTML(title)}</strong><small>${range}</small></span><em>${isCurrent ? "当前" : "跳转"}</em></button>`;
    }).join("");
    const summary = current ? `${current.title} · ${currentIndex + 1}/${chapters.length}` : `${chapters.length} 章`;
    const key = `chapter:${source.pageId}`;
    return `<details class="browser-episodes browser-chapters" data-browser-episodes="${escapeHTML(key)}" ${state.episodePickerOpen.has(key) ? "open" : ""}><summary><span>章节</span><em>${escapeHTML(summary)}</em></summary><div class="browser-episode-list">${items}</div></details>`;
  }

  function browserChapterIndex(chapters, position) {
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

  function browserCommandResultHTML(source = {}) {
    const result = source.commandResult;
    const at = new Date(result?.updatedAt || 0).getTime();
    if (!result || !at || Date.now() - at > 22000) return "";
    const label = browserCommandLabel(result.action);
    const position = Number(result.positionSeconds) || 0;
    const detail = result.status === "failed"
      ? `未执行 · ${result.message || label}`
      : result.status === "fallback"
        ? `已发送网页快捷键 · ${result.message || label}`
        : `网页已确认 · ${label}${position > 0 && /seek|restart|chapter/.test(result.action) ? `，当前 ${formatTime(position)}` : ""}`;
    return `<p class="playback-command-result ${result.status === "failed" ? "is-error" : result.status === "fallback" ? "is-fallback" : "is-applied"}" aria-label="最近网页执行结果">${escapeHTML(detail)}</p>`;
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

  function automaticActionTime(value) {
    const date = new Date(value || 0);
    if (!Number.isFinite(date.getTime()) || date.getTime() <= 0) return "刚刚";
    return date.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" });
  }

  function automaticActionsForSource(source = {}) {
    const site = playbackSiteKey(source);
    return site ? (state.data?.automaticActions || []).filter((action) => action.site === site) : [];
  }

  function recentAutomaticActionHint(source = {}) {
    const action = automaticActionsForSource(source)[0];
    const at = new Date(action?.at || 0).getTime();
    if (!at || Date.now() - at > 5 * 60 * 1000) return "";
    return action.error ? "自动设置未完成" : "刚刚自动调整";
  }

  function playbackAutomaticActionsHTML(source = {}) {
    const actions = automaticActionsForSource(source).slice(0, 2);
    if (!actions.length) return "";
    return `<section class="playback-automation" aria-label="最近自动操作"><div class="playback-automation-head"><strong>最近自动操作</strong><small>${escapeHTML(automaticActionTime(actions[0].at))}</small></div>${actions.map((action) => {
      const effects = Array.isArray(action.effects) ? action.effects.filter(Boolean) : [];
      const stateLabel = action.undone ? "已撤销" : action.error ? (effects.length ? "部分完成" : "未执行") : "已自动完成";
      const summary = effects.length ? effects.join(" · ") : action.error || "没有改变当前播放";
      const detail = [action.reason, action.error && effects.length ? action.error : ""].filter(Boolean).join(" · ");
      const undo = action.canUndo ? `<button type="button" data-automatic-action-undo="${escapeHTML(action.id)}">撤销这次音量调整</button>` : "";
      return `<div class="playback-automation-item"><span>${escapeHTML(stateLabel)}</span><strong>${escapeHTML(summary)}</strong><small>${escapeHTML(detail)}</small>${undo}</div>`;
    }).join("")}</section>`;
  }

  function playbackRuleSessionHTML(source = {}) {
    const rule = playbackRuleForSource(source);
    if (!rule || !source.playbackRuleOverridden || !source.pageId) return "";
    return `<div class="playback-rule-session" aria-label="本次播放设置"><span><strong>本次播放使用手动设置</strong><small>倍速和字幕不会被本站默认改回</small></span><button type="button" data-playback-rule-resume="${escapeHTML(source.pageId)}">恢复本站默认</button></div>`;
  }

  function playbackRuleEditorHTML(source = {}) {
    const rule = playbackRuleForSource(source);
    const player = source.player || {};
    const displays = state.data?.displays || [];
    const initialRate = rule ? Number(rule.playbackRate || 0) : Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
    const standardRates = [0, .75, 1, 1.25, 1.5, 1.75, 2];
    const rates = standardRates.includes(initialRate) ? standardRates : [...standardRates, initialRate].sort((a, b) => a - b);
    const rateOptions = rates.map((rate) => `<option value="${rate}" ${Math.abs(rate - initialRate) < .01 ? "selected" : ""}>${rate ? `${Number(rate.toFixed(2))}×` : "不指定"}</option>`).join("");
    const captions = rule?.captions || (player.captionsAvailable ? (player.captionsEnabled ? "on" : "off") : "keep");
    const displayOptions = [`<option value="">不自动移屏</option>`, ...displays.map((display) => `<option value="${escapeHTML(display.id)}" ${rule?.targetDisplayId === display.id ? "selected" : ""}>E${escapeHTML(display.index)} · ${escapeHTML(display.alias || display.name || "显示器")}</option>`)].join("");
    const summary = rule ? [rule.playbackRate ? `${Number(rule.playbackRate.toFixed(2))}×` : "", rule.captions === "on" ? "字幕开" : rule.captions === "off" ? "字幕关" : "", rule.targetDisplayId ? `E${escapeHTML(displays.find((display) => display.id === rule.targetDisplayId)?.index || "?")}` : "", rule.autoFullscreen ? "自动全屏" : "", rule.autoAudioFocus ? "声音聚焦" : ""].filter(Boolean).join(" · ") : "未设置";
    return `<form class="playback-rule-form" data-playback-rule-form data-url="${escapeHTML(source.url || "")}" data-label="${escapeHTML(browserSourceSite(source).label)}"><div class="playback-rule-head"><span><strong>本站默认</strong><small>${escapeHTML(summary)}</small></span></div><div class="playback-rule-fields"><label><span>倍速</span><select name="playbackRate">${rateOptions}</select></label><label><span>字幕</span><select name="captions"><option value="keep" ${captions === "keep" ? "selected" : ""}>不指定</option><option value="on" ${captions === "on" ? "selected" : ""}>自动开启</option><option value="off" ${captions === "off" ? "selected" : ""}>自动关闭</option></select></label><label class="playback-rule-display"><span>播放屏幕</span><select name="targetDisplayId">${displayOptions}</select></label><label class="playback-rule-toggle"><input type="checkbox" name="autoFullscreen" ${rule?.autoFullscreen ? "checked" : ""}><span>播放时自动全屏</span></label><label class="playback-rule-toggle"><input type="checkbox" name="autoAudioFocus" ${rule?.autoAudioFocus ? "checked" : ""}><span>播放时压低其他应用，停止后恢复</span></label></div><div class="playback-rule-actions"><button class="primary-action" type="submit">保存本站默认</button>${rule ? `<button type="button" data-playback-rule-delete="${escapeHTML(rule.site)}">清除</button>` : ""}</div></form>`;
  }

  function browserPlaybackSettingsHTML(explicitSource = null) {
    const info = explicitSource?.player ? { source: explicitSource, player: explicitSource.player } : browserPlayerForForegroundVideo();
    if (!info) return "";
    const { source, player } = info;
    const rate = Math.max(.25, Math.min(4, Number(player.playbackRate) || 1));
    const rateLabel = `${Number(rate.toFixed(2))}×`;
    const sessionHint = source.playbackRuleOverridden && playbackRuleForSource(source) ? "本次手动" : recentAutomaticActionHint(source);
    const meta = [rateLabel, player.captionsAvailable ? `字幕${player.captionsEnabled ? "开" : "关"}` : "", player.qualityLabel || "", sessionHint].filter(Boolean).join(" · ");
    const target = escapeHTML(source.pageId);
    const captions = player.captionsAvailable ? `<button data-action-type="video" data-action="video_captions_toggle" data-target-id="${target}" data-refresh="true">${player.captionsEnabled ? "关闭字幕" : "开启字幕"}</button>` : "";
    const quality = player.qualityAvailable ? `<button data-action-type="video" data-action="video_quality_menu" data-target-id="${target}">清晰度${player.qualityLabel ? ` · ${escapeHTML(player.qualityLabel)}` : ""}</button>` : "";
    return `<details class="playback-settings" ${state.playbackSettingsOpen ? "open" : ""}><summary><span>播放设置</span><em>${escapeHTML(meta || "网页播放器")}</em></summary><div class="context-actions playback-setting-actions"><button data-action-type="video" data-action="video_speed_down" data-target-id="${target}" data-refresh="true">速度 −</button><button data-action-type="video" data-action="video_speed_reset" data-target-id="${target}" data-refresh="true">恢复 1×</button><button data-action-type="video" data-action="video_speed_up" data-target-id="${target}" data-refresh="true">速度 +</button>${captions}${quality}</div>${sourceVolumeHTML("browser", source.pageId, player.volume, player.muted, "当前网页音量")}${player.gainAvailable ? audioGainHTML("browser", source.pageId, player.audioGain) : ""}${playbackRuleSessionHTML(source)}${playbackAutomaticActionsHTML(source)}${playbackRuleEditorHTML(source)}</details>`;
  }

  async function savePlaybackRule(form) {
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
      showToast("已保存本站播放习惯");
      renderRemote();
    } catch (error) {
      showToast(error.message);
    } finally {
      submit.disabled = false;
    }
  }

  async function deletePlaybackRule(site) {
    try {
      const result = await request(`/api/playback/rules?site=${encodeURIComponent(site)}`, { method: "DELETE" });
      state.data.playbackRules = result.playbackRules || [];
      showToast("已清除本站默认");
      renderRemote();
    } catch (error) { showToast(error.message); }
  }

  async function resumePlaybackRuleForSession(pageId, button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/playback/rules/session", { method: "POST", body: JSON.stringify({ pageId, overridden: false }) });
      showToast("已恢复本站默认");
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function undoAutomaticAction(actionId, button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      const result = await request("/api/playback/rules/automatic-action", { method: "POST", body: JSON.stringify({ id: actionId, action: "undo" }) });
      state.data.automaticActions = result.automaticActions || [];
      showToast("已恢复其他应用音量，本次播放不再自动压低");
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  function mediaSessionLabel(session = {}) {
    const id = String(session.appId || session.id || "");
    const text = id.toLowerCase();
    if (text.includes("playbridge")) return "PlayBridge";
    if (text.includes("spotify")) return "Spotify";
    if (text.includes("chrome")) return "Chrome";
    if (text.includes("edge")) return "Edge";
    if (text.includes("firefox")) return "Firefox";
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

  function audioGainHTML(kind, targetId, gain = 1) {
    const value = Number(gain) || 1;
    const options = [1, 1.25, 1.5, 2].map(level =>
      '<option value="' + level + '"' + (level === value ? ' selected' : '') + '>' + Math.round(level * 100) + '%</option>'
    ).join("");
    return '<label class="now-output now-audio-output"><span><strong>声音放大</strong></span><select data-audio-gain="' + kind + '" data-gain-target="' + escapeHTML(targetId) + '" data-current-gain="' + value + '">' + options + '</select></label>';
  }

  function volumePercent(value) {
    return Math.round(Math.max(0, Math.min(1, Number(value) || 0)) * 100);
  }

  function audioDevices() {
    return state.data?.audioRouting?.devices || [];
  }

  function audioDeviceOptionsHTML(selected = "") {
    return `<option value="" ${selected ? "" : "selected"}>跟随系统默认</option>${audioDevices().map((device) => `<option value="${escapeHTML(device.id)}" ${device.id === selected ? "selected" : ""}>${escapeHTML(device.name || "音频输出")}${device.default ? "（默认）" : ""}</option>`).join("")}`;
  }

  function defaultAudioDeviceOptionsHTML(selected = "") {
    return audioDevices().map((device) => `<option value="${escapeHTML(device.id)}" ${device.id === selected ? "selected" : ""}>${escapeHTML(device.name || "音频输出")}${device.default ? "（当前）" : ""}</option>`).join("");
  }

  function castAudioSelectorHTML(cast = {}) {
    const devices = audioDevices();
    const media = String(cast.mode || "").toLowerCase() === "media";
    const mpvAvailable = Boolean(state.data?.castCompatibility?.mpv?.available) || String(cast.backend || "").toLowerCase() === "mpv";
    const enabled = media && mpvAvailable && devices.length > 1;
    let status = `当前 ${cast.audioDeviceName || "跟随系统默认"}`;
    if (!media) status = "网页投屏由浏览器管理声音去向";
    else if (!devices.length) status = "暂未检测到可用扬声器";
    else if (!mpvAvailable) status = "需要可用的 mpv 才能为投屏指定扬声器";
    else if (devices.length < 2) status = `当前 ${cast.audioDeviceName || devices[0]?.name || "系统默认"} · 连接第二个扬声器后可切换`;
    else if (String(cast.backend || "").toLowerCase() !== "mpv") status += " · 选择后自动切到 mpv 并保持进度";
    const options = devices.length ? audioDeviceOptionsHTML(cast.audioDeviceId || "") : '<option value="">没有可用扬声器</option>';
    return `<label class="now-output now-audio-output"><span><strong>声音去向</strong><small>${escapeHTML(status)}</small></span><select aria-label="当前投屏声音去向" data-cast-audio-device data-current-device-id="${escapeHTML(cast.audioDeviceId || "")}" ${enabled ? "" : "disabled"}>${options}</select></label>`;
  }

  function audioApplicationHTML(application) {
    const label = audioApplicationLabel(application);
    const selected = application.routeDeviceId || "";
    return `<article class="audio-route-row"><span><strong>${escapeHTML(label)}</strong><small>当前从 ${escapeHTML(application.deviceName || "系统默认")} 播放 · ${volumePercent(application.volume)}%${application.muted ? " · 静音" : ""}</small></span><label><span class="sr-only">${escapeHTML(label)} 声音去向</span><select data-audio-route data-process-id="${Number(application.processId) || 0}" data-current-device-id="${escapeHTML(selected)}">${audioDeviceOptionsHTML(selected)}</select></label></article>`;
  }

  function mediaSessionAudioApplication(session = {}) {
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

  function mediaSessionAudioRouteHTML(session = {}) {
    const devices = audioDevices();
    const application = mediaSessionAudioApplication(session);
    const enabled = devices.length > 1 && Boolean(application?.processId);
    const status = devices.length < 2
      ? "连接第二个扬声器后可切换"
      : (application ? `当前从 ${application.deviceName || "系统默认"} 播放 · 按应用生效` : "开始播放后检测应用输出");
    const options = application
      ? audioDeviceOptionsHTML(application.routeDeviceId || "")
      : `<option value="">${escapeHTML(devices.length < 2 ? "需要至少两个输出设备" : "等待应用开始播放")}</option>`;
    return `<label class="source-output"><span><strong>声音去向</strong><small>${escapeHTML(status)}</small></span><select aria-label="${escapeHTML(mediaSessionLabel(session))} 声音去向" data-audio-route data-process-id="${Number(application?.processId) || 0}" data-current-device-id="${escapeHTML(application?.routeDeviceId || "")}" ${enabled ? "" : "disabled"}>${options}</select></label>`;
  }

  function runningApplicationHTML(application) {
    const process = String(application.processName || "应用");
    const title = String(application.title || process);
    const meta = `${process} · PID ${Number(application.processId) || 0}${Number(application.windowCount) > 1 ? ` · ${Number(application.windowCount)} 个窗口` : ""}`;
    const actions = application.protected
      ? `<em class="task-protected">已保护</em>`
      : `<div class="task-actions"><button type="button" data-application-action="close" data-process-id="${Number(application.processId) || 0}" data-process-name="${escapeHTML(process)}" data-application-title="${escapeHTML(title)}">关闭</button><button type="button" class="force" data-application-action="force_kill" data-process-id="${Number(application.processId) || 0}" data-process-name="${escapeHTML(process)}" data-application-title="${escapeHTML(title)}">强制结束</button></div>`;
    return `<article class="task-row ${application.protected ? "protected" : ""}"><span><strong>${escapeHTML(title)}</strong><small>${escapeHTML(application.protectedReason || meta)}</small></span>${actions}</article>`;
  }

  function applicationManagerHTML() {
    const applications = state.data?.runningApplications || [];
    const error = state.data?.applicationError || "";
    if (!applications.length && !error) return "";
    const summary = error || `${applications.length} 个窗口应用`;
    const content = applications.length
      ? `<div class="task-list">${applications.map(runningApplicationHTML).join("")}</div>`
      : `<div class="empty-state compact">${escapeHTML(error || "当前没有可管理的窗口应用")}</div>`;
    return `<section class="more-group"><details class="task-manager application-manager"><summary><span><strong>应用管理</strong><small>关闭无响应或暂时不用的电脑应用</small></span><em>${escapeHTML(summary)}</em></summary>${content}<p class="task-warning">优先使用“关闭”；强制结束可能丢失未保存内容。</p></details></section>`;
  }

  function scheduledPowerStatus(schedule = state.data?.scheduledShutdown || {}) {
    if (!schedule.active) return "未设置定时任务";
    const label = schedule.label || (schedule.action === "restart" ? "重启" : "关机");
    const at = new Date(schedule.shutdownAt || 0);
    const timeLabel = Number.isFinite(at.getTime()) ? at.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" }) : "稍后";
    return `已设置 ${timeLabel} ${label}`;
  }

  function powerManagerHTML() {
    const schedule = state.data?.scheduledShutdown || {};
    return `<section class="more-group power-manager"><div class="more-group-head"><h2>电脑与电源</h2><span>${escapeHTML(scheduledPowerStatus(schedule))}</span></div><div class="power-screen-actions"><button type="button" class="power-wake" data-system-power="display_on"><strong>打开屏幕</strong><small>关屏后从这里恢复</small></button><button type="button" data-system-power="display_off"><strong>关闭屏幕</strong><small>按住确认</small></button><button type="button" data-system-power="lock"><strong>锁定电脑</strong><small>保留运行状态</small></button><button type="button" data-system-power="sleep"><strong>睡眠</strong><small>按住确认</small></button></div><details class="task-manager power-extra"><summary><span><strong>定时与关机</strong><small>设置倒计时或立即重启、关机</small></span></summary><form class="power-schedule" data-power-schedule><label><span>自定义时间</span><span class="power-minute-field"><input type="number" min="1" max="720" step="1" value="30" inputmode="numeric" data-power-minutes><em>分钟</em></span></label><div><button type="submit" data-power-schedule-action="shutdown">定时关机</button><button type="submit" data-power-schedule-action="restart">定时重启</button></div></form><div class="power-danger-actions"><button type="button" data-system-power="restart">立即重启</button><button type="button" data-system-power="shutdown">立即关机</button>${schedule.active ? '<button type="button" data-system-power="shutdown_cancel">取消定时</button>' : ""}</div><p class="task-warning">关机、重启、睡眠与关屏需要持续按住 1.2 秒，避免误触。</p></details></section>`;
  }

  async function controlSystemPower(button) {
    const action = button.dataset.systemPower || "";
    const copy = {
      display_on: ["打开屏幕", "已发送亮屏信号", ""],
      display_off: ["关闭屏幕", "屏幕将关闭；手机仍可继续控制，并可用“打开屏幕”恢复。", "屏幕已关闭"],
      lock: ["锁定电脑", "电脑将回到锁屏界面，后台服务保持运行。", "电脑已锁定"],
      sleep: ["让电脑睡眠", "睡眠后需要由电脑硬件或局域网唤醒能力恢复。", "电脑即将睡眠"],
      restart: ["立即重启", "所有应用将关闭，未保存内容可能丢失。", "电脑即将重启"],
      shutdown: ["立即关机", "所有应用将关闭，未保存内容可能丢失。", "电脑即将关机"],
      shutdown_cancel: ["取消定时", "", "已取消定时任务"],
    }[action];
    if (!copy) return;
    const dangerous = ["display_off", "sleep", "restart", "shutdown"].includes(action);
    if (dangerous && !await confirmPowerAction(copy[0], copy[1])) return;
    const ok = await performAction({ type: "system", action, confirm: dangerous }, { button, success: copy[2] || copy[0] });
    if (ok && !["shutdown", "restart", "sleep"].includes(action)) await bootstrap({ quiet: true });
  }

  async function scheduleSystemPower(form, action) {
    const input = $("[data-power-minutes]", form);
    const minutes = Math.round(Number(input?.value));
    if (!Number.isFinite(minutes) || minutes < 1 || minutes > 720) {
      showToast("请输入 1 到 720 分钟");
      input?.focus();
      return;
    }
    const label = action === "restart" ? "重启" : "关机";
    if (!await confirmPowerAction(`定时${label}`, `确认 ${minutes} 分钟后自动${label}？`)) return;
    const button = form.querySelector(`[data-power-schedule-action="${action}"]`);
    const ok = await performAction({ type: "system", action: `${action}_schedule_${minutes * 60}`, confirm: true }, { button, success: `已设置 ${minutes} 分钟后${label}` });
    if (ok) await bootstrap({ quiet: true });
  }

  function sourceVolumeHTML(kind, targetId, volume, muted, label = "内容音量") {
    const value = volumePercent(volume);
    const target = escapeHTML(targetId || "");
    const session = kind === "media_session";
    const actionType = session ? "media_session" : "video";
    const muteAction = session ? "toggle_mute" : "video_page_mute";
    return `<div class="source-volume ${muted ? "is-muted" : ""}"><button type="button" aria-label="${muted ? "取消静音" : "静音"}" aria-pressed="${muted ? "true" : "false"}" data-action-type="${actionType}" data-action="${muteAction}" data-target-id="${target}" data-refresh="true">${muted ? "已静音" : "静音"}</button><label><span><span>${escapeHTML(label)}</span><output data-volume-output>${value}%</output></span><input type="range" min="0" max="100" step="1" value="${value}" aria-label="${escapeHTML(label)}" data-source-volume="${session ? "media_session" : "browser"}" data-volume-target-id="${target}"></label></div>`;
  }

  function mediaSessionTimelineHTML(session = {}) {
    const duration = Math.max(0, Math.floor(Number(session.durationSeconds) || 0));
    if (!session.canSeek || duration <= 0) return "";
    const position = Math.max(0, Math.min(duration, Math.floor(Number(session.positionSeconds) || 0)));
    const target = escapeHTML(session.id || "");
    const label = `${mediaSessionLabel(session)} 播放进度`;
    return `<label class="source-timeline"><span><span>播放进度</span><output data-media-position-output>${formatTime(position)} / ${formatTime(duration)}</output></span><input type="range" min="0" max="${duration}" step="1" value="${position}" aria-label="${escapeHTML(label)}" data-media-session-position data-target-id="${target}" data-current-position="${position}"></label>`;
  }

  function selectedMediaSession() {
    const sessions = state.data?.mediaSessions || [];
    const selected = sessions.find((session) => session.id === state.mediaSessionId);
    if (selected) return selected;
    return sessions.find((session) => session.status === "playing") || sessions.find((session) => session.active) || sessions[0] || null;
  }

  function mediaSessionAudioKey(session = {}) {
    return String(session.audioProcess || session.appId || session.id || "").toLowerCase().replace(/\.exe$/, "");
  }

  function canDuckOtherMedia(sessions, activeSession) {
    if (!activeSession || activeSession.status !== "playing") return false;
    const targetKey = mediaSessionAudioKey(activeSession);
    return sessions.some((session) => session.id !== activeSession.id
      && session.status === "playing"
      && session.volumeAvailable
      && !session.muted
      && Number(session.volume) > .18
      && mediaSessionAudioKey(session) !== targetKey);
  }

  function mediaGroupActionsHTML(sessions, activeSession) {
    if (sessions.length < 2 || !activeSession) return "";
    const playing = sessions.filter((session) => session.status === "playing");
    const restoreCount = Number(state.data?.mediaGroup?.restoreCount) || 0;
    const audioRestoreCount = Number(state.data?.mediaGroup?.audioRestoreCount) || 0;
    const audioFocused = state.data?.mediaGroup?.audioFocusTargetId === activeSession.id && audioRestoreCount > 0;
    const focusUseful = activeSession.status !== "playing" || playing.some((session) => session.id !== activeSession.id);
    const duckUseful = canDuckOtherMedia(sessions, activeSession);
    const restore = restoreCount > 0
      ? `<button type="button" data-action-type="media_group" data-action="resume_paused" data-success="已恢复 ${restoreCount} 个播放来源" data-refresh="true">恢复 ${restoreCount} 个</button>`
      : "";
    const restoreAudio = audioRestoreCount > 0
      ? `<button type="button" data-action-type="media_group" data-action="restore_ducked" data-success="已恢复 ${audioRestoreCount} 个应用音量" data-refresh="true">恢复音量 ${audioRestoreCount}</button>`
      : "";
    const duckLabel = audioFocused && !duckUseful ? "声音已突出" : "压低其他";
    return `<div class="media-group-actions" aria-label="多来源播放控制"><button type="button" data-action-type="media_group" data-action="pause_all" data-success="已暂停全部播放来源" data-refresh="true" ${playing.length ? "" : "disabled"}>全部暂停</button>${restore}${restoreAudio}<button type="button" class="primary-group-action" data-action-type="media_group" data-action="focus_session" data-target-id="${escapeHTML(activeSession.id)}" data-success="现在只播放 ${escapeHTML(mediaSessionLabel(activeSession))}" data-refresh="true" ${focusUseful ? "" : "disabled"}>只播当前</button><button type="button" data-action-type="media_group" data-action="duck_others" data-target-id="${escapeHTML(activeSession.id)}" data-success="已突出 ${escapeHTML(mediaSessionLabel(activeSession))}，其他应用降到 15%" data-refresh="true" aria-pressed="${audioFocused ? "true" : "false"}" ${duckUseful ? "" : "disabled"}>${duckLabel}</button></div>`;
  }

  function explicitPlaybackContext() {
    const explicitBrowserSource = freshBrowserSources().find((source) => source.pageId === state.browserSourcePageId);
    if (explicitBrowserSource) return { kind: "browser_player", label: browserSourceSite(explicitBrowserSource).label, browserSource: explicitBrowserSource };
    const explicitMediaSession = (state.data?.mediaSessions || []).find((session) => session.id === state.mediaSessionId);
    if (explicitMediaSession) return { kind: "media_session", label: mediaSessionLabel(explicitMediaSession), session: explicitMediaSession };
    return null;
  }

  function foregroundBrowserProcess() {
    const win = state.data?.foregroundWindow || {};
    const process = String(win.processName || win.process || "").toLowerCase().replace(/\.exe$/, "");
    return /chrome|edge|firefox|browser|brave|vivaldi|opera|^arc$/.test(process) ? process : "";
  }

  function contextKind() {
    const explicit = explicitPlaybackContext();
    if (explicit) return explicit;
    if (state.data?.cast?.active) return { kind: "player", label: "正在播放" };
    const video = foregroundVideoContext();
    if (video) return { kind: "video", label: video.site, video };
    const text = `${state.data?.foregroundWindow?.processName || state.data?.foregroundWindow?.process || ""} ${state.data?.foregroundWindow?.title || ""}`.toLowerCase();
    const playing = (state.data?.mediaSessions || []).find((session) => session.status === "playing");
    if (playing) return { kind: "media_session", label: mediaSessionLabel(playing), session: playing };
    const browserSource = selectedBrowserSource();
    if (browserSource) return { kind: "browser_player", label: browserSourceSite(browserSource).label, browserSource };
    const browser = foregroundBrowserProcess();
    const foregroundSession = browser && (state.data?.mediaSessions || []).find(session =>
      mediaSessionAudioKey(session) === browser && session.status === "paused");
    if (foregroundSession) return { kind: "media_session", label: mediaSessionLabel(foregroundSession), session: foregroundSession };
    if (browser || /chrome|edge|firefox|browser/.test(text)) return { kind: "browser", label: "浏览器" };
    const session = selectedMediaSession();
    if (session) return { kind: "media_session", label: mediaSessionLabel(session), session };
    return { kind: "desktop", label: "电脑" };
  }

  function miniPlaybackModel() {
    const context = contextKind();
    const cast = state.data?.cast || {};
    if (context.kind === "player" && cast.active) {
      const paused = cast.status === "paused";
      return {
        kind: "cast",
        targetId: cast.id || "",
        title: cast.title || "正在投屏",
		meta: [cast.source || shortURL(cast.url), cast.qualityLabel || "", statusLabel(cast.status)].filter(Boolean).join(" · "),
        position: Number(cast.positionSeconds) || 0,
        duration: Number(cast.durationSeconds) || 0,
        playing: !paused,
        canToggle: cast.status !== "error",
        toggleAttributes: `data-cast-control="${paused ? "resume" : "pause"}"`,
      };
    }

    if (context.kind === "browser_player") {
      const source = context.browserSource || selectedBrowserSource() || {};
      const player = source.player || {};
      const count = freshBrowserSources().length;
      const playing = player.status === "playing";
      return {
        kind: "browser",
        targetId: source.pageId || "",
        title: source.title || "网页播放器",
        meta: [browserSourceSite(source).label, count > 1 ? `${count} 个网页播放器` : "", statusLabel(player.status)].filter(Boolean).join(" · "),
        position: Number(player.positionSeconds) || 0,
        duration: Number(player.durationSeconds) || 0,
        playing,
        canToggle: Boolean(source.pageId),
        toggleAttributes: `data-action-type="video" data-action="space" data-target-id="${escapeHTML(source.pageId || "")}" data-refresh="true"`,
      };
    }

    if (context.kind === "video") {
      const video = context.video || foregroundVideoContext() || {};
      return {
        kind: "video",
        title: video.title || "当前视频",
        meta: `${video.site || "视频"} · 前台播放`,
        position: 0,
        duration: 0,
        playing: null,
        canToggle: true,
        toggleAttributes: 'data-action-type="video" data-action="space" data-refresh="true"',
      };
    }

    if (context.kind === "media_session") {
      const session = context.session || selectedMediaSession() || {};
      const sessions = state.data?.mediaSessions || [];
      const playing = session.status === "playing";
      const canToggle = playing ? session.canPause : session.canPlay;
      return {
        kind: "media",
        targetId: session.id || "",
        title: session.title || "系统媒体",
        meta: [mediaSessionLabel(session), sessions.length > 1 ? `${sessions.length} 个播放来源` : "", statusLabel(session.status)].filter(Boolean).join(" · "),
        position: Number(session.positionSeconds) || 0,
        duration: Number(session.durationSeconds) || 0,
        playing,
        canToggle: Boolean(session.id) && Boolean(canToggle),
        toggleAttributes: `data-action-type="media_session" data-action="play_pause" data-target-id="${escapeHTML(session.id || "")}" data-refresh="true"`,
      };
    }
    return null;
  }

  function syncNativeMediaSession({ clear = false } = {}) {
    const native = window.CAATVNative;
    const model = clear ? null : miniPlaybackModel();
    const available = Boolean(state.data?.paired && state.token && model);
    if (available && !state.nativeMediaSessionActive && typeof native?.configureMediaSession === "function") {
      try {
        native.configureMediaSession(JSON.stringify({ origin: location.origin, token: state.token }));
        state.nativeMediaSessionActive = true;
      } catch {}
      return;
    }
    if (state.nativeMediaSessionActive && typeof native?.clearMediaSession === "function") {
      try { native.clearMediaSession(); } catch {}
    }
    state.nativeMediaSessionActive = false;
  }

  function renderMiniPlayer() {
    const root = $("#miniPlayer");
    const shell = $("#remoteScreen");
    if (!root || !shell) return;
    const model = miniPlaybackModel();
    const fullControlVisible = model?.kind === "cast"
      ? state.tab === "home" || (state.tab === "remote" && state.mode === "context")
      : state.tab === "home" || (state.tab === "remote" && state.mode === "context");
    const shouldShow = Boolean(model) && !fullControlVisible;
    root.classList.toggle("hidden", !shouldShow);
    shell.classList.toggle("has-mini-player", shouldShow);
    if (!shouldShow) {
      root.replaceChildren();
      return;
    }

    const progress = model.duration > 0 ? Math.min(100, Math.max(0, (model.position / model.duration) * 100)) : 0;
    const timeMeta = model.duration > 0 ? `${formatTime(model.position)} / ${formatTime(model.duration)}` : "";
    const timerMeta = playbackTimerMetaForModel(model);
    const toggleLabel = model.playing === null ? "播放或暂停" : (model.playing ? "暂停" : "播放");
    root.innerHTML = `
      <span class="mini-player-progress ${model.duration > 0 ? "" : "hidden"}" aria-hidden="true"><i style="width:${progress}%"></i></span>
      <button class="mini-player-copy" type="button" data-mini-player-open="${model.kind}" data-mini-target-id="${escapeHTML(model.targetId || "")}" aria-label="打开完整控制：${escapeHTML(model.title)}">
        <strong>${escapeHTML(model.title)}</strong>
        <span>${escapeHTML([model.meta, timeMeta, timerMeta].filter(Boolean).join(" · "))}</span>
      </button>
      <button class="mini-player-toggle" type="button" ${model.toggleAttributes} aria-label="${toggleLabel}" ${model.canToggle ? "" : "disabled"}>${iconSVG(model.playing ? "pause" : "play")}</button>`;
  }

  function playbackTimerMetaForModel(model = {}) {
    const timer = state.data?.playbackTimer || {};
    if (!timer.active) return "";
    const expectedType = { cast: "cast", browser: "browser", media: "media_session" }[model.kind];
    if (!expectedType || timer.targetType !== expectedType || (timer.targetId && model.targetId && timer.targetId !== model.targetId)) return "";
    if (timer.mode === "end") return "本集结束后停住";
    const minutes = Math.max(1, Math.ceil((Number(timer.remainingSeconds) || 0) / 60));
    return `${minutes} 分钟后${timer.effect === "stop" ? "停止" : "暂停"}`;
  }

  function playbackTimerSupportsEnd(model = {}) {
    return (model.kind === "cast" || model.kind === "browser") && Boolean(model.targetId) && Number(model.duration) > 0;
  }

  function renderPlaybackTimerControl({ force = false } = {}) {
    const button = $("#playbackTimerButton");
    const popover = $("#playbackTimerPopover");
    if (!button || !popover) return;
    const timer = state.data?.playbackTimer || {};
    const model = miniPlaybackModel();
    const timerFailed = timer.status === "error" && Boolean(timer.error);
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
    const supportsEnd = endTimerActive || playbackTimerSupportsEnd(model || {});
    const effect = state.playbackTimerEffect === "stop" ? "stop" : "pause";
    const effectLabel = effect === "stop" ? "停止播放" : "暂停播放";
    const activeEffectLabel = timer.effect === "stop" ? "停止播放" : "暂停播放";
    const title = timer.active ? (endTimerActive ? "本集结束后停住" : `${remainingMinutes} 分钟后${activeEffectLabel}`) : (timerFailed ? "定时未执行" : "播放定时");
    const detail = timer.active
      ? (endTimerActive ? `“${timer.targetTitle || "当前播放"}”结束时停住，不自动播放待播下一条` : `只${activeEffectLabel}“${timer.targetTitle || "当前播放"}”，切换内容不会误停`)
      : (timerFailed ? timer.error : "选择动作和触发条件；新定时会覆盖旧定时");
    const endPreset = supportsEnd ? `<button class="playback-timer-end" type="button" data-playback-timer-end aria-pressed="${endTimerActive ? "true" : "false"}"><strong>本集结束</strong><span>播完停住，不自动连播</span></button>` : "";
    const restoreCustomFocus = document.activeElement?.id === "playbackTimerCustomMinutes";
    popover.innerHTML = `<div class="playback-timer-head"><span><strong>${escapeHTML(title)}</strong><small>${escapeHTML(detail)}</small></span><button type="button" data-playback-timer-close aria-label="关闭播放定时弹层">×</button></div><p class="playback-timer-safety">只控制当前播放 · 不关机、不睡眠电脑</p><section class="playback-timer-section" aria-labelledby="playbackTimerEffectLabel"><strong id="playbackTimerEffectLabel">到时执行</strong><div class="playback-timer-effects" role="group" aria-labelledby="playbackTimerEffectLabel"><button type="button" data-playback-timer-effect="pause" aria-pressed="${effect === "pause" ? "true" : "false"}"><strong>暂停播放</strong><span>保留当前位置</span></button><button type="button" data-playback-timer-effect="stop" aria-pressed="${effect === "stop" ? "true" : "false"}"><strong>停止播放</strong><span>结束当前内容</span></button></div></section><section class="playback-timer-section" aria-labelledby="playbackTimerTriggerLabel"><strong id="playbackTimerTriggerLabel">触发条件</strong><div class="playback-timer-presets">${[15, 30, 60].map((minutes) => `<button type="button" data-playback-timer-minutes="${minutes}" aria-pressed="${timer.active && !endTimerActive && Number(timer.durationMinutes) === minutes ? "true" : "false"}"><strong>${minutes}</strong><span>分钟</span></button>`).join("")}</div>${endPreset}<form class="playback-timer-custom" data-playback-timer-custom><label for="playbackTimerCustomMinutes">自定义时长</label><span><input id="playbackTimerCustomMinutes" name="minutes" type="number" inputmode="numeric" min="1" max="360" step="1" value="${escapeHTML(state.playbackTimerCustomMinutes)}" placeholder="1–360" aria-describedby="playbackTimerCustomHint"><button type="submit">设置</button></span><small id="playbackTimerCustomHint">分钟</small></form></section>${timer.active ? '<button class="playback-timer-cancel" type="button" data-playback-timer-cancel>取消当前定时</button>' : ""}`;
    if (restoreCustomFocus) popover.querySelector("#playbackTimerCustomMinutes")?.focus({ preventScroll: true });
  }

  async function setPlaybackTimer(minutes, button) {
    const model = miniPlaybackModel() || {};
    const targetType = { cast: "cast", browser: "browser", media: "media_session" }[model.kind] || "";
    state.playbackTimerOpen = false;
    renderPlaybackTimerControl();
    const effect = state.playbackTimerEffect === "stop" ? "stop" : "pause";
    const ok = await performAction({ type: "playback_timer", action: "schedule", effect, value: minutes, targetId: model.targetId || "", text: targetType }, { button, success: `已设置 ${minutes} 分钟后${effect === "stop" ? "停止播放" : "暂停播放"}` });
    if (ok) await bootstrap({ quiet: true });
  }

  async function setEndOfContentPlaybackTimer(button) {
    if (state.data?.playbackTimer?.active && state.data.playbackTimer.mode === "end") {
      state.playbackTimerOpen = false;
      renderPlaybackTimerControl();
      return;
    }
    const model = miniPlaybackModel() || {};
    const targetType = { cast: "cast", browser: "browser" }[model.kind] || "";
    state.playbackTimerOpen = false;
    renderPlaybackTimerControl();
    const ok = await performAction({ type: "playback_timer", action: "schedule_end", targetId: model.targetId || "", text: targetType }, { button, success: "已设置本集结束后停住" });
    if (ok) await bootstrap({ quiet: true });
  }

  async function cancelPlaybackTimer(button) {
    state.playbackTimerOpen = false;
    renderPlaybackTimerControl();
    const ok = await performAction({ type: "playback_timer", action: "cancel" }, { button, success: "播放定时已取消" });
    if (ok) await bootstrap({ quiet: true });
  }

  function selectPlaybackSource(kind, id) {
    state.browserSourcePageId = kind === "browser" ? id : "";
    state.mediaSessionId = kind === "media" ? id : "";
  }

  function openMiniPlayer(kind, targetId = "") {
    vibrate();
    if (kind === "cast") return setTab("home");
    if (kind === "browser" || kind === "media") selectPlaybackSource(kind, targetId);
    state.mode = "context";
    writeSetting(MODE_KEY, state.mode);
    setTab("remote");
  }

  function fullscreenControlsHTML(context) {
    const kind = context.kind;
    const playerAttrs = kind === "player" ? 'data-cast-control="fullscreen"'
      : kind === "browser_player" ? `data-action-type="video" data-action="video_helper_fullscreen" data-target-id="${escapeHTML(context.browserSource?.pageId || "")}" data-refresh="true"`
      : kind === "video" ? 'data-action-type="video" data-action="video_player_fullscreen"'
      : 'disabled';
    const foreground = state.data?.foregroundWindow || {};
    const foregroundIsBrowser = Boolean(foregroundBrowserProcess());
    const sourceTitle = String(context.browserSource?.title || "").toLowerCase();
    const foregroundTitle = String(foreground.title || "").toLowerCase();
    const selectedPageIsForeground = sourceTitle && foregroundTitle && (foregroundTitle.includes(sourceTitle) || sourceTitle.includes(foregroundTitle));
    const windowAvailable = foregroundIsBrowser && (kind === "video" || kind === "browser" || (kind === "browser_player" && selectedPageIsForeground));
    const hint = kind === "media_session" ? "系统媒体未提供全屏控制；切换到网页来源或电脑播放器后可用。"
      : kind === "desktop" ? "打开电脑播放器或浏览器后，即可使用对应的全屏控制。"
      : kind === "browser_player" ? (windowAvailable ? "播放器全屏控制已选网页；窗口全屏控制电脑前台浏览器。" : "控制已选网页播放器；窗口全屏需先将该网页切到电脑前台。")
      : kind === "player" ? "控制电脑上的投屏播放器。"
      : "播放器全屏仅放大视频；窗口全屏控制电脑前台浏览器。";
    return `<section class="fullscreen-controls" aria-label="全屏控制"><div class="fullscreen-actions">${iconLabelControlHTML("fullscreen", "播放器全屏", playerAttrs)}${iconLabelControlHTML("fullscreen", "窗口全屏", windowAvailable ? 'data-action-type="shortcut" data-action="browser_fullscreen"' : 'disabled')}${kind === "video" && context.video?.bilibili ? iconLabelControlHTML("fullscreen", "网页全屏", 'data-action-type="video" data-action="video_web_fullscreen"') : ""}</div><p>${hint}</p></section>`;
  }

  function contextHTML(context) {
    return `${fullscreenControlsHTML(context)}${contextBodyHTML(context)}`;
  }

  function contextBodyHTML(context) {
    const kind = context.kind;
    if (kind === "player") {
      const paused = state.data?.cast?.status === "paused";
      const recoveryBusy = ["refreshing_source", "retrying"].includes(state.data?.cast?.recovery?.state);
      const failed = state.data?.cast?.status === "error" || recoveryBusy;
      const position = Number(state.data.cast.positionSeconds) || 0;
      const duration = Number(state.data.cast.durationSeconds) || 0;
      const seekControls = `<div class="seek-control-row" aria-label="时间跳转">${seekControlHTML(-1, 30, `data-cast-control="seek" data-cast-value="${Math.max(0, position - 30)}"`)}${seekControlHTML(-1, 10, `data-cast-control="seek_back" ${holdSeekAttributes("cast", -1, position, duration)}`)}${seekControlHTML(1, 10, `data-cast-control="seek_forward" ${holdSeekAttributes("cast", 1, position, duration)}`)}${seekControlHTML(1, 30, `data-cast-control="seek" data-cast-value="${duration ? Math.min(duration, position + 30) : position + 30}"`)}</div>`;
      const transport = `<div class="playback-transport-row" aria-label="播放控制">${playbackTransportControlHTML("previous", "上一集", 'data-cast-control="previous"')}${playbackTransportControlHTML(paused || failed ? "play" : "pause", recoveryBusy ? "正在恢复播放" : failed ? "等待处理" : paused ? "播放" : "暂停", `data-cast-control="${paused ? "resume" : "pause"}" ${failed ? 'disabled aria-busy="true"' : ""}`, true)}${playbackTransportControlHTML("next", "下一集", 'data-cast-control="queue_next"')}</div>`;
      const secondary = `<div class="icon-action-grid">${iconLabelControlHTML("speed", "1×", 'data-cast-control="set_speed" data-cast-value="1"')}${iconLabelControlHTML("speed", "1.5×", 'data-cast-control="set_speed" data-cast-value="1.5"')}${iconLabelControlHTML("volume-down", "音量减", 'data-cast-control="volume_down"')}${iconLabelControlHTML("volume-up", "音量加", 'data-cast-control="volume_up"')}</div>`;
      return `<article class="context-card"><h2>${escapeHTML(state.data.cast.title || "正在播放")}</h2><p>电脑播放器 · ${escapeHTML(statusLabel(state.data.cast.status))}</p>${castRecoveryHTML(state.data.cast, state.data?.castQueue?.items || [])}<div class="context-control-stack">${transport}${seekControls}${secondary}${state.data.cast.backend === "mpv" ? audioGainHTML("cast", state.data.cast.id, state.data.cast.audioGain) : ""}</div></article>`;
    }
    if (kind === "video") {
      const video = context.video || foregroundVideoContext() || { site: "视频", title: "当前播放" };
      const play = playbackTransportControlHTML("play", "播放 / 暂停", 'data-action-type="video" data-action="space"', true);
      const primary = video.bilibili
        ? `<div class="playback-transport-row" aria-label="播放控制">${playbackTransportControlHTML("previous", "上一集", 'data-action-type="video" data-action="video_prev_episode"')}${play}${playbackTransportControlHTML("next", "下一集", 'data-action-type="video" data-action="video_next_episode"')}</div>`
        : `<div class="playback-transport-row single" aria-label="播放控制">${play}</div>`;
      const secondary = video.bilibili
        ? `${iconLabelControlHTML("captions", "弹幕", 'data-action-type="video" data-action="video_danmaku_toggle"')}`
        : `${iconLabelControlHTML("volume-off", "静音", 'data-action-type="media" data-action="mute"')}`;
      const seekControls = `<div class="seek-control-row" aria-label="时间跳转">${seekControlHTML(-1, 30, 'data-action-type="video" data-action="video_seek_back_30"')}${seekControlHTML(-1, 10, 'data-action-type="video" data-action="video_seek_back"')}${seekControlHTML(1, 10, 'data-action-type="video" data-action="video_seek_forward"')}${seekControlHTML(1, 30, 'data-action-type="video" data-action="video_seek_forward_30"')}</div>`;
      return `<article class="context-card current-video-card"><h2>${escapeHTML(video.title)}</h2><p>${escapeHTML(video.site)} · 当前播放</p><div class="context-control-stack">${primary}${seekControls}<div class="icon-action-grid">${secondary}</div></div>${browserPlaybackSettingsHTML()}</article>`;
    }
    if (kind === "browser_player") {
      const source = context.browserSource || selectedBrowserSource() || {};
      const site = browserSourceSite(source);
      const target = escapeHTML(source.pageId || "");
      const position = Number(source.player?.positionSeconds) || 0;
      const duration = Number(source.player?.durationSeconds) || 0;
      const previous = playbackTransportControlHTML("previous", site.bilibili ? "上一集" : "上一项", `data-action-type="video" data-action="video_prev_episode" data-target-id="${target}" data-refresh="true"`);
      const next = playbackTransportControlHTML("next", site.bilibili ? "下一集" : "下一项", `data-action-type="video" data-action="video_next_episode" data-target-id="${target}" data-refresh="true"`);
      const play = playbackTransportControlHTML(source.player?.status === "playing" ? "pause" : "play", source.player?.status === "playing" ? "暂停" : "播放", `data-action-type="video" data-action="space" data-target-id="${target}" data-refresh="true"`, true);
      const seekControls = `<div class="seek-control-row" aria-label="时间跳转">${seekControlHTML(-1, 30, `data-action-type="video" data-action="video_seek" data-value="${Math.max(0, position - 30)}" data-target-id="${target}" data-refresh="true"`)}${seekControlHTML(-1, 10, `data-action-type="video" data-action="video_seek_back" data-target-id="${target}" data-refresh="true" ${holdSeekAttributes("video", -1, position, duration, source.pageId || "")}`)}${seekControlHTML(1, 10, `data-action-type="video" data-action="video_seek_forward" data-target-id="${target}" data-refresh="true" ${holdSeekAttributes("video", 1, position, duration, source.pageId || "")}`)}${seekControlHTML(1, 30, `data-action-type="video" data-action="video_seek" data-value="${duration ? Math.min(duration, position + 30) : position + 30}" data-target-id="${target}" data-refresh="true"`)}</div>`;
      return `<article class="context-card current-video-card"><h2>${escapeHTML(source.title || "网页播放器")}</h2><p>${escapeHTML(site.label)} · 已连接网页</p><div class="context-control-stack"><div class="playback-transport-row" aria-label="播放控制">${previous}${play}${next}</div>${seekControls}</div>${browserCommandResultHTML(source)}${browserEpisodePickerHTML(source)}${browserChapterPickerHTML(source)}${browserPlaybackSettingsHTML(source)}</article>`;
    }
    if (kind === "media_session") {
      const session = context.session || selectedMediaSession() || {};
      const playing = session.status === "playing";
      const canToggle = playing ? session.canPause : session.canPlay;
      const hasTimeline = Boolean(session.canSeek) && Number(session.durationSeconds) > 0;
      const meta = [session.artist, mediaSessionLabel(session), `${formatTime(session.positionSeconds)} / ${formatTime(session.durationSeconds)}`].filter(Boolean).join(" · ");
      const timeline = mediaSessionTimelineHTML(session);
      const volume = session.volumeAvailable ? sourceVolumeHTML("media_session", session.id, session.volume, session.muted, `${mediaSessionLabel(session)} 应用音量`) : "";
      const position = Math.max(0, Number(session.positionSeconds) || 0);
      const duration = Math.max(0, Number(session.durationSeconds) || 0);
      const back30 = Math.max(0, position - 30);
      const forward30 = duration ? Math.min(duration, position + 30) : position + 30;
      const seekControls = `<div class="seek-control-row" aria-label="时间跳转">${seekControlHTML(-1, 30, `data-action-type="media_session" data-action="set_position" data-target-id="${escapeHTML(session.id)}" data-value="${back30}" data-refresh="true" ${hasTimeline ? "" : "disabled"}`)}${seekControlHTML(-1, 10, `data-action-type="media_session" data-action="seek_back" data-target-id="${escapeHTML(session.id)}" data-refresh="true" ${holdSeekAttributes("media_session", -1, position, duration, session.id || "")} ${hasTimeline ? "" : "disabled"}`)}${seekControlHTML(1, 10, `data-action-type="media_session" data-action="seek_forward" data-target-id="${escapeHTML(session.id)}" data-refresh="true" ${holdSeekAttributes("media_session", 1, position, duration, session.id || "")} ${hasTimeline ? "" : "disabled"}`)}${seekControlHTML(1, 30, `data-action-type="media_session" data-action="set_position" data-target-id="${escapeHTML(session.id)}" data-value="${forward30}" data-refresh="true" ${hasTimeline ? "" : "disabled"}`)}</div>`;
      const transport = `<div class="playback-transport-row" aria-label="播放控制">${playbackTransportControlHTML("previous", "上一项", `data-action-type="media_session" data-action="previous" data-target-id="${escapeHTML(session.id)}" data-refresh="true" ${session.canPrevious ? "" : "disabled"}`)}${playbackTransportControlHTML(playing ? "pause" : "play", playing ? "暂停" : "播放", `data-action-type="media_session" data-action="play_pause" data-target-id="${escapeHTML(session.id)}" data-refresh="true" ${canToggle ? "" : "disabled"}`, true)}${playbackTransportControlHTML("next", "下一项", `data-action-type="media_session" data-action="next" data-target-id="${escapeHTML(session.id)}" data-refresh="true" ${session.canNext ? "" : "disabled"}`)}</div>`;
      return `<article class="context-card media-session-card"><h2>${escapeHTML(session.title || "系统媒体")}</h2><p>${escapeHTML(meta)}</p><div class="context-control-stack">${transport}${seekControls}</div>${timeline}${volume}${mediaSessionAudioRouteHTML(session)}</article>`;
    }
    if (kind === "browser") {
      return `<article class="context-card"><h2>${escapeHTML(state.data?.foregroundWindow?.title || "浏览器")}</h2><p>浏览器</p><div class="context-actions"><button data-action-type="shortcut" data-action="browser_back">后退</button><button data-action-type="shortcut" data-action="browser_refresh">刷新</button><button data-action-type="shortcut" data-action="browser_forward">前进</button><button data-action-type="shortcut" data-action="browser_prev_tab">上个标签</button><button class="primary-action" data-action-type="shortcut" data-action="browser_new_tab">新标签</button><button data-action-type="shortcut" data-action="browser_next_tab">下个标签</button><button data-action-type="shortcut" data-action="browser_close_tab">关闭标签</button><button data-action-type="shortcut" data-action="browser_reopen_tab">恢复标签</button></div></article>`;
    }
    return `<article class="context-card"><h2>控制电脑</h2><p>桌面</p><div class="context-actions"><button data-action-type="shortcut" data-action="alt_tab">切换窗口</button><button class="primary-action" data-action-type="shortcut" data-action="desktop">显示桌面</button><button data-action-type="key" data-key="escape">返回</button></div></article>`;
  }

  function commonControlsHTML(kind) {
    const queue = state.data?.castQueue?.items || [];
    const sessions = state.data?.mediaSessions || [];
    const selectedPlaybackContext = explicitPlaybackContext() || contextKind();
    const activeSession = selectedPlaybackContext.kind === "media_session" ? selectedPlaybackContext.session : null;
    const sessionSection = sessions.length > 1 || (sessions.length === 1 && kind === "browser_player") ? `<section class="remote-control-group"><div class="remote-group-head"><h3>播放来源</h3><span>${sessions.length} 个会话</span></div>${mediaGroupActionsHTML(sessions, activeSession)}<div class="session-source-grid">${sessions.map((session) => `<button class="session-source ${activeSession?.id === session.id ? "active" : ""}" data-media-session-select="${escapeHTML(session.id)}" aria-pressed="${activeSession?.id === session.id ? "true" : "false"}"><span><strong>${escapeHTML(mediaSessionLabel(session))}</strong><small>${escapeHTML(session.title || session.artist || "等待媒体信息")}</small></span><em>${session.status === "playing" ? "播放中" : "已暂停"}${session.volumeAvailable ? ` · ${session.muted ? "静音" : `${volumePercent(session.volume)}%`}` : ""}</em></button>`).join("")}</div></section>` : "";
    const browserSources = freshBrowserSources();
    const activeBrowserSource = selectedPlaybackContext.kind === "browser_player" ? selectedPlaybackContext.browserSource : null;
    const browserSourceSection = browserSources.length > 1 || (browserSources.length === 1 && kind === "media_session") ? `<section class="remote-control-group"><div class="remote-group-head"><h3>网页来源</h3><span>${browserSources.length} 个标签</span></div><div class="session-source-grid">${browserSources.map((source) => `<button class="session-source ${activeBrowserSource?.pageId === source.pageId ? "active" : ""}" data-browser-source-select="${escapeHTML(source.pageId)}" aria-pressed="${activeBrowserSource?.pageId === source.pageId ? "true" : "false"}"><span><strong>${escapeHTML(browserSourceSite(source).label)}</strong><small>${escapeHTML(source.title || shortURL(source.url))}</small></span><em>${source.player?.status === "playing" ? "播放中" : "已暂停"}</em></button>`).join("")}</div></section>` : "";
    const browserSection = kind === "video" || kind === "browser_player" || (kind === "media_session" && foregroundBrowserProcess()) ? `<section class="remote-control-group"><div class="remote-group-head"><h3>浏览器</h3><span>标签与页面</span></div><div class="control-grid media-control-grid"><button data-action-type="shortcut" data-action="browser_prev_tab">上个标签</button><button data-action-type="shortcut" data-action="browser_new_tab">新标签</button><button data-action-type="shortcut" data-action="browser_next_tab">下个标签</button><button data-action-type="shortcut" data-action="browser_back">后退</button><button data-action-type="shortcut" data-action="browser_refresh">刷新</button><button data-action-type="shortcut" data-action="browser_forward">前进</button><button data-action-type="shortcut" data-action="browser_close_tab">关闭标签</button><button data-action-type="shortcut" data-action="browser_reopen_tab">恢复标签</button></div></section>` : "";
    const hasTargetedPlayback = ["player", "video", "browser_player", "media_session"].includes(kind);
    const mediaTitle = hasTargetedPlayback ? "电脑音量" : "媒体播放";
    const mediaSection = `<section class="remote-control-group"><div class="remote-group-head"><h3>${mediaTitle}</h3><span>系统范围</span></div>${hasTargetedPlayback ? "" : `<div class="playback-transport-row" aria-label="通用媒体播放控制">${playbackTransportControlHTML("previous", "上一项", 'data-action-type="media" data-action="previous"')}${playbackTransportControlHTML("play-pause", "播放 / 暂停", 'data-action-type="media" data-action="play_pause"', true)}${playbackTransportControlHTML("next", "下一项", 'data-action-type="media" data-action="next"')}</div>`}<div class="media-volume-icons" aria-label="系统音量">${playbackTransportControlHTML("volume-down", "降低音量", 'data-action-type="media" data-action="volume_down"')}${playbackTransportControlHTML("volume-off", "切换静音", 'data-action-type="media" data-action="mute"')}${playbackTransportControlHTML("volume-up", "提高音量", 'data-action-type="media" data-action="volume_up"')}</div></section>`;
    const queueSection = queue.length ? `<section class="remote-control-group"><div class="remote-group-head"><h3>播放列表</h3><span>${queue.length} 条待播</span></div><div class="remote-queue">${queue.slice(0, 6).map((item, index) => `<article><span class="list-index">${String(index + 1).padStart(2, "0")}</span><span class="list-copy"><strong>${escapeHTML(item.title || shortURL(item.url))}</strong><small>${escapeHTML(item.source || shortURL(item.url))}</small></span>${queueActionsHTML(item, index, queue.length)}</article>`).join("")}</div></section>` : "";
    return `<div class="common-controls">${browserSourceSection}${sessionSection}${browserSection}${mediaSection}${queueSection}</div>`;
  }

  function dpadHTML() {
    return `<div class="dpad-wrap"><div class="dpad-top"><button data-action-type="key" data-key="escape">返回</button><button data-action-type="shortcut" data-action="desktop">主页</button><button data-action-type="shortcut" data-action="alt_tab">窗口</button></div><div class="dpad" aria-label="方向键"><button class="dpad-up" aria-label="向上" data-action-type="key" data-key="up">${iconSVG("chevron-up")}</button><button class="dpad-left" aria-label="向左" data-action-type="key" data-key="left">${iconSVG("chevron-left")}</button><button class="dpad-ok" aria-label="确定" data-action-type="key" data-key="enter">OK</button><button class="dpad-right" aria-label="向右" data-action-type="key" data-key="right">${iconSVG("chevron-right")}</button><button class="dpad-down" aria-label="向下" data-action-type="key" data-key="down">${iconSVG("chevron-down")}</button></div></div>`;
  }

  function keyboardHTML() {
    return `<div class="keyboard-card"><label>输入到电脑<textarea id="keyboardText" placeholder="在这里输入，然后发送到电脑" aria-describedby="keyboardHelp keyboardFeedback">${escapeHTML(state.keyboardDraft)}</textarea></label><p id="keyboardHelp" class="field-help">保留换行与空格 · Ctrl / ⌘ + Enter 发送</p><button id="sendTextButton" class="primary wide" type="button" ${state.keyboardSending ? 'disabled aria-busy="true"' : ""}>${state.keyboardSending ? "正在发送…" : "发送文字"}</button><p id="keyboardFeedback" class="keyboard-feedback" role="status">${escapeHTML(state.keyboardFeedback)}</p><div class="key-grid"><button data-action-type="key" data-key="escape">Esc</button><button data-action-type="key" data-key="tab">Tab</button><button data-action-type="key" data-key="enter">Enter</button><button data-action-type="key" data-key="backspace" aria-label="退格">⌫</button><button data-action-type="key" data-key="left" aria-label="向左">←</button><button data-action-type="key" data-key="up" aria-label="向上">↑</button><button data-action-type="key" data-key="down" aria-label="向下">↓</button><button data-action-type="key" data-key="right" aria-label="向右">→</button></div></div>`;
  }

  function updateKeyboardFeedback() {
    const button = $("#sendTextButton");
    if (button) {
      button.disabled = state.keyboardSending;
      button.setAttribute("aria-busy", String(state.keyboardSending));
      button.textContent = state.keyboardSending ? "正在发送…" : "发送文字";
    }
    if ($("#keyboardFeedback")) $("#keyboardFeedback").textContent = state.keyboardFeedback;
  }

  async function sendKeyboardText() {
    if (state.keyboardSending) return;
    const text = state.keyboardDraft;
    if (!text.trim()) {
      state.keyboardFeedback = "请输入要发送的文字";
      updateKeyboardFeedback();
      $("#keyboardText")?.focus();
      return;
    }
    const revision = state.keyboardDraftRevision;
    state.keyboardSending = true;
    state.keyboardFeedback = "";
    updateKeyboardFeedback();
    try {
      const ok = await performAction({ type: "text", text });
      if (ok && state.keyboardDraftRevision === revision) {
        state.keyboardDraft = "";
        if ($("#keyboardText")) $("#keyboardText").value = "";
      }
      state.keyboardFeedback = ok
        ? (state.keyboardDraftRevision === revision ? "文字已发送到电脑" : "已发送，正在编辑的新文字已保留")
        : "发送失败，文字已保留，请重试";
    } finally {
      state.keyboardSending = false;
      updateKeyboardFeedback();
    }
  }

  function renderCast() {
    const displays = state.data?.displays || [];
    const selectedDisplay = $("#castDisplay").value;
    $("#castDisplayField").classList.toggle("hidden", displays.length < 2);
    $("#castDisplay").innerHTML = `<option value="">自动选择</option>${displays.map((display) => `<option value="${escapeHTML(display.id)}">${escapeHTML(display.alias || display.name || display.id)}</option>`).join("")}`;
    if ([...$("#castDisplay").options].some((option) => option.value === selectedDisplay)) {
      $("#castDisplay").value = selectedDisplay;
    }
    const devices = audioDevices();
    const audioSelect = $("#castAudioDevice");
    const selectedAudio = audioSelect.value || readSetting(CAST_AUDIO_KEY) || "";
    $("#castAudioField").classList.toggle("hidden", devices.length <= 1);
    audioSelect.innerHTML = audioDeviceOptionsHTML(selectedAudio);
    if ([...audioSelect.options].some((option) => option.value === selectedAudio)) audioSelect.value = selectedAudio;
    const queue = state.data?.castQueue?.items || [];
    const favorites = state.data?.castFavorites || [];
    const history = state.data?.castHistory || [];
    $("#castCollections").innerHTML = `
      ${queue.length || state.data?.castQueue?.lastChange ? collectionHTML("待播队列", queue, "queue") : ""}
      ${favorites.length ? collectionHTML("收藏", favorites, "favorite") : ""}
      ${history.length ? collectionHTML("最近投过", history.slice(0, 8), "history") : `<section class="collection"><div class="section-row"><h2>最近投过</h2></div><div class="empty-state">投过的内容会出现在这里</div></section>`}`;
  }

  function libraryItemKey(item = {}) {
    return String(item.url || item.id || "").trim().toLowerCase();
  }

  function quickReplayItems(excludeURL = "", limit = 4) {
    const currentKey = String(excludeURL || "").trim().toLowerCase();
    const merged = [
      ...(state.data?.castFavorites || []).map((item) => ({ item, kind: "favorite" })),
      ...(state.data?.castHistory || []).map((item) => ({ item, kind: "history" })),
    ];
    const seen = new Set();
    return merged.filter(({ item }) => {
      const key = libraryItemKey(item);
      if (!key || key === currentKey || seen.has(key)) return false;
      seen.add(key);
      return true;
    }).slice(0, limit);
  }

  function libraryMeta(item = {}, kind = "history") {
    const source = item.source || shortURL(item.url);
    const count = Number(item.count) > 1 ? `播放 ${Number(item.count)} 次` : "";
    const resume = resumePoint(item);
    return [kind === "favorite" ? "已收藏" : count, source, resume ? `看到 ${formatTime(resume)}` : ""].filter(Boolean).join(" · ");
  }

  function quickReplayHTML({ excludeURL = "", limit = 4 } = {}) {
    const entries = quickReplayItems(excludeURL, limit);
    if (!entries.length) return "";
    const cards = entries.map(({ item, kind }) => {
      const id = escapeHTML(item.id || "");
      const url = escapeHTML(item.url || "");
      const title = escapeHTML(item.title || shortURL(item.url));
      const resume = resumePoint(item);
      const attrs = `data-cast-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}" data-cast-start-time="${resume}"`;
      return `<article class="replay-card"><button class="replay-card-main" type="button" ${attrs} aria-label="${resume ? `继续播放 ${title}` : `再次播放 ${title}`}"><span class="replay-art" aria-hidden="true">${iconSVG("play")}</span><span class="replay-copy"><strong>${title}</strong><small>${escapeHTML(libraryMeta(item, kind))}</small></span></button><button class="replay-card-more" type="button" data-library-item-menu="${id}" data-library-item-kind="${kind}" data-item-url="${url}" aria-haspopup="dialog" aria-controls="libraryItemDialog" aria-label="管理 ${title}">更多</button></article>`;
    }).join("");
    return `<section class="collection quick-replay"><div class="section-row"><span><h2>快速重播</h2></span><button type="button" data-tab-target="cast">全部</button></div><div class="replay-grid">${cards}</div></section>`;
  }

  function collectionHTML(title, items, kind) {
    const batchAction = kind === "queue" && title === "待播队列" && items.length > 1 ? `<button class="queue-batch-open" type="button" data-queue-batch-open aria-haspopup="dialog" aria-controls="queueBatchDialog">批量</button>` : "";
    const clearLabel = kind === "favorite" ? "清空收藏" : "清空记录";
    const libraryClear = ["favorite", "history"].includes(kind) && items.length ? `<button class="queue-clear" type="button" data-library-clear="${kind}">${clearLabel}</button>` : "";
    const headerAction = kind === "queue" && items.length ? `<span class="queue-header-actions">${batchAction}<button class="queue-clear" type="button" data-queue-action="clear">清空队列</button></span>` : libraryClear;
    const change = kind === "queue" ? queueChangeHTML() : "";
	const playbackMode = kind === "queue" && title === "待播队列" ? queuePlaybackModeSummaryHTML() : "";
    const list = items.length ? `<div class="collection-list">${items.map((item, index) => {
      const resume = resumePoint(item);
      const source = item.source || shortURL(item.url);
      const meta = kind === "queue"
        ? [source, queueAdderMeta(item, source), resume ? `已看到 ${formatTime(resume)}` : ""].filter(Boolean).join(" · ")
        : libraryMeta(item, kind);
      const actions = kind === "queue"
        ? queueActionsHTML(item, index, items.length)
        : libraryItemActionsHTML(item, kind, resume);
      return `<article class="list-item"><span class="list-index">${String(index + 1).padStart(2, "0")}</span><span class="list-copy"><strong>${escapeHTML(item.title || shortURL(item.url))}</strong><small>${escapeHTML(meta)}</small></span>${actions}</article>`;
    }).join("")}</div>` : `<div class="empty-state compact">待播队列现在为空</div>`;
	return `<section class="collection"><div class="section-row"><h2>${escapeHTML(title)}</h2>${headerAction}</div>${playbackMode}${change}${list}</section>`;
  }

  function queueAdderMeta(item = {}, source = "") {
    const actor = String(item.addedBy || "").trim();
    return actor && actor !== String(source || "").trim() ? `${actor} 添加` : "";
  }

  function queueChangeHTML() {
    const queue = state.data?.castQueue || {};
    const change = queue.lastChange;
    if (!change) return "";
    const notice = queueExternalNotice(queue);
    const title = change.itemTitle ? ` · ${escapeHTML(change.itemTitle)}` : "";
    const undo = change.undoAvailable ? `<button type="button" data-queue-undo="${Number(change.revision) || Number(queue.revision) || 0}">撤销</button>` : "";
    const label = notice ? `${escapeHTML(notice.actor)} 已更新队列` : "最近队列操作";
    return `<div class="queue-change${notice ? " is-external" : ""}"><span><small>${label}</small><strong>${escapeHTML(change.actor || "电脑")} · ${escapeHTML(change.action || "已更新")}${title}</strong></span>${undo}</div>`;
  }

	function queuePlaybackModeLabel(queue = state.data?.castQueue || {}) {
	  return queue.playbackModeLabel || ({ repeat_one: "单集循环", repeat_all: "列表循环" })[queue.playbackMode] || "顺序播放";
	}

	function queuePlaybackModeSummaryHTML() {
	  const queue = state.data?.castQueue || {};
	  const persistence = queue.persisted === false ? "暂未保存" : "重启后保留";
	  const actor = queue.playbackModeActor ? `${escapeHTML(queue.playbackModeActor)} 最近设置 · ${persistence}` : `多设备共享 · ${persistence}`;
	  return `<button class="queue-playback-mode-summary" type="button" data-playback-mode-open aria-haspopup="dialog" aria-controls="queuePlaybackModeDialog"><span><small>播放方式 · ${actor}</small><strong>${escapeHTML(queuePlaybackModeLabel(queue))}</strong></span><em>更改</em></button>`;
	}

	function playbackModeOptions() {
	  return [
		["sequence", "顺序播放", "播完后继续队首；队列空时停止"],
		["repeat_one", "单集循环", "当前内容结束后从头播放"],
		["repeat_all", "列表循环", "播完放回队尾，持续循环"],
	  ];
	}

	function openQueuePlaybackMode() {
	  let dialog = $("#queuePlaybackModeDialog");
	  if (!dialog) {
		dialog = document.createElement("dialog");
		dialog.id = "queuePlaybackModeDialog";
		dialog.className = "queue-dialog playback-mode-dialog";
		document.body.append(dialog);
	  }
	  renderQueuePlaybackModeDialog(dialog, state.data?.castQueue || {});
	  dialog.showModal();
	  dialog.querySelector('[aria-pressed="true"]')?.focus();
	}

	function renderQueuePlaybackModeDialog(dialog, queue) {
	  const focusedMode = dialog.open ? document.activeElement?.dataset?.playbackMode : "";
	  const activeMode = queue.playbackMode || "sequence";
	  const options = playbackModeOptions().map(([mode, label, hint]) => `<button type="button" data-playback-mode="${mode}" aria-pressed="${mode === activeMode}"><span><strong>${label}</strong><small>${hint}</small></span><em>${mode === activeMode ? "已选" : ""}</em></button>`).join("");
	  const itemCount = Array.isArray(queue.items) ? queue.items.length : 0;
	  const shuffle = itemCount > 1 ? `<button class="playback-mode-shuffle" type="button" data-queue-shuffle><span><strong>打乱待播</strong><small>随机重排 ${itemCount} 条，不影响当前播放</small></span><em>可撤销</em></button>` : "";
	  const persistence = queue.persisted === false ? "当前运行可用 · 暂未保存" : "多设备共享 · 重启后保留";
	  dialog.innerHTML = `<div class="queue-sheet playback-mode-sheet" role="document" aria-labelledby="queuePlaybackModeTitle"><div class="queue-sheet-head"><span><small>${persistence}</small><strong id="queuePlaybackModeTitle">播放方式</strong></span><button type="button" data-playback-mode-close aria-label="关闭播放方式">关闭</button></div><div class="playback-mode-options" role="group" aria-labelledby="queuePlaybackModeTitle">${options}</div>${shuffle}<p class="playback-mode-note">“本集结束后暂停”仍是一次性设置，并优先于这里的循环方式。</p></div>`;
	  if (focusedMode) dialog.querySelector(`[data-playback-mode="${focusedMode}"]`)?.focus();
	}

	function syncOpenQueuePlaybackMode(queue) {
	  const dialog = $("#queuePlaybackModeDialog");
	  if (dialog?.open) renderQueuePlaybackModeDialog(dialog, queue || {});
	}

	async function setQueuePlaybackMode(button) {
	  const dialog = button.closest("#queuePlaybackModeDialog");
	  const controls = $$('button[data-playback-mode]', dialog);
	  controls.forEach((control) => { control.disabled = true; });
	  try {
		const queue = await request("/api/cast/queue/playback-mode", { method: "POST", body: JSON.stringify({ mode: button.dataset.playbackMode }) });
		state.data.castQueue = queue;
		dialog.close();
		render();
		showToast(`已设为${queuePlaybackModeLabel(queue)}`);
		vibrate();
	  } catch (error) {
		showToast(error.message);
		controls.forEach((control) => { control.disabled = false; });
	  }
	}

	async function shuffleQueue(button) {
	  const dialog = button.closest("#queuePlaybackModeDialog");
	  const controls = $$('button[data-playback-mode], button[data-queue-shuffle]', dialog);
	  controls.forEach((control) => { control.disabled = true; });
	  button.setAttribute("aria-busy", "true");
	  try {
		const queue = await request("/api/cast/queue/shuffle", { method: "POST" });
		state.data.castQueue = queue;
		dialog.close();
		render();
		showToast(`已打乱 ${queue.items?.length || 0} 条待播，可从最近队列操作撤销`);
		vibrate();
	  } catch (error) {
		showToast(error.message);
		controls.forEach((control) => { control.disabled = false; });
		button.removeAttribute("aria-busy");
	  }
	}

  function queueActionsHTML(item, index, total) {
    const id = escapeHTML(item.id || "");
    const title = escapeHTML(item.title || shortURL(item.url));
    return `<span class="list-actions queue-primary-actions"><button class="list-action primary" data-cast-item-kind="queue" data-item-id="${id}">播放</button><button class="list-action" type="button" data-queue-menu="${id}" aria-haspopup="dialog" aria-controls="queueManageDialog" aria-label="管理 ${title}">管理</button></span>`;
  }

  function libraryItemActionsHTML(item, kind, resume) {
    const id = escapeHTML(item.id || "");
    const url = escapeHTML(item.url || "");
    const title = escapeHTML(item.title || shortURL(item.url));
    const attrs = `data-cast-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}" data-cast-start-time="${resume}"`;
    return `<span class="list-actions library-primary-actions"><button class="list-action primary" ${attrs} aria-label="${resume ? `从 ${formatTime(resume)} 继续播放` : "再次播放"}${title}">${resume ? "继续" : "再播"}</button><button class="list-action" type="button" data-library-item-menu="${id}" data-library-item-kind="${kind}" data-item-url="${url}" aria-haspopup="dialog" aria-controls="libraryItemDialog" aria-label="更多播放方式 ${title}">更多</button></span>`;
  }

  function resumePoint(item = {}) {
    const resume = Number(item.resumeSeconds) || 0;
    const duration = Number(item.durationSeconds) || 0;
    return duration >= 60 && resume >= 30 && duration - resume > 30 && resume / duration < .95 ? Math.floor(resume) : 0;
  }

  function displaySettingsHTML() {
    const kind = contextKind().kind;
    const displays = state.data?.displays || [];
    const currentDisplayID = kind === "video"
      ? (state.data?.currentPlayback?.window?.displayId || state.data?.foregroundWindow?.displayId || "")
      : (state.data?.foregroundWindow?.displayId || "");
    const moveTargets = displays.filter((display) => display.id !== currentDisplayID);
    const displayButtons = kind === "browser_player" ? "" : moveTargets.map((display) => {
      const label = display.alias || display.name || `显示器 ${display.index}`;
      if (kind === "video") {
        return `<button class="primary-control" data-action-type="scene" data-action="present_display" data-target-id="${escapeHTML(display.id)}" data-success="已在 E${escapeHTML(display.index)} 全屏播放" data-refresh="true">投到 E${escapeHTML(display.index)}<small>${escapeHTML(label)} · 全屏</small></button>`;
      }
      return `<button data-action-type="system" data-action="window_move_display_${escapeHTML(display.id)}" data-success="已移到 ${escapeHTML(label)}">移到 E${escapeHTML(display.index)}<small>${escapeHTML(label)}</small></button>`;
    }).join("");
    const screenSection = `<section class="more-group display-settings"><div class="remote-group-head"><h2>屏幕与显示</h2><span>${displays.length > 1 ? `${displays.length} 个显示器` : "投影模式"}</span></div>${displayButtons ? `<div class="control-grid move-grid">${displayButtons}</div>` : ""}<div class="control-grid projection-grid"><button data-action-type="system" data-action="display_mode_extend" data-success="已切换为扩展模式" data-refresh="true">扩展</button><button data-action-type="system" data-action="display_mode_clone" data-success="已切换为复制模式" data-refresh="true">复制</button><button data-action-type="system" data-action="display_mode_internal" data-success="已切换为仅电脑屏幕" data-refresh="true">仅电脑</button><button data-action-type="system" data-action="display_mode_external" data-success="已切换为仅外接屏幕" data-refresh="true">仅外接</button></div><a class="setting-row" href="/host?tool=displays"><span><strong>显示器详情</strong><small>预览画面、识别屏幕与亮度设置</small></span><em>打开</em></a></section>`;
    return screenSection;
  }

  function settingsDisclosure(id, title, hint, content) {
    return `<details class="settings-disclosure" data-settings-section="${id}"><summary><span><strong>${title}</strong><small>${hint}</small></span><span class="disclosure-arrow" aria-hidden="true">${iconSVG("chevron-right")}</span></summary><div class="settings-disclosure-body">${content}</div></details>`;
  }

  function moreToolsHTML() {
    const toolRows = (tools) => `<div class="settings-list">${tools.map(([id, label, hint]) => `<a class="setting-row" href="/host?tool=${id}"><span><strong>${label}</strong><small>${hint}</small></span><span class="setting-chevron">${iconSVG("chevron-right")}</span></a>`).join("")}</div>`;
    const shortcuts = [["launchers", "launcher"], ["tvProfiles", "tv"], ["macros", "macro"]].flatMap(([key, type]) =>
      (state.data?.[key] || []).map((item) => actionTile(item.name || item.label || "常用操作", type === "tv" ? "启动并全屏" : type === "macro" ? "组合操作" : "打开", "play", type, item.id))
    ).join("");
    return `${shortcuts ? `<section class="more-group"><h2>常用操作</h2><div class="quick-grid">${shortcuts}</div></section>` : ""}
      <section class="more-group"><h2>文件与连接</h2>${toolRows([["files", "文件传输", "查看与管理上传文件"], ["browser", "网页播放器", "连接浏览器里的视频"], ["devices", "配对设备", "管理有权控制电脑的手机"]])}</section>
      ${settingsDisclosure("maintenance", "工具与维护", "快捷操作、网络发现与排障", toolRows([["launchers", "启动器", "查看常用网站与应用"], ["tv", "电视模式", "查看影音启动配置"], ["macros", "自定义宏", "查看组合操作"], ["wake", "局域网唤醒", "唤醒已配置的电脑"], ["discovery", "局域网设备", "查找其他接收器"], ["diagnostics", "连接诊断与配置", "检查连接、备份与导入"], ["events", "最近事件", "查看操作与播放记录"]]))}`;
  }

  function renderMore() {
    const audioRouting = state.data?.audioRouting || {};
    const devices = audioDevices();
    const audioApplications = audioRouting.applications || [];
    const audioRoutingError = state.data?.audioRoutingError || "";
    const currentAudioDevice = devices.find((device) => device.default) || devices[0];
    const audioRoutingHint = audioRoutingError
      || (devices.length < 2
        ? (currentAudioDevice ? "连接第二个输出设备后，可为单个应用指定不同扬声器。" : "暂未检测到可用音频输出设备。")
        : "只在需要时展开，为单个应用覆盖系统默认设置。");
    const audioRoutingContent = devices.length > 1 && audioApplications.length
      ? `<div class="audio-route-list">${audioApplications.map(audioApplicationHTML).join("")}</div>`
      : `<div class="empty-state compact audio-route-empty">${escapeHTML(audioRoutingHint)}</div>`;
    const defaultOptions = devices.length ? defaultAudioDeviceOptionsHTML(currentAudioDevice?.id || "") : '<option value="">没有可用扬声器</option>';
    const audioRoutingSection = `<section class="more-group" data-audio-routing-section><div class="more-group-head"><h2>电脑声音</h2><span>系统范围</span></div><label class="system-audio-output"><span><strong>系统默认扬声器</strong><small>影响所有跟随系统默认的应用</small></span><select data-default-audio-device data-current-device-id="${escapeHTML(currentAudioDevice?.id || "")}" ${devices.length ? "" : "disabled"}>${defaultOptions}</select></label><details class="task-manager audio-device-manager"><summary><span><strong>按应用单独设置</strong><small>${escapeHTML(audioRoutingHint)}</small></span><em>${audioApplications.length} 个活动应用</em></summary>${audioRoutingContent}</details></section>`;
    const showAndroidDownload = typeof window.CAATVNative?.openDevicePicker !== "function";
    const root = $("#moreContent");
    if (!root || state.applicationActionPending) return;
    // Preserve an open selector or unfinished timer input during background refresh.
    if (root.contains(document.activeElement) && document.activeElement.matches("input, select, textarea")) return;
    const renderKey = JSON.stringify([
      audioRouting,
      state.data?.displays || [],
      state.data?.launchers || [],
      state.data?.tvProfiles || [],
      state.data?.macros || [],
      state.data?.foregroundWindow?.displayId || "",
      state.data?.currentPlayback?.window?.displayId || "",
      contextKind().kind,
      state.data?.audioRoutingError || "",
      state.data?.runningApplications || [],
      state.data?.applicationError || "",
      state.data?.scheduledShutdown || {},
      state.haptics,
      state.shakeLocate,
      showAndroidDownload,
    ]);
    if (renderKey === state.moreRenderKey && root.childElementCount) return;
    const currentManager = $(".application-manager", root);
    if (currentManager) state.applicationManagerOpen = currentManager.open;
    const currentAudioManager = $(".audio-device-manager", root);
    if (currentAudioManager) state.audioDeviceManagerOpen = currentAudioManager.open;
    const currentPowerMinutes = $("[data-power-minutes]", root)?.value;
    const currentPowerExtra = $(".power-extra", root);
    if (currentPowerExtra) state.powerExtraOpen = currentPowerExtra.open;
    const activeApplicationButton = document.activeElement?.closest?.("[data-application-action]");
    const focusState = activeApplicationButton ? {
      processId: activeApplicationButton.dataset.processId || "",
      action: activeApplicationButton.dataset.applicationAction || "",
    } : null;
    const openSections = new Set($$("[data-settings-section][open]", root).map((section) => section.dataset.settingsSection));
    state.moreRenderKey = renderKey;
    root.innerHTML = `
      ${settingsDisclosure("screen-audio", "屏幕与声音", "显示器、投影模式与扬声器", displaySettingsHTML() + audioRoutingSection)}
      ${settingsDisclosure("computer", "电脑与电源", "屏幕开关、定时关机与应用管理", powerManagerHTML() + applicationManagerHTML())}
      ${moreToolsHTML()}
      <section class="more-group"><h2>连接与偏好</h2><div class="settings-list">
        ${typeof navigator.vibrate === "function" ? `<button id="hapticToggle" class="setting-row" type="button" aria-pressed="${state.haptics ? "true" : "false"}"><span><strong>触感反馈</strong><small>按键时提供轻微震动</small></span><em>${state.haptics ? "已开启" : "已关闭"}</em></button>` : ""}
        <button id="shakeLocateToggle" class="setting-row" type="button" aria-pressed="${state.shakeLocate ? "true" : "false"}"><span><strong>摇晃找鼠标</strong><small>左右摇手机，电脑光标会来回摆动</small></span><em>${state.shakeLocate ? "已开启" : "开启"}</em></button>
        ${showAndroidDownload ? `<a class="setting-row" href="/downloads/caatv-android.apk" download="CAATV-Mobile-0.2.3-debug.apk" aria-label="下载 CAATV Android App 0.2.3 测试版"><span><strong>Android App</strong><small>断线自动重连 · 0.2.3 测试版</small></span><em>下载</em></a><a class="setting-row" href="/assets/CAATV-Mobile-0.2.3-source.zip" download><span><strong>Android App 对应源码</strong><small>GPL-3.0-only · 含构建脚本</small></span><em>下载</em></a>` : ""}
        <button id="forgetButton" class="setting-row danger"><span><strong>断开这台电脑</strong><small>下次需要重新配对</small></span><em>断开</em></button>
      </div></section>`;
    $$("[data-settings-section]", root).forEach((section) => { section.open = openSections.has(section.dataset.settingsSection); });
    const nextManager = $(".application-manager", root);
    if (nextManager) nextManager.open = state.applicationManagerOpen;
    const nextAudioManager = $(".audio-device-manager", root);
    if (nextAudioManager) nextAudioManager.open = Boolean(state.audioDeviceManagerOpen);
    if (currentPowerMinutes !== undefined && $("[data-power-minutes]", root)) $("[data-power-minutes]", root).value = currentPowerMinutes;
    const nextPowerExtra = $(".power-extra", root);
    if (nextPowerExtra) nextPowerExtra.open = Boolean(state.powerExtraOpen);
    if (focusState) {
      const target = $$('[data-application-action]', root).find((button) => button.dataset.processId === focusState.processId && button.dataset.applicationAction === focusState.action);
      target?.focus({ preventScroll: true });
    }
  }

  async function controlRemoteApplication(button) {
    const action = button.dataset.applicationAction;
    const title = button.dataset.applicationTitle || button.dataset.processName || "这个应用";
    const force = action === "force_kill";
    const message = force
      ? `强制结束“${title}”？\n\n未保存内容会丢失，仅在普通关闭无响应时使用。`
      : `确认关闭“${title}”？\n\n应用仍可询问是否保存未保存内容。`;
    if (!window.confirm(message)) return;
    const controls = $$("[data-application-action]", button.closest(".task-manager") || document);
    state.applicationActionPending = true;
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      await request("/api/action", { method: "POST", body: JSON.stringify({
        type: "application",
        action,
        targetId: button.dataset.processId || "",
        text: button.dataset.processName || "",
        confirm: true,
      }) });
      showToast(force ? "应用已强制结束" : "已请求应用正常关闭");
      await new Promise((resolve) => window.setTimeout(resolve, 900));
      state.applicationActionPending = false;
      state.moreRenderKey = "";
      button.blur();
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
    } finally {
      state.applicationActionPending = false;
      button.removeAttribute("aria-busy");
      controls.forEach((control) => { if (control.isConnected) control.disabled = false; });
    }
  }

  async function performAction(payload, options = {}) {
    // A transport tap chooses its target before a refreshed snapshot can reorder sources.
    if (payload.targetId && payload.type === "media_session" && payload.action === "play_pause") {
      selectPlaybackSource("media", payload.targetId);
    } else if (payload.targetId && payload.type === "video" && payload.action === "space") {
      selectPlaybackSource("browser", payload.targetId);
    }
    vibrate();
    const button = options.button;
    if (button) {
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
    }
    try {
      await request("/api/action", { method: "POST", body: JSON.stringify(payload) });
      if (options.success) showToast(options.success);
      if (options.refresh) setTimeout(() => bootstrap({ quiet: true }), 900);
      return true;
    } catch (error) {
      showToast(error.message);
      return false;
    } finally {
      if (button) {
        button.disabled = false;
        button.removeAttribute("aria-busy");
      }
    }
  }

  async function castControl(action, value = 0, button = null, targetId = undefined) {
    vibrate();
    if (button) {
      button.disabled = true;
      button.setAttribute("aria-busy", "true");
    }
    try {
      await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action, value, targetId }) });
      await bootstrap({ quiet: true });
      return true;
    } catch (error) {
      showToast(error.message);
      return false;
    } finally {
      if (button) {
        button.disabled = false;
        button.removeAttribute("aria-busy");
      }
    }
  }

  function castPayload(item = {}) {
    return {
      url: item.url || $("#castUrl")?.value.trim() || "",
      title: item.title || $("#castTitle")?.value.trim() || "",
      source: item.source || state.data?.deviceLabel || "手机",
      mode: item.mode || "",
      audioDeviceId: item.audioDeviceId || $("#castAudioDevice")?.value || "",
      receiverDisplayId: item.receiverDisplayId || $("#castDisplay")?.value || "",
      startTime: Number(item.startTime ?? item.resumeSeconds) || 0,
    };
  }

  async function startCast(payload) {
    if (!payload.url) return showToast("请先粘贴投屏链接");
    try {
      await request("/api/cast/start", { method: "POST", body: JSON.stringify(payload) });
      showToast("已发送到电脑");
      await bootstrap({ quiet: true });
      setTab("home");
    } catch (error) { showToast(error.message); }
  }

  async function addQueue(payload, queuePosition = "end") {
    if (!payload.url) return showToast("请先粘贴投屏链接");
    try {
      await request("/api/cast/queue", { method: "POST", body: JSON.stringify({ ...payload, queuePosition }) });
      showToast(queuePosition === "next" ? "会在当前内容后播放" : "已加到队尾");
      await bootstrap({ quiet: true });
    } catch (error) { showToast(error.message); }
  }

  async function uploadAndCastFiles() {
    const files = [...($("#castFileInput")?.files || [])].slice(0, 12);
    if (!files.length) return showToast("请先选择音视频文件");
    const form = new FormData();
    files.forEach((file) => form.append("file", file, file.name));
    try {
      const uploaded = await request("/api/files/batch", { method: "POST", body: form });
      const castable = (uploaded.files || []).filter((file) => file.castable && file.streamUrl);
      if (!castable.length) return showToast("文件已上传，但没有可播放的音视频");
      const payloadFor = (file) => ({
        url: new URL(file.streamUrl, location.href).toString(),
        title: file.name || "本地媒体",
        source: state.data?.deviceLabel || "手机文件",
        mode: "media",
        audioDeviceId: $("#castAudioDevice")?.value || "",
      });
      await request("/api/cast/start", { method: "POST", body: JSON.stringify(payloadFor(castable[0])) });
      for (const file of castable.slice(1)) {
        await request("/api/cast/queue", { method: "POST", body: JSON.stringify(payloadFor(file)) });
      }
      showToast(castable.length > 1 ? `已播放首个文件，另有 ${castable.length - 1} 个加入待播` : "已上传并播放");
      $("#castFileInput").value = "";
      await bootstrap({ quiet: true });
      setTab("home");
    } catch (error) { showToast(error.message); }
  }

  async function consumeInitialIntent() {
    if (state.initialIntentConsumed || !state.data?.paired) return;
    state.initialIntentConsumed = true;
    const sharedURL = initialParams.get("cast") || initialParams.get("url");
    if (sharedURL) {
      $("#castUrl").value = sharedURL;
      $("#castTitle").value = initialParams.get("title") || "";
      setTab("cast", { scroll: false });
    }
    const ids = (initialParams.get("sharedFiles") || initialParams.get("sharedFile") || "").split(",").filter(Boolean);
    if (initialParams.get("castSharedFile") === "1" && ids.length) {
      const files = ids.map((id) => (state.data.files || []).find((file) => file.id === id)).filter((file) => file?.castable && file.streamUrl);
      if (files.length) {
        const payloadFor = (file) => ({
          url: new URL(file.streamUrl, location.href).toString(),
          title: file.name || "分享媒体",
          source: "手机分享",
          mode: "media",
          audioDeviceId: $("#castAudioDevice")?.value || "",
        });
        try {
          await request("/api/cast/start", { method: "POST", body: JSON.stringify(payloadFor(files[0])) });
          for (const file of files.slice(1)) {
            await request("/api/cast/queue", { method: "POST", body: JSON.stringify(payloadFor(file)) });
          }
          showToast("已自动播放分享的媒体");
          await bootstrap({ quiet: true });
          setTab("home");
        } catch (error) { showToast(error.message); }
      }
    }
    const shareError = initialParams.get("shareError");
    if (shareError) showToast(shareError);
  }

  function findCastItem(kind, id, url) {
    const source = kind === "favorite" ? state.data?.castFavorites : state.data?.castHistory;
    return (source || []).find((item) => item.id === id || item.url === url);
  }

  async function playCollectionItem(button) {
    const kind = button.dataset.castItemKind;
    const controls = button.closest(".list-actions") ? [...button.closest(".list-actions").querySelectorAll("button")] : [button];
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      if (kind === "queue") {
        await request("/api/cast/queue/play", { method: "POST", body: JSON.stringify({ id: button.dataset.itemId }) });
        await bootstrap({ quiet: true });
        setTab("home");
        return;
      }
      const item = findCastItem(kind, button.dataset.itemId, button.dataset.itemUrl);
      if (!item) throw new Error("播放记录已不存在");
      const payload = castPayload(item);
      if (button.dataset.castStartTime !== undefined) payload.startTime = Number(button.dataset.castStartTime) || 0;
      await request("/api/cast/start", { method: "POST", body: JSON.stringify(payload) });
      showToast("已发送到电脑");
      await bootstrap({ quiet: true });
      setTab("home");
    } catch (error) {
      showToast(error.message);
    } finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  function openLibraryItemMenu(button) {
    const kind = button.dataset.libraryItemKind || "history";
    const item = findCastItem(kind, button.dataset.libraryItemMenu, button.dataset.itemUrl);
    if (!item) return showToast("播放记录已不存在");
    let dialog = $("#libraryItemDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "libraryItemDialog";
      dialog.className = "queue-dialog library-action-dialog";
      document.body.append(dialog);
    }
    const id = escapeHTML(item.id || "");
    const url = escapeHTML(item.url || "");
    const title = escapeHTML(item.title || shortURL(item.url));
    const resume = resumePoint(item);
    const fromStart = resume ? `<button type="button" data-library-item-action="play_start" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">从头播放</button>` : "";
    const collectionAction = kind === "favorite"
      ? `<button class="danger" type="button" data-library-item-action="remove" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">移除收藏</button>`
      : `<button type="button" data-library-item-action="favorite_save" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">加入收藏</button><button class="danger" type="button" data-library-item-action="remove" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">删除记录</button>`;
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="libraryItemDialogTitle"><div class="queue-sheet-head"><span><small>播放与管理</small><strong id="libraryItemDialogTitle">${title}</strong></span><button type="button" data-library-item-dialog-close aria-label="关闭播放与管理">关闭</button></div><div class="queue-sheet-actions">${fromStart}<button class="primary" type="button" data-library-item-action="queue_next" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">接着播放</button><button type="button" data-library-item-action="queue_end" data-library-item-kind="${kind}" data-item-id="${id}" data-item-url="${url}">加到队尾</button>${collectionAction}</div></div>`;
    dialog.showModal();
  }

  async function manageLibraryItem(button) {
    const kind = button.dataset.libraryItemKind || "history";
    const item = findCastItem(kind, button.dataset.itemId, button.dataset.itemUrl);
    if (!item) return showToast("播放记录已不存在");
    const controls = $$('button[data-library-item-action]', button.closest("dialog") || document);
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    try {
      const action = button.dataset.libraryItemAction || "";
      const payload = castPayload(item);
      payload.startTime = action === "play_start" ? 0 : resumePoint(item);
      if (action === "favorite_save") {
        state.data.castFavorites = await request("/api/cast/favorites/save", { method: "POST", body: JSON.stringify(payload) });
        showToast("已加入收藏");
        $("#libraryItemDialog")?.close();
        render();
        return;
      }
      if (action === "remove") {
        const label = kind === "favorite" ? "移除这条收藏？" : "删除这条播放记录？";
        if (!window.confirm(label)) return;
        const path = kind === "favorite" ? "/api/cast/favorites/remove" : "/api/cast/history/remove";
        const result = await request(path, { method: "POST", body: JSON.stringify({ id: item.id, url: item.url }) });
        if (kind === "favorite") state.data.castFavorites = result;
        else state.data.castHistory = result;
        showToast(kind === "favorite" ? "已移除收藏" : "播放记录已删除");
        $("#libraryItemDialog")?.close();
        render();
        return;
      }
      if (action === "play_start") {
        await request("/api/cast/start", { method: "POST", body: JSON.stringify(payload) });
        showToast("已从头播放");
        $("#libraryItemDialog")?.close();
        await bootstrap({ quiet: true });
        setTab("home");
        return;
      }
      const queuePosition = action === "queue_next" ? "next" : "end";
      await request("/api/cast/queue", { method: "POST", body: JSON.stringify({ ...payload, queuePosition }) });
      showToast(queuePosition === "next" ? "会在当前内容后播放" : "已加到队尾");
      $("#libraryItemDialog")?.close();
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
      await bootstrap({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  async function clearLibraryCollection(button) {
    const kind = button.dataset.libraryClear;
    const favorite = kind === "favorite";
    const prompt = favorite ? "清空全部收藏？\n\n这不会删除播放历史。" : "清空全部播放记录？\n\n收藏内容会保留。";
    if (!window.confirm(prompt)) return;
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    try {
      const path = favorite ? "/api/cast/favorites/clear" : "/api/cast/history/clear";
      const result = await request(path, { method: "POST" });
      if (favorite) state.data.castFavorites = result;
      else state.data.castHistory = result;
      showToast(favorite ? "收藏已清空" : "播放记录已清空");
      render();
    } catch (error) {
      showToast(error.message);
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  async function manageCastQueue(button) {
    const action = button.dataset.queueAction || "";
    if (action === "clear" && !window.confirm("清空全部待播内容？\n\n当前正在播放的内容不会停止。")) return;
    const positionSelect = action === "position" ? button.closest(".queue-position-control")?.querySelector("[data-queue-position-select]") : null;
    const requestedIndex = Number(positionSelect?.value);
    if (action === "position" && !Number.isInteger(requestedIndex)) return showToast("请选择目标位置");
    const scope = button.closest(".collection, .remote-control-group") || document;
    const controls = [...$$('button[data-queue-action], button[data-cast-item-kind="queue"], select[data-queue-position-select]', scope)];
    const disabledStates = new Map(controls.map((control) => [control, control.disabled]));
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    vibrate();
    try {
      const requestOptions = { method: "POST" };
      let path = "/api/cast/queue/move";
      if (action === "remove") path = "/api/cast/queue/remove";
      if (action === "clear") path = "/api/cast/queue/clear";
      if (action !== "clear") requestOptions.body = JSON.stringify(action === "remove"
        ? { id: button.dataset.queueId || "" }
        : { id: button.dataset.queueId || "", action, ...(action === "position" ? { index: requestedIndex } : {}) });
      await request(path, requestOptions);
      $("#queueManageDialog")?.close();
      showToast(({ first: "已设为下一条", up: "已上移", down: "已下移", position: `已移到第 ${requestedIndex + 1} 条`, remove: "已移出队列", clear: "待播队列已清空" })[action] || "队列已更新");
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
      await bootstrap({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = disabledStates.get(control) || false; });
      button.removeAttribute("aria-busy");
    }
  }

  async function undoCastQueueChange(button) {
    button.disabled = true;
    button.setAttribute("aria-busy", "true");
    vibrate();
    try {
      await request("/api/cast/queue/undo", { method: "POST", body: JSON.stringify({ revision: Number(button.dataset.queueUndo) || 0 }) });
      showToast("已撤销最近一次队列操作");
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
      await bootstrap({ quiet: true });
    } finally {
      button.disabled = false;
      button.removeAttribute("aria-busy");
    }
  }

  function openQueueManager(button) {
    const queue = state.data?.castQueue?.items || [];
    const index = queue.findIndex((item) => item.id === button.dataset.queueMenu);
    if (index < 0) return showToast("待播内容已不存在");
    const item = queue[index];
    let dialog = $("#queueManageDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "queueManageDialog";
      dialog.className = "queue-dialog";
      document.body.append(dialog);
    }
    dialog.dataset.queueItemId = item.id || "";
    dialog.dataset.queueRevision = String(Number(state.data?.castQueue?.revision) || 0);
    renderQueueManagerDialog(dialog, item, index, queue.length, "调整播放顺序");
    dialog.showModal();
  }

  function renderQueueManagerDialog(dialog, item, index, total, caption) {
    const id = escapeHTML(item.id || "");
    const title = escapeHTML(item.title || shortURL(item.url));
    const firstDisabled = index === 0 ? "disabled aria-disabled=\"true\"" : "";
    const downDisabled = index + 1 >= total ? "disabled aria-disabled=\"true\"" : "";
    const selectDisabled = total <= 1 ? "disabled aria-disabled=\"true\"" : "";
    const positionOptions = Array.from({ length: total }, (_, optionIndex) => `<option value="${optionIndex}" ${optionIndex === index ? "selected" : ""}>第 ${optionIndex + 1} 条</option>`).join("");
    dialog.dataset.queueItemTitle = item.title || shortURL(item.url);
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="queueDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="queueDialogTitle">${title}</strong></span><button type="button" data-queue-dialog-close aria-label="关闭队列管理">关闭</button></div><div class="queue-position-control"><span><small>队列位置</small><strong id="queueDialogPosition">第 ${index + 1} / ${total} 条</strong></span><select data-queue-position-select data-current-index="${index}" aria-label="移动到队列位置" aria-describedby="queueDialogPosition" ${selectDisabled}>${positionOptions}</select><button type="button" data-queue-action="position" data-queue-id="${id}" disabled aria-disabled="true" aria-label="将 ${title} 移动到所选位置">移动</button></div><div class="queue-sheet-actions"><button type="button" data-queue-action="first" data-queue-id="${id}" ${firstDisabled}>设为下一条</button><button type="button" data-queue-action="up" data-queue-id="${id}" ${firstDisabled}>上移一位</button><button type="button" data-queue-action="down" data-queue-id="${id}" ${downDisabled}>下移一位</button><button type="button" class="danger" data-queue-action="remove" data-queue-id="${id}">移出队列</button></div></div>`;
  }

  function syncOpenQueueManager(queue = {}) {
    const dialog = $("#queueManageDialog");
    if (!dialog?.open || !dialog.dataset.queueItemId) return;
    const revision = Number(queue.revision) || 0;
    if (revision === (Number(dialog.dataset.queueRevision) || 0)) return;
    dialog.dataset.queueRevision = String(revision);
    const items = Array.isArray(queue.items) ? queue.items : [];
    const index = items.findIndex((item) => item.id === dialog.dataset.queueItemId);
    const notice = queueExternalNotice(queue);
    const caption = notice ? `${notice.actor} 已更新队列` : "队列顺序已刷新";
    if (index >= 0) {
      renderQueueManagerDialog(dialog, items[index], index, items.length, caption);
      return;
    }
    const title = escapeHTML(dialog.dataset.queueItemTitle || "这条内容");
    dialog.innerHTML = `<div class="queue-sheet" role="document" aria-labelledby="queueDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="queueDialogTitle">${title}</strong></span><button type="button" data-queue-dialog-close aria-label="关闭队列管理">关闭</button></div><p class="queue-sheet-stale" role="status">这条内容已不在待播队列，列表已经刷新。</p></div>`;
  }

  function openQueueBatchManager() {
    const items = state.data?.castQueue?.items || [];
    if (items.length < 2) return showToast("至少需要两条待播内容");
    state.queueBatchSelected = new Set();
    let dialog = $("#queueBatchDialog");
    if (!dialog) {
      dialog = document.createElement("dialog");
      dialog.id = "queueBatchDialog";
      dialog.className = "queue-dialog queue-batch-dialog";
      document.body.append(dialog);
    }
    renderQueueBatchDialog(dialog, items, "待播队列");
    dialog.showModal();
  }

  function closeQueueBatchManager() {
    state.queueBatchSelected.clear();
    $("#queueBatchDialog")?.close();
  }

  function renderQueueBatchDialog(dialog, items, caption) {
    const active = dialog.open && dialog.contains(document.activeElement) ? document.activeElement : null;
    const focusState = active ? {
      itemID: active.matches("[data-queue-batch-select]") ? active.value : "",
      itemIndex: active.matches("[data-queue-batch-select]") ? $$('[data-queue-batch-select]', dialog).indexOf(active) : -1,
      action: active.dataset.queueBatchAction || "",
      toggleAll: active.matches("[data-queue-batch-toggle-all]"),
      close: active.matches("[data-queue-batch-close]"),
    } : null;
    const itemIDs = new Set(items.map((item) => item.id));
    state.queueBatchSelected = new Set([...state.queueBatchSelected].filter((id) => itemIDs.has(id)));
    dialog.dataset.queueRevision = String(Number(state.data?.castQueue?.revision) || 0);
    const rows = items.map((item, index) => {
      const id = escapeHTML(item.id || "");
      const source = item.source || shortURL(item.url);
      const meta = [source, queueAdderMeta(item, source)].filter(Boolean).join(" · ");
      const checked = state.queueBatchSelected.has(item.id) ? "checked" : "";
      return `<label class="queue-batch-item"><input type="checkbox" value="${id}" data-queue-batch-select ${checked}><span class="list-index">${String(index + 1).padStart(2, "0")}</span><span class="list-copy"><strong>${escapeHTML(item.title || shortURL(item.url))}</strong><small>${escapeHTML(meta)}</small></span></label>`;
    }).join("");
    dialog.innerHTML = `<div class="queue-sheet queue-batch-sheet" role="document" aria-labelledby="queueBatchDialogTitle"><div class="queue-sheet-head"><span><small>${escapeHTML(caption)}</small><strong id="queueBatchDialogTitle">批量管理</strong></span><button type="button" data-queue-batch-close aria-label="关闭批量管理">关闭</button></div><div class="queue-batch-tools"><p id="queueBatchHint">选择后一次调整，当前播放不会停止。</p><button type="button" data-queue-batch-toggle-all>全选</button></div><div class="queue-batch-list" role="group" aria-describedby="queueBatchHint">${rows}</div><div class="queue-batch-footer"><strong data-queue-batch-count>已选择 0 条</strong><div class="queue-batch-actions"><button type="button" data-queue-batch-action="next" disabled>放到接下来</button><button type="button" data-queue-batch-action="end" disabled>移到队尾</button><button type="button" class="danger" data-queue-batch-action="remove" disabled>移出队列</button></div></div></div>`;
    updateQueueBatchDialog(dialog);
    if (focusState) {
      const checkboxes = $$('[data-queue-batch-select]', dialog);
      let target = focusState.itemID ? checkboxes.find((checkbox) => checkbox.value === focusState.itemID) : null;
      if (!target && focusState.itemIndex >= 0) target = checkboxes[Math.min(focusState.itemIndex, checkboxes.length - 1)];
      if (!target && focusState.action) target = $$('[data-queue-batch-action]', dialog).find((button) => button.dataset.queueBatchAction === focusState.action);
      if (!target && focusState.toggleAll) target = $("[data-queue-batch-toggle-all]", dialog);
      if (!target && focusState.close) target = $("[data-queue-batch-close]", dialog);
      target?.focus({ preventScroll: true });
    }
  }

  function updateQueueBatchDialog(dialog) {
    if (!dialog) return;
    const selectedCount = state.queueBatchSelected.size;
    const itemCount = $$("[data-queue-batch-select]", dialog).length;
    const count = $("[data-queue-batch-count]", dialog);
    if (count) count.textContent = `已选择 ${selectedCount} 条`;
    const toggleAll = $("[data-queue-batch-toggle-all]", dialog);
    if (toggleAll) toggleAll.textContent = selectedCount === itemCount ? "清除选择" : "全选";
    $$('[data-queue-batch-action]', dialog).forEach((button) => {
      button.disabled = selectedCount === 0;
      button.setAttribute("aria-disabled", String(selectedCount === 0));
    });
  }

  function toggleQueueBatchAll(button) {
    const dialog = button.closest("#queueBatchDialog");
    const checkboxes = $$('[data-queue-batch-select]', dialog);
    const shouldSelect = state.queueBatchSelected.size !== checkboxes.length;
    state.queueBatchSelected = new Set(shouldSelect ? checkboxes.map((checkbox) => checkbox.value) : []);
    checkboxes.forEach((checkbox) => { checkbox.checked = shouldSelect; });
    updateQueueBatchDialog(dialog);
    vibrate();
  }

  async function manageQueueBatch(button) {
    const action = button.dataset.queueBatchAction || "";
    const items = state.data?.castQueue?.items || [];
    const ids = items.map((item) => item.id).filter((id) => state.queueBatchSelected.has(id));
    if (!ids.length) return showToast("请至少选择一条待播内容");
    if (action === "remove" && !window.confirm(`移出选中的 ${ids.length} 条待播内容？\n\n当前正在播放的内容不会停止。`)) return;
    const dialog = button.closest("#queueBatchDialog");
    const controls = $$('button, input', dialog);
    controls.forEach((control) => { control.disabled = true; });
    button.setAttribute("aria-busy", "true");
    vibrate();
    try {
      await request("/api/cast/queue/batch", { method: "POST", body: JSON.stringify({ ids, action }) });
      closeQueueBatchManager();
      showToast(({ next: `${ids.length} 条已放到接下来`, end: `${ids.length} 条已移到队尾`, remove: `已移出 ${ids.length} 条` })[action] || "队列已更新");
      await bootstrap({ quiet: true });
    } catch (error) {
      showToast(error.message);
      await bootstrap({ quiet: true });
    } finally {
      controls.forEach((control) => { control.disabled = false; });
      button.removeAttribute("aria-busy");
    }
  }

  function syncOpenQueueBatchManager(queue = {}) {
    const dialog = $("#queueBatchDialog");
    if (!dialog?.open) return;
    const revision = Number(queue.revision) || 0;
    if (revision === (Number(dialog.dataset.queueRevision) || 0)) return;
    const items = Array.isArray(queue.items) ? queue.items : [];
    if (!items.length) {
      closeQueueBatchManager();
      showToast("待播队列现在为空");
      return;
    }
    const notice = queueExternalNotice(queue);
    renderQueueBatchDialog(dialog, items, notice ? `${notice.actor} 已更新队列` : "队列已经刷新");
  }

  function stopSocket(reason = "") {
    clearTimeout(retryTimer);
    retryTimer = 0;
    const old = session;
    session = null;
    cancelTouchpads();
    if (!old) return;
    clearTimeout(old.timer);
    try { old.socket.close(1000, reason); } catch {}
  }

  function retrySocket() {
    stopSocket("remote-retry");
    updateConnection();
    if (!transportActive || !state.data?.paired) return;
    retryTimer = setTimeout(() => {
      retryTimer = 0;
      connectWS();
    }, retryDelay);
    retryDelay = Math.min(retryDelay * 2, MAX_RETRY);
  }

  function connectWS() {
    if (!transportActive || !state.data?.paired || session || retryTimer) return;
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";
    let socket;
    try {
      socket = new WebSocket(`${protocol}//${location.host}/ws${state.token ? `?token=${encodeURIComponent(state.token)}` : ""}`);
    } catch {
      retrySocket();
      return;
    }
    const current = { socket, ready: false, waitingForPong: false, expires: 0, timer: 0 };
    session = current;
    const expire = () => { if (session === current) retrySocket(); };
    function armDeadline() {
      clearTimeout(current.timer);
      current.expires = Date.now() + SOCKET_TIMEOUT;
      current.timer = setTimeout(expire, SOCKET_TIMEOUT);
    }
    function ping() {
      if (session !== current) return;
      if (Date.now() >= current.expires) return expire();
      current.waitingForPong = true;
      armDeadline();
      try { socket.send(JSON.stringify({ type: "ping" })); } catch { expire(); }
    }
    armDeadline();
    socket.addEventListener("open", ping);
    socket.addEventListener("error", expire);
    socket.addEventListener("close", expire);
    socket.addEventListener("message", (event) => {
      if (session !== current) return;
      let msg;
      try { msg = JSON.parse(event.data); } catch { return; }
      if (msg?.type === "pong" && current.waitingForPong) {
        if (Date.now() >= current.expires) return expire();
        clearTimeout(current.timer);
        current.ready = true;
        current.waitingForPong = false;
        current.expires = Date.now() + PING_INTERVAL + SOCKET_TIMEOUT;
        current.timer = setTimeout(ping, PING_INTERVAL);
        retryDelay = FIRST_RETRY;
        updateConnection();
      } else if (msg?.type === "device_removed") {
        stopSocket();
        writeSetting(TOKEN_KEY, null);
        state.token = "";
        state.data = null;
        showPair();
        bootstrap();
      }
    });
  }

  function pointerReady() {
    if (!session?.ready || session.socket.readyState !== WebSocket.OPEN) return false;
    if (Date.now() < session.expires) return true;
    retrySocket();
    return false;
  }

  function wsSend(message) {
    if (!pointerReady()) return false;
    // Obsolete movement should not build up behind a congested connection.
    if (session.socket.bufferedAmount > 0 &&
        (message.type === "pointer.move" || message.type === "pointer.scroll")) return false;
    try {
      session.socket.send(JSON.stringify(message));
      return true;
    } catch {
      retrySocket();
      return false;
    }
  }

  function syncTransport() {
    const active = networkAvailable && !pageHidden && !document.hidden;
    if (!state.data && !networkAvailable) {
      $("#loadingScreen p").textContent = "网络已断开，请连接接收器所在的网络";
    }
    if (active === transportActive) return;
    if (!active) {
      // Release a held drag on its original socket if the transport still works.
      cancelTouchpads();
      transportActive = false;
      stopSocket(networkAvailable ? "remote-hidden" : "remote-offline");
      clearTimeout(state.refreshTimer);
      state.bootstrapSeq++;
      cancelBootstrap?.();
      cancelBootstrap = null;
      state.httpOnline = false;
    } else {
      transportActive = true;
      if (!state.data) $("#loadingScreen p").textContent = "正在寻找 CAATV 接收器…";
      retryDelay = FIRST_RETRY;
      connectWS();
      bootstrap();
    }
    updateConnection();
  }

  const touchpadCleanups = new Map();
  function cancelTouchpads() {
    for (const [element, cancel] of touchpadCleanups) {
      cancel();
      if (!element.isConnected) touchpadCleanups.delete(element);
    }
  }

  function setupTouchpad(element) {
    for (const [oldElement, cancel] of touchpadCleanups) {
      if (!oldElement.isConnected) { cancel(); touchpadCleanups.delete(oldElement); }
    }
    let pointers = new Map();
    let lastCenter = null;
    let startPoint = null;
    let moved = false;
    let downTimer = 0;
    let dragging = false;
    let acceptContextMenu = false;
    let lastTapAt = 0;
    let singleTapTimer = 0;
    let gestureMaxPointers = 0;
    let gestureStartedAt = 0;
    const sensitivity = 1.55;
    const cancelGesture = () => {
      acceptContextMenu = false;
      clearTimeout(downTimer);
      clearTimeout(singleTapTimer);
      if (dragging) wsSend({ type: "pointer.up", button: "left" });
      dragging = false;
      const captured = [...pointers.keys()];
      pointers.clear();
      lastCenter = startPoint = null;
      moved = false;
      gestureMaxPointers = lastTapAt = 0;
      for (const id of captured) {
        if (element.hasPointerCapture(id)) element.releasePointerCapture(id);
      }
    };
    touchpadCleanups.set(element, cancelGesture);

    element.addEventListener("pointerdown", (event) => {
      if (!pointerReady()) return;
      acceptContextMenu = true;
      element.setPointerCapture(event.pointerId);
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      startPoint = { x: event.clientX, y: event.clientY, at: performance.now() };
      if (pointers.size === 1) {
        moved = false;
        gestureStartedAt = performance.now();
        gestureMaxPointers = 1;
      } else {
        if (dragging) {
          wsSend({ type: "pointer.up", button: "left" });
          dragging = false;
        }
        gestureMaxPointers = Math.max(gestureMaxPointers, pointers.size);
        clearTimeout(downTimer);
      }
      if (pointers.size === 1) {
        downTimer = setTimeout(() => {
          dragging = wsSend({ type: "pointer.down", button: "left" });
          if (dragging) vibrate(15);
        }, 520);
      }
    });
    element.addEventListener("pointermove", (event) => {
      const previous = pointers.get(event.pointerId);
      if (!previous) return;
      pointers.set(event.pointerId, { x: event.clientX, y: event.clientY });
      if (pointers.size >= 2) {
        clearTimeout(downTimer);
        const values = [...pointers.values()];
        const center = { x: (values[0].x + values[1].x) / 2, y: (values[0].y + values[1].y) / 2 };
        if (lastCenter) {
          const delta = Math.round((center.y - lastCenter.y) * 1.4);
          if (Math.abs(delta) > 1) {
            moved = true;
            wsSend({ type: "pointer.scroll", delta: -delta });
          }
        }
        lastCenter = center;
      } else {
        const dx = (event.clientX - previous.x) * sensitivity;
        const dy = (event.clientY - previous.y) * sensitivity;
        if (Math.abs(dx) + Math.abs(dy) > 1) {
          moved = true;
          clearTimeout(downTimer);
          wsSend({ type: "pointer.move", dx, dy });
        }
      }
    });
    const end = (event) => {
      clearTimeout(downTimer);
      const point = pointers.get(event.pointerId);
      pointers.delete(event.pointerId);
      lastCenter = null;
      if (dragging) {
        wsSend({ type: "pointer.up", button: "left" });
        dragging = false;
      } else if (!moved && pointers.size === 0 && gestureMaxPointers === 2 && performance.now() - gestureStartedAt < 480) {
        clearTimeout(singleTapTimer);
        lastTapAt = 0;
        wsSend({ type: "pointer.click", button: "right" });
        vibrate([10, 28, 10]);
      } else if (!moved && pointers.size === 0 && gestureMaxPointers === 1 && point && startPoint && performance.now() - startPoint.at < 420) {
        const now = performance.now();
        if (lastTapAt && now - lastTapAt < 300) {
          clearTimeout(singleTapTimer);
          lastTapAt = 0;
          wsSend({ type: "pointer.double_click", button: "left" });
          vibrate([8, 35, 8]);
        } else {
          lastTapAt = now;
          singleTapTimer = setTimeout(() => {
            wsSend({ type: "pointer.click", button: "left" });
            vibrate();
          }, 260);
        }
      }
      if (pointers.size === 0) gestureMaxPointers = 0;
    };
    element.addEventListener("pointerup", end);
    element.addEventListener("pointercancel", cancelGesture);
    element.addEventListener("lostpointercapture", (event) => {
      if (pointers.has(event.pointerId)) cancelGesture();
    });
    element.addEventListener("contextmenu", (event) => {
      event.preventDefault();
      if (!acceptContextMenu) return;
      cancelGesture();
      wsSend({ type: "pointer.click", button: "right" });
    });
  }

  let shakeWebMotionListening = false;
  let nativeMotionActive = false;
  let shakeMotionSampleReceived = false;
  let shakeMotionProbeTimer = 0;
  let shakeLastSign = 0;
  let shakeAlternations = 0;
  let shakeWindowStartedAt = 0;
  let shakeLastTriggeredAt = 0;

  function motionAcceleration(event) {
    return [event.nativeAcceleration, event.acceleration, event.accelerationIncludingGravity]
      .find((candidate) => candidate && [candidate.x, candidate.y, candidate.z]
        .some(Number.isFinite)) || {};
  }

  function motionAxis(acceleration) {
    const angle = Number(screen.orientation?.angle ?? window.orientation ?? 0);
    return Math.abs(angle) === 90 || Math.abs(angle) === 270 ? Number(acceleration.y) || 0 : Number(acceleration.x) || 0;
  }

  function nativeMotionControl() {
    const control = window.CAATVNative?.setMotionSensorEnabled;
    return typeof control === "function" ? control.bind(window.CAATVNative) : null;
  }

  function motionUnavailableMessage() {
    if (!window.isSecureContext && location.protocol !== "file:") {
      return "浏览器通过局域网 HTTP 无法读取动作传感器，请使用 CAATV App";
    }
    return "当前浏览器未开放动作传感器，请检查网站权限或使用 CAATV App";
  }

  function handleNativeMotion(sample) {
    if (sample?.error) {
      if (state.shakeLocate) {
        state.shakeLocate = false;
        writeSetting(SHAKE_LOCATE_KEY, "off");
        nativeMotionActive = false;
        renderMore();
        showToast("这台手机没有可用的动作传感器");
      }
      return;
    }
    handleShakeLocate({ nativeAcceleration: sample });
  }

  window.CAATVNativeMotion = handleNativeMotion;

  function handleShakeLocate(event) {
    if (!state.shakeLocate || document.hidden) return;
    const acceleration = motionAcceleration(event);
    if (![acceleration.x, acceleration.y, acceleration.z].some(Number.isFinite)) return;
    shakeMotionSampleReceived = true;
    clearTimeout(shakeMotionProbeTimer);
    shakeMotionProbeTimer = 0;
    const axis = motionAxis(acceleration);
    const sign = Math.abs(axis) >= 8.5 ? Math.sign(axis) : 0;
    if (!sign) return;
    const now = performance.now();
    if (!shakeWindowStartedAt || now - shakeWindowStartedAt > 1100) {
      shakeWindowStartedAt = now;
      shakeAlternations = 0;
      shakeLastSign = sign;
      return;
    }
    if (sign === shakeLastSign) return;
    shakeLastSign = sign;
    shakeAlternations += 1;
    if (shakeAlternations < 3 || now - shakeLastTriggeredAt < 2600) return;
    shakeLastTriggeredAt = now;
    shakeAlternations = 0;
    performAction({ type: "pointer", action: "locate" }, { success: "正在电脑上定位鼠标" });
  }

  function startShakeLocateListener() {
    const nativeControl = nativeMotionControl();
    const webMotionAvailable = "DeviceMotionEvent" in window;
    if (!nativeControl && !webMotionAvailable) return false;
    if (webMotionAvailable && !shakeWebMotionListening) {
      window.addEventListener("devicemotion", handleShakeLocate, { passive: true });
      shakeWebMotionListening = true;
    }
    if (nativeControl && !nativeMotionActive && !document.hidden) {
      const started = nativeControl(true);
      if (started === false) return false;
      nativeMotionActive = true;
    }
    return true;
  }

  function stopNativeMotionSensor() {
    const nativeControl = nativeMotionControl();
    if (nativeControl && nativeMotionActive) nativeControl(false);
    nativeMotionActive = false;
  }

  function armShakeMotionProbe() {
    shakeMotionSampleReceived = false;
    clearTimeout(shakeMotionProbeTimer);
    shakeMotionProbeTimer = window.setTimeout(() => {
      if (!state.shakeLocate || shakeMotionSampleReceived) return;
      state.shakeLocate = false;
      writeSetting(SHAKE_LOCATE_KEY, "off");
      stopNativeMotionSensor();
      renderMore();
      showToast(motionUnavailableMessage());
    }, 1800);
  }

  async function toggleShakeLocate(button) {
    if (state.shakeLocate) {
      state.shakeLocate = false;
      writeSetting(SHAKE_LOCATE_KEY, "off");
      clearTimeout(shakeMotionProbeTimer);
      shakeMotionProbeTimer = 0;
      stopNativeMotionSensor();
      renderMore();
      return;
    }
    try {
      if (!nativeMotionControl() && typeof window.DeviceMotionEvent?.requestPermission === "function") {
        const permission = await window.DeviceMotionEvent.requestPermission();
        if (permission !== "granted") throw new Error("未获得动作传感器权限");
      }
      state.shakeLocate = true;
      if (!startShakeLocateListener()) throw new Error(motionUnavailableMessage());
      armShakeMotionProbe();
      writeSetting(SHAKE_LOCATE_KEY, "on");
      renderMore();
      showToast("已开启，左右摇手机即可找鼠标");
    } catch (error) {
      state.shakeLocate = false;
      writeSetting(SHAKE_LOCATE_KEY, "off");
      clearTimeout(shakeMotionProbeTimer);
      shakeMotionProbeTimer = 0;
      stopNativeMotionSensor();
      renderMore();
      showToast(error.message || "无法开启摇晃找鼠标");
      button?.setAttribute("aria-pressed", "false");
    }
  }

  document.addEventListener("click", (event) => {
    const powerButton = event.target.closest("[data-system-power]");
    if (powerButton) return controlSystemPower(powerButton);
    const timerEffect = event.target.closest("[data-playback-timer-effect]");
    if (timerEffect) {
      state.playbackTimerEffect = timerEffect.dataset.playbackTimerEffect === "stop" ? "stop" : "pause";
      vibrate();
      return renderPlaybackTimerControl({ force: true });
    }
    const timerPreset = event.target.closest("[data-playback-timer-minutes]");
    if (timerPreset) return setPlaybackTimer(Number(timerPreset.dataset.playbackTimerMinutes), timerPreset);
    const timerEnd = event.target.closest("[data-playback-timer-end]");
    if (timerEnd) return setEndOfContentPlaybackTimer(timerEnd);
    const timerCancel = event.target.closest("[data-playback-timer-cancel]");
    if (timerCancel) return cancelPlaybackTimer(timerCancel);
    if (event.target.closest("[data-playback-timer-close]")) {
      state.playbackTimerOpen = false;
      return renderPlaybackTimerControl({ force: true });
    }
    if (event.target.closest("#playbackTimerButton")) {
      state.playbackTimerOpen = !state.playbackTimerOpen;
      if (state.playbackTimerOpen && state.data?.playbackTimer?.active && state.data.playbackTimer.mode !== "end") {
        state.playbackTimerEffect = state.data.playbackTimer.effect === "stop" ? "stop" : "pause";
      }
      vibrate();
      return renderPlaybackTimerControl();
    }
    if (state.playbackTimerOpen && !event.target.closest("#playbackTimerPopover")) {
      state.playbackTimerOpen = false;
      renderPlaybackTimerControl();
    }
    const miniPlayerButton = event.target.closest("[data-mini-player-open]");
    if (miniPlayerButton) return openMiniPlayer(miniPlayerButton.dataset.miniPlayerOpen, miniPlayerButton.dataset.miniTargetId || "");
    const tabButton = event.target.closest("[data-tab-target]");
    if (tabButton) return setTab(tabButton.dataset.tabTarget);
    const modeButton = event.target.closest("[data-mode]");
    if (modeButton) {
      state.mode = modeButton.dataset.mode;
      writeSetting(MODE_KEY, state.mode);
      vibrate();
      renderRemote();
      return renderMiniPlayer();
    }
    if (event.target.closest("[data-bilibili-open]")) {
      const cast = state.data.cast;
      const dialog = $("#bilibiliDialog");
      dialog.dataset.castId = cast.id;
      $("#bilibiliText").value = "";
      $("#bilibiliLocalForm").hidden = cast.mode !== "media";
      dialog.querySelector('[data-bilibili-action="player"]').hidden = !cast.bilibili || cast.mode === "page";
      dialog.querySelector('[data-bilibili-action="phone"]').hidden = !cast.bilibili;
      $("#bilibiliFeedback").textContent = cast.bilibili ? "" : "本次投屏未提供 B 站视频编号。";
      dialog.showModal();
      return;
    }
    if (event.target.closest("[data-bilibili-close]")) return $("#bilibiliDialog").close();
    const biliButton = event.target.closest("[data-bilibili-action]");
    if (biliButton) return bilibiliAction(biliButton.dataset.bilibiliAction, biliButton);
    const castButton = event.target.closest("[data-cast-control]");
    if (castButton) return castControl(castButton.dataset.castControl, Number(castButton.dataset.castValue) || 0, castButton);
	if (event.target.closest("[data-playback-mode-close]")) return $("#queuePlaybackModeDialog")?.close();
	const playbackModeOpen = event.target.closest("[data-playback-mode-open]");
	if (playbackModeOpen) return openQueuePlaybackMode();
	const playbackModeButton = event.target.closest("[data-playback-mode]");
	if (playbackModeButton) return setQueuePlaybackMode(playbackModeButton);
	const queueShuffleButton = event.target.closest("[data-queue-shuffle]");
	if (queueShuffleButton) return shuffleQueue(queueShuffleButton);
    const mediaSessionButton = event.target.closest("[data-media-session-select]");
    if (mediaSessionButton) {
      selectPlaybackSource("media", mediaSessionButton.dataset.mediaSessionSelect);
      vibrate();
      const session = (state.data?.mediaSessions || []).find((item) => item.id === state.mediaSessionId);
      renderPlaybackSelectionSurfaces();
      return showToast(`上方控制已切换到 ${mediaSessionLabel(session || {})}`);
    }
    const browserSourceButton = event.target.closest("[data-browser-source-select]");
    if (browserSourceButton) {
      selectPlaybackSource("browser", browserSourceButton.dataset.browserSourceSelect);
      vibrate();
      const source = freshBrowserSources().find((item) => item.pageId === state.browserSourcePageId);
      renderPlaybackSelectionSurfaces();
      return showToast(`上方控制已切换到 ${browserSourceSite(source || {}).label}`);
    }
    const deleteRuleButton = event.target.closest("[data-playback-rule-delete]");
    if (deleteRuleButton) return deletePlaybackRule(deleteRuleButton.dataset.playbackRuleDelete);
    const resumeRuleButton = event.target.closest("[data-playback-rule-resume]");
    if (resumeRuleButton) return resumePlaybackRuleForSession(resumeRuleButton.dataset.playbackRuleResume, resumeRuleButton);
    const automaticUndoButton = event.target.closest("[data-automatic-action-undo]");
    if (automaticUndoButton) return undoAutomaticAction(automaticUndoButton.dataset.automaticActionUndo, automaticUndoButton);
    if (event.target.closest("[data-queue-batch-close]")) return closeQueueBatchManager();
    const queueBatchOpen = event.target.closest("[data-queue-batch-open]");
    if (queueBatchOpen) return openQueueBatchManager();
    const queueBatchToggle = event.target.closest("[data-queue-batch-toggle-all]");
    if (queueBatchToggle) return toggleQueueBatchAll(queueBatchToggle);
    const queueBatchAction = event.target.closest("[data-queue-batch-action]");
    if (queueBatchAction) return manageQueueBatch(queueBatchAction);
    if (event.target.closest("[data-queue-dialog-close]")) return $("#queueManageDialog")?.close();
    if (event.target.closest("[data-library-item-dialog-close]")) return $("#libraryItemDialog")?.close();
    const libraryMenuButton = event.target.closest("[data-library-item-menu]");
    if (libraryMenuButton) return openLibraryItemMenu(libraryMenuButton);
    const libraryActionButton = event.target.closest("[data-library-item-action]");
    if (libraryActionButton) return manageLibraryItem(libraryActionButton);
    const libraryClearButton = event.target.closest("[data-library-clear]");
    if (libraryClearButton) return clearLibraryCollection(libraryClearButton);
    const queueUndoButton = event.target.closest("[data-queue-undo]");
    if (queueUndoButton) return undoCastQueueChange(queueUndoButton);
    const queueMenuButton = event.target.closest("[data-queue-menu]");
    if (queueMenuButton) return openQueueManager(queueMenuButton);
    const queueButton = event.target.closest("[data-queue-action]");
    if (queueButton) return manageCastQueue(queueButton);
    const itemButton = event.target.closest("[data-cast-item-kind]");
    if (itemButton) return playCollectionItem(itemButton);
    const applicationButton = event.target.closest("[data-application-action]");
    if (applicationButton) return controlRemoteApplication(applicationButton);
    const actionButton = event.target.closest("[data-action-type]");
    if (actionButton) {
      const type = actionButton.dataset.actionType;
      const payload = { type };
      if (type === "macro") {
        const macro = (state.data?.macros || []).find((item) => item.id === actionButton.dataset.targetId);
        if (macro?.confirm) {
          if (!window.confirm(`运行“${macro.name}”？\n${macro.description || "此组合操作需要确认。"}`)) return;
          payload.confirm = true;
        }
      }
      if (actionButton.dataset.action) payload.action = actionButton.dataset.action;
      if (actionButton.dataset.key) payload.key = actionButton.dataset.key;
      if (actionButton.dataset.targetId) payload.targetId = actionButton.dataset.targetId;
      if (actionButton.dataset.text !== undefined) payload.text = actionButton.dataset.text;
      if (actionButton.dataset.value !== undefined) payload.value = Number(actionButton.dataset.value) || 0;
      const browserCommand = type === "video" && Boolean(payload.targetId);
      return performAction(payload, {
        button: actionButton,
        success: actionButton.dataset.success || (browserCommand ? "已发送，等待网页确认" : ""),
        refresh: actionButton.dataset.refresh === "true" || browserCommand,
      });
    }
    if (event.target.closest("#sendTextButton")) return sendKeyboardText();
    if (event.target.closest("#hapticToggle")) {
      state.haptics = !state.haptics;
      writeSetting(HAPTIC_KEY, state.haptics ? "on" : "off");
      renderMore();
      vibrate();
    }
    const shakeLocateButton = event.target.closest("#shakeLocateToggle");
    if (shakeLocateButton) return toggleShakeLocate(shakeLocateButton);
    if (event.target.closest("#forgetButton")) {
      cancelTouchpads();
      writeSetting(TOKEN_KEY, null);
      document.cookie = "caatv_token=; Max-Age=0; Path=/; SameSite=Lax";
      state.data = null;
      state.token = "";
      stopSocket("remote-disconnect");
      bootstrap();
    }
  });

  document.addEventListener("keydown", (event) => {
    if (event.target.id === "keyboardText" && event.key === "Enter" && (event.ctrlKey || event.metaKey) && !event.isComposing && !event.repeat) {
      event.preventDefault();
      sendKeyboardText();
    }
  });

  document.addEventListener("input", (event) => {
    if (event.target.id === "keyboardText") {
      state.keyboardDraft = event.target.value;
      state.keyboardDraftRevision++;
      state.keyboardFeedback = "";
      updateKeyboardFeedback();
      return;
    }
    if (event.target.matches?.("#playbackTimerCustomMinutes")) {
      state.playbackTimerCustomMinutes = event.target.value;
      return;
    }
    const castPosition = event.target.closest?.("[data-cast-position]");
    if (castPosition) {
      const output = castPosition.closest(".cast-timeline")?.querySelector("[data-cast-position-output]");
      if (output) output.textContent = `${formatTime(castPosition.value)} / ${formatTime(castPosition.max)}`;
      return;
    }
    const position = event.target.closest?.("[data-media-session-position]");
    if (position) {
      const output = position.closest(".source-timeline")?.querySelector("[data-media-position-output]");
      if (output) output.textContent = `${formatTime(position.value)} / ${formatTime(position.max)}`;
      return;
    }
    const slider = event.target.closest?.("[data-source-volume]");
    if (!slider) return;
    const output = slider.closest(".source-volume")?.querySelector("[data-volume-output]");
    if (output) output.textContent = `${slider.value}%`;
  });

  document.addEventListener("change", async (event) => {
    const gain = event.target.closest?.("[data-audio-gain]");
    if (gain) {
      const targetId = gain.dataset.gainTarget;
      const value = Number(gain.value);
      gain.disabled = true;
      try {
        const ok = gain.dataset.audioGain === "cast"
          ? await castControl("set_gain", value, null, targetId)
          : await performAction({ type: "video", action: "video_set_gain", targetId, value }, { success: "已发送，等待网页确认", refresh: true });
        if (!ok) gain.value = gain.dataset.currentGain;
      } finally {
        gain.disabled = false;
      }
      return;
    }
    const defaultAudio = event.target.closest?.("[data-default-audio-device]");
    if (defaultAudio) {
      const previous = defaultAudio.dataset.currentDeviceId || "";
      defaultAudio.disabled = true;
      try {
        const ok = await performAction({ type: "audio_default", text: defaultAudio.value });
        if (!ok) {
          defaultAudio.value = previous;
        } else {
          await new Promise((resolve) => window.setTimeout(resolve, 700));
          await bootstrap({ quiet: true });
          showToast("系统默认扬声器已切换");
        }
      } finally {
        defaultAudio.disabled = false;
      }
      return;
    }
    const queueBatchSelect = event.target.closest?.("[data-queue-batch-select]");
    if (queueBatchSelect) {
      if (queueBatchSelect.checked) state.queueBatchSelected.add(queueBatchSelect.value);
      else state.queueBatchSelected.delete(queueBatchSelect.value);
      updateQueueBatchDialog(queueBatchSelect.closest("#queueBatchDialog"));
      vibrate();
      return;
    }
    const queuePosition = event.target.closest?.("[data-queue-position-select]");
    if (queuePosition) {
      const moveButton = queuePosition.closest(".queue-position-control")?.querySelector('[data-queue-action="position"]');
      if (moveButton) {
        const unchanged = Number(queuePosition.value) === Number(queuePosition.dataset.currentIndex);
        moveButton.disabled = unchanged;
        moveButton.setAttribute("aria-disabled", String(unchanged));
      }
      return;
    }
    const castPosition = event.target.closest?.("[data-cast-position]");
    if (castPosition) {
      castPosition.disabled = true;
      await castControl("seek", Number(castPosition.value));
      castPosition.dataset.currentPosition = castPosition.value;
      castPosition.disabled = false;
      return;
    }
    const castAudio = event.target.closest?.("#castAudioDevice");
    if (castAudio) {
      writeSetting(CAST_AUDIO_KEY, castAudio.value);
      return;
    }
    const activeCastAudio = event.target.closest?.("[data-cast-audio-device]");
    if (activeCastAudio) {
      const previous = activeCastAudio.dataset.currentDeviceId || "";
      activeCastAudio.disabled = true;
      activeCastAudio.setAttribute("aria-busy", "true");
      try {
        const result = await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action: "set_audio_device", targetId: activeCastAudio.value }) });
        state.data.cast = result;
        await bootstrap({ quiet: true });
        showToast(`声音已切换到 ${result?.audioDeviceName || "系统默认"}`);
      } catch (error) {
        activeCastAudio.value = previous;
        showToast(error.message);
      } finally {
        activeCastAudio.disabled = false;
        activeCastAudio.removeAttribute("aria-busy");
      }
      return;
    }
	const castQuality = event.target.closest?.("[data-cast-quality]");
	if (castQuality) {
	  const previous = castQuality.dataset.currentQuality || "";
	  const requestedLabel = castQuality.selectedOptions?.[0]?.textContent?.trim() || "所选画质";
	  castQuality.disabled = true;
	  castQuality.setAttribute("aria-busy", "true");
	  try {
		const result = await request("/api/cast/control", { method: "POST", body: JSON.stringify({ action: "set_quality", value: Number(castQuality.value) }) });
		state.data.cast = result;
		const actual = result?.qualityLabel || requestedLabel;
		showToast(actual === requestedLabel ? `已切换到 ${actual}` : `当前最高可用：${actual}`);
		await bootstrap({ quiet: true });
	  } catch (error) {
		castQuality.value = previous;
		showToast(error.message);
	  } finally {
		castQuality.disabled = false;
		castQuality.removeAttribute("aria-busy");
	  }
	  return;
	}
    const route = event.target.closest?.("[data-audio-route]");
    if (route) {
      const previous = route.dataset.currentDeviceId || "";
      route.disabled = true;
      const ok = await performAction({ type: "audio_route", targetId: route.dataset.processId || "", text: route.value });
      if (!ok) {
        route.value = previous;
      } else {
        await new Promise((resolve) => window.setTimeout(resolve, 900));
        await bootstrap({ quiet: true });
        showToast("应用声音去向已更新");
      }
      route.disabled = false;
      return;
    }
    const position = event.target.closest?.("[data-media-session-position]");
    if (position) {
      const previous = position.dataset.currentPosition || "0";
      position.disabled = true;
      const ok = await performAction({
        type: "media_session",
        action: "set_position",
        targetId: position.dataset.targetId || "",
        value: Number(position.value),
      });
      if (!ok) {
        position.value = previous;
        const output = position.closest(".source-timeline")?.querySelector("[data-media-position-output]");
        if (output) output.textContent = `${formatTime(previous)} / ${formatTime(position.max)}`;
      } else {
        position.dataset.currentPosition = position.value;
        showToast(`已跳到 ${formatTime(position.value)}`);
        await new Promise((resolve) => window.setTimeout(resolve, 700));
        await bootstrap({ quiet: true });
      }
      position.disabled = false;
      return;
    }
    const slider = event.target.closest?.("[data-source-volume]");
    if (!slider) return;
    const mediaSession = slider.dataset.sourceVolume === "media_session";
    performAction({
      type: mediaSession ? "media_session" : "video",
      action: mediaSession ? "set_volume" : "video_set_volume",
      targetId: slider.dataset.volumeTargetId || "",
      value: Number(slider.value) / 100,
    }, { success: `音量 ${slider.value}%`, refresh: true });
  });

  document.addEventListener("submit", (event) => {
    const powerForm = event.target.closest?.("[data-power-schedule]");
    if (powerForm) {
      event.preventDefault();
      return scheduleSystemPower(powerForm, event.submitter?.dataset.powerScheduleAction || "shutdown");
    }
    const timerForm = event.target.closest?.("[data-playback-timer-custom]");
    if (timerForm) {
      event.preventDefault();
      const minutes = Number(new FormData(timerForm).get("minutes"));
      if (!Number.isInteger(minutes) || minutes < 1 || minutes > 360) {
        return showToast("请输入 1–360 的整数分钟");
      }
      return setPlaybackTimer(minutes, event.submitter || timerForm.querySelector('button[type="submit"]'));
    }
    const form = event.target.closest?.("[data-playback-rule-form]");
    if (!form) return;
    event.preventDefault();
    savePlaybackRule(form);
  });

  document.addEventListener("toggle", (event) => {
    if (event.target.matches?.(".playback-settings")) {
      state.playbackSettingsOpen = event.target.open;
    }
    if (event.target.matches?.(".browser-episodes")) {
      const pageID = event.target.dataset.browserEpisodes;
      if (event.target.open) state.episodePickerOpen.add(pageID);
      else state.episodePickerOpen.delete(pageID);
    }
  }, true);

  $("#pairForm").addEventListener("submit", async (event) => {
    event.preventDefault();
    const code = $("#pairCodeInput").value.trim();
    const label = $("#deviceLabelInput").value.trim() || defaultDeviceLabel();
    $("#pairButton").disabled = true;
    $("#pairError").classList.add("hidden");
    try {
      const result = await request("/api/pair", { method: "POST", body: JSON.stringify({ code, label }) }, true);
      state.token = result.token;
      writeSetting(TOKEN_KEY, result.token);
      writeSetting(LABEL_KEY, result.label || label);
      await bootstrap();
    } catch (error) {
      $("#pairError").textContent = error.message;
      $("#pairError").classList.remove("hidden");
    } finally { $("#pairButton").disabled = false; }
  });

  $("#bilibiliLocalForm").addEventListener("submit", (event) => {
    event.preventDefault();
    bilibiliAction("show", event.currentTarget.querySelector("button"));
  });
  $("#castForm").addEventListener("submit", (event) => {
    event.preventDefault();
    startCast(castPayload());
  });
  $("#queueCastButton").addEventListener("click", () => addQueue(castPayload(), "next"));
  $("#queueEndCastButton").addEventListener("click", () => addQueue(castPayload(), "end"));
  $("#uploadCastButton").addEventListener("click", uploadAndCastFiles);
  $("#refreshButton").addEventListener("click", () => bootstrap());
  setupPowerConfirmation();
  window.CAATVHoldSeek?.install({
    formatSeconds: formatTime,
    start: () => vibrate(12),
    commit: async ({ kind, targetId, value, label }) => {
      showToast(`正在跳到 ${label}`);
      if (kind === "cast") {
        const ok = await castControl("seek", value);
        if (ok) showToast(`已跳到 ${label}`);
        return;
      }
      const browser = kind === "video";
      await performAction({
        type: browser ? "video" : "media_session",
        action: browser ? "video_seek" : "set_position",
        targetId,
        value,
      }, {
        success: browser ? "已发送，等待网页确认" : `已跳到 ${label}`,
        refresh: true,
      });
    },
    error: (error) => showToast(error?.message || "跳转失败，请重试"),
  });
  $("#receiverButton").addEventListener("click", (event) => {
    const openNativePicker = window.CAATVNative?.openDevicePicker;
    if (typeof openNativePicker !== "function") return;
    event.preventDefault();
    event.stopPropagation();
    openNativePicker.call(window.CAATVNative);
  });

  window.addEventListener("blur", cancelTouchpads);
  window.addEventListener("pagehide", () => { pageHidden = true; syncTransport(); });
  window.addEventListener("pageshow", () => {
    pageHidden = false;
    networkAvailable = navigator.onLine !== false;
    syncTransport();
  });
  window.addEventListener("offline", () => { networkAvailable = false; syncTransport(); });
  window.addEventListener("online", () => { networkAvailable = true; syncTransport(); });
  document.addEventListener("visibilitychange", () => {
    if (!document.hidden) networkAvailable = navigator.onLine !== false;
    syncTransport();
    if (document.hidden) {
      stopNativeMotionSensor();
      return;
    }
    if (state.shakeLocate) startShakeLocateListener();
  });
  if ("serviceWorker" in navigator) navigator.serviceWorker.register("/sw.js").catch(() => {});
  if (state.shakeLocate && !startShakeLocateListener()) {
    state.shakeLocate = false;
    writeSetting(SHAKE_LOCATE_KEY, "off");
  } else if (state.shakeLocate) {
    armShakeMotionProbe();
  }
  syncTransport();
})();
