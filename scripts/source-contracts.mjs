import { readFileSync, readdirSync } from "node:fs";
import { resolve } from "node:path";

// Structural checks complement behavior tests. Search the production package,
// so moving a handler does not silently weaken checks or block refactoring.
export function readGoPackage(directory) {
  return readdirSync(directory)
    .filter((name) => name.endsWith(".go") && !name.endsWith("_test.go"))
    .sort()
    .map((name) => readFileSync(resolve(directory, name), "utf8"))
    .join("\n");
}
