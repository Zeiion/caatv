import { execFileSync } from "node:child_process";
import { existsSync, readFileSync } from "node:fs";
import { dirname, isAbsolute, relative, resolve, sep } from "node:path";
import { fileURLToPath } from "node:url";

const root = fileURLToPath(new URL("../", import.meta.url));
// Include new documentation during development, while respecting .gitignore.
const documents = [...new Set(execFileSync("git", ["ls-files", "--cached", "--others", "--exclude-standard", "-z", "--", "*.md"], {
  cwd: root,
  encoding: "utf8",
}).split("\0").filter((path) => path && existsSync(resolve(root, path))))];
const failures = [];
let links = 0;

for (const document of documents) {
  // Examples are not rendered links. Keep newlines so failure locations stay useful.
  const source = readFileSync(resolve(root, document), "utf8")
    .replace(/^(`{3,}|~{3,})[^\n]*\n[\s\S]*?^\1[^\n]*$/gm, (block) => block.replace(/[^\n]/g, " "))
    .replace(/`[^`\n]*`/g, (code) => " ".repeat(code.length));
  const destinations = [
    ...source.matchAll(/!?\[[^\]\n]*\]\(\s*(?:<([^>\n]+)>|([^\s)]+))(?:\s+["'][^\n]*?["'])?\s*\)/g),
    ...source.matchAll(/\b(?:src|href)\s*=\s*["']([^"']+)["']/g),
    ...source.matchAll(/^\s{0,3}\[[^\]\n]+\]:\s*(?:<([^>\n]+)>|(\S+))/gm),
  ];
  for (const match of destinations) {
    const target = (match[1] ?? match[2]).trim();
    if (!target || target.startsWith("#") || /^(?:https?:|mailto:|tel:|data:|\/\/)/i.test(target)) continue;
    const line = source.slice(0, match.index).split("\n").length;
    const label = `${document}:${line}: ${target}`;
    if (/^[a-z][a-z\d+.-]*:/i.test(target) || target.startsWith("/") || target.includes("\\")) {
      failures.push(`${label} (use a repository-relative, portable link)`);
      continue;
    }
    let pathname;
    try {
      pathname = decodeURIComponent(target.split(/[?#]/, 1)[0]);
    } catch {
      failures.push(`${label} (invalid URL encoding)`);
      continue;
    }
    const absolute = resolve(root, dirname(document), pathname);
    const local = relative(root, absolute);
    if (local === ".." || local.startsWith(`..${sep}`) || isAbsolute(local)) {
      failures.push(`${label} (outside repository)`);
    } else if (!existsSync(absolute)) {
      failures.push(`${label} (missing file or directory)`);
    }
    links += 1;
  }
}

if (failures.length) {
  console.error(`Documentation link checks failed:\n${failures.join("\n")}`);
  process.exitCode = 1;
} else {
  console.log(`Documentation links verified (${links} local destinations in ${documents.length} Markdown files).`);
}
