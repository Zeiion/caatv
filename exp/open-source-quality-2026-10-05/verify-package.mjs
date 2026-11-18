import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { existsSync, readFileSync, readdirSync } from "node:fs";
import { isAbsolute, join, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const repository = fileURLToPath(new URL("../../", import.meta.url));
const packageRoot = resolve(process.argv[2] ?? "dist/caatv-quality-2026-10-05");
assert.ok(existsSync(join(packageRoot, "caatv.exe")), "Windows binary is missing");

for (const name of ["README.md", "LICENSE", "CODE_OF_CONDUCT.md", "CONTRIBUTING.md", "SECURITY.md", "THIRD_PARTY_NOTICES.md", "TODO.md", "result.md", "caatv.ps1"]) {
  assert.ok(readFileSync(join(packageRoot, name)).length > 0, `missing package document: ${name}`);
}
for (const name of [".caatv", ".tmp", ".git", "node_modules", "artifacts"]) {
  assert.ok(!existsSync(join(packageRoot, name)), `private/development data in package: ${name}`);
}

let linkedFiles = 0;
const readme = readFileSync(join(packageRoot, "README.md"), "utf8");
for (const match of readme.matchAll(/!?\[[^\]\n]*\]\(([^\s)]+)\)|\b(?:src|href)=["']([^"']+)["']/g)) {
  const destination = match[1] ?? match[2];
  if (/^(?:https?:|#)/i.test(destination)) continue;
  const target = resolve(packageRoot, decodeURIComponent(destination.split(/[?#]/, 1)[0]));
  const local = relative(packageRoot, target);
  assert.ok(local !== ".." && !local.startsWith(`..${sep}`) && !isAbsolute(local), destination);
  assert.ok(existsSync(target), `README link missing in distribution: ${destination}`);
  linkedFiles += 1;
}

const digest = (path) => createHash("sha256").update(readFileSync(path)).digest("hex");
let designFiles = 0;
function verifyDesign(directory) {
  for (const entry of readdirSync(join(repository, directory), { withFileTypes: true })) {
    const local = join(directory, entry.name);
    if (entry.isDirectory()) verifyDesign(local);
    else {
      assert.equal(digest(join(packageRoot, local)), digest(join(repository, local)), `design resource mismatch: ${local}`);
      designFiles += 1;
    }
  }
}
verifyDesign("design-system");
console.log(`Package content verified: ${linkedFiles} README local links, ${designFiles} matching design-system files, governance documents and no runtime data.`);
