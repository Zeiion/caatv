import { mkdirSync } from "node:fs";
import { execFileSync } from "node:child_process";
import path from "node:path";
import process from "node:process";

const root = path.resolve(process.cwd(), "..", "..");
const target = resolveTarget(process.platform, process.arch);
const outputDir = path.join(root, "desktop", "tauri-shell", "src-tauri", "binaries");
const output = path.join(outputDir, `caatv-server-${target.triple}${target.ext}`);

mkdirSync(outputDir, { recursive: true });

execFileSync("go", ["build", "-o", output, "./cmd/caatv-server"], {
  cwd: root,
  stdio: "inherit",
  env: {
    ...process.env,
    CGO_ENABLED: "0",
    GOCACHE: process.env.GOCACHE || path.join(process.env.TMPDIR || "/tmp", "caatv-go-cache"),
    GOOS: target.goos,
    GOARCH: target.goarch,
  },
});

function resolveTarget(platform, arch) {
  if (platform === "darwin" && arch === "arm64") {
    return { triple: "aarch64-apple-darwin", goos: "darwin", goarch: "arm64", ext: "" };
  }
  if (platform === "darwin" && arch === "x64") {
    return { triple: "x86_64-apple-darwin", goos: "darwin", goarch: "amd64", ext: "" };
  }
  if (platform === "win32" && arch === "x64") {
    return { triple: "x86_64-pc-windows-msvc", goos: "windows", goarch: "amd64", ext: ".exe" };
  }
  if (platform === "win32" && arch === "arm64") {
    return { triple: "aarch64-pc-windows-msvc", goos: "windows", goarch: "arm64", ext: ".exe" };
  }
  if (platform === "linux" && arch === "x64") {
    return { triple: "x86_64-unknown-linux-gnu", goos: "linux", goarch: "amd64", ext: "" };
  }
  if (platform === "linux" && arch === "arm64") {
    return { triple: "aarch64-unknown-linux-gnu", goos: "linux", goarch: "arm64", ext: "" };
  }
  throw new Error(`unsupported host target: ${platform}/${arch}`);
}
