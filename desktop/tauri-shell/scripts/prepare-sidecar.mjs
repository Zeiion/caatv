import "../../../scripts/sync-design.mjs";
import { copyFileSync, mkdirSync, readdirSync, rmSync, statSync } from "node:fs";
import { execFileSync } from "node:child_process";
import path from "node:path";
import process from "node:process";

const root = path.resolve(process.cwd(), "..", "..");
const target = resolveTarget(process.platform, process.arch);
const outputDir = path.join(root, "desktop", "tauri-shell", "src-tauri", "binaries");
const output = path.join(outputDir, `caatv-server-${target.triple}${target.ext}`);
const tempOutputDir = process.env.TEMP || process.env.TMPDIR || root;

mkdirSync(outputDir, { recursive: true });
mkdirSync(tempOutputDir, { recursive: true });

if (process.env.CAATV_FORCE_SIDECAR_REBUILD !== "1" && sidecarIsFresh(root, output)) {
  console.log(`sidecar already up to date: ${output}`);
  process.exit(0);
}

const tempOutput = path.join(tempOutputDir, `caatv-sidecar-${process.pid}${target.ext}`);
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

execFileSync("go", buildArgs, {
  cwd: root,
  stdio: "inherit",
  env: goEnv,
});
rmSync(output, { force: true });
copyFileSync(tempOutput, output);
rmSync(tempOutput, { force: true });

function resolveTarget(platform, arch) {
  if (platform === "darwin" && arch === "arm64") {
    return { triple: "aarch64-apple-darwin", goos: "darwin", goarch: "arm64", ext: "", ldflags: [] };
  }
  if (platform === "darwin" && arch === "x64") {
    return { triple: "x86_64-apple-darwin", goos: "darwin", goarch: "amd64", ext: "", ldflags: [] };
  }
  if (platform === "win32" && arch === "x64") {
    return { triple: "x86_64-pc-windows-msvc", goos: "windows", goarch: "amd64", ext: ".exe", ldflags: ["-ldflags=-linkmode=internal -H=windowsgui"] };
  }
  if (platform === "win32" && arch === "arm64") {
    return { triple: "aarch64-pc-windows-msvc", goos: "windows", goarch: "arm64", ext: ".exe", ldflags: ["-ldflags=-linkmode=internal -H=windowsgui"] };
  }
  if (platform === "linux" && arch === "x64") {
    return { triple: "x86_64-unknown-linux-gnu", goos: "linux", goarch: "amd64", ext: "", ldflags: [] };
  }
  if (platform === "linux" && arch === "arm64") {
    return { triple: "aarch64-unknown-linux-gnu", goos: "linux", goarch: "arm64", ext: "", ldflags: [] };
  }
  throw new Error(`unsupported host target: ${platform}/${arch}`);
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
