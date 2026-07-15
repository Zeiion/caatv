import { spawnSync } from "node:child_process";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const shellDir = path.resolve(scriptDir, "..");
const preparePath = path.join(scriptDir, "prepare-sidecar.mjs");
const cliPath = path.join(shellDir, "node_modules", "@tauri-apps", "cli", "tauri.js");
const dryRun = process.env.CAATV_TAURI_BUILD_DRY_RUN === "1";
const platform = dryRun && process.env.CAATV_TAURI_BUILD_PLATFORM
  ? process.env.CAATV_TAURI_BUILD_PLATFORM
  : process.platform;
const userArgs = process.argv.slice(2);
const target = readTarget(userArgs);
const hasBundles = hasOption(userArgs, "--bundles", "-b");
const hasNoBundle = hasOption(userArgs, "--no-bundle");
const bundles = hasBundles || hasNoBundle
  ? ""
  : process.env.CAATV_TAURI_BUNDLES || defaultBundles(platform, target);
const prepareArgs = [preparePath];
const args = [cliPath, "build"];

if (target) {
  prepareArgs.push("--target", target);
}
if (bundles) {
  args.push("--bundles", bundles);
}
args.push(...userArgs);

if (dryRun) {
  console.log(JSON.stringify({
    platform,
    target,
    bundles: bundles || null,
    prepare: {
      command: process.execPath,
      args: prepareArgs,
      forceRebuild: true,
    },
    command: process.execPath,
    args,
  }));
  process.exit(0);
}

const prepareResult = spawnSync(process.execPath, prepareArgs, {
  cwd: shellDir,
  env: {
    ...process.env,
    CAATV_FORCE_SIDECAR_REBUILD: "1",
  },
  stdio: "inherit",
});
exitOnFailure(prepareResult, "sidecar preparation");

const buildResult = spawnSync(process.execPath, args, {
  cwd: shellDir,
  env: process.env,
  stdio: "inherit",
});
exitOnFailure(buildResult, "Tauri build");
process.exit(0);

function exitOnFailure(result, label) {
  if (result.error) {
    throw result.error;
  }
  if (result.status !== 0) {
    console.error(`${label} failed with exit code ${result.status ?? "unknown"}`);
    process.exit(result.status ?? 1);
  }
}

function defaultBundles(targetPlatform, targetTriple) {
  if (targetTriple.includes("windows")) {
    return "nsis";
  }
  if (targetTriple.endsWith("apple-darwin")) {
    return "app";
  }
  if (targetPlatform === "win32") {
    return "nsis";
  }
  if (targetPlatform === "darwin") {
    return "app";
  }
  return "";
}

function hasOption(args, longName, shortName = "") {
  const optionArgs = argsBeforeSeparator(args);
  return optionArgs.some((arg) => (
    arg === longName
    || arg.startsWith(`${longName}=`)
    || (shortName && (arg === shortName || arg.startsWith(`${shortName}=`)))
  ));
}

function readTarget(args) {
  const optionArgs = argsBeforeSeparator(args);
  const values = [];
  for (let index = 0; index < optionArgs.length; index += 1) {
    const arg = optionArgs[index];
    if (arg === "--target" || arg === "-t") {
      const value = optionArgs[index + 1];
      if (!value || value.startsWith("-")) {
        throw new Error(`${arg} requires a Rust target triple`);
      }
      values.push(value);
      index += 1;
      continue;
    }
    if (arg.startsWith("--target=") || arg.startsWith("-t=")) {
      const value = arg.slice(arg.indexOf("=") + 1);
      if (!value) {
        throw new Error(`${arg.split("=")[0]} requires a Rust target triple`);
      }
      values.push(value);
    }
  }
  const unique = [...new Set(values)];
  if (unique.length > 1) {
    throw new Error(`conflicting Rust target triples: ${unique.join(", ")}`);
  }
  return unique[0] || "";
}

function argsBeforeSeparator(args) {
  const separator = args.indexOf("--");
  return separator === -1 ? args : args.slice(0, separator);
}
