import { spawnSync } from "node:child_process";
import { readdirSync } from "node:fs";
import { fileURLToPath } from "node:url";
import { join } from "node:path";

const root = fileURLToPath(new URL("../", import.meta.url));

function run(command, args) {
  console.log(`\n> ${command} ${args.join(" ")}`);
  const result = spawnSync(command, args, { cwd: root, stdio: "inherit" });
  if (result.error) {
    console.error(result.error.message);
    process.exit(1);
  }
  if (result.status !== 0) process.exit(result.status ?? 1);
}

function checkJavaScript(directory) {
  for (const entry of readdirSync(join(root, directory), { withFileTypes: true })) {
    const path = join(directory, entry.name);
    if (entry.isDirectory()) checkJavaScript(path);
    else if (/\.(?:mjs|cjs|js)$/.test(entry.name)) run(process.execPath, ["--check", path]);
  }
}

run("go", ["vet", "./..."]);
run("go", ["test", "./..."]);
run(process.execPath, ["--check", "tailwind.config.js"]);
for (const directory of ["ui/static", "desktop/tauri-shell/ui", "scripts", "desktop/tauri-shell/scripts"]) {
  checkJavaScript(directory);
}
for (const script of ["check-assets.mjs", "check-docs.mjs", "verify-mobile.mjs", "verify-desktop-shell.mjs", "test-desktop-recovery.mjs", "test-touchpad-lifecycle.mjs", "test-service-worker.mjs", "test-tooling.mjs"]) {
  run(process.execPath, [`scripts/${script}`]);
}
console.log("\nAll core checks passed. Run npm run test:race and npm run test:ui for concurrency and browser checks.");
