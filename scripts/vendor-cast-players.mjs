import { copyFileSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const root = join(dirname(fileURLToPath(import.meta.url)), "..");
const output = join(root, "ui", "static", "assets", "vendor");

mkdirSync(output, { recursive: true });

const assets = [
  ["node_modules/hls.js/dist/hls.min.js", "hls.min.js"],
  ["node_modules/hls.js/LICENSE", "hls.js.LICENSE"],
  ["node_modules/dashjs/dist/modern/umd/dash.mediaplayer.min.js", "dash.mediaplayer.min.js"],
  ["node_modules/dashjs/dist/modern/umd/dash.mediaplayer.min.js.LICENSE.txt", "dash.mediaplayer.min.js.LICENSE.txt"],
  ["node_modules/dashjs/LICENSE.md", "dashjs.LICENSE.md"],
];

for (const [source, destination] of assets) {
  const target = join(output, destination);
  copyFileSync(join(root, source), target);
  if (destination.endsWith(".js")) {
    const content = readFileSync(target, "utf8").replace(/\n\/\/# sourceMappingURL=.*\s*$/, "\n");
    writeFileSync(target, content);
  }
}

console.log(`Vendored ${assets.length} cast player assets into ${output}`);
