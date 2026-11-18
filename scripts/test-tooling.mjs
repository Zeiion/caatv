import assert from "node:assert/strict";
import { spawnSync } from "node:child_process";
import { copyFileSync, mkdtempSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
const fixture = mkdtempSync(join(tmpdir(), "caatv-tooling-"));
let checks = 0;

function run(command, args) {
  const result = spawnSync(command, args, { cwd: fixture, encoding: "utf8", timeout: 15000 });
  if (result.error) throw result.error;
  return { status: result.status, output: `${result.stdout}${result.stderr}` };
}

try {
  mkdirSync(join(fixture, "scripts"));
  for (const name of ["check-docs.mjs", "caatv.ps1", "caatv.sh"]) {
    copyFileSync(join(root, "scripts", name), join(fixture, "scripts", name));
  }
  assert.equal(run("git", ["init", "--quiet"]).status, 0);
  writeFileSync(join(fixture, "go.mod"), "module fixture\n\ngo 1.22.0\n");
  writeFileSync(join(fixture, "with space.md"), "# Target\n");
  writeFileSync(join(fixture, "image.png"), "fixture");

  const good = '[space](<with space.md>)\n![image](image.png)\n[reference]: with%20space.md\n<img src="image.png">\n```md\n[example](missing.md)\n```\n`[inline example](missing.md)`\n';
  writeFileSync(join(fixture, "README.md"), good);
  assert.equal(run(process.execPath, ["scripts/check-docs.mjs"]).status, 0, "valid links and code examples");
  checks += 1;
  for (const broken of ["[missing](missing.md)", '<img src="missing.png">', "[ref]: missing.md", "[private](C:/Users/private.md)", "[outside](../outside.md)"]) {
    writeFileSync(join(fixture, "README.md"), `${good}\n${broken}\n`);
    const result = run(process.execPath, ["scripts/check-docs.mjs"]);
    assert.equal(result.status, 1, broken);
    assert.match(result.output, /README\.md:\d+:/, "error includes document and line");
    checks += 1;
  }

  // Exercise destructive-path rejection only in disposable source trees.
  const shell = process.platform === "win32" ? "powershell.exe" : "bash";
  const releaseArgs = (directory) => process.platform === "win32"
    ? ["-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "scripts/caatv.ps1", "build", "-DistDir", directory]
    : ["scripts/caatv.sh", "build", "--dist-dir", directory];
  const sourceGuard = run(shell, releaseArgs(fixture));
  assert.notEqual(sourceGuard.status, 0);
  assert.match(sourceGuard.output, /source directory or its parent/);
  assert.ok(readFileSync(join(fixture, "go.mod"), "utf8").includes("module fixture"));
  checks += 1;
  const existing = join(fixture, "existing");
  mkdirSync(existing);
  writeFileSync(join(existing, "private.txt"), "keep me");
  const unknownGuard = run(shell, releaseArgs(existing));
  assert.notEqual(unknownGuard.status, 0);
  assert.match(unknownGuard.output, /[Rr]efusing to replace/);
  assert.equal(readFileSync(join(existing, "private.txt"), "utf8"), "keep me");
  checks += 1;

  const usedPackage = join(fixture, "used-package");
  mkdirSync(join(usedPackage, ".caatv"), { recursive: true });
  writeFileSync(join(usedPackage, process.platform === "win32" ? "caatv.exe" : "caatv"), "old package");
  writeFileSync(join(usedPackage, process.platform === "win32" ? "caatv.ps1" : "caatv.sh"), "old package");
  writeFileSync(join(usedPackage, ".caatv", "state.json"), "keep paired devices");
  const runtimeGuard = run(shell, releaseArgs(usedPackage));
  assert.notEqual(runtimeGuard.status, 0);
  assert.match(runtimeGuard.output, /runtime data/);
  assert.equal(readFileSync(join(usedPackage, ".caatv", "state.json"), "utf8"), "keep paired devices");
  checks += 1;
  console.log(`Tooling behavior verified (${checks} checks: document links and safe release paths).`);
} finally {
  // fixture is an absolute path returned by mkdtempSync beneath the OS temp directory.
  assert.ok(resolve(fixture).startsWith(`${resolve(tmpdir())}${process.platform === "win32" ? "\\" : "/"}caatv-tooling-`));
  rmSync(fixture, { recursive: true, force: true });
}
