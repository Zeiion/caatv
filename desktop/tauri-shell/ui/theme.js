(() => {
  const storageKey = "caatv.theme";
  const root = document.documentElement;

  function applyTheme(value) {
    const theme = value === "dark" ? "dark" : "light";
    root.dataset.theme = theme;
    document.querySelector('meta[name="theme-color"]')?.setAttribute("content", theme === "dark" ? "#101010" : "#fcfcfc");
    document.querySelectorAll("[data-theme-toggle]").forEach((button) => {
      const label = theme === "dark" ? "切换为浅色主题" : "切换为暗色主题";
      button.setAttribute("aria-label", label);
      button.title = label;
    });
  }

  let savedTheme;
  try { savedTheme = localStorage.getItem(storageKey); } catch {}
  applyTheme(savedTheme);

  document.addEventListener("DOMContentLoaded", () => applyTheme(root.dataset.theme));
  document.addEventListener("click", (event) => {
    if (!event.target.closest("[data-theme-toggle]")) return;
    const next = root.dataset.theme === "dark" ? "light" : "dark";
    applyTheme(next);
    try { localStorage.setItem(storageKey, next); } catch {}
  });
  window.addEventListener("storage", (event) => {
    if (event.key === storageKey || event.key === null) applyTheme(event.newValue);
  });
})();
