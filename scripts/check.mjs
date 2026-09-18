import { spawnSync } from "node:child_process";
import { readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";
const root = fileURLToPath(new URL("../", import.meta.url));
function run(command, args) {
 console.log(`\n> ${command} ${args.join(" ")}`);
 const result = spawnSync(command, args, { cwd: root, stdio: "inherit" });
 if (result.error) { console.error(result.error.message); process.exit(1); }
 if (result.status !== 0) process.exit(result.status ?? 1);
}
run("go", ["vet", "./..."]);
run("go", ["test", "./..."]);
for (const dir of ["ui/static", "ui/static/assets", "desktop/tauri-shell/ui"]) {
 for (const name of readdirSync(join(root,dir)).filter((name)=>name.endsWith(".js"))) run(process.execPath,["--check",join(dir,name)]);
}
for (const script of ["check-assets.mjs", "verify-mobile.mjs", "verify-desktop-shell.mjs", "test-touchpad-lifecycle.mjs"]) run(process.execPath,[`scripts/${script}`]);
console.log("\nAll core checks passed. Run npm run test:race and npm run test:ui for concurrency and browser checks.");
