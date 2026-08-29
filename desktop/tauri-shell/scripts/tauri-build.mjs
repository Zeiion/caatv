import { spawnSync } from "node:child_process";
import process from "node:process";

const bundleTarget = resolveBundleTarget(process.platform);
const args = ["build"];
if (bundleTarget) {
  args.push("--bundles", bundleTarget);
}

const result = spawnSync("tauri", args, {
  stdio: "inherit",
  shell: process.platform === "win32",
});

if (result.error) {
  console.error(result.error.message);
  process.exit(1);
}

process.exit(result.status ?? 1);

function resolveBundleTarget(platform) {
  if (platform === "win32") {
    return "nsis";
  }
  if (platform === "darwin") {
    return "app";
  }
  return null;
}
