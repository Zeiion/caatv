import assert from "node:assert/strict";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { isAbsolute, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../ui/static/", import.meta.url));
const pages = readdirSync(root).filter((name) => name.endsWith(".html"));
const referenced = new Set();

function assetPath(url, owner) {
  const pathname = decodeURIComponent(new URL(url, "http://localhost").pathname);
  const absolute = resolve(root, `.${pathname}`);
  const local = relative(root, absolute);
  assert.ok(local !== ".." && !local.startsWith(`..${sep}`) && !isAbsolute(local), `${owner}: resource escapes static root`);
  assert.ok(existsSync(absolute), `${owner}: missing ${pathname}`);
  referenced.add(pathname.slice(1));
  return absolute;
}

// Inspect HTML and the offline cache, then validate installable PWA icons too.
for (const name of [...pages, "sw.js"]) {
  const source = readFileSync(resolve(root, name), "utf8");
  for (const match of source.matchAll(/["'](\/assets\/[^"']+)["']/g)) {
    assetPath(match[1], name);
  }
}

const manifest = JSON.parse(readFileSync(resolve(root, "manifest.webmanifest"), "utf8"));
assert.ok(manifest.icons?.length, "manifest.webmanifest: install icons are missing");
for (const icon of manifest.icons) {
  const absolute = assetPath(icon.src, "manifest.webmanifest");
  if (icon.type !== "image/png") continue;
  const png = readFileSync(absolute);
  assert.ok(png.length >= 24 && png.subarray(0, 8).equals(Buffer.from([137, 80, 78, 71, 13, 10, 26, 10])), `${icon.src}: invalid PNG signature`);
  assert.equal(png.toString("ascii", 12, 16), "IHDR", `${icon.src}: missing PNG header`);
  const dimensions = `${png.readUInt32BE(16)}x${png.readUInt32BE(20)}`;
  assert.equal(icon.sizes, dimensions, `${icon.src}: manifest dimensions differ from image`);
}

for (const name of ["index.html", "assets/remote-v2.js", "assets/remote-v2.css"]) {
  assert.ok(!/watchRemote|watchMode|watch-mode|watch-remote|圆表模式/.test(readFileSync(resolve(root, name), "utf8")), `${name}: removed wearable UI returned`);
}
assert.ok(referenced.has("assets/remote-v2.js") && referenced.has("assets/desktop-v2.js"));
assert.equal(
  readFileSync(resolve(root, "assets/design-system.css"), "utf8"),
  readFileSync(new URL("../desktop/tauri-shell/ui/design-system.css", import.meta.url), "utf8"),
  "Desktop design tokens are stale; run npm run build:css.",
);
for (const name of pages) {
  assert.ok(readFileSync(resolve(root, name), "utf8").includes("/assets/design-system.css"), `${name}: shared design tokens missing`);
}
assert.equal(
  readFileSync(resolve(root, "assets/theme.js"), "utf8"),
  readFileSync(new URL("../desktop/tauri-shell/ui/theme.js", import.meta.url), "utf8"),
  "Desktop theme controller is stale; run node scripts/sync-design.mjs.",
);
console.log(`Static resource references verified (${referenced.size} assets, ${pages.length} pages, ${manifest.icons.length} manifest icons).`);
