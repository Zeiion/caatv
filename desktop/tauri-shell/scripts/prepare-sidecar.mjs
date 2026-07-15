import { mkdirSync, readdirSync, renameSync, rmSync, statSync } from "node:fs";
import { execFileSync } from "node:child_process";
import path from "node:path";
import process from "node:process";
import { fileURLToPath } from "node:url";

const scriptDir = path.dirname(fileURLToPath(import.meta.url));
const root = path.resolve(scriptDir, "..", "..", "..");
const explicitTarget = readExplicitTarget(process.argv.slice(2));
const target = resolveTarget(explicitTarget || resolveHostTriple(process.platform, process.arch));
const outputDir = path.join(root, "desktop", "tauri-shell", "src-tauri", "binaries");
const output = path.join(outputDir, `caatv-server-${target.triple}${target.ext}`);

mkdirSync(outputDir, { recursive: true });

if (process.env.CAATV_FORCE_SIDECAR_REBUILD !== "1" && sidecarIsFresh(root, output)) {
  console.log(`sidecar already up to date: ${output}`);
  process.exit(0);
}

const tempOutput = path.join(
  outputDir,
  `.caatv-sidecar-stage-${target.triple}-${process.pid}-${Date.now()}${target.ext}`,
);
const buildArgs = ["build", ...target.ldflags, "-o", tempOutput, "./cmd/caatv-server"];
const goEnv = {
  ...process.env,
  CGO_ENABLED: "0",
  GOOS: target.goos,
  GOARCH: target.goarch,
};
if (process.env.GOCACHE) {
  goEnv.GOCACHE = path.resolve(process.env.GOCACHE);
}

try {
  execFileSync("go", buildArgs, {
    cwd: root,
    stdio: "inherit",
    env: goEnv,
  });
  renameSync(tempOutput, output);
} finally {
  rmSync(tempOutput, { force: true });
}

function resolveTarget(triple) {
  if (triple === "aarch64-apple-darwin") {
    return { triple: "aarch64-apple-darwin", goos: "darwin", goarch: "arm64", ext: "", ldflags: [] };
  }
  if (triple === "x86_64-apple-darwin") {
    return { triple: "x86_64-apple-darwin", goos: "darwin", goarch: "amd64", ext: "", ldflags: [] };
  }
  if (triple === "x86_64-pc-windows-msvc") {
    return { triple: "x86_64-pc-windows-msvc", goos: "windows", goarch: "amd64", ext: ".exe", ldflags: ["-ldflags=-linkmode=internal -H=windowsgui"] };
  }
  if (triple === "aarch64-pc-windows-msvc") {
    throw new Error("unsupported sidecar target aarch64-pc-windows-msvc: CAATV Desktop currently supports Windows x64 only");
  }
  if (triple === "x86_64-unknown-linux-gnu") {
    return { triple: "x86_64-unknown-linux-gnu", goos: "linux", goarch: "amd64", ext: "", ldflags: [] };
  }
  if (triple === "aarch64-unknown-linux-gnu") {
    return { triple: "aarch64-unknown-linux-gnu", goos: "linux", goarch: "arm64", ext: "", ldflags: [] };
  }
  throw new Error(`unsupported sidecar target: ${triple}`);
}

function resolveHostTriple(platform, arch) {
  const hostTargets = new Map([
    ["darwin/arm64", "aarch64-apple-darwin"],
    ["darwin/x64", "x86_64-apple-darwin"],
    ["win32/x64", "x86_64-pc-windows-msvc"],
    ["win32/arm64", "aarch64-pc-windows-msvc"],
    ["linux/x64", "x86_64-unknown-linux-gnu"],
    ["linux/arm64", "aarch64-unknown-linux-gnu"],
  ]);
  const triple = hostTargets.get(`${platform}/${arch}`);
  if (!triple) {
    throw new Error(`unsupported host target: ${platform}/${arch}`);
  }
  return triple;
}

function readExplicitTarget(args) {
  const values = [];
  for (let index = 0; index < args.length; index += 1) {
    const arg = args[index];
    if (arg === "--target" || arg === "-t") {
      const value = args[index + 1];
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
      continue;
    }
    throw new Error(`unknown prepare-sidecar argument: ${arg}`);
  }
  const unique = [...new Set(values)];
  if (unique.length > 1) {
    throw new Error(`conflicting sidecar target triples: ${unique.join(", ")}`);
  }
  return unique[0] || "";
}

function sidecarIsFresh(rootDir, outputPath) {
  let outputStat;
  try {
    outputStat = statSync(outputPath);
  } catch {
    return false;
  }

  const newestInputMtime = newestMtime([
    new URL(import.meta.url),
    path.join(rootDir, "go.mod"),
    path.join(rootDir, "go.sum"),
    path.join(rootDir, "cmd", "caatv-server"),
    path.join(rootDir, "internal"),
    path.join(rootDir, "ui"),
  ]);
  return outputStat.mtimeMs >= newestInputMtime;
}

function newestMtime(paths) {
  let newest = 0;
  for (const entryPath of paths) {
    newest = Math.max(newest, newestMtimeForPath(entryPath));
  }
  return newest;
}

function newestMtimeForPath(entryPath) {
  let entryStat;
  try {
    entryStat = statSync(entryPath);
  } catch {
    return 0;
  }

  if (!entryStat.isDirectory()) {
    return entryStat.mtimeMs;
  }

  let newest = entryStat.mtimeMs;
  for (const child of readdirSync(entryPath, { withFileTypes: true })) {
    if (child.name === "node_modules" || child.name === "target") {
      continue;
    }
    newest = Math.max(newest, newestMtimeForPath(path.join(entryPath, child.name)));
  }
  return newest;
}
