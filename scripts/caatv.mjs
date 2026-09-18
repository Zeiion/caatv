import { spawn } from "node:child_process";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const args = process.argv.slice(2).filter((value) => value !== "--");
const windows = process.platform === "win32";
const child = spawn(windows ? "powershell" : "bash", windows
  ? ["-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/caatv.ps1", ...args]
  : ["scripts/caatv.sh", ...args], { cwd: root, stdio: "inherit" });
child.on("error", (error) => { console.error(`Could not start CAATV: ${error.message}`); process.exitCode = 1; });
child.on("exit", (code, signal) => { process.exitCode = code ?? (signal ? 1 : 0); });
for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => child.kill(signal));
