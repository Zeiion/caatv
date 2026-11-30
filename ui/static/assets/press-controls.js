(() => {
  "use strict";

  document.addEventListener("contextmenu", event => {
    if (event.target.closest?.('button, [role="button"], summary, .touchpad')) event.preventDefault();
  });

  function bindConfirmation(button, start, cancel) {
    button.addEventListener("pointerdown", event => {
      if (event.button !== 0 || !event.isPrimary) return;
      event.preventDefault();
      button.setPointerCapture(event.pointerId);
      start();
    });
    button.addEventListener("pointermove", event => {
      if (!button.hasPointerCapture(event.pointerId)) return;
      const rect = button.getBoundingClientRect();
      if (event.clientX < rect.left || event.clientX >= rect.right ||
          event.clientY < rect.top || event.clientY >= rect.bottom) cancel();
    });
    for (const name of ["pointerup", "pointercancel", "lostpointercapture", "blur"]) {
      button.addEventListener(name, cancel);
    }
    window.addEventListener("blur", cancel);
    document.addEventListener("visibilitychange", () => { if (document.hidden) cancel(); });
    button.addEventListener("keydown", event => {
      if (event.key !== "Enter" && event.key !== " ") return;
      event.preventDefault();
      if (!event.repeat) start();
    });
    button.addEventListener("keyup", cancel);
    button.addEventListener("click", event => event.preventDefault());
  }

  window.CAATVPressControls = { bindConfirmation };
})();
