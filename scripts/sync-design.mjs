import { copyFileSync } from "node:fs";
// Tauri bundles only its frontend directory; keep one authored token source.
copyFileSync(
  new URL("../ui/static/assets/design-system.css", import.meta.url),
  new URL("../desktop/tauri-shell/ui/design-system.css", import.meta.url),
);
console.log("Shared design tokens synchronized to the desktop shell.");
copyFileSync(
  new URL("../ui/static/assets/theme.js", import.meta.url),
  new URL("../desktop/tauri-shell/ui/theme.js", import.meta.url),
);
