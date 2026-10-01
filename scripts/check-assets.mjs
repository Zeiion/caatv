import { readFileSync, existsSync, readdirSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import assert from "node:assert/strict";
const root = fileURLToPath(new URL("../ui/static/", import.meta.url));
const pages = readdirSync(root).filter((name) => name.endsWith(".html"));
const referenced = new Set();
for (const name of [...pages,"sw.js"]) {
 const source = readFileSync(resolve(root,name),"utf8");
 for (const match of source.matchAll(/["'](\/assets\/[^"']+)["']/g)) {
  const asset = new URL(match[1],"http://localhost").pathname.slice(1);
  assert.ok(existsSync(resolve(root,asset)),`${name}: missing ${asset}`);
  referenced.add(asset);
 }
}
for (const name of ["index.html","assets/remote-v2.js","assets/remote-v2.css"]) {
 assert.ok(!/watchRemote|watchMode|watch-mode|watch-remote|圆表模式/.test(readFileSync(resolve(root,name),"utf8")),`${name}: removed wearable UI returned`);
}
assert.ok(referenced.has("assets/remote-v2.js") && referenced.has("assets/desktop-v2.js"));
console.log(`Static resource references verified (${referenced.size} assets, ${pages.length} pages).`);

assert.equal(readFileSync(resolve(root,"assets/design-system.css"),"utf8"), readFileSync(new URL("../desktop/tauri-shell/ui/design-system.css",import.meta.url),"utf8"), "Desktop design tokens are stale; run npm run build:css.");
for (const name of pages) assert.ok(readFileSync(resolve(root,name),"utf8").includes('/assets/design-system.css'), `${name}: shared design tokens missing`);
