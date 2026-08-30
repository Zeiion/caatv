(() => {
  "use strict";

  const LONG_PRESS_DELAY_MS = 420;
  const REPEAT_INTERVAL_MS = 260;
  const MOVE_TOLERANCE_PX = 14;
  const INITIAL_OFFSET_SECONDS = 20;
  const STEP_SECONDS = 10;
  const FAST_STEP_SECONDS = 30;
  const FAST_STEP_AFTER_TICKS = 5;

  function finiteSeconds(value) {
    const number = Number(value);
    return Number.isFinite(number) ? Math.max(0, number) : 0;
  }

  function clampTarget(value, duration) {
    const target = finiteSeconds(value);
    const upper = finiteSeconds(duration);
    return upper > 0 ? Math.min(upper, target) : target;
  }

  function install(options = {}) {
    const root = options.root || document;
    if (!root?.addEventListener || typeof options.commit !== "function") return () => {};

    const selector = options.selector || "[data-hold-seek]";
    const formatSeconds = typeof options.formatSeconds === "function"
      ? options.formatSeconds
      : (value) => String(Math.floor(finiteSeconds(value)));
    const suppressedClicks = new WeakMap();
    let active = null;

    const restoreButton = (state) => {
      if (!state?.button) return;
      state.button.textContent = state.originalText;
      if (state.originalAriaLabel === null) state.button.removeAttribute("aria-label");
      else state.button.setAttribute("aria-label", state.originalAriaLabel);
      state.button.removeAttribute("data-hold-seek-active");
    };

    const clearState = (state) => {
      window.clearTimeout(state?.delayTimer);
      window.clearInterval(state?.repeatTimer);
      try { state?.button?.releasePointerCapture?.(state.pointerId); } catch {}
      restoreButton(state);
    };

    const updatePreview = (state, offset) => {
      state.target = clampTarget(state.position + (state.direction * offset), state.duration);
      const label = formatSeconds(state.target);
      state.button.textContent = label;
      state.button.dataset.holdSeekActive = "true";
      state.button.setAttribute("aria-label", `松手跳到 ${label}`);
      options.preview?.({ ...state, label });
    };

    const beginPreview = (state) => {
      if (active !== state) return;
      if (!state.button.isConnected || state.button.disabled) {
        cancel();
        return;
      }
      state.started = true;
      state.ticks = 0;
      state.offset = INITIAL_OFFSET_SECONDS;
      state.button.setPointerCapture?.(state.pointerId);
      updatePreview(state, state.offset);
      options.start?.({ ...state, label: formatSeconds(state.target) });
      state.repeatTimer = window.setInterval(() => {
        if (active !== state) return;
        if (!state.button.isConnected || state.button.disabled) {
          cancel();
          return;
        }
        state.ticks += 1;
        const step = state.ticks >= FAST_STEP_AFTER_TICKS ? FAST_STEP_SECONDS : STEP_SECONDS;
        const previous = state.target;
        state.offset += step;
        updatePreview(state, state.offset);
        if (state.target === previous) window.clearInterval(state.repeatTimer);
      }, REPEAT_INTERVAL_MS);
    };

    const finish = (event, shouldCommit, suppressClick = false) => {
      const state = active;
      if (!state || (event?.pointerId !== undefined && event.pointerId !== state.pointerId)) return;
      active = null;
      clearState(state);
      if ((!state.started || !shouldCommit) && suppressClick) {
        suppressedClicks.set(state.button, performance.now() + 900);
      }
      if (!state.started || !shouldCommit) return;
      event?.preventDefault?.();
      suppressedClicks.set(state.button, performance.now() + 900);
      const detail = {
        kind: state.kind,
        direction: state.direction,
        position: state.position,
        duration: state.duration,
        targetId: state.targetId,
        value: state.target,
        label: formatSeconds(state.target),
      };
      Promise.resolve(options.commit(detail)).catch((error) => options.error?.(error));
    };

    const cancel = (event, suppressClick = false) => finish(event, false, suppressClick);

    const pointerDown = (event) => {
      const button = event.target?.closest?.(selector);
      if (!button || button.disabled || event.isPrimary === false || (event.button !== undefined && event.button !== 0)) return;
      if (active) cancel();
      const direction = Number(button.dataset.holdSeekDirection);
      if (direction !== -1 && direction !== 1) return;
      const state = {
        button,
        pointerId: event.pointerId,
        startX: event.clientX,
        startY: event.clientY,
        direction,
        position: finiteSeconds(button.dataset.holdSeekPosition),
        duration: finiteSeconds(button.dataset.holdSeekDuration),
        targetId: button.dataset.holdSeekTarget || "",
        kind: button.dataset.holdSeekKind || "",
        target: finiteSeconds(button.dataset.holdSeekPosition),
        originalText: button.textContent,
        originalAriaLabel: button.getAttribute("aria-label"),
        started: false,
        delayTimer: 0,
        repeatTimer: 0,
      };
      active = state;
      state.delayTimer = window.setTimeout(() => beginPreview(state), LONG_PRESS_DELAY_MS);
    };

    const pointerMove = (event) => {
      if (!active || event.pointerId !== active.pointerId) return;
      const distance = Math.hypot(event.clientX - active.startX, event.clientY - active.startY);
      if (distance > MOVE_TOLERANCE_PX) cancel(event, true);
    };

    const click = (event) => {
      const button = event.target?.closest?.(selector);
      if (!button || performance.now() >= (suppressedClicks.get(button) || 0)) return;
      event.preventDefault();
      event.stopImmediatePropagation();
    };

    const contextMenu = (event) => {
      if (event.target?.closest?.(selector)) event.preventDefault();
    };

    const pointerUp = (event) => finish(event, true);
    const visibilityChange = () => { if (document.hidden) cancel(); };

    root.addEventListener("pointerdown", pointerDown);
    root.addEventListener("pointermove", pointerMove);
    root.addEventListener("pointerup", pointerUp);
    root.addEventListener("pointercancel", cancel);
    root.addEventListener("click", click, true);
    root.addEventListener("contextmenu", contextMenu);
    document.addEventListener("visibilitychange", visibilityChange);

    return () => {
      cancel();
      root.removeEventListener("pointerdown", pointerDown);
      root.removeEventListener("pointermove", pointerMove);
      root.removeEventListener("pointerup", pointerUp);
      root.removeEventListener("pointercancel", cancel);
      root.removeEventListener("click", click, true);
      root.removeEventListener("contextmenu", contextMenu);
      document.removeEventListener("visibilitychange", visibilityChange);
    };
  }

  window.CAATVHoldSeek = { install };
})();
