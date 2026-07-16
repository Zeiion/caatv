#!/usr/bin/env node

import fs from "node:fs";
import path from "node:path";
import process from "node:process";

const MEDIA_TARGETS = ["tauri", "chrome", "msedge"];
const MEDIA_TYPES = ["mp4", "hls", "dash"];
const PAGE_TARGETS = ["tauri", "chrome", "msedge"];
const DEFAULT_MAX_AGE_HOURS = 168;
const EXIT_RESULTS = ["exit.status", "exit.desktop-shell", "exit.sidecar", "exit.receiver-process", "exit.page-process"];

const CORE_REPORT_RESULTS = [
  "host.windows",
  "provenance.windows",
  "provenance.script-start",
  "provenance.desktop-shell",
  "provenance.sidecar",
  "provenance.runtime-link",
  "provenance.installer",
  "provenance.nsis-install",
  "provenance.browser",
  "provenance.script-integrity",
  "final.status",
  "final.receiver-process",
  "final.page-process",
];

const EXIT_CORE_RESULTS = [
  "host.windows",
  "provenance.windows",
  "provenance.script-start",
  "provenance.desktop-shell",
  "provenance.sidecar",
  "provenance.runtime-link",
  "provenance.installer",
  "provenance.nsis-install",
  "provenance.browser",
  "provenance.script-integrity",
  "exit.precondition",
  "exit.operator",
  ...EXIT_RESULTS,
];

const MEDIA_RESULTS = [
  "media.start",
  "media.display.status",
  "media.display.window",
  "media.type.resolve",
  "media.playback.contract",
  "media.receiver.contract",
  "media.audio.telemetry",
  "media.timeline",
  "media.controls",
  "media.control.pause",
  "media.control.seek",
  "media.control.resume",
  "media.visible",
  "media.handoff.status",
  "media.handoff.window",
  "media.handoff.visible",
  "media.stop.status",
  "media.stop.process",
  "media.stop.window",
  "media.stop.visible",
];

const PAGE_RESULTS = [
  "page.start",
  "page.display.status",
  "page.display.window",
  "page.browser",
  "page.visible",
  "page.handoff.status",
  "page.handoff.window",
  "page.handoff.visible",
  "page.stop.status",
  "page.stop.process",
  "page.stop.visible",
];

const TAURI_PAGE_CONTEXT_RESULTS = [
  "media.start",
  "media.receiver.contract",
  "media.display.window",
  "media.stop.status",
  "media.stop.process",
  "media.stop.window",
];

const NEGATIVE_RESULTS = ["negative.no-session", "negative.invalid-pin"];

const TAURI_STRICT_RESULTS = [
  "window.dpi-awareness",
  "media.tauri.precondition",
  "media.tauri.hidden-duration",
  "media.owner.final",
];

const BROWSER_FALLBACK_RESULTS = [
  "media.browser-fallback.precondition",
  "media.browser-fallback.lease-acquire",
  "media.browser-fallback.launch",
  "media.browser-fallback.lease-release",
];

const PAGE_BROWSER_FALLBACK_RESULTS = [
  "page.browser-fallback.precondition",
  "page.browser-fallback.launch",
];

function usage() {
  return [
    "Usage:",
    "  node scripts/verify-cast-windows-matrix.mjs [options] <report.json|directory>...",
    "",
    "Options:",
    `  --max-age-hours <n>  Reject reports older than n hours (default ${DEFAULT_MAX_AGE_HOURS})`,
    "  --json-output <path> Write the machine-readable summary to a JSON file",
    "  --json-only          Print only the machine-readable summary",
    "  --self-test          Run the built-in pass/fail/missing/stale/conflict tests",
    "  --help               Show this help",
  ].join("\n");
}

function parseArgs(argv) {
  const options = {
    maxAgeHours: DEFAULT_MAX_AGE_HOURS,
    jsonOutput: "",
    jsonOnly: false,
    selfTest: false,
    inputs: [],
  };
  for (let index = 0; index < argv.length; index += 1) {
    const arg = argv[index];
    if (arg === "--help" || arg === "-h") {
      options.help = true;
    } else if (arg === "--self-test") {
      options.selfTest = true;
    } else if (arg === "--json-only") {
      options.jsonOnly = true;
    } else if (arg === "--max-age-hours") {
      index += 1;
      options.maxAgeHours = Number(argv[index]);
    } else if (arg.startsWith("--max-age-hours=")) {
      options.maxAgeHours = Number(arg.slice("--max-age-hours=".length));
    } else if (arg === "--json-output") {
      index += 1;
      options.jsonOutput = argv[index] || "";
    } else if (arg.startsWith("--json-output=")) {
      options.jsonOutput = arg.slice("--json-output=".length);
    } else if (arg.startsWith("-")) {
      throw new Error(`Unknown option: ${arg}`);
    } else {
      options.inputs.push(arg);
    }
  }
  if (!Number.isFinite(options.maxAgeHours) || options.maxAgeHours <= 0) {
    throw new Error("--max-age-hours must be a positive number");
  }
  return options;
}

function collectInputFiles(inputs) {
  const files = [];
  const seen = new Set();
  for (const input of inputs) {
    const resolved = path.resolve(input);
    if (!fs.existsSync(resolved)) {
      throw new Error(`Report input does not exist: ${resolved}`);
    }
    const stat = fs.statSync(resolved);
    const candidates = stat.isDirectory()
      ? fs.readdirSync(resolved)
        .filter((name) => name.toLowerCase().endsWith(".json"))
        .map((name) => path.join(resolved, name))
      : [resolved];
    for (const candidate of candidates) {
      const real = fs.realpathSync(candidate);
      if (!seen.has(real)) {
        seen.add(real);
        files.push(real);
      }
    }
  }
  return files.sort();
}

function loadReports(files) {
  const reports = [];
  const issues = [];
  for (const file of files) {
    try {
      const parsed = JSON.parse(fs.readFileSync(file, "utf8"));
      if (parsed?.kind === "caatv-windows-cast-matrix-summary-v1") {
        continue;
      }
      const entries = Array.isArray(parsed) ? parsed : [parsed];
      if (entries.length === 0) {
        throw new Error("report array is empty");
      }
      entries.forEach((report, index) => {
        if (!report || typeof report !== "object" || Array.isArray(report)) {
          throw new Error(`report entry ${index} is not an object`);
        }
        reports.push({ report, source: entries.length === 1 ? file : `${file}#${index}` });
      });
    } catch (error) {
      issues.push(`Cannot read ${file}: ${error.message}`);
    }
  }
  return { reports, issues };
}

function lower(value) {
  return String(value ?? "").trim().toLowerCase();
}

function resultEntries(report, id) {
  return Array.isArray(report?.results)
    ? report.results.filter((entry) => entry?.id === id)
    : [];
}

function singlePassIssue(report, id) {
  const entries = resultEntries(report, id);
  if (entries.length === 0) {
    return `missing ${id}`;
  }
  if (entries.length > 1) {
    return `duplicate ${id}`;
  }
  if (entries[0]?.status !== "PASS") {
    return `${id}=${entries[0]?.status || "UNKNOWN"}`;
  }
  return "";
}

function requirePasses(report, ids) {
  return ids.map((id) => singlePassIssue(report, id)).filter(Boolean);
}

function firstResult(report, id) {
  return resultEntries(report, id)[0] || null;
}

function resolvedMediaType(report) {
  const top = report?.resolvedMediaType;
  if (typeof top === "string") {
    return lower(top);
  }
  if (top && typeof top === "object") {
    return lower(top.resolvedType || top.mediaType);
  }
  return "";
}

function receiverContract(report) {
  const top = report?.mediaReceiverContract;
  if (top && typeof top === "object") {
    return top;
  }
  return {};
}

function playbackContract(report) {
  const top = report?.mediaPlaybackContract;
  return top && typeof top === "object" ? top : {};
}

function audioTelemetry(report) {
  const top = report?.mediaAudioTelemetry;
  return top && typeof top === "object" ? top : {};
}

function mediaTarget(report) {
  const contract = receiverContract(report);
  const receiver = lower(contract.actualReceiver);
  if (receiver === "tauri") {
    return "tauri";
  }
  if (receiver === "browser") {
    const browser = lower(contract.actualBrowser);
    if (browser === "chrome" || browser === "msedge") {
      return browser;
    }
  }
  return "";
}

function browserForPage(report) {
  return lower(firstResult(report, "page.browser")?.details?.actual);
}

function canonicalize(value) {
  if (Array.isArray(value)) return value.map(canonicalize);
  if (value && typeof value === "object") {
    return Object.fromEntries(Object.keys(value).sort().map((key) => [key, canonicalize(value[key])]));
  }
  return value;
}

function stableJSON(value) {
  return JSON.stringify(canonicalize(value));
}

function sameEvidence(left, right) {
  return stableJSON(left) === stableJSON(right);
}

function clean(value) {
  return String(value ?? "").trim();
}

function list(value) {
  if (Array.isArray(value)) return value;
  return value === null || value === undefined ? [] : [value];
}

function upper(value) {
  return clean(value).toUpperCase();
}

function windowsPath(value) {
  return clean(value).replaceAll("/", "\\").toLowerCase();
}

function canonicalWindowsPath(value) {
  const raw = clean(value).replaceAll("/", "\\");
  return raw ? path.win32.normalize(raw).replace(/\\+$/u, "").toLowerCase() : "";
}

function windowsPathInside(childValue, parentValue) {
  const child = canonicalWindowsPath(childValue);
  const parent = canonicalWindowsPath(parentValue);
  return Boolean(child && parent && (child === parent || child.startsWith(`${parent}\\`)));
}

function windowsLeaf(value) {
  const normalized = windowsPath(value).replace(/\\+$/u, "");
  return normalized.slice(normalized.lastIndexOf("\\") + 1);
}

function registryPathIdentity(value) {
  return windowsPath(value)
    .replace(/^microsoft\.powershell\.core\\registry::hkey_local_machine\\/u, "hklm:\\")
    .replace(/^microsoft\.powershell\.core\\registry::hkey_current_user\\/u, "hkcu:\\")
    .replace(/^hkey_local_machine\\/u, "hklm:\\")
    .replace(/^hkey_current_user\\/u, "hkcu:\\")
    .replace(/\\+$/u, "");
}

function splitWindowsCommandLine(commandLine) {
  const command = String(commandLine ?? "");
  const args = [];
  const isSeparator = (value) => value === " " || value === "\t";
  let index = 0;
  while (index < command.length) {
    while (index < command.length && isSeparator(command[index])) index += 1;
    if (index >= command.length) break;
    let argument = "";
    let inQuotes = false;
    while (index < command.length) {
      const current = command[index];
      if (!inQuotes && isSeparator(current)) break;
      if (current === "\\") {
        const slashStart = index;
        while (index < command.length && command[index] === "\\") index += 1;
        const slashCount = index - slashStart;
        if (index < command.length && command[index] === '"') {
          argument += "\\".repeat(Math.floor(slashCount / 2));
          if (slashCount % 2 === 1) {
            argument += '"';
            index += 1;
          } else {
            index += 1;
            if (inQuotes && index < command.length && command[index] === '"') {
              argument += '"';
              index += 1;
            } else {
              inQuotes = !inQuotes;
            }
          }
        } else {
          argument += "\\".repeat(slashCount);
        }
        continue;
      }
      if (current === '"') {
        index += 1;
        if (inQuotes && index < command.length && command[index] === '"') {
          argument += '"';
          index += 1;
        } else {
          inQuotes = !inQuotes;
        }
        continue;
      }
      argument += current;
      index += 1;
    }
    args.push(argument);
    while (index < command.length && isSeparator(command[index])) index += 1;
  }
  return args;
}

function hasExactUserDataDirArgument(commandLine, profilePath) {
  const command = String(commandLine ?? "");
  const profile = clean(profilePath);
  if (!command.trim() || !profile) return false;
  const args = splitWindowsCommandLine(command);
  const expected = profile.toLowerCase();
  const prefix = "--user-data-dir=";
  let matchCount = 0;
  let matchedValue = "";
  for (let index = 1; index < args.length; index += 1) {
    const argument = args[index];
    if (argument === "--") break;
    if (argument === "--user-data-dir") {
      matchCount += 1;
      matchedValue = "";
      continue;
    }
    if (argument.startsWith(prefix)) {
      matchCount += 1;
      matchedValue = argument.slice(prefix.length);
    }
  }
  return matchCount === 1 && matchedValue.toLowerCase() === expected;
}

function positiveInteger(value) {
  const numeric = Number(value);
  return Number.isInteger(numeric) && numeric > 0;
}

// Windows FILETIME values exceed Number.MAX_SAFE_INTEGER. JSON has already parsed
// them by this point, so comparisons use their lossless string representation when
// the producer emits a string and the same parsed representation otherwise.
function positiveCreationToken(value) {
  if (typeof value === "bigint") return value > 0n;
  if (typeof value === "number") return Number.isInteger(value) && value > 0;
  return /^\d+$/u.test(clean(value)) && clean(value) !== "0";
}

function creationToken(value) {
  return positiveCreationToken(value) ? clean(value) : "";
}

function isLoopbackBaseUrl(value) {
  try {
    const parsed = new URL(clean(value));
    if (!new Set(["http:", "https:"]).has(parsed.protocol)) return false;
    const host = lower(parsed.hostname).replace(/^\[|\]$/gu, "");
    if (host === "localhost" || host.endsWith(".localhost") || host === "::1") return true;
    const octets = host.split(".").map(Number);
    return octets.length === 4 && octets.every((part) => Number.isInteger(part) && part >= 0 && part <= 255) && octets[0] === 127;
  } catch {
    return false;
  }
}

function isLoopbackOrWildcardListenerAddress(value) {
  const address = lower(value).replace(/^\[|\]$/gu, "");
  if (["*", "::", "0:0:0:0:0:0:0:0", "0.0.0.0", "localhost", "::1"].includes(address)) return true;
  const octets = address.split(".").map(Number);
  return octets.length === 4 && octets.every((part) => Number.isInteger(part) && part >= 0 && part <= 255) && octets[0] === 127;
}

function binaryIdentity(binary) {
  return {
    role: lower(binary?.role),
    executable: lower(binary?.executable),
    path: windowsPath(binary?.path),
    version: clean(binary?.version),
    versionSource: lower(binary?.versionSource),
    fileVersion: clean(binary?.fileVersion),
    productVersion: clean(binary?.productVersion),
    sha256: upper(binary?.sha256),
  };
}

function sortedBinaryIdentities(evidence) {
  const binaries = Array.isArray(evidence?.binaries) ? evidence.binaries : [];
  return binaries.map(binaryIdentity).sort((left, right) => stableJSON(left).localeCompare(stableJSON(right)));
}

function installerIdentity(report) {
  return binaryIdentity(report?.installer?.binary || {});
}

function browserIdentity(browser) {
  return {
    name: lower(browser?.name),
    executable: lower(browser?.executable),
    path: windowsPath(browser?.path),
    version: clean(browser?.version),
    versionSource: lower(browser?.versionSource),
    fileVersion: clean(browser?.fileVersion),
    productVersion: clean(browser?.productVersion),
    sha256: upper(browser?.sha256),
  };
}

function sortedBrowserIdentities(report) {
  const browsers = Array.isArray(report?.browserBinaries) ? report.browserBinaries : [];
  return browsers.map(browserIdentity).sort((left, right) => stableJSON(left).localeCompare(stableJSON(right)));
}

function evidenceIdentity(report) {
  const windows = report?.windowsBuild || {};
  return {
    computer: clean(report?.computer),
    hostId: clean(report?.hostId),
    windowsProductName: clean(windows.productName),
    windowsProductVersion: clean(windows.productVersion),
    windowsVersionString: clean(windows.versionString),
    windowsCurrentBuild: clean(windows.currentBuild),
    windowsUpdateBuildRevision: clean(windows.updateBuildRevision),
    windowsEditionId: clean(windows.editionId),
    windowsDisplayVersion: clean(windows.displayVersion),
    windowsFullBuild: clean(windows.fullBuild),
    scriptPath: windowsPath(report?.acceptanceScript?.path),
    scriptSha256: upper(report?.acceptanceScript?.sha256),
    desktopShellBinaries: stableJSON(sortedBinaryIdentities(report?.desktopShell)),
    sidecarBinaries: stableJSON(sortedBinaryIdentities(report?.sidecar)),
    installerBinary: stableJSON(installerIdentity(report)),
    browserBinaries: stableJSON(sortedBrowserIdentities(report)),
  };
}

function requiredValue(value) {
  return value !== null && value !== undefined && clean(value) !== "";
}

function binaryEvidenceIssues(evidence, expectedRole) {
  const issues = [];
  const binaries = Array.isArray(evidence?.binaries) ? evidence.binaries : [];
  if (evidence?.querySucceeded !== true) issues.push(`${expectedRole} process query was not successful`);
  if (binaries.length === 0) {
    issues.push(`missing ${expectedRole} binary identity collection`);
    return issues;
  }
  if (binaries.length !== 1) issues.push(`${expectedRole} must have exactly one binary identity, found ${binaries.length}`);
  binaries.forEach((binary, index) => {
    const identity = binaryIdentity(binary);
    if (binary?.found !== true) issues.push(`${expectedRole} binary ${index + 1} was not found`);
    if (identity.role !== expectedRole) issues.push(`${expectedRole} binary ${index + 1} has role=${identity.role || "missing"}`);
    for (const field of ["executable", "path", "version", "versionSource", "sha256"]) {
      if (!identity[field]) issues.push(`${expectedRole} binary ${index + 1} is missing ${field}`);
    }
  });
  const fullIdentities = new Set(binaries.map((binary) => stableJSON(binaryIdentity(binary))));
  const versions = new Set(binaries.map((binary) => clean(binary?.version)).filter(Boolean));
  const hashes = new Set(binaries.map((binary) => upper(binary?.sha256)).filter(Boolean));
  if (fullIdentities.size !== 1 || versions.size !== 1 || hashes.size !== 1) {
    issues.push(`${expectedRole} has multiple binary identities or versions`);
  }
  return issues;
}

function installerEvidenceIssues(report) {
  const issues = [];
  const installer = report?.installer || {};
  const binary = installer?.binary || {};
  const identity = installerIdentity(report);
  if (installer?.provided !== true) issues.push("installer provenance was not supplied");
  if (installer?.isExe !== true) issues.push("installer provenance is not an .exe candidate");
  if (binary?.found !== true) issues.push("installer binary was not found");
  for (const field of ["executable", "path", "version", "versionSource", "sha256"]) {
    if (!identity[field]) issues.push(`installer binary is missing ${field}`);
  }
  if (identity.role !== "installer") issues.push(`installer binary has role=${identity.role || "missing"}`);
  return issues;
}

function browserEvidenceIssues(report, requiredBrowser = "") {
  const issues = [];
  const rawBrowsers = Array.isArray(report?.browserBinaries) ? report.browserBinaries : [];
  const byRole = new Map();
  rawBrowsers.forEach((rawBrowser, index) => {
    const browser = browserIdentity(rawBrowser);
    if (!browser.name) issues.push(`browser binary ${index + 1} is missing name`);
    if (!["chrome", "msedge", "brave", "chromium"].includes(browser.name)) issues.push(`browser binary ${index + 1} has unsupported name=${browser.name || "missing"}`);
    if (!browser.path) issues.push(`browser binary ${index + 1} is missing path`);
    if (!path.win32.isAbsolute(clean(rawBrowser?.path)) || canonicalWindowsPath(rawBrowser?.path) !== windowsPath(rawBrowser?.path).replace(/\\+$/u, "")) {
      issues.push(`browser binary ${index + 1} path is not an absolute canonical Windows path`);
    }
    if (!browser.fileVersion && !browser.productVersion) issues.push(`browser binary ${index + 1} is missing version`);
    if (!/^[A-F0-9]{64}$/u.test(browser.sha256)) issues.push(`browser binary ${index + 1} is missing a valid SHA256`);
    if (requiredValue(rawBrowser?.error)) issues.push(`browser binary ${index + 1} reports an evidence error`);
    const expectedLeaf = { chrome: "chrome.exe", msedge: "msedge.exe", brave: "brave.exe", chromium: "chrome.exe" }[browser.name];
    if (expectedLeaf && windowsLeaf(browser.path) !== expectedLeaf) {
      issues.push(`browser binary ${index + 1} path is not the exact ${expectedLeaf} executable`);
    }
    if (!byRole.has(browser.name)) byRole.set(browser.name, []);
    byRole.get(browser.name).push(browser);
  });
  if (rawBrowsers.length === 0) issues.push("missing browser binary identity collection");
  for (const [role, identities] of byRole) {
    if (role && identities.length !== 1) {
      issues.push(`browser role ${role} must have exactly one binary identity, found ${identities.length}`);
    }
  }
  const wanted = lower(requiredBrowser);
  if (wanted && !["chrome", "msedge"].includes(wanted)) {
    issues.push(`required browser ${wanted} is not Chrome or Edge`);
  } else if (wanted && (byRole.get(wanted)?.length || 0) !== 1) {
    issues.push(`expected browser ${wanted} must have exactly one complete browserBinaries entry`);
  }

  const provenance = resultEntries(report, "provenance.browser");
  if (provenance.length === 1 && provenance[0]?.status === "PASS") {
    const details = provenance[0]?.details;
    if (!Array.isArray(details)) {
      issues.push("provenance.browser.details is not an array");
    } else if (!sameEvidence(rawBrowsers, details)) {
      issues.push("top-level browserBinaries does not match provenance.browser.details");
    }
  }
  return issues;
}

function topLevelResultEvidenceIssues(report, topName, resultId) {
  const issues = [];
  const top = report?.[topName];
  const entries = resultEntries(report, resultId);
  if (!top || typeof top !== "object" || Array.isArray(top)) {
    issues.push(`missing top-level ${topName}`);
    return issues;
  }
  if (entries.length !== 1 || entries[0]?.status !== "PASS") {
    return issues;
  }
  const details = entries[0]?.details;
  if (!details || typeof details !== "object" || Array.isArray(details)) {
    issues.push(`${resultId}.details is missing`);
  } else if (!sameEvidence(top, details)) {
    issues.push(`top-level ${topName} does not match ${resultId}.details`);
  }
  return issues;
}

function runtimeProcessIdentity(evidence) {
  const processes = list(evidence?.processes);
  const process = processes.length === 1 ? processes[0] : {};
  const binaries = list(evidence?.binaries);
  const binary = binaries.length === 1 ? binaries[0] : {};
  return {
    processId: Number(process?.processId || 0),
    parentProcessId: Number(process?.parentProcessId || 0),
    processCreationFileTime: creationToken(process?.processCreationFileTime),
    executablePath: windowsPath(process?.executablePath),
    binaryPath: windowsPath(binary?.path),
    binarySha256: upper(binary?.sha256),
  };
}

function runtimeListenerIdentity(listener) {
  const matched = list(listener?.matchedListeners);
  const entry = matched.length === 1 ? matched[0] : {};
  return {
    baseUrl: clean(listener?.baseUrl),
    localAddress: lower(entry?.localAddress),
    localPort: Number(entry?.localPort || 0),
    processId: Number(entry?.owningProcess || entry?.owningProcessId || 0),
    processCreationFileTime: creationToken(entry?.owningProcessCreationFileTime),
  };
}

function runtimeSnapshotIdentity(snapshot) {
  const contract = snapshot?.contract || {};
  return {
    listener: runtimeListenerIdentity(snapshot?.listener),
    sidecar: runtimeProcessIdentity(snapshot?.sidecar),
    desktopShell: runtimeProcessIdentity(snapshot?.desktopShell),
    contract: {
      listenerProcessId: Number(contract?.listenerProcessId || 0),
      listenerProcessCreationFileTime: creationToken(contract?.listenerProcessCreationFileTime),
      sidecarProcessId: Number(contract?.sidecarProcessId || 0),
      sidecarProcessCreationFileTime: creationToken(contract?.sidecarProcessCreationFileTime),
      sidecarParentProcessId: Number(contract?.sidecarParentProcessId || 0),
      shellProcessId: Number(contract?.shellProcessId || 0),
      shellProcessCreationFileTime: creationToken(contract?.shellProcessCreationFileTime),
    },
  };
}

function runtimeRawListenerIssues(listener, label) {
  const issues = [];
  const raw = list(listener?.listeners);
  const allowed = list(listener?.allowedListeners);
  const matched = list(listener?.matchedListeners);
  if (
    listener?.querySucceeded !== true || listener?.baseUrlLoopback !== true || listener?.addressContractPass !== true ||
    !isLoopbackBaseUrl(listener?.baseUrl) || !positiveInteger(listener?.port)
  ) {
    issues.push(`${label} is not a successful loopback listener query`);
  }
  if (raw.length === 0) {
    issues.push(`${label} raw socket evidence is empty`);
    return issues;
  }
  const rawInvalid = raw.some((entry) => (
    Number(entry?.localPort || 0) !== Number(listener?.port || 0) ||
    !isLoopbackOrWildcardListenerAddress(entry?.localAddress) || entry?.addressAllowed !== true ||
    !positiveInteger(entry?.owningProcess) || !positiveCreationToken(entry?.owningProcessCreationFileTime)
  ));
  if (rawInvalid) issues.push(`${label} raw socket evidence violates the loopback address/owner contract`);
  if (!sameEvidence(raw, allowed)) issues.push(`${label} allowedListeners is not the exact allowed subset of raw listeners`);
  const deduplicated = [];
  const seenOwners = new Set();
  raw.forEach((entry) => {
    const key = `${Number(entry?.owningProcess || 0)}|${creationToken(entry?.owningProcessCreationFileTime)}`;
    if (!seenOwners.has(key)) {
      seenOwners.add(key);
      deduplicated.push(entry);
    }
  });
  if (!sameEvidence(deduplicated, matched)) issues.push(`${label} matchedListeners is not derivable from raw listener owner identities`);
  return issues;
}

function runtimeLinkContractIssues(report) {
  const issues = topLevelResultEvidenceIssues(report, "runtimeLink", "provenance.runtime-link");
  const runtime = report?.runtimeLink;
  if (!runtime || typeof runtime !== "object" || Array.isArray(runtime)) return issues;

  const contract = runtime?.contract || {};
  const listener = runtime?.listener || {};
  const sidecar = runtime?.sidecar || {};
  const desktopShell = runtime?.desktopShell || {};
  const listenerPids = list(listener?.owningProcessIds).map(Number).filter((value) => Number.isInteger(value) && value > 0);
  const sidecarProcesses = list(sidecar?.processes);
  const shellProcesses = list(desktopShell?.processes);
  const matchedListeners = list(listener?.matchedListeners);
  const listenerPid = listenerPids.length === 1 ? listenerPids[0] : 0;
  const sidecarPid = Number(contract?.sidecarProcessId || 0);
  const sidecarParentPid = Number(contract?.sidecarParentProcessId || 0);
  const shellPid = Number(contract?.shellProcessId || 0);
  const listenerCreation = creationToken(contract?.listenerProcessCreationFileTime);
  const sidecarCreation = creationToken(contract?.sidecarProcessCreationFileTime);
  const shellCreation = creationToken(contract?.shellProcessCreationFileTime);
  const stability = runtime?.stability || {};
  const snapshots = list(runtime?.snapshots);

  if (runtime?.pass !== true || lower(runtime?.reasonCode) !== "ready") {
    issues.push("top-level runtimeLink is not a ready PASS contract");
  }
  if (contract?.pass !== true || lower(contract?.reasonCode) !== "ready") {
    issues.push("top-level runtimeLink.contract is not a ready PASS contract");
  }
  for (const [field, value] of [
    ["listenerOwnerCount", contract?.listenerOwnerCount],
    ["sidecarProcessCount", contract?.sidecarProcessCount],
    ["sidecarBinaryCount", contract?.sidecarBinaryCount],
    ["shellProcessCount", contract?.shellProcessCount],
    ["shellBinaryCount", contract?.shellBinaryCount],
  ]) {
    if (Number(value) !== 1) issues.push(`runtimeLink.contract.${field} is not 1`);
  }
  if (contract?.sidecarBinaryComplete !== true) issues.push("runtimeLink sidecar binary is not complete");
  if (contract?.shellBinaryComplete !== true) issues.push("runtimeLink desktop-shell binary is not complete");
  if (listener?.querySucceeded !== true || listenerPids.length !== 1) {
    issues.push("runtimeLink listener does not have one proven owner PID");
  }
  if (!isLoopbackBaseUrl(report?.baseUrl)) {
    issues.push("report BaseUrl is not an HTTP(S) loopback URL");
  }
  if (clean(listener?.baseUrl) !== clean(report?.baseUrl)) {
    issues.push("runtimeLink listener BaseUrl does not match the report BaseUrl");
  }
  if (listener?.baseUrlLoopback !== true || listener?.addressContractPass !== true) {
    issues.push("runtimeLink listener does not prove the loopback/wildcard address contract");
  }
  issues.push(...runtimeRawListenerIssues(listener, "runtimeLink listener"));
  if (matchedListeners.length !== 1) {
    issues.push("runtimeLink listener does not have exactly one matched listener endpoint");
  } else {
    const matched = matchedListeners[0];
    if (!isLoopbackOrWildcardListenerAddress(matched?.localAddress)) {
      issues.push("runtimeLink matched listener is not bound to a loopback or wildcard address");
    }
    if (Number(matched?.localPort || 0) !== Number(listener?.port || 0)) {
      issues.push("runtimeLink matched listener port does not match the BaseUrl port");
    }
    if (Number(matched?.owningProcess || matched?.owningProcessId || 0) !== listenerPid) {
      issues.push("runtimeLink matched listener owner does not match the listener PID");
    }
    if (!positiveCreationToken(matched?.owningProcessCreationFileTime)) {
      issues.push("runtimeLink matched listener is missing its owner creation FILETIME");
    }
  }
  if (listenerPid <= 0 || sidecarPid !== listenerPid || Number(contract?.listenerProcessId || 0) !== listenerPid) {
    issues.push("runtimeLink listener PID is not the exact sidecar PID");
  }
  if (sidecarParentPid <= 0 || shellPid <= 0 || sidecarParentPid !== shellPid) {
    issues.push("runtimeLink sidecar parent PID is not the exact desktop-shell PID");
  }
  if (sidecar?.querySucceeded !== true || Number(sidecar?.processCount) !== 1 || sidecarProcesses.length !== 1) {
    issues.push("runtimeLink sidecar role is not uniquely proven");
  } else {
    if (Number(sidecarProcesses[0]?.processId || 0) !== sidecarPid || Number(sidecarProcesses[0]?.parentProcessId || 0) !== shellPid) {
      issues.push("runtimeLink sidecar process evidence does not match its contract PIDs");
    }
    if (!positiveCreationToken(sidecarProcesses[0]?.processCreationFileTime)) {
      issues.push("runtimeLink sidecar process is missing its creation FILETIME");
    }
  }
  if (desktopShell?.querySucceeded !== true || Number(desktopShell?.processCount) !== 1 || shellProcesses.length !== 1) {
    issues.push("runtimeLink desktop-shell role is not uniquely proven");
  } else {
    if (Number(shellProcesses[0]?.processId || 0) !== shellPid) {
      issues.push("runtimeLink desktop-shell process evidence does not match its contract PID");
    }
    if (!positiveCreationToken(shellProcesses[0]?.processCreationFileTime)) {
      issues.push("runtimeLink desktop-shell process is missing its creation FILETIME");
    }
  }
  const sidecarBinaries = list(sidecar?.binaries);
  const shellBinaries = list(desktopShell?.binaries);
  if (
    sidecarProcesses.length === 1 && sidecarBinaries.length === 1 &&
    (
      windowsPath(sidecarProcesses[0]?.executablePath) !== windowsPath(sidecarBinaries[0]?.path) ||
      windowsLeaf(sidecarProcesses[0]?.executablePath) !== lower(sidecarBinaries[0]?.executable) ||
      windowsLeaf(sidecarProcesses[0]?.executablePath) !== lower(sidecarProcesses[0]?.name)
    )
  ) {
    issues.push("runtimeLink sidecar process executable does not match its proven binary identity");
  }
  if (
    shellProcesses.length === 1 && shellBinaries.length === 1 &&
    (
      windowsPath(shellProcesses[0]?.executablePath) !== windowsPath(shellBinaries[0]?.path) ||
      windowsLeaf(shellProcesses[0]?.executablePath) !== lower(shellBinaries[0]?.executable) ||
      windowsLeaf(shellProcesses[0]?.executablePath) !== lower(shellProcesses[0]?.name)
    )
  ) {
    issues.push("runtimeLink desktop-shell process executable does not match its proven binary identity");
  }
  if (!listenerCreation || !sidecarCreation || !shellCreation) {
    issues.push("runtimeLink contract is missing process creation FILETIME identities");
  }
  if (
    listenerCreation && sidecarCreation && listenerCreation !== sidecarCreation ||
    sidecarProcesses.length === 1 && sidecarCreation !== creationToken(sidecarProcesses[0]?.processCreationFileTime) ||
    shellProcesses.length === 1 && shellCreation !== creationToken(shellProcesses[0]?.processCreationFileTime) ||
    matchedListeners.length === 1 && listenerCreation !== creationToken(matchedListeners[0]?.owningProcessCreationFileTime)
  ) {
    issues.push("runtimeLink creation FILETIME identities do not match across listener, sidecar, shell, and contract evidence");
  }
  if (runtime?.stable !== true || stability?.pass !== true || lower(stability?.reasonCode) !== "ready") {
    issues.push("runtimeLink does not prove a stable two-snapshot runtime identity");
  }
  if (stability?.processesStable !== true || stability?.binaryIdentityStable !== true) {
    issues.push("runtimeLink stability does not attest stable processes and binaries");
  }
  for (const [field, expected] of [
    ["listenerProcessId", listenerPid],
    ["sidecarProcessId", sidecarPid],
    ["shellProcessId", shellPid],
  ]) {
    if (Number(stability?.[field] || 0) !== expected) issues.push(`runtimeLink.stability.${field} does not match the runtime contract`);
  }
  for (const [field, expected] of [
    ["listenerProcessCreationFileTime", listenerCreation],
    ["sidecarProcessCreationFileTime", sidecarCreation],
    ["shellProcessCreationFileTime", shellCreation],
  ]) {
    if (!expected || creationToken(stability?.[field]) !== expected) issues.push(`runtimeLink.stability.${field} does not match the runtime contract`);
  }
  if (snapshots.length !== 2) {
    issues.push("runtimeLink must contain exactly two provenance snapshots");
  } else {
    const captureTimes = snapshots.map((snapshot) => Date.parse(snapshot?.capturedAt));
    if (!captureTimes.every(Number.isFinite) || captureTimes[0] >= captureTimes[1]) {
      issues.push("runtimeLink snapshots do not have distinct increasing capture times");
    }
    snapshots.forEach((snapshot, index) => {
      if (!requiredValue(snapshot?.capturedAt) || !snapshot?.listener || !snapshot?.sidecar || !snapshot?.desktopShell || !snapshot?.contract) {
        issues.push(`runtimeLink snapshot ${index + 1} is incomplete`);
        return;
      }
      const identity = runtimeSnapshotIdentity(snapshot);
      const snapshotListener = snapshot.listener;
      const snapshotSidecar = snapshot.sidecar;
      const snapshotShell = snapshot.desktopShell;
      const snapshotContract = snapshot.contract;
      issues.push(...runtimeRawListenerIssues(snapshotListener, `runtimeLink snapshot ${index + 1} listener`));
      if (
        snapshotListener?.querySucceeded !== true || snapshotListener?.baseUrlLoopback !== true || snapshotListener?.addressContractPass !== true ||
        list(snapshotListener?.matchedListeners).length !== 1 ||
        snapshotSidecar?.querySucceeded !== true || Number(snapshotSidecar?.processCount) !== 1 || list(snapshotSidecar?.processes).length !== 1 ||
        snapshotShell?.querySucceeded !== true || Number(snapshotShell?.processCount) !== 1 || list(snapshotShell?.processes).length !== 1 ||
        snapshotContract?.pass !== true || lower(snapshotContract?.reasonCode) !== "ready"
      ) {
        issues.push(`runtimeLink snapshot ${index + 1} does not contain a ready unique runtime contract`);
      }
      if (
        identity.listener.processId !== identity.sidecar.processId ||
        identity.listener.processCreationFileTime !== identity.sidecar.processCreationFileTime ||
        identity.sidecar.parentProcessId !== identity.desktopShell.processId ||
        identity.contract.listenerProcessId !== identity.listener.processId ||
        identity.contract.listenerProcessCreationFileTime !== identity.listener.processCreationFileTime ||
        identity.contract.sidecarProcessId !== identity.sidecar.processId ||
        identity.contract.sidecarProcessCreationFileTime !== identity.sidecar.processCreationFileTime ||
        identity.contract.sidecarParentProcessId !== identity.desktopShell.processId ||
        identity.contract.shellProcessId !== identity.desktopShell.processId ||
        identity.contract.shellProcessCreationFileTime !== identity.desktopShell.processCreationFileTime
      ) {
        issues.push(`runtimeLink snapshot ${index + 1} PID/creation identities are internally inconsistent`);
      }
    });
    if (!sameEvidence(runtimeSnapshotIdentity(snapshots[0]), runtimeSnapshotIdentity(snapshots[1]))) {
      issues.push("runtimeLink process identity changed between provenance snapshots");
    }
    if (!sameEvidence(runtimeSnapshotIdentity(snapshots[1]), runtimeSnapshotIdentity({ listener, sidecar, desktopShell, contract }))) {
      issues.push("runtimeLink top-level identity does not match its final provenance snapshot");
    }
  }
  if (!sameEvidence(sidecar, report?.sidecar)) {
    issues.push("runtimeLink sidecar evidence does not match top-level sidecar evidence");
  }
  if (!sameEvidence(desktopShell, report?.desktopShell)) {
    issues.push("runtimeLink desktop-shell evidence does not match top-level desktopShell evidence");
  }
  return issues;
}

function nsisInstallContractIssues(report) {
  const issues = topLevelResultEvidenceIssues(report, "nsisInstall", "provenance.nsis-install");
  const nsis = report?.nsisInstall;
  if (!nsis || typeof nsis !== "object" || Array.isArray(nsis)) return issues;

  const evidence = nsis?.evidence || {};
  const assessment = nsis?.assessment || {};
  const registryQueries = list(evidence?.registryQueries);
  const matches = list(evidence?.matches);
  const match = matches.length === 1 ? matches[0] : {};
  const runtimeShellPid = Number(report?.runtimeLink?.contract?.shellProcessId || 0);
  const shellBinaries = list(report?.desktopShell?.binaries);
  const shellPath = shellBinaries.length === 1 ? shellBinaries[0]?.path : "";
  const expectedRegistryQueries = new Map([
    ["hkcu-current-user", windowsPath("HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall")],
    ["hklm-64", windowsPath("HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall")],
    ["hklm-32", windowsPath("HKLM:\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall")],
  ]);
  const queryMatchTotal = registryQueries.reduce((sum, query) => sum + Number(query?.matchCount || 0), 0);
  const matchedQueries = registryQueries.filter((query) => Number(query?.matchCount || 0) > 0);

  if (nsis?.pass !== true || lower(nsis?.reasonCode) !== "ready") {
    issues.push("top-level nsisInstall is not a ready PASS contract");
  }
  if (assessment?.pass !== true || lower(assessment?.reasonCode) !== "ready") {
    issues.push("top-level nsisInstall.assessment is not a ready PASS contract");
  }
  if (
    assessment?.registryQueriesComplete !== true ||
    assessment?.registryQuerySetExact !== true ||
    assessment?.registryQueriesUnique !== true ||
    Number(assessment?.failedRegistryQueryCount) !== 0
  ) {
    issues.push("nsisInstall assessment does not prove all registry views were queried successfully");
  }
  if (Number(assessment?.queryMatchTotal) !== 1 || assessment?.matchViewBindingExact !== true) {
    issues.push("nsisInstall assessment does not prove one registration bound to one exact registry view");
  }
  const seenRegistryNames = new Set();
  if (registryQueries.length !== expectedRegistryQueries.size) {
    issues.push("nsisInstall does not contain the exact three uninstall registry-view queries");
  }
  registryQueries.forEach((query) => {
    const name = lower(query?.name);
    const expectedPath = expectedRegistryQueries.get(name);
    if (!expectedPath) {
      issues.push(`nsisInstall contains unexpected registry query ${name || "<missing-name>"}`);
    } else if (windowsPath(query?.path) !== expectedPath) {
      issues.push(`nsisInstall registry query ${name} has the wrong path`);
    }
    if (seenRegistryNames.has(name)) issues.push(`nsisInstall contains duplicate registry query ${name || "<missing-name>"}`);
    seenRegistryNames.add(name);
    if (query?.querySucceeded !== true) issues.push(`nsisInstall registry query ${name || "<missing-name>"} was not successful`);
    if (!Number.isInteger(Number(query?.matchCount)) || Number(query?.matchCount) < 0) {
      issues.push(`nsisInstall registry query ${name || "<missing-name>"} has an invalid matchCount`);
    }
  });
  for (const expectedName of expectedRegistryQueries.keys()) {
    if (!seenRegistryNames.has(expectedName)) issues.push(`nsisInstall is missing registry query ${expectedName}`);
  }
  if (Number(evidence?.matchCount) !== 1 || matches.length !== 1) {
    issues.push("nsisInstall does not prove exactly one uninstall registration");
  }
  if (queryMatchTotal !== 1 || matchedQueries.length !== 1) {
    issues.push("nsisInstall registry query match counts do not prove exactly one uninstall registration");
  } else if (
    lower(match?.registryViewName) !== lower(matchedQueries[0]?.name) ||
    windowsPath(match?.registryViewPath) !== windowsPath(matchedQueries[0]?.path)
  ) {
    issues.push("nsisInstall uninstall registration is not bound to its exact registry query view");
  }
  for (const field of ["displayNameMatches", "installLocationFound", "shellInsideInstallLocation", "uninstallExecutableFound", "uninstallInsideInstallLocation", "uninstallNameMatches"]) {
    if (evidence?.[field] !== true) issues.push(`nsisInstall.evidence.${field} is not true`);
  }
  for (const field of ["installLocation", "shellPath", "uninstallExecutable"]) {
    if (!requiredValue(evidence?.[field])) issues.push(`nsisInstall.evidence.${field} is missing`);
  }
  if (assessment?.uninstallInsideInstallLocation !== true) {
    issues.push("nsisInstall does not attest that the uninstaller is inside InstallLocation");
  }
  if (assessment?.uninstallNameMatches !== true) {
    issues.push("nsisInstall does not attest the expected NSIS uninstall executable name");
  }
  if (
    !windowsPathInside(evidence?.uninstallExecutable, evidence?.installLocation) ||
    canonicalWindowsPath(evidence?.uninstallExecutable) === canonicalWindowsPath(evidence?.installLocation)
  ) {
    issues.push("nsisInstall uninstall executable is outside InstallLocation");
  }
  if (!/^uninstall\.exe$/iu.test(windowsLeaf(evidence?.uninstallExecutable))) {
    issues.push("nsisInstall uninstall executable does not have an expected NSIS uninstall name");
  }
  if (clean(evidence?.expectedDisplayName) !== "CAATV Desktop" || clean(match?.displayName) !== "CAATV Desktop") {
    issues.push("nsisInstall uninstall registration does not have the exact CAATV Desktop display name");
  }
  if (!requiredValue(match?.registryPath)) issues.push("nsisInstall uninstall registration path is missing");
  if (windowsPath(match?.installLocation) !== windowsPath(evidence?.installLocation)) {
    issues.push("nsisInstall registration InstallLocation does not match its evidence");
  }
  const uninstallCommand = clean(match?.uninstallString);
  const uninstallMatch = uninstallCommand.match(/^\s*(?:"([^"]+\.exe)"|([^\s]+\.exe))(?:\s|$)/iu);
  if (!uninstallMatch || windowsPath(uninstallMatch[1] || uninstallMatch[2]) !== windowsPath(evidence?.uninstallExecutable)) {
    issues.push("nsisInstall registration uninstall command does not match its proven uninstall executable");
  }
  if (runtimeShellPid <= 0 || Number(evidence?.shellProcessId || 0) !== runtimeShellPid) {
    issues.push("nsisInstall shell PID does not match the runtime-link shell PID");
  }
  if (!shellPath || windowsPath(evidence?.shellPath) !== windowsPath(shellPath)) {
    issues.push("nsisInstall shell path does not match the proven desktop-shell binary");
  }
  if (!windowsPathInside(evidence?.shellPath, evidence?.installLocation) || canonicalWindowsPath(evidence?.shellPath) === canonicalWindowsPath(evidence?.installLocation)) {
    issues.push("nsisInstall proven desktop shell is outside InstallLocation");
  }
  const matchedViewRoot = registryPathIdentity(match?.registryViewPath);
  const matchedRegistrationPath = registryPathIdentity(match?.registryPath);
  if (!matchedViewRoot || !matchedRegistrationPath.startsWith(`${matchedViewRoot}\\`)) {
    issues.push("nsisInstall registration path is outside its exact matched registry view");
  }
  return issues;
}

function provenanceContractConsistencyIssues(report) {
  return [...runtimeLinkContractIssues(report), ...nsisInstallContractIssues(report)];
}

function ageIssue(report, nowMs, maxAgeHours) {
  const generatedMs = Date.parse(report?.generatedAt);
  if (!Number.isFinite(generatedMs)) {
    return "generatedAt is missing or invalid";
  }
  const ageHours = (nowMs - generatedMs) / 3_600_000;
  if (ageHours < -5 / 60) {
    return `generatedAt is ${Math.abs(ageHours).toFixed(2)} hours in the future`;
  }
  if (ageHours > maxAgeHours) {
    return `report is stale (${ageHours.toFixed(2)}h > ${maxAgeHours}h)`;
  }
  return "";
}

function isAllowedModeSkip(report, entry) {
  if (entry?.status !== "SKIP") return false;
  if (entry?.id === "media") return report?.skipMedia === true;
  if (entry?.id === "page") return report?.skipPage === true;
  return (
    entry?.id === "media.browser" &&
    report?.skipPage === true &&
    report?.skipMedia !== true &&
    lower(report?.expectedMediaReceiver) === "tauri" &&
    mediaTarget(report) === "tauri"
  );
}

function genericReportIssues(item, nowMs, maxAgeHours) {
  const { report, source } = item;
  const issues = [];
  if (report?.kind !== "caatv-windows-cast-acceptance-v2" || Number(report?.schemaVersion) !== 2) {
    issues.push(`${source}: unsupported or missing acceptance report schema`);
  }
  const age = ageIssue(report, nowMs, maxAgeHours);
  if (age) issues.push(`${source}: ${age}`);
  if (report?.fatalError) issues.push(`${source}: fatalError=${report.fatalError}`);
  if (Number(report?.summary?.fail || 0) > 0) {
    issues.push(`${source}: report summary contains ${report.summary.fail} failure(s)`);
  }
  if (!Array.isArray(report?.results)) {
    issues.push(`${source}: results array is missing`);
  } else {
    const counts = {
      pass: report.results.filter((entry) => entry?.status === "PASS").length,
      fail: report.results.filter((entry) => entry?.status === "FAIL").length,
      warning: report.results.filter((entry) => entry?.status === "WARN").length,
      incomplete: report.results.filter((entry) => ["WARN", "MANUAL", "SKIP"].includes(entry?.status)).length,
    };
    for (const [field, expected] of Object.entries(counts)) {
      if (Number(report?.summary?.[field]) !== expected) {
        issues.push(`${source}: summary.${field}=${report?.summary?.[field] ?? "missing"}, counted ${expected}`);
      }
    }
    const invalid = report.results.filter((entry) => entry?.status !== "PASS" && !isAllowedModeSkip(report, entry));
    if (invalid.length > 0) {
      issues.push(`${source}: non-PASS results: ${invalid.map((entry) => `${entry?.id || "<missing-id>"}=${entry?.status || "UNKNOWN"}`).join(", ")}`);
    }
    const malformed = report.results.filter((entry) => !entry?.id || !["PASS", "FAIL", "WARN", "MANUAL", "SKIP"].includes(entry?.status));
    if (malformed.length > 0) {
      issues.push(`${source}: malformed result entries: ${malformed.length}`);
    }
  }
  if (report?.nonInteractive === true) {
    issues.push(`${source}: nonInteractive report cannot prove manual picture, sound, or touchpad checks`);
  }
  return issues;
}

function strictEvidenceIssues(report) {
  const issues = [];
  if (report?.requireProvenance !== true) issues.push("requireProvenance is not true");
  if (report?.requireNsisInstall !== true) issues.push("requireNsisInstall is not true");
  const windows = report?.windowsBuild || {};
  for (const [field, value] of [
    ["productName", windows.productName],
    ["productVersion", windows.productVersion],
    ["versionString", windows.versionString],
    ["currentBuild", windows.currentBuild],
    ["updateBuildRevision", windows.updateBuildRevision],
    ["editionId", windows.editionId],
    ["displayVersion", windows.displayVersion],
    ["fullBuild", windows.fullBuild],
  ]) {
    if (!requiredValue(value)) issues.push(`missing Windows build identity ${field}`);
  }
  if (
    requiredValue(windows.currentBuild) &&
    requiredValue(windows.updateBuildRevision) &&
    clean(windows.fullBuild) !== `${clean(windows.currentBuild)}.${clean(windows.updateBuildRevision)}`
  ) {
    issues.push("Windows fullBuild does not match currentBuild.updateBuildRevision");
  }
  if (!requiredValue(report?.computer)) issues.push("missing evidence identity computer");
  if (!requiredValue(report?.hostId)) issues.push("missing evidence identity hostId");
  if (!requiredValue(report?.acceptanceScript?.path)) issues.push("missing acceptance script path");
  if (!requiredValue(report?.acceptanceScript?.sha256)) issues.push("missing acceptance script SHA256");
  issues.push(...binaryEvidenceIssues(report?.desktopShell, "desktop-shell"));
  issues.push(...binaryEvidenceIssues(report?.sidecar, "sidecar"));
  issues.push(...installerEvidenceIssues(report));
  issues.push(...browserEvidenceIssues(report));
  return issues;
}

function strictCoreIssues(report) {
  return [
    ...requirePasses(report, CORE_REPORT_RESULTS),
    ...strictEvidenceIssues(report),
    ...provenanceContractConsistencyIssues(report),
  ];
}

function mediaContractConsistencyIssues(report, type, target) {
  const issues = [];
  const pairs = [
    ["resolvedMediaType", "media.type.resolve", report?.resolvedMediaType],
    ["mediaReceiverContract", "media.receiver.contract", report?.mediaReceiverContract],
    ["mediaPlaybackContract", "media.playback.contract", report?.mediaPlaybackContract],
    ["mediaAudioTelemetry", "media.audio.telemetry", report?.mediaAudioTelemetry],
  ];
  for (const [topName, resultId, top] of pairs) {
    const result = firstResult(report, resultId);
    if (!top || typeof top !== "object" || Array.isArray(top)) {
      issues.push(`missing top-level ${topName}`);
      continue;
    }
    if (!result || result.status !== "PASS") {
      issues.push(`${resultId} is not a unique PASS result`);
      continue;
    }
    if (!result.details || typeof result.details !== "object" || Array.isArray(result.details)) {
      issues.push(`${resultId}.details is missing`);
      continue;
    }
    if (!sameEvidence(top, result.details)) {
      issues.push(`top-level ${topName} does not match ${resultId}.details`);
    }
    if (top.pass !== true) issues.push(`top-level ${topName}.pass is not true`);
  }

  const typeEvidence = report?.resolvedMediaType || {};
  const receiver = receiverContract(report);
  const playback = playbackContract(report);
  const audio = audioTelemetry(report);
  const expectedEngine = { mp4: "native", hls: "hls", dash: "dash" }[type];
  const expectedContentType = { mp4: "video/mp4", hls: "application/vnd.apple.mpegurl", dash: "application/dash+xml" }[type];
  if (lower(typeEvidence.requestedType) !== type || lower(typeEvidence.resolvedType) !== type) {
    issues.push(`top-level requested/resolved media type does not prove ${type}`);
  }
  if (lower(playback.mediaType) !== type) issues.push(`top-level playback mediaType is not ${type}`);
  if (lower(playback.expectedContentType) !== expectedContentType || lower(playback.actualContentType) !== expectedContentType || playback.contentTypeMatches !== true) {
    issues.push(`top-level playback content type does not prove ${expectedContentType}`);
  }
  if (lower(playback.expectedPlaybackEngine) !== expectedEngine || playback.playbackEngineMatches !== true) {
    issues.push(`top-level expected playback engine evidence does not prove ${expectedEngine}`);
  }
  if (lower(playback.actualPlaybackEngine) !== expectedEngine) {
    issues.push(`top-level playback engine is ${lower(playback.actualPlaybackEngine) || "missing"}, need ${expectedEngine}`);
  }
  if (lower(receiver.actualReceiver) !== (target === "tauri" ? "tauri" : "browser")) {
    issues.push(`top-level actualReceiver=${lower(receiver.actualReceiver) || "missing"} does not match ${target}`);
  }
  if (lower(receiver.requestedReceiver) !== (target === "tauri" ? "tauri" : "browser") || lower(receiver.effectiveExpectedReceiver) !== (target === "tauri" ? "tauri" : "browser")) {
    issues.push(`top-level requested/effective receiver does not prove ${target === "tauri" ? "tauri" : "browser"}`);
  }
  if (target !== "tauri" && lower(receiver.actualBrowser) !== target) {
    issues.push(`top-level actualBrowser=${lower(receiver.actualBrowser) || "missing"}, need ${target}`);
  }
  if (target !== "tauri" && (lower(receiver.expectedBrowser) !== target || receiver.browserIdentified !== true)) {
    issues.push(`top-level browser expectation/identity does not prove ${target}`);
  }
  if (receiver.receiverMatches !== true || receiver.browserMatches !== true) {
    issues.push("top-level receiver match evidence is not true");
  }
  if (typeof audio.receiverMuted !== "boolean") issues.push("top-level receiverMuted is not boolean");
  if (typeof audio.receiverVolume !== "number" || !Number.isFinite(audio.receiverVolume) || audio.receiverVolume < 0 || audio.receiverVolume > 1) {
    issues.push("top-level receiverVolume is not a finite number in [0,1]");
  }
  if (audio.receiverMutedPresent !== true || audio.receiverMutedTypeValid !== true) {
    issues.push("top-level muted telemetry presence/type evidence is not true");
  }
  if (audio.receiverVolumePresent !== true || audio.receiverVolumeTypeValid !== true || audio.receiverVolumeFinite !== true || audio.receiverVolumeInRange !== true) {
    issues.push("top-level volume telemetry evidence is incomplete");
  }
  return issues;
}

function expectedBrowserBinary(report, target) {
  const matches = list(report?.browserBinaries).filter((browser) => lower(browser?.name) === target);
  return matches.length === 1 ? matches[0] : null;
}

function fallbackResultCrossCheckIssues(report, resultId, fallback, nestedName = "") {
  const issues = [];
  const entries = resultEntries(report, resultId);
  if (entries.length !== 1 || entries[0]?.status !== "PASS") return issues;
  const details = entries[0]?.details;
  if (!details || typeof details !== "object" || Array.isArray(details)) {
    issues.push(`${resultId}.details is missing`);
  } else if (nestedName) {
    if (!sameEvidence(details?.[nestedName], fallback?.[nestedName])) {
      issues.push(`${resultId}.details.${nestedName} does not match browserReceiverFallback.${nestedName}`);
    }
  } else if (!sameEvidence(details, fallback)) {
    issues.push(`${resultId}.details does not match top-level browserReceiverFallback`);
  }
  return issues;
}

function fallbackWindowIssues(window, target, expectedPath, profileLeaf, label) {
  const issues = [];
  if (!window || typeof window !== "object" || Array.isArray(window)) return [`missing ${label}`];
  if (lower(window?.browser) !== target) issues.push(`${label}.browser is not ${target}`);
  if (!positiveInteger(window?.processId)) issues.push(`${label}.processId is missing`);
  if (!positiveCreationToken(window?.processCreationFileTime)) issues.push(`${label}.processCreationFileTime is missing`);
  if (!positiveCreationToken(window?.handle)) issues.push(`${label}.handle is missing`);
  if (window?.isForeground !== true) issues.push(`${label} is not the foreground window`);
  if (clean(window?.handle) !== clean(window?.foregroundHandle) || Number(window?.processId) !== Number(window?.foregroundProcessId)) {
    issues.push(`${label} does not match its captured foreground HWND/process`);
  }
  if (window?.visible !== true || window?.minimized === true) issues.push(`${label} is not visibly presented`);
  if (windowsPath(window?.executablePath) !== windowsPath(expectedPath)) issues.push(`${label}.executablePath does not match the selected browser binary`);
  if (windowsLeaf(window?.profilePath) !== profileLeaf) issues.push(`${label}.profilePath is not the exact ${profileLeaf} profile`);
  if (!hasExactUserDataDirArgument(window?.commandLine, window?.profilePath)) issues.push(`${label}.commandLine does not prove its exact profile argument`);
  const rect = window?.rect || {};
  if (![rect?.x, rect?.y, rect?.width, rect?.height].every((value) => Number.isInteger(Number(value)))) {
    issues.push(`${label}.rect is incomplete`);
  } else if (Number(rect.width) <= 0 || Number(rect.height) <= 0) {
    issues.push(`${label}.rect has non-positive dimensions`);
  }
  return issues;
}

function mediaFallbackDisplayWindowIssues(report, selectedWindow) {
  const issues = [];
  const details = firstResult(report, "media.display.window")?.details;
  const assessment = details?.assessment;
  const observedWindow = assessment?.window;
  const display = assessment?.display;
  if (!details || details?.pass !== true || !assessment || assessment?.pass !== true || !observedWindow || !display) {
    return ["media.display.window.details does not contain a passing window/display assessment"];
  }
  const windowIdentity = (window) => ({
    processId: Number(window?.processId || 0),
    processCreationFileTime: creationToken(window?.processCreationFileTime),
    executablePath: windowsPath(window?.executablePath),
    profilePath: windowsPath(window?.profilePath),
    handle: clean(window?.handle),
    isForeground: window?.isForeground === true,
    rect: {
      x: Number(window?.rect?.x), y: Number(window?.rect?.y),
      width: Number(window?.rect?.width), height: Number(window?.rect?.height),
    },
  });
  if (!sameEvidence(windowIdentity(selectedWindow), windowIdentity(observedWindow))) {
    issues.push("browserReceiverFallback.selectedWindow does not match media.display.window evidence");
  }
  if (
    clean(details?.foreground?.handle) !== clean(selectedWindow?.handle) ||
    Number(details?.foreground?.processId || 0) !== Number(selectedWindow?.processId || 0)
  ) {
    issues.push("media.display.window foreground evidence does not match browserReceiverFallback.selectedWindow");
  }
  const windowRect = selectedWindow?.rect || {};
  const displayX = Number(display?.x);
  const displayY = Number(display?.y);
  const displayWidth = Number(display?.width);
  const displayHeight = Number(display?.height);
  const windowX = Number(windowRect?.x);
  const windowY = Number(windowRect?.y);
  const windowWidth = Number(windowRect?.width);
  const windowHeight = Number(windowRect?.height);
  const values = [displayX, displayY, displayWidth, displayHeight, windowX, windowY, windowWidth, windowHeight];
  if (!values.every(Number.isFinite) || displayWidth <= 0 || displayHeight <= 0 || windowWidth <= 0 || windowHeight <= 0) {
    issues.push("media.display.window rectangle evidence is invalid");
    return issues;
  }
  const intersectionWidth = Math.max(0, Math.min(windowX + windowWidth, displayX + displayWidth) - Math.max(windowX, displayX));
  const intersectionHeight = Math.max(0, Math.min(windowY + windowHeight, displayY + displayHeight) - Math.max(windowY, displayY));
  const intersectionArea = intersectionWidth * intersectionHeight;
  const windowCoverage = intersectionArea / (windowWidth * windowHeight);
  const displayCoverage = intersectionArea / (displayWidth * displayHeight);
  const centerX = windowX + windowWidth / 2;
  const centerY = windowY + windowHeight / 2;
  if (
    windowCoverage < 0.8 || displayCoverage < 0.9 ||
    centerX < displayX || centerX >= displayX + displayWidth || centerY < displayY || centerY >= displayY + displayHeight
  ) {
    issues.push("browserReceiverFallback.selectedWindow does not satisfy the media display coverage contract");
  }
  return issues;
}

function fallbackCleanupIssues(cleanup, profileLeaf, label, browserBinaries) {
  const issues = [];
  if (!cleanup || typeof cleanup !== "object" || Array.isArray(cleanup)) return [`missing ${label}`];
  if (cleanup?.pass !== true) issues.push(`${label}.pass is not true`);
  if (windowsLeaf(cleanup?.profilePath) !== profileLeaf) issues.push(`${label}.profilePath is not the exact ${profileLeaf} profile`);
  const results = list(cleanup?.results);
  const identityCount = Number(cleanup?.identityCount);
  if (!Number.isInteger(identityCount) || identityCount < 0 || identityCount !== results.length) {
    issues.push(`${label}.identityCount does not prove every exact-profile process identity`);
  }
  const initial = cleanup?.initial || {};
  const initialProcesses = list(initial?.processes);
  if (initial?.querySucceeded !== true || initialProcesses.length !== identityCount) {
    issues.push(`${label}.initial does not match identityCount`);
  }
  const browserPathByName = new Map(list(browserBinaries).map((browser) => [lower(browser?.name), windowsPath(browser?.path)]));
  const processIdentityKey = (process) => stableJSON({
    processId: Number(process?.processId || 0),
    processCreationFileTime: creationToken(process?.processCreationFileTime),
    executablePath: windowsPath(process?.executablePath),
    browser: lower(process?.browser),
    profilePath: windowsPath(process?.profilePath),
  });
  const processIdentityIssues = (process, prefix, requireCommand) => {
    const processIssues = [];
    const browser = lower(process?.browser);
    if (!positiveInteger(process?.processId)) processIssues.push(`${prefix}.processId is missing`);
    if (!positiveCreationToken(process?.processCreationFileTime)) processIssues.push(`${prefix}.processCreationFileTime is missing`);
    if (!browser || windowsPath(process?.executablePath) !== browserPathByName.get(browser)) processIssues.push(`${prefix} does not match one proven browser binary`);
    if (windowsLeaf(process?.profilePath) !== profileLeaf || windowsPath(process?.profilePath) !== windowsPath(cleanup?.profilePath)) {
      processIssues.push(`${prefix}.profilePath does not match the exact cleanup profile`);
    }
    if (requireCommand && !hasExactUserDataDirArgument(process?.commandLine, cleanup?.profilePath)) {
      processIssues.push(`${prefix}.commandLine does not contain the exact --user-data-dir argument`);
    }
    return processIssues;
  };
  initialProcesses.forEach((process, index) => issues.push(...processIdentityIssues(process, `${label}.initial.processes[${index}]`, true)));
  const handledIdentities = results.map((result) => result?.expected || result?.identity?.expected || null);
  const initialIdentityKeys = initialProcesses.map(processIdentityKey).sort();
  const handledIdentityKeys = handledIdentities.map(processIdentityKey).sort();
  if (!sameEvidence(initialIdentityKeys, handledIdentityKeys)) {
    issues.push(`${label}.results do not handle every initial process identity exactly once`);
  }
  results.forEach((result, index) => {
    const prefix = `${label}.results[${index}]`;
    if (result?.pass !== true || (result?.killed !== true && result?.alreadyGone !== true)) {
      issues.push(`${prefix} does not prove a safe kill or an already-gone exact identity`);
    }
    const identity = result?.identity || null;
    if (result?.alreadyGone === true) {
      const expected = result?.expected || identity?.expected;
      if (!expected || (identity && identity?.pass !== true)) {
        issues.push(`${prefix} does not retain a complete already-gone expected identity`);
      } else {
        issues.push(...processIdentityIssues(expected, `${prefix}.expected`, true));
      }
    } else if (
      !identity || identity?.pass !== true ||
      identity?.commandMatches !== true || identity?.pathMatches !== true ||
      identity?.browserMatches !== true || identity?.creationMatches !== true ||
      !identity?.expected || !identity?.actual
    ) {
      issues.push(`${prefix}.identity is incomplete or mismatched`);
    } else {
      const expected = identity.expected;
      const actual = identity.actual;
      issues.push(...processIdentityIssues(expected, `${prefix}.identity.expected`, true));
      issues.push(...processIdentityIssues(actual, `${prefix}.identity.actual`, true));
      if (
        Number(expected?.processId) !== Number(actual?.processId) ||
        creationToken(expected?.processCreationFileTime) !== creationToken(actual?.processCreationFileTime) ||
        windowsPath(expected?.executablePath) !== windowsPath(actual?.executablePath) ||
        lower(expected?.browser) !== lower(actual?.browser)
      ) {
        issues.push(`${prefix}.identity expected/actual process identities do not match`);
      }
    }
  });
  const remaining = cleanup?.remaining || {};
  if (remaining?.querySucceeded !== true || list(remaining?.processes).length !== 0) {
    issues.push(`${label}.remaining does not prove the exact profile is gone`);
  }
  return issues;
}

function pageInputBindingIssues(fallback, expectedPath) {
  const issues = [];
  const binding = fallback?.pageInputBinding;
  const window = fallback?.pageSelectedWindow;
  const rebind = fallback?.pageRebindStatus;
  if (!binding || typeof binding !== "object" || Array.isArray(binding)) return ["missing browserReceiverFallback.pageInputBinding"];
  if (!rebind || typeof rebind !== "object" || Array.isArray(rebind)) {
    issues.push("missing browserReceiverFallback.pageRebindStatus");
  } else {
    if (rebind?.active !== true || lower(rebind?.mode) !== "page" || lower(rebind?.status) !== "loaded" || lower(rebind?.presentationStatus) !== "presented" || rebind?.cleanupPending === true) {
      issues.push("pageRebindStatus does not prove an active loaded/presented page session");
    }
    if (lower(rebind?.command) !== "rebind_page") issues.push("pageRebindStatus.command is not rebind_page");
    if (!sameEvidence(rebind?.pageInputBinding, binding)) issues.push("pageRebindStatus.pageInputBinding does not match browserReceiverFallback.pageInputBinding");
    if (clean(rebind?.id) !== clean(binding?.castId)) issues.push("pageInputBinding.castId does not match pageRebindStatus.id");
    if (Number(rebind?.presentationSeq || 0) !== Number(binding?.presentationSeq || 0)) {
      issues.push("pageInputBinding.presentationSeq does not match pageRebindStatus.presentationSeq");
    }
    for (const [statusField, bindingField] of [
      ["receiverDisplayId", "displayId"], ["receiverDisplayX", "displayX"], ["receiverDisplayY", "displayY"],
      ["receiverDisplayWidth", "displayWidth"], ["receiverDisplayHeight", "displayHeight"],
    ]) {
      const matches = statusField === "receiverDisplayId"
        ? clean(rebind?.[statusField]) === clean(binding?.[bindingField])
        : Number(rebind?.[statusField]) === Number(binding?.[bindingField]);
      if (!matches) issues.push(`pageRebindStatus.${statusField} does not match pageInputBinding.${bindingField}`);
    }
  }
  for (const field of ["castId", "profilePath", "executablePath", "displayId", "boundAt"]) {
    if (!requiredValue(binding?.[field])) issues.push(`pageInputBinding.${field} is missing`);
  }
  if (!Number.isFinite(Date.parse(binding?.boundAt))) issues.push("pageInputBinding.boundAt is invalid");
  for (const field of ["presentationSeq", "processId", "processCreatedFileTime", "windowHandle", "windowWidth", "windowHeight", "displayWidth", "displayHeight"]) {
    if (!positiveCreationToken(binding?.[field])) issues.push(`pageInputBinding.${field} is missing or non-positive`);
  }
  for (const field of ["windowX", "windowY", "displayX", "displayY"]) {
    if (!Number.isInteger(Number(binding?.[field]))) issues.push(`pageInputBinding.${field} is not an integer coordinate`);
  }
  if (windowsPath(binding?.executablePath) !== windowsPath(expectedPath)) issues.push("pageInputBinding.executablePath does not match the selected browser binary");
  if (windowsLeaf(binding?.profilePath) !== "caatv-cast-page") issues.push("pageInputBinding.profilePath is not the exact caatv-cast-page profile");
  if (window && typeof window === "object") {
    for (const [windowField, bindingField] of [
      ["processId", "processId"],
      ["processCreationFileTime", "processCreatedFileTime"],
      ["handle", "windowHandle"],
    ]) {
      if (clean(window?.[windowField]) !== clean(binding?.[bindingField])) {
        issues.push(`pageSelectedWindow.${windowField} does not match pageInputBinding.${bindingField}`);
      }
    }
    if (windowsPath(window?.executablePath) !== windowsPath(binding?.executablePath)) issues.push("pageSelectedWindow executable path does not match pageInputBinding");
    if (windowsPath(window?.profilePath) !== windowsPath(binding?.profilePath)) issues.push("pageSelectedWindow profile path does not match pageInputBinding");
    const rect = window?.rect || {};
    for (const [rectField, bindingField] of [["x", "windowX"], ["y", "windowY"], ["width", "windowWidth"], ["height", "windowHeight"]]) {
      if (Number(rect?.[rectField]) !== Number(binding?.[bindingField])) issues.push(`pageSelectedWindow.rect.${rectField} does not match pageInputBinding.${bindingField}`);
    }
  }
  const displayArea = Number(binding?.displayWidth) * Number(binding?.displayHeight);
  const intersectionWidth = Math.max(0, Math.min(Number(binding?.windowX) + Number(binding?.windowWidth), Number(binding?.displayX) + Number(binding?.displayWidth)) - Math.max(Number(binding?.windowX), Number(binding?.displayX)));
  const intersectionHeight = Math.max(0, Math.min(Number(binding?.windowY) + Number(binding?.windowHeight), Number(binding?.displayY) + Number(binding?.displayHeight)) - Math.max(Number(binding?.windowY), Number(binding?.displayY)));
  if (!(displayArea > 0) || (intersectionWidth * intersectionHeight) / displayArea < 0.9) {
    issues.push("pageInputBinding window does not cover at least 90% of its reported display");
  }
  return issues;
}

function browserReceiverFallbackIssues(report, target, mode) {
  const issues = [];
  const fallback = report?.browserReceiverFallback;
  if (!fallback || typeof fallback !== "object" || Array.isArray(fallback)) return ["missing top-level browserReceiverFallback"];
  const contract = fallback?.contract || {};
  const binary = expectedBrowserBinary(report, target);
  const expectedPath = binary?.path || "";
  if (fallback?.requested !== true) issues.push("browserReceiverFallback.requested is not true");
  if (contract?.pass !== true || lower(contract?.reasonCode) !== "ready") issues.push("browserReceiverFallback.contract is not ready");
  if (contract?.loopback !== true || !isLoopbackBaseUrl(contract?.baseUrl) || clean(contract?.baseUrl) !== clean(report?.baseUrl)) {
    issues.push("browserReceiverFallback.contract does not prove the report loopback BaseUrl");
  }
  if (lower(contract?.expectedReceiver) !== "browser" || lower(contract?.expectedBrowser) !== target) {
    issues.push("browserReceiverFallback.contract receiver/browser does not match the matrix cell");
  }
  if (lower(fallback?.selectedBrowser) !== target || windowsPath(fallback?.selectedBrowserPath) !== windowsPath(expectedPath)) {
    issues.push("browserReceiverFallback selected browser/path does not match browserBinaries evidence");
  }
  const lease = fallback?.receiverLease || {};
  if (lease?.acquired !== true || lease?.released !== true || requiredValue(lease?.error)) {
    issues.push("browserReceiverFallback receiver lease was not acquired and released cleanly");
  }
  const acquire = lease?.acquire || {};
  const release = lease?.release || {};
  const acquireResult = firstResult(report, "media.browser-fallback.lease-acquire");
  const releaseResult = firstResult(report, "media.browser-fallback.lease-release");
  const acquireAt = Date.parse(acquireResult?.at);
  const releaseAt = Date.parse(releaseResult?.at);
  const expiresAt = Date.parse(acquire?.expiresAt);
  if (
    lower(acquire?.receiverKind) !== "browser" || acquire?.tokenPresent !== true ||
    !/^[A-F0-9]{64}$/u.test(clean(acquire?.tokenSha256)) || !Number.isFinite(Date.parse(acquire?.expiresAt))
  ) {
    issues.push("browserReceiverFallback lease acquire evidence is incomplete");
  }
  if (release?.released !== true || lower(release?.receiverKind) !== "browser") {
    issues.push("browserReceiverFallback lease release evidence is incomplete");
  }
  if (!/^[A-F0-9]{64}$/u.test(clean(release?.tokenSha256)) || upper(release?.tokenSha256) !== upper(acquire?.tokenSha256)) {
    issues.push("browserReceiverFallback lease release token hash does not match the acquired lease");
  }
  if (!Number.isFinite(acquireAt) || !Number.isFinite(releaseAt) || !Number.isFinite(expiresAt) || acquireAt >= expiresAt || releaseAt < acquireAt || releaseAt > expiresAt) {
    issues.push("browserReceiverFallback lease acquire/release/expiry timestamps are invalid or out of order");
  }
  issues.push(...fallbackWindowIssues(fallback?.selectedWindow, target, expectedPath, "caatv-cast-receiver", "browserReceiverFallback.selectedWindow"));
  issues.push(...mediaFallbackDisplayWindowIssues(report, fallback?.selectedWindow));
  issues.push(...fallbackCleanupIssues(fallback?.mediaCleanup, "caatv-cast-receiver", "browserReceiverFallback.mediaCleanup", report?.browserBinaries));
  if (windowsPath(fallback?.selectedWindow?.profilePath) !== windowsPath(fallback?.mediaCleanup?.profilePath)) {
    issues.push("browserReceiverFallback selected media window profile does not match mediaCleanup.profilePath");
  }
  for (const id of ["media.browser-fallback.lease-acquire", "media.browser-fallback.launch", "media.browser-fallback.lease-release"]) {
    issues.push(...fallbackResultCrossCheckIssues(report, id, fallback));
  }
  issues.push(...fallbackResultCrossCheckIssues(report, "media.browser-fallback.precondition", fallback, "contract"));

  if (mode === "page") {
    const pagePrecondition = firstResult(report, "page.browser-fallback.precondition")?.details;
    const pageMatches = list(pagePrecondition?.browserMatches);
    if (
      !pagePrecondition || pagePrecondition?.requested !== true || pagePrecondition?.loopback !== true ||
      !isLoopbackBaseUrl(pagePrecondition?.baseUrl) || clean(pagePrecondition?.baseUrl) !== clean(report?.baseUrl) ||
      lower(pagePrecondition?.expectedBrowser) !== target || pageMatches.length !== 1 ||
      lower(pageMatches[0]?.name) !== target || windowsPath(pageMatches[0]?.path) !== windowsPath(expectedPath)
    ) {
      issues.push("page.browser-fallback.precondition.details does not prove the exact local browser selection");
    }
    if (windowsPath(fallback?.pageSelectedBrowserPath) !== windowsPath(expectedPath)) {
      issues.push("browserReceiverFallback.pageSelectedBrowserPath does not match browserBinaries evidence");
    }
    issues.push(...fallbackWindowIssues(fallback?.pageSelectedWindow, target, expectedPath, "caatv-cast-page", "browserReceiverFallback.pageSelectedWindow"));
    issues.push(...pageInputBindingIssues(fallback, expectedPath));
    issues.push(...fallbackCleanupIssues(fallback?.pageCleanup, "caatv-cast-page", "browserReceiverFallback.pageCleanup", report?.browserBinaries));
    if (
      windowsPath(fallback?.pageSelectedWindow?.profilePath) !== windowsPath(fallback?.pageCleanup?.profilePath) ||
      windowsPath(fallback?.pageInputBinding?.profilePath) !== windowsPath(fallback?.pageCleanup?.profilePath)
    ) {
      issues.push("browserReceiverFallback page window/binding profile does not match pageCleanup.profilePath");
    }
    issues.push(...fallbackResultCrossCheckIssues(report, "page.browser-fallback.launch", fallback));
  }
  return issues;
}

function mediaCellIssues(report, target, type) {
  const issues = [
    ...strictCoreIssues(report),
    ...requirePasses(report, MEDIA_RESULTS),
    ...mediaContractConsistencyIssues(report, type, target),
  ];
  const expectedReceiver = lower(report?.expectedMediaReceiver);
  const expectedType = lower(report?.expectedMediaType);
  const actualTarget = mediaTarget(report);
  const actualType = resolvedMediaType(report);
  if (report?.skipMedia === true) issues.push("skipMedia is true");
  if (expectedType !== type) issues.push(`expectedMediaType=${expectedType || "missing"}, need ${type}`);
  if (actualType !== type) issues.push(`resolvedMediaType=${actualType || "missing"}, need ${type}`);
  if (target === "tauri") {
    if (expectedReceiver !== "tauri") issues.push(`expectedMediaReceiver=${expectedReceiver || "missing"}, need tauri`);
    if (report?.requireTauriHidden !== true) issues.push("requireTauriHidden is not true for the Tauri cell");
    if (report?.requireTauriTrayHidden !== true) issues.push("requireTauriTrayHidden is not true for the Tauri cell");
    issues.push(...requirePasses(report, TAURI_STRICT_RESULTS));
  } else {
    if (expectedReceiver !== "browser") issues.push(`expectedMediaReceiver=${expectedReceiver || "missing"}, need browser`);
    if (lower(report?.expectedBrowser) !== target) issues.push(`expectedBrowser=${lower(report?.expectedBrowser) || "missing"}, need ${target}`);
    issues.push(...requirePasses(report, ["provenance.browser"]));
    if (report?.useLocalBrowserReceiverFallback !== true) {
      issues.push("browser media cell did not use the explicit local receiver fallback");
    }
    issues.push(...requirePasses(report, BROWSER_FALLBACK_RESULTS));
    issues.push(...browserEvidenceIssues(report, target));
    issues.push(...browserReceiverFallbackIssues(report, target, "media"));
  }
  if (actualTarget !== target) issues.push(`actual media target=${actualTarget || "unresolved"}, need ${target}`);
  const playback = playbackContract(report);
  const expectedEngine = { mp4: "native", hls: "hls", dash: "dash" }[type];
  if (lower(playback.actualPlaybackEngine) !== expectedEngine) {
    issues.push(`actualPlaybackEngine=${lower(playback.actualPlaybackEngine) || "missing"}, need ${expectedEngine}`);
  }
  return issues;
}

function pageCandidateIssues(report, target) {
  const issues = [...strictCoreIssues(report), ...requirePasses(report, PAGE_RESULTS)];
  if (report?.skipPage === true) issues.push("skipPage is true");
  const actualBrowser = browserForPage(report);
  if (target === "tauri") {
    issues.push(...requirePasses(report, TAURI_PAGE_CONTEXT_RESULTS));
    issues.push(...requirePasses(report, TAURI_STRICT_RESULTS));
    if (lower(report?.expectedMediaReceiver) !== "tauri") {
      issues.push("Tauri page context requires expectedMediaReceiver=tauri");
    }
    if (mediaTarget(report) !== "tauri") issues.push("Tauri page context did not prove a Tauri media receiver in the same report");
    if (report?.requireTauriHidden !== true) issues.push("Tauri page context did not require hidden-shell recovery");
    if (report?.requireTauriTrayHidden !== true) issues.push("Tauri page context did not require strict tray-hidden recovery");
  } else {
    issues.push(...requirePasses(report, ["provenance.browser"]));
    if (lower(report?.expectedBrowser) !== target) issues.push(`expectedBrowser=${lower(report?.expectedBrowser) || "missing"}, need ${target}`);
    if (actualBrowser !== target) issues.push(`actual page browser=${actualBrowser || "unresolved"}, need ${target}`);
    if (report?.useLocalBrowserReceiverFallback !== true) {
      issues.push("browser page candidate did not use the explicit local receiver fallback");
    }
    issues.push(...requirePasses(report, PAGE_BROWSER_FALLBACK_RESULTS));
    issues.push(...browserEvidenceIssues(report, target));
    issues.push(...browserReceiverFallbackIssues(report, target, "page"));
  }
  return issues;
}

function exitCandidateIssues(report) {
  const issues = [
    ...requirePasses(report, EXIT_CORE_RESULTS),
    ...strictEvidenceIssues(report),
    ...provenanceContractConsistencyIssues(report),
  ];
  if (report?.exitCleanupOnly !== true) issues.push("exitCleanupOnly is not true");
  return issues;
}

function reportSummary(item) {
  const report = item.report;
  return {
    source: item.source,
    generatedAt: report.generatedAt || "",
    computer: report.computer || "",
    hostId: report.hostId || "",
    expectedMediaReceiver: report.expectedMediaReceiver || "",
    expectedMediaType: report.expectedMediaType || "",
    expectedBrowser: report.expectedBrowser || "",
    actualMediaTarget: mediaTarget(report),
    actualMediaType: resolvedMediaType(report),
    actualPageBrowser: browserForPage(report),
  };
}

function newestCohort(items) {
  if (items.length === 0) return { selected: null, tied: [], unordered: [] };
  const dated = items.map((item) => ({ item, time: Date.parse(item.report?.generatedAt) }));
  const unordered = dated.filter(({ time }) => !Number.isFinite(time)).map(({ item }) => item);
  const validTimes = dated.map(({ time }) => time).filter(Number.isFinite);
  const latest = validTimes.length > 0 ? Math.max(...validTimes) : Number.NEGATIVE_INFINITY;
  const tied = dated
    .filter(({ time }) => (Number.isFinite(time) ? time : Number.NEGATIVE_INFINITY) === latest)
    .map(({ item }) => item)
    .sort((left, right) => left.source.localeCompare(right.source));
  return { selected: tied[0] || null, tied, unordered };
}

function latestAmbiguityIssues(cohort, label) {
  const issues = [];
  if (cohort.unordered.length > 0) {
    issues.push(`cannot order reports with invalid generatedAt for ${label}: ${cohort.unordered.map((item) => item.source).join(", ")}`);
  }
  if (cohort.tied.length > 1) {
    issues.push(`ambiguous latest reports for ${label}: ${cohort.tied.map((item) => item.source).join(", ")}`);
  }
  return issues;
}

function identityConsistencyIssues(items) {
  if (items.length === 0) return [];
  const keys = Object.keys(evidenceIdentity(items[0].report));
  const issues = [];
  for (const key of keys) {
    const values = new Map();
    for (const item of items) {
      const value = evidenceIdentity(item.report)[key] || "<missing>";
      if (!values.has(value)) values.set(value, []);
      values.get(value).push(item.source);
    }
    if (values.size > 1) {
      issues.push(`Conflicting ${key}: ${[...values.entries()].map(([value, sources]) => `${value} (${sources.join(", ")})`).join("; ")}`);
    }
  }
  return issues;
}

export function evaluateReports(items, { nowMs = Date.now(), maxAgeHours = DEFAULT_MAX_AGE_HOURS, loadIssues = [] } = {}) {
  const issues = [...loadIssues];
  const selectedItems = new Set();

  function selectedIssues(item, specificIssues) {
    if (!item) return [];
    selectedItems.add(item);
    return [...genericReportIssues(item, nowMs, maxAgeHours), ...specificIssues];
  }

  const mediaMatrix = [];
  for (const target of MEDIA_TARGETS) {
    for (const type of MEDIA_TYPES) {
      const claimed = items.filter((item) => (
        item.report?.skipMedia !== true &&
        lower(item.report?.expectedMediaType) === type &&
        (
          (target === "tauri" && lower(item.report?.expectedMediaReceiver) === "tauri") ||
          (target !== "tauri" && lower(item.report?.expectedMediaReceiver) === "browser" && lower(item.report?.expectedBrowser) === target)
        )
      ));
      const cohort = newestCohort(claimed);
      const selected = cohort.selected;
      const cellIssues = [];
      if (claimed.length === 0) {
        cellIssues.push(`missing ${target}/${type} report`);
      } else {
        cellIssues.push(...latestAmbiguityIssues(cohort, `${target}/${type}`));
        selectedIssues(selected, mediaCellIssues(selected.report, target, type))
          .forEach((issue) => cellIssues.push(issue.startsWith(`${selected.source}:`) ? issue : `${selected.source}: ${issue}`));
      }
      const status = selected && cellIssues.length === 0 ? "PASS" : claimed.length === 0 ? "MISSING" : "FAIL";
      mediaMatrix.push({
        target,
        type,
        status,
        selected: selected ? reportSummary(selected) : null,
        candidates: claimed.map(reportSummary),
        issues: cellIssues,
      });
      issues.push(...cellIssues);
    }
  }

  const pageMatrix = [];
  for (const target of PAGE_TARGETS) {
    const claimed = items.filter((item) => {
      if (item.report?.skipPage === true) return false;
      if (target === "tauri") return lower(item.report?.expectedMediaReceiver) === "tauri";
      return lower(item.report?.expectedMediaReceiver) === "browser" && lower(item.report?.expectedBrowser) === target;
    });
    const cohort = newestCohort(claimed);
    const selected = cohort.selected;
    const pageIssues = [];
    if (claimed.length === 0) {
      pageIssues.push(`missing page/${target} report`);
    } else {
      pageIssues.push(...latestAmbiguityIssues(cohort, `page/${target}`));
      selectedIssues(selected, pageCandidateIssues(selected.report, target))
        .forEach((issue) => pageIssues.push(issue.startsWith(`${selected.source}:`) ? issue : `${selected.source}: ${issue}`));
    }
    const status = selected && pageIssues.length === 0 ? "PASS" : claimed.length === 0 ? "MISSING" : "FAIL";
    pageMatrix.push({ target, status, selected: selected ? reportSummary(selected) : null, candidates: claimed.map(reportSummary), issues: pageIssues });
    issues.push(...pageIssues);
  }

  const normalClaims = items.filter((item) => item.report?.exitCleanupOnly !== true);
  const negativeCohort = newestCohort(normalClaims);
  const negativeIssues = [];
  if (!negativeCohort.selected) {
    negativeIssues.push(`missing PASS evidence for ${NEGATIVE_RESULTS.join(", ")}`);
  } else {
    negativeIssues.push(...latestAmbiguityIssues(negativeCohort, "negative cases"));
    selectedIssues(negativeCohort.selected, requirePasses(negativeCohort.selected.report, NEGATIVE_RESULTS))
      .forEach((issue) => negativeIssues.push(issue.startsWith(`${negativeCohort.selected.source}:`) ? issue : `${negativeCohort.selected.source}: ${issue}`));
  }
  const negative = {
    status: negativeCohort.selected ? (negativeIssues.length === 0 ? "PASS" : "FAIL") : "MISSING",
    selected: negativeCohort.selected ? reportSummary(negativeCohort.selected) : null,
    issues: negativeIssues,
  };
  issues.push(...negative.issues);

  const negativeCoordinateClaims = normalClaims.filter((item) => item.report?.requireNegativeCoordinates === true);
  const negativeCoordinateCohort = newestCohort(negativeCoordinateClaims);
  const negativeCoordinateIssues = [];
  if (!negativeCoordinateCohort.selected) {
    negativeCoordinateIssues.push("missing strict negative-coordinate display coverage");
  } else {
    negativeCoordinateIssues.push(...latestAmbiguityIssues(negativeCoordinateCohort, "negative-coordinate coverage"));
    selectedIssues(negativeCoordinateCohort.selected, [singlePassIssue(negativeCoordinateCohort.selected.report, "display.negative")].filter(Boolean))
      .forEach((issue) => negativeCoordinateIssues.push(issue.startsWith(`${negativeCoordinateCohort.selected.source}:`) ? issue : `${negativeCoordinateCohort.selected.source}: ${issue}`));
  }
  const negativeCoordinates = {
    status: negativeCoordinateCohort.selected ? (negativeCoordinateIssues.length === 0 ? "PASS" : "FAIL") : "MISSING",
    selected: negativeCoordinateCohort.selected ? reportSummary(negativeCoordinateCohort.selected) : null,
    issues: negativeCoordinateIssues,
  };
  issues.push(...negativeCoordinates.issues);

  const exitClaims = items.filter((item) => item.report?.exitCleanupOnly === true);
  const exitCohort = newestCohort(exitClaims);
  const exitSource = exitCohort.selected;
  const exitIssues = [];
  if (!exitSource) {
    exitIssues.push("missing strict -ExitCleanupOnly report");
  } else {
    exitIssues.push(...latestAmbiguityIssues(exitCohort, "exit cleanup"));
    selectedIssues(exitSource, exitCandidateIssues(exitSource.report))
      .forEach((issue) => exitIssues.push(issue.startsWith(`${exitSource.source}:`) ? issue : `${exitSource.source}: ${issue}`));
  }
  const exitCleanup = {
    status: exitSource ? (exitIssues.length === 0 ? "PASS" : "FAIL") : "MISSING",
    selected: exitSource ? reportSummary(exitSource) : null,
    issues: exitIssues,
  };
  issues.push(...exitCleanup.issues);

  issues.push(...identityConsistencyIssues([...selectedItems]));

  const uniqueIssues = [...new Set(issues)];
  return {
    kind: "caatv-windows-cast-matrix-summary-v1",
    schemaVersion: 1,
    ok: uniqueIssues.length === 0,
    generatedAt: new Date(nowMs).toISOString(),
    maxAgeHours,
    reportCount: items.length,
    reports: items.map(reportSummary),
    mediaMatrix,
    pageMatrix,
    globalChecks: { negative, negativeCoordinates, exitCleanup },
    issues: uniqueIssues,
  };
}

function formatCell(status) {
  return status === "PASS" ? "PASS" : status === "MISSING" ? "MISS" : "FAIL";
}

function printHuman(summary) {
  console.log("CAATV Windows cast acceptance matrix");
  console.log(`Reports: ${summary.reportCount}; max age: ${summary.maxAgeHours}h`);
  console.log("");
  console.log("Media       MP4   HLS   DASH");
  for (const target of MEDIA_TARGETS) {
    const statuses = MEDIA_TYPES.map((type) => formatCell(summary.mediaMatrix.find((cell) => cell.target === target && cell.type === type).status));
    console.log(`${target.padEnd(11)} ${statuses.map((status) => status.padEnd(5)).join(" ")}`);
  }
  console.log("");
  console.log("Page context");
  for (const row of summary.pageMatrix) {
    console.log(`${row.target.padEnd(11)} ${formatCell(row.status)}`);
  }
  console.log("");
  console.log(`Negative cases      ${formatCell(summary.globalChecks.negative.status)}`);
  console.log(`Negative coordinates ${formatCell(summary.globalChecks.negativeCoordinates.status)}`);
  console.log(`Exit cleanup        ${formatCell(summary.globalChecks.exitCleanup.status)}`);
  console.log("");
  if (summary.ok) {
    console.log("PASS: the strict Windows matrix is complete and internally consistent.");
  } else {
    console.log(`FAIL: ${summary.issues.length} issue(s)`);
    summary.issues.forEach((issue) => console.log(`- ${issue}`));
  }
}

function makeResult(id, status = "PASS", details = {}) {
  return { id, status, message: `${id} ${status}`, details, at: new Date().toISOString() };
}

function makeSelfTestBinary(role, executable, binaryPath, version, sha256, processId = 100) {
  return {
    role,
    processId,
    processName: executable,
    executable,
    path: binaryPath,
    found: true,
    version,
    versionSource: "product-version",
    fileVersion: version,
    productVersion: version,
    sha256,
    error: "",
  };
}

function makeSelfTestProcessEvidence(role, executable, binaryPath, version, sha256, processId = 100, parentProcessId = 0) {
  const processCreationFileTime = `13370000000000${String(processId).padStart(4, "0")}`;
  return {
    role,
    querySucceeded: true,
    processCount: 1,
    processes: [{ processId, parentProcessId, processCreationFileTime, name: executable, executablePath: binaryPath, commandLine: binaryPath, pathError: "" }],
    binaries: [makeSelfTestBinary(role, executable, binaryPath, version, sha256, processId)],
    error: null,
  };
}

function makeSelfTestRuntimeLink(sidecar, desktopShell) {
  const sidecarProcessId = Number(sidecar.processes[0].processId);
  const shellProcessId = Number(desktopShell.processes[0].processId);
  const sidecarProcessCreationFileTime = sidecar.processes[0].processCreationFileTime;
  const shellProcessCreationFileTime = desktopShell.processes[0].processCreationFileTime;
  const listener = {
    querySucceeded: true,
    baseUrl: "http://127.0.0.1:4545",
    baseUrlLoopback: true,
    addressContractPass: true,
    host: "127.0.0.1",
    port: 4545,
    method: "Get-NetTCPConnection",
    listeners: [{ localAddress: "127.0.0.1", localPort: 4545, owningProcess: sidecarProcessId, owningProcessCreationFileTime: sidecarProcessCreationFileTime, addressAllowed: true }],
    allowedListeners: [{ localAddress: "127.0.0.1", localPort: 4545, owningProcess: sidecarProcessId, owningProcessCreationFileTime: sidecarProcessCreationFileTime, addressAllowed: true }],
    matchedListeners: [{ localAddress: "127.0.0.1", localPort: 4545, owningProcess: sidecarProcessId, owningProcessCreationFileTime: sidecarProcessCreationFileTime, addressAllowed: true }],
    owningProcessIds: [sidecarProcessId],
    error: "",
  };
  const contract = {
    pass: true,
    reasonCode: "ready",
    listenerProcessId: sidecarProcessId,
    listenerProcessCreationFileTime: sidecarProcessCreationFileTime,
    sidecarProcessId,
    sidecarProcessCreationFileTime,
    sidecarParentProcessId: shellProcessId,
    shellProcessId,
    shellProcessCreationFileTime,
    listenerOwnerCount: 1,
    sidecarProcessCount: 1,
    sidecarBinaryCount: 1,
    shellProcessCount: 1,
    shellBinaryCount: 1,
    sidecarBinaryComplete: true,
    shellBinaryComplete: true,
  };
  const firstSnapshot = {
    capturedAt: "2026-07-16T00:00:00.000Z",
    listener: clone(listener),
    sidecar: clone(sidecar),
    desktopShell: clone(desktopShell),
    contract: clone(contract),
  };
  const secondSnapshot = {
    capturedAt: "2026-07-16T00:00:00.100Z",
    listener: clone(listener),
    sidecar: clone(sidecar),
    desktopShell: clone(desktopShell),
    contract: clone(contract),
  };
  return {
    pass: true,
    reasonCode: "ready",
    stable: true,
    stability: {
      pass: true,
      reasonCode: "ready",
      listenerProcessId: sidecarProcessId,
      listenerProcessCreationFileTime: sidecarProcessCreationFileTime,
      sidecarProcessId,
      sidecarProcessCreationFileTime,
      shellProcessId,
      shellProcessCreationFileTime,
      processesStable: true,
      binaryIdentityStable: true,
    },
    snapshots: [firstSnapshot, secondSnapshot],
    listener,
    sidecar,
    desktopShell,
    contract,
  };
}

function makeSelfTestNsisInstall(runtimeLink) {
  const shellPath = runtimeLink.desktopShell.binaries[0].path;
  const shellProcessId = runtimeLink.contract.shellProcessId;
  const installLocation = "C:\\Program Files\\CAATV";
  const uninstallExecutable = `${installLocation}\\uninstall.exe`;
  const match = {
    registryPath: "Microsoft.PowerShell.Core\\Registry::HKEY_LOCAL_MACHINE\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\CAATV Desktop",
    registryViewName: "HKLM-64",
    registryViewPath: "HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
    displayName: "CAATV Desktop",
    displayVersion: "0.1.0",
    publisher: "CAATV",
    installLocation,
    displayIcon: shellPath,
    uninstallString: `\"${uninstallExecutable}\"`,
    quietUninstallString: "",
  };
  const evidence = {
    expectedDisplayName: "CAATV Desktop",
    shellProcessId,
    shellPath,
    registryPaths: [
      "HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
      "HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
      "HKLM:\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall",
    ],
    registryQueries: [
      { name: "HKCU-current-user", path: "HKCU:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall", pathExists: true, querySucceeded: true, matchCount: 0, error: "" },
      { name: "HKLM-64", path: "HKLM:\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall", pathExists: true, querySucceeded: true, matchCount: 1, error: "" },
      { name: "HKLM-32", path: "HKLM:\\Software\\WOW6432Node\\Microsoft\\Windows\\CurrentVersion\\Uninstall", pathExists: true, querySucceeded: true, matchCount: 0, error: "" },
    ],
    matchCount: 1,
    matches: [match],
    displayNameMatches: true,
    installLocation,
    installLocationFound: true,
    shellInsideInstallLocation: true,
    uninstallExecutable,
    uninstallExecutableFound: true,
    uninstallInsideInstallLocation: true,
    uninstallNameMatches: true,
  };
  const assessment = {
    pass: true,
    reasonCode: "ready",
    registryQueriesComplete: true,
    registryQuerySetExact: true,
    registryQueriesUnique: true,
    queryMatchTotal: 1,
    matchViewBindingExact: true,
    failedRegistryQueryCount: 0,
    uninstallInsideInstallLocation: true,
    uninstallNameMatches: true,
  };
  return { pass: true, reasonCode: "ready", evidence, assessment };
}

function makeSelfTestBrowserBinaries() {
  return [
    { name: "chrome", path: "C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe", fileVersion: "140.0.0.0", productVersion: "140.0.0.0", sha256: "A".repeat(64), error: null },
    { name: "msedge", path: "C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe", fileVersion: "140.0.0.0", productVersion: "140.0.0.0", sha256: "B".repeat(64), error: null },
  ];
}

function makeSelfTestFallbackCleanup(profilePath, browserPath, browser, processId, processCreationFileTime) {
  const commandLine = `"${browserPath}" --user-data-dir="${profilePath}"`;
  const identity = {
    pass: true,
    expected: { profilePath, executablePath: browserPath, browser, processId, processCreationFileTime, commandLine },
    actual: { profilePath, executablePath: browserPath, browser, processId, processCreationFileTime, commandLine },
    commandMatches: true,
    pathMatches: true,
    browserMatches: true,
    creationMatches: true,
  };
  return {
    profilePath,
    pass: true,
    identityCount: 1,
    results: [{ pass: true, killed: true, alreadyGone: false, reasonCode: "killed", identity }],
    initial: { querySucceeded: true, processes: [clone(identity.expected)], error: null },
    remaining: { querySucceeded: true, processes: [], error: null },
  };
}

function makeSelfTestFallback(target, type, pageEnabled, browserBinaries) {
  const browserPath = browserBinaries.find((browser) => browser.name === target).path;
  const mediaProfile = "C:\\Users\\qa\\AppData\\Local\\Temp\\caatv-cast-receiver";
  const pageProfile = "C:\\Users\\qa\\AppData\\Local\\Temp\\caatv-cast-page";
  const mediaCreation = "133700000000003001";
  const pageCreation = "133700000000003101";
  const mediaWindow = {
    kind: "receiver",
    processId: 3001,
    processCreationFileTime: mediaCreation,
    executablePath: browserPath,
    profilePath: mediaProfile,
    commandLine: `"${browserPath}" --user-data-dir="${mediaProfile}"`,
    browser: target,
    handle: 9001,
    isForeground: true,
    foregroundHandle: 9001,
    foregroundProcessId: 3001,
    visible: true,
    minimized: false,
    rect: { x: 0, y: 0, width: 1920, height: 1080 },
  };
  const castId = `self-${target}-${type}`;
  const pageBinding = pageEnabled ? {
    castId,
    presentationSeq: 2,
    profilePath: pageProfile,
    executablePath: browserPath,
    processId: 3101,
    processCreatedFileTime: pageCreation,
    windowHandle: 9101,
    windowX: 0,
    windowY: 0,
    windowWidth: 1920,
    windowHeight: 1080,
    displayId: "DISPLAY1",
    displayX: 0,
    displayY: 0,
    displayWidth: 1920,
    displayHeight: 1080,
    boundAt: "2026-07-16T00:00:10.000Z",
  } : null;
  const pageWindow = pageEnabled ? {
    kind: "page",
    processId: 3101,
    processCreationFileTime: pageCreation,
    executablePath: browserPath,
    profilePath: pageProfile,
    commandLine: `"${browserPath}" --user-data-dir="${pageProfile}"`,
    browser: target,
    handle: 9101,
    isForeground: true,
    foregroundHandle: 9101,
    foregroundProcessId: 3101,
    visible: true,
    minimized: false,
    rect: { x: 0, y: 0, width: 1920, height: 1080 },
  } : null;
  return {
    requested: true,
    contract: {
      pass: true,
      reasonCode: "ready",
      baseUrl: "http://127.0.0.1:4545",
      loopback: true,
      expectedReceiver: "browser",
      expectedBrowser: target,
      requireTauriHidden: false,
      skipMedia: false,
    },
    selectedBrowser: target,
    selectedBrowserPath: browserPath,
    selectedWindow: mediaWindow,
    pageSelectedBrowserPath: pageEnabled ? browserPath : "",
    pageSelectedWindow: pageWindow,
    pageRebindStatus: pageEnabled ? {
      active: true,
      id: castId,
      mode: "page",
      status: "loaded",
      presentationStatus: "presented",
      cleanupPending: false,
      command: "rebind_page",
      presentationSeq: 2,
      receiverDisplayId: "DISPLAY1",
      receiverDisplayX: 0,
      receiverDisplayY: 0,
      receiverDisplayWidth: 1920,
      receiverDisplayHeight: 1080,
      pageInputBinding: pageBinding,
    } : null,
    pageInputBinding: pageBinding,
    receiverLease: {
      acquired: true,
      released: true,
      acquire: {
        receiverKind: "browser",
        expiresAt: "2099-07-16T00:05:00.000Z",
        tokenPresent: true,
        tokenSha256: "A".repeat(64),
      },
      release: { released: true, receiverKind: "browser", tokenSha256: "A".repeat(64) },
      error: null,
    },
    mediaCleanup: makeSelfTestFallbackCleanup(mediaProfile, browserPath, target, 3001, mediaCreation),
    pageCleanup: pageEnabled ? makeSelfTestFallbackCleanup(pageProfile, browserPath, target, 3101, pageCreation) : null,
  };
}

function makeSelfTestWindowsBuild() {
  return {
    versionString: "Microsoft Windows NT 10.0.26100.0",
    productVersion: "10.0.26100.0",
    productName: "Windows 11 Pro",
    editionId: "Professional",
    displayVersion: "24H2",
    releaseId: "",
    currentBuild: "26100",
    updateBuildRevision: 4652,
    fullBuild: "26100.4652",
    registryError: null,
  };
}

function makeSelfTestReport(target, type, index, nowMs) {
  const browserTarget = target !== "tauri";
  const expectedBrowser = browserTarget ? target : "chrome";
  const engine = { mp4: "native", hls: "hls", dash: "dash" }[type];
  const receiver = browserTarget ? "browser" : "tauri";
  const results = [
    ...CORE_REPORT_RESULTS,
    ...MEDIA_RESULTS,
    ...NEGATIVE_RESULTS,
    "display.negative",
    "media.browser",
  ].map((id) => makeResult(id));
  if (target === "tauri") results.push(...TAURI_STRICT_RESULTS.map((id) => makeResult(id)));
  if (browserTarget) results.push(...BROWSER_FALLBACK_RESULTS.map((id) => makeResult(id)));
  const pageEnabled = type === "mp4";
  const browserBinaries = makeSelfTestBrowserBinaries();
  const browserReceiverFallback = browserTarget ? makeSelfTestFallback(target, type, pageEnabled, browserBinaries) : null;
  if (pageEnabled) results.push(...PAGE_RESULTS.map((id) => makeResult(id, "PASS", id === "page.browser" ? { actual: expectedBrowser, expected: expectedBrowser } : {})));
  if (browserTarget && pageEnabled) results.push(...PAGE_BROWSER_FALLBACK_RESULTS.map((id) => makeResult(id)));
  if (!pageEnabled) results.push(makeResult("page", "SKIP"));
  if (target === "tauri" && !pageEnabled) {
    results.find((entry) => entry.id === "media.browser").status = "SKIP";
  }
  const typeEvidence = {
    pass: true,
    reasonCode: "explicit",
    message: `Expected media type is explicitly set to ${type}`,
    requestedType: type,
    resolvedType: type,
    inferenceSource: "parameter",
    mediaUrl: `https://example.test/sample.${type === "hls" ? "m3u8" : type === "dash" ? "mpd" : "mp4"}`,
    normalizedContentType: { mp4: "video/mp4", hls: "application/vnd.apple.mpegurl", dash: "application/dash+xml" }[type],
    contentTypeMediaType: type,
    urlMediaType: type,
  };
  const playbackEvidence = {
    pass: true,
    reasonCode: "ready",
    message: `${type} playback contract ready`,
    mediaType: type,
    expectedContentType: { mp4: "video/mp4", hls: "application/vnd.apple.mpegurl", dash: "application/dash+xml" }[type],
    actualContentType: { mp4: "video/mp4", hls: "application/vnd.apple.mpegurl", dash: "application/dash+xml" }[type],
    contentTypeMatches: true,
    expectedPlaybackEngine: engine,
    actualPlaybackEngine: engine,
    playbackEngineMatches: true,
  };
  const receiverEvidence = {
    pass: true,
    reasonCode: "ready",
    message: `${receiver} receiver ready`,
    requestedReceiver: receiver,
    effectiveExpectedReceiver: receiver,
    actualReceiver: receiver,
    receiverMatches: true,
    requireTauriHidden: target === "tauri",
    expectedBrowser,
    actualBrowser: browserTarget ? target : "",
    browserIdentified: browserTarget ? true : null,
    browserMatches: true,
  };
  const audioEvidence = {
    pass: true,
    reasonCode: "ready",
    message: "Receiver audio telemetry is present",
    receiverMutedPresent: true,
    receiverMuted: false,
    receiverMutedTypeValid: true,
    receiverVolumePresent: true,
    receiverVolume: 0.65,
    receiverVolumeTypeValid: true,
    receiverVolumeFinite: true,
    receiverVolumeInRange: true,
  };
  const desktopShell = makeSelfTestProcessEvidence(
    "desktop-shell",
    "caatv-desktop-shell.exe",
    "C:\\Program Files\\CAATV\\caatv-desktop-shell.exe",
    "0.1.0",
    "DESKTOP-SHA",
    100,
    0,
  );
  const sidecar = makeSelfTestProcessEvidence(
    "sidecar",
    "caatv-server.exe",
    "C:\\Program Files\\CAATV\\caatv-server.exe",
    "0.1.0",
    "SIDECAR-SHA",
    200,
    100,
  );
  const runtimeLink = makeSelfTestRuntimeLink(sidecar, desktopShell);
  const nsisInstall = makeSelfTestNsisInstall(runtimeLink);
  const playbackResult = results.find((entry) => entry.id === "media.playback.contract");
  playbackResult.details = playbackEvidence;
  const typeResult = results.find((entry) => entry.id === "media.type.resolve");
  typeResult.details = typeEvidence;
  const receiverResult = results.find((entry) => entry.id === "media.receiver.contract");
  receiverResult.details = receiverEvidence;
  const audioResult = results.find((entry) => entry.id === "media.audio.telemetry");
  audioResult.details = audioEvidence;
  results.find((entry) => entry.id === "provenance.runtime-link").details = runtimeLink;
  results.find((entry) => entry.id === "provenance.nsis-install").details = nsisInstall;
  results.find((entry) => entry.id === "provenance.browser").details = browserBinaries;
  if (browserTarget) {
    const selectedWindow = browserReceiverFallback.selectedWindow;
    results.find((entry) => entry.id === "media.display.window").details = {
      pass: true,
      assessment: {
        pass: true,
        window: clone(selectedWindow),
        display: { id: "DISPLAY1", x: 0, y: 0, width: 1920, height: 1080 },
      },
      foreground: { handle: selectedWindow.handle, processId: selectedWindow.processId },
    };
    results.find((entry) => entry.id === "media.browser-fallback.precondition").details = { contract: browserReceiverFallback.contract };
    for (const id of ["media.browser-fallback.lease-acquire", "media.browser-fallback.launch", "media.browser-fallback.lease-release"]) {
      results.find((entry) => entry.id === id).details = browserReceiverFallback;
    }
    if (pageEnabled) {
      results.find((entry) => entry.id === "page.browser-fallback.precondition").details = {
        requested: true,
        baseUrl: "http://127.0.0.1:4545",
        loopback: true,
        expectedBrowser: target,
        browserMatches: [{ name: target, path: browserReceiverFallback.pageSelectedBrowserPath }],
      };
      results.find((entry) => entry.id === "page.browser-fallback.launch").details = browserReceiverFallback;
    }
  }
  return {
    kind: "caatv-windows-cast-acceptance-v2",
    schemaVersion: 2,
    generatedAt: new Date(nowMs - index * 60_000).toISOString(),
    computer: "WINDOWS-QA",
    powershell: "5.1",
    windowsBuild: makeSelfTestWindowsBuild(),
    acceptanceScript: { path: "C:\\CAATV\\cast-windows-acceptance.ps1", sha256: "SCRIPT-SHA" },
    baseUrl: "http://127.0.0.1:4545",
    hostId: "host-qa",
    expectedBrowser,
    expectedMediaReceiver: receiver,
    expectedMediaType: type,
    resolvedMediaType: typeEvidence,
    mediaReceiverContract: receiverEvidence,
    mediaPlaybackContract: playbackEvidence,
    mediaAudioTelemetry: audioEvidence,
    browserBinaries,
    browserReceiverFallback,
    desktopShell,
    sidecar,
    runtimeLink,
    installer: { provided: true, isExe: true, binary: makeSelfTestBinary("installer", "CAATV-setup.exe", "C:\\Installers\\CAATV-setup.exe", "0.1.0", "INSTALLER-SHA") },
    nsisInstall,
    nonInteractive: false,
    skipMedia: false,
    skipPage: !pageEnabled,
    requireTauriHidden: target === "tauri",
    requireTauriTrayHidden: target === "tauri",
    requireNegativeCoordinates: true,
    requireProvenance: true,
    requireNsisInstall: true,
    useLocalBrowserReceiverFallback: browserTarget,
    summary: { pass: results.filter((entry) => entry.status === "PASS").length, fail: 0, warning: 0, incomplete: results.filter((entry) => entry.status !== "PASS").length },
    results,
    fatalError: null,
  };
}

function makeSelfTestExitReport(nowMs) {
  const results = EXIT_CORE_RESULTS.map((id) => makeResult(id));
  const desktopShell = makeSelfTestProcessEvidence(
    "desktop-shell",
    "caatv-desktop-shell.exe",
    "C:\\Program Files\\CAATV\\caatv-desktop-shell.exe",
    "0.1.0",
    "DESKTOP-SHA",
    100,
    0,
  );
  const sidecar = makeSelfTestProcessEvidence(
    "sidecar",
    "caatv-server.exe",
    "C:\\Program Files\\CAATV\\caatv-server.exe",
    "0.1.0",
    "SIDECAR-SHA",
    200,
    100,
  );
  const runtimeLink = makeSelfTestRuntimeLink(sidecar, desktopShell);
  const nsisInstall = makeSelfTestNsisInstall(runtimeLink);
  const browserBinaries = makeSelfTestBrowserBinaries();
  results.find((entry) => entry.id === "provenance.runtime-link").details = runtimeLink;
  results.find((entry) => entry.id === "provenance.nsis-install").details = nsisInstall;
  results.find((entry) => entry.id === "provenance.browser").details = browserBinaries;
  return {
    kind: "caatv-windows-cast-acceptance-v2",
    schemaVersion: 2,
    generatedAt: new Date(nowMs - 10 * 60_000).toISOString(),
    computer: "WINDOWS-QA",
    powershell: "5.1",
    windowsBuild: makeSelfTestWindowsBuild(),
    acceptanceScript: { path: "C:\\CAATV\\cast-windows-acceptance.ps1", sha256: "SCRIPT-SHA" },
    baseUrl: "http://127.0.0.1:4545",
    hostId: "host-qa",
    browserBinaries,
    desktopShell,
    sidecar,
    runtimeLink,
    installer: { provided: true, isExe: true, binary: makeSelfTestBinary("installer", "CAATV-setup.exe", "C:\\Installers\\CAATV-setup.exe", "0.1.0", "INSTALLER-SHA") },
    nsisInstall,
    nonInteractive: false,
    skipMedia: true,
    skipPage: true,
    requireProvenance: true,
    requireNsisInstall: true,
    exitCleanupOnly: true,
    summary: { pass: results.length, fail: 0, warning: 0, incomplete: 0 },
    results,
    fatalError: null,
  };
}

function clone(value) {
  return JSON.parse(JSON.stringify(value));
}

function syncSelfTestFallbackResultDetails(report) {
  const fallback = report.browserReceiverFallback;
  for (const id of ["media.browser-fallback.lease-acquire", "media.browser-fallback.launch", "media.browser-fallback.lease-release"]) {
    const result = report.results.find((entry) => entry.id === id);
    if (result) result.details = clone(fallback);
  }
  const precondition = report.results.find((entry) => entry.id === "media.browser-fallback.precondition");
  if (precondition) precondition.details = { contract: clone(fallback?.contract) };
  const pageLaunch = report.results.find((entry) => entry.id === "page.browser-fallback.launch");
  if (pageLaunch) pageLaunch.details = clone(fallback);
}

function runSelfTest() {
  const nowMs = Date.parse("2026-07-16T01:00:00.000Z");
  const baseItems = [];
  let index = 0;
  for (const target of MEDIA_TARGETS) {
    for (const type of MEDIA_TYPES) {
      baseItems.push({ report: makeSelfTestReport(target, type, index, nowMs), source: `self://${target}/${type}` });
      index += 1;
    }
  }
  baseItems.push({ report: makeSelfTestExitReport(nowMs), source: "self://exit-cleanup" });
  const cases = [];
  const passSummary = evaluateReports(baseItems, { nowMs, maxAgeHours: 24 });
  cases.push(["complete", passSummary.ok === true]);
  const spacedProfile = "C:\\Users\\First Last\\AppData\\Local\\Temp\\caatv-cast-page";
  cases.push([
    "profile-argument-whole-quoted",
    hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--user-data-dir=${spacedProfile}" --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-quoted-value",
    hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-dir="${spacedProfile}" --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-separate-value-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-dir "${spacedProfile}" --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-after-terminator-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" -- "--user-data-dir=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-first-wrong-later-exact-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--user-data-dir=${spacedProfile}-wrong" "--user-data-dir=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-first-exact-later-wrong-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--user-data-dir=${spacedProfile}" "--user-data-dir=${spacedProfile}-wrong"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-empty-then-exact-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-dir "--user-data-dir=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-uppercase-switch-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--USER-DATA-DIR=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-prefix-like-then-exact",
    hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-directory=ignored "--user-data-dir=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-whole-quoted-suffix-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--user-data-dir=${spacedProfile} evil" --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-prefix-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-dir="${spacedProfile}-extra" --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-unquoted-spaced-value-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" --user-data-dir=${spacedProfile} --app=https://example.test`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-url-fake-flag-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--app=https://example.test/?next=--user-data-dir=${spacedProfile}"`,
      spacedProfile,
    ),
  ]);
  cases.push([
    "profile-argument-other-quoted-fake-flag-rejected",
    !hasExactUserDataDirArgument(
      `"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe" "--note=prefix --user-data-dir=${spacedProfile} suffix"`,
      spacedProfile,
    ),
  ]);

  const missingItems = baseItems.filter((item) => item.source !== "self://msedge/dash");
  const missingSummary = evaluateReports(missingItems, { nowMs, maxAgeHours: 24 });
  cases.push(["missing-cell", !missingSummary.ok && missingSummary.issues.some((issue) => issue.includes("missing msedge/dash"))]);

  const failedItems = clone(baseItems);
  const failedResult = failedItems[0].report.results.find((entry) => entry.id === "media.timeline");
  failedResult.status = "FAIL";
  failedItems[0].report.summary.fail = 1;
  const failedSummary = evaluateReports(failedItems, { nowMs, maxAgeHours: 24 });
  cases.push(["failed-result", !failedSummary.ok && failedSummary.issues.some((issue) => issue.includes("media.timeline"))]);

  const staleItems = clone(baseItems);
  staleItems[0].report.generatedAt = new Date(nowMs - 25 * 3_600_000).toISOString();
  const staleSummary = evaluateReports(staleItems, { nowMs, maxAgeHours: 24 });
  cases.push(["stale", !staleSummary.ok && staleSummary.issues.some((issue) => issue.includes("stale"))]);

  const conflictItems = clone(baseItems);
  const conflicting = clone(conflictItems[0]);
  conflicting.source = "self://tauri/mp4-conflict";
  conflicting.report.sidecar.binaries[0].sha256 = "DIFFERENT-SIDECAR";
  conflictItems.push(conflicting);
  const conflictSummary = evaluateReports(conflictItems, { nowMs, maxAgeHours: 24 });
  cases.push(["latest-timestamp-ambiguity", !conflictSummary.ok && conflictSummary.issues.some((issue) => issue.includes("ambiguous latest reports for tauri/mp4"))]);

  const retryItems = clone(baseItems);
  const olderFailure = clone(retryItems[0]);
  olderFailure.source = "self://tauri/mp4-old-failure";
  olderFailure.report.generatedAt = new Date(nowMs - 12 * 3_600_000).toISOString();
  olderFailure.report.results.find((entry) => entry.id === "media.timeline").status = "FAIL";
  olderFailure.report.summary.fail = 1;
  olderFailure.report.sidecar.binaries[0].version = "0.0.9";
  olderFailure.report.sidecar.binaries[0].sha256 = "OLD-SIDECAR-SHA";
  retryItems.push(olderFailure);
  const retrySummary = evaluateReports(retryItems, { nowMs, maxAgeHours: 24 });
  cases.push(["newest-retry-wins", retrySummary.ok === true]);

  const warningItems = clone(baseItems);
  warningItems[0].report.results.find((entry) => entry.id === "window.dpi-awareness").status = "WARN";
  warningItems[0].report.summary.warning = 1;
  warningItems[0].report.summary.incomplete = 1;
  const warningSummary = evaluateReports(warningItems, { nowMs, maxAgeHours: 24 });
  cases.push(["reject-warning", !warningSummary.ok && warningSummary.issues.some((issue) => issue.includes("window.dpi-awareness=WARN"))]);

  const manualItems = clone(baseItems);
  manualItems[0].report.results.find((entry) => entry.id === "media.visible").status = "MANUAL";
  manualItems[0].report.summary.incomplete = 1;
  const manualSummary = evaluateReports(manualItems, { nowMs, maxAgeHours: 24 });
  cases.push(["reject-manual", !manualSummary.ok && manualSummary.issues.some((issue) => issue.includes("media.visible=MANUAL"))]);

  const unexpectedSkipItems = clone(baseItems);
  unexpectedSkipItems[0].report.results.push(makeResult("display.handoff-target", "SKIP"));
  unexpectedSkipItems[0].report.summary.incomplete += 1;
  const unexpectedSkipSummary = evaluateReports(unexpectedSkipItems, { nowMs, maxAgeHours: 24 });
  cases.push(["reject-unexpected-skip", !unexpectedSkipSummary.ok && unexpectedSkipSummary.issues.some((issue) => issue.includes("display.handoff-target=SKIP"))]);

  const tauriStrictItems = clone(baseItems);
  tauriStrictItems[0].report.results = tauriStrictItems[0].report.results.filter((entry) => entry.id !== "media.tauri.hidden-duration");
  const tauriStrictSummary = evaluateReports(tauriStrictItems, { nowMs, maxAgeHours: 24 });
  cases.push(["tauri-strict-results", !tauriStrictSummary.ok && tauriStrictSummary.issues.some((issue) => issue.includes("missing media.tauri.hidden-duration"))]);

  const tauriDuplicateItems = clone(baseItems);
  tauriDuplicateItems[0].report.results.push(makeResult("media.owner.final"));
  tauriDuplicateItems[0].report.summary.pass += 1;
  const tauriDuplicateSummary = evaluateReports(tauriDuplicateItems, { nowMs, maxAgeHours: 24 });
  cases.push(["tauri-unique-pass", !tauriDuplicateSummary.ok && tauriDuplicateSummary.issues.some((issue) => issue.includes("duplicate media.owner.final"))]);

  const fallbackItems = clone(baseItems);
  fallbackItems.find((item) => item.source === "self://chrome/mp4").report.useLocalBrowserReceiverFallback = false;
  const fallbackSummary = evaluateReports(fallbackItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-fallback-required", !fallbackSummary.ok && fallbackSummary.issues.some((issue) => issue.includes("explicit local receiver fallback"))]);

  const pageFallbackItems = clone(baseItems);
  const chromePageReport = pageFallbackItems.find((item) => item.source === "self://chrome/mp4").report;
  chromePageReport.results = chromePageReport.results.filter((entry) => entry.id !== "page.browser-fallback.launch");
  chromePageReport.summary.pass -= 1;
  const pageFallbackSummary = evaluateReports(pageFallbackItems, { nowMs, maxAgeHours: 24 });
  cases.push(["page-browser-fallback-required", !pageFallbackSummary.ok && pageFallbackSummary.issues.some((issue) => issue.includes("missing page.browser-fallback.launch"))]);

  const ambiguousBinaryItems = clone(baseItems);
  ambiguousBinaryItems[0].report.sidecar.binaries.push(makeSelfTestBinary(
    "sidecar",
    "caatv-server.exe",
    "C:\\Other\\caatv-server.exe",
    "0.2.0",
    "OTHER-SIDECAR-SHA",
  ));
  const ambiguousBinarySummary = evaluateReports(ambiguousBinaryItems, { nowMs, maxAgeHours: 24 });
  cases.push(["reject-role-binary-ambiguity", !ambiguousBinarySummary.ok && ambiguousBinarySummary.issues.some((issue) => issue.includes("sidecar has multiple binary identities or versions"))]);

  const windowsIdentityItems = clone(baseItems);
  delete windowsIdentityItems[0].report.windowsBuild.updateBuildRevision;
  const windowsIdentitySummary = evaluateReports(windowsIdentityItems, { nowMs, maxAgeHours: 24 });
  cases.push(["windows-full-identity", !windowsIdentitySummary.ok && windowsIdentitySummary.issues.some((issue) => issue.includes("updateBuildRevision"))]);

  const windowsProductItems = clone(baseItems);
  delete windowsProductItems[0].report.windowsBuild.productName;
  const windowsProductSummary = evaluateReports(windowsProductItems, { nowMs, maxAgeHours: 24 });
  cases.push(["windows-product-name", !windowsProductSummary.ok && windowsProductSummary.issues.some((issue) => issue.includes("productName"))]);

  const windowsVersionItems = clone(baseItems);
  delete windowsVersionItems[0].report.windowsBuild.productVersion;
  const windowsVersionSummary = evaluateReports(windowsVersionItems, { nowMs, maxAgeHours: 24 });
  cases.push(["windows-product-version", !windowsVersionSummary.ok && windowsVersionSummary.issues.some((issue) => issue.includes("productVersion"))]);

  const missingRuntimeResultItems = clone(baseItems);
  missingRuntimeResultItems[0].report.results = missingRuntimeResultItems[0].report.results.filter((entry) => entry.id !== "provenance.runtime-link");
  missingRuntimeResultItems[0].report.summary.pass -= 1;
  const missingRuntimeResultSummary = evaluateReports(missingRuntimeResultItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-link-result-required", !missingRuntimeResultSummary.ok && missingRuntimeResultSummary.issues.some((issue) => issue.includes("missing provenance.runtime-link"))]);

  const runtimeResultMismatchItems = clone(baseItems);
  runtimeResultMismatchItems[0].report.runtimeLink.contract.shellProcessId = 999;
  const runtimeResultMismatchSummary = evaluateReports(runtimeResultMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-link-result-cross-check", !runtimeResultMismatchSummary.ok && runtimeResultMismatchSummary.issues.some((issue) => issue.includes("does not match provenance.runtime-link.details"))]);

  const missingRuntimeTopItems = clone(baseItems);
  delete missingRuntimeTopItems[0].report.runtimeLink;
  const missingRuntimeTopSummary = evaluateReports(missingRuntimeTopItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-link-top-level-required", !missingRuntimeTopSummary.ok && missingRuntimeTopSummary.issues.some((issue) => issue.includes("missing top-level runtimeLink"))]);

  const runtimeContractTamperItems = clone(baseItems);
  runtimeContractTamperItems[0].report.runtimeLink.contract.sidecarParentProcessId = 999;
  runtimeContractTamperItems[0].report.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(runtimeContractTamperItems[0].report.runtimeLink);
  const runtimeContractTamperSummary = evaluateReports(runtimeContractTamperItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-link-contract-tamper", !runtimeContractTamperSummary.ok && runtimeContractTamperSummary.issues.some((issue) => issue.includes("parent PID"))]);

  const missingNsisResultItems = clone(baseItems);
  missingNsisResultItems[0].report.results = missingNsisResultItems[0].report.results.filter((entry) => entry.id !== "provenance.nsis-install");
  missingNsisResultItems[0].report.summary.pass -= 1;
  const missingNsisResultSummary = evaluateReports(missingNsisResultItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-install-result-required", !missingNsisResultSummary.ok && missingNsisResultSummary.issues.some((issue) => issue.includes("missing provenance.nsis-install"))]);

  const nsisResultMismatchItems = clone(baseItems);
  nsisResultMismatchItems[0].report.nsisInstall.assessment.reasonCode = "tampered";
  const nsisResultMismatchSummary = evaluateReports(nsisResultMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-install-result-cross-check", !nsisResultMismatchSummary.ok && nsisResultMismatchSummary.issues.some((issue) => issue.includes("does not match provenance.nsis-install.details"))]);

  const nsisContractTamperItems = clone(baseItems);
  nsisContractTamperItems[0].report.nsisInstall.evidence.shellInsideInstallLocation = false;
  nsisContractTamperItems[0].report.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(nsisContractTamperItems[0].report.nsisInstall);
  const nsisContractTamperSummary = evaluateReports(nsisContractTamperItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-install-contract-tamper", !nsisContractTamperSummary.ok && nsisContractTamperSummary.issues.some((issue) => issue.includes("shellInsideInstallLocation"))]);

  const nsisRegistryQueryItems = clone(baseItems);
  nsisRegistryQueryItems[0].report.nsisInstall.evidence.registryQueries[1].querySucceeded = false;
  nsisRegistryQueryItems[0].report.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(nsisRegistryQueryItems[0].report.nsisInstall);
  const nsisRegistryQuerySummary = evaluateReports(nsisRegistryQueryItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-registry-views-complete", !nsisRegistryQuerySummary.ok && nsisRegistryQuerySummary.issues.some((issue) => issue.includes("registry query hklm-64 was not successful"))]);

  const contractMismatchItems = clone(baseItems);
  contractMismatchItems[0].report.mediaPlaybackContract.actualPlaybackEngine = "hls";
  const contractMismatchSummary = evaluateReports(contractMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["top-result-contract-cross-check", !contractMismatchSummary.ok && contractMismatchSummary.issues.some((issue) => issue.includes("does not match media.playback.contract.details"))]);

  const typeMismatchItems = clone(baseItems);
  typeMismatchItems[0].report.resolvedMediaType.resolvedType = "hls";
  const typeMismatchSummary = evaluateReports(typeMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["top-type-cross-check", !typeMismatchSummary.ok && typeMismatchSummary.issues.some((issue) => issue.includes("does not match media.type.resolve.details"))]);

  const receiverMismatchItems = clone(baseItems);
  receiverMismatchItems[0].report.mediaReceiverContract.actualReceiver = "browser";
  const receiverMismatchSummary = evaluateReports(receiverMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["top-receiver-cross-check", !receiverMismatchSummary.ok && receiverMismatchSummary.issues.some((issue) => issue.includes("does not match media.receiver.contract.details"))]);

  const audioMismatchItems = clone(baseItems);
  audioMismatchItems[0].report.mediaAudioTelemetry.receiverVolume = 2;
  const audioMismatchSummary = evaluateReports(audioMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["top-audio-cross-check", !audioMismatchSummary.ok && audioMismatchSummary.issues.some((issue) => issue.includes("does not match media.audio.telemetry.details"))]);

  const emptyBrowserItems = clone(baseItems);
  emptyBrowserItems[0].report.browserBinaries = [];
  emptyBrowserItems[0].report.results.find((entry) => entry.id === "provenance.browser").details = [];
  const emptyBrowserSummary = evaluateReports(emptyBrowserItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-evidence-empty", !emptyBrowserSummary.ok && emptyBrowserSummary.issues.some((issue) => issue.includes("missing browser binary identity collection"))]);

  const browserResultTamperItems = clone(baseItems);
  browserResultTamperItems[0].report.results.find((entry) => entry.id === "provenance.browser").details[0].path = "C:\\Tampered\\chrome.exe";
  const browserResultTamperSummary = evaluateReports(browserResultTamperItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-result-cross-check", !browserResultTamperSummary.ok && browserResultTamperSummary.issues.some((issue) => issue.includes("does not match provenance.browser.details"))]);

  const missingBrowserHashItems = clone(baseItems);
  missingBrowserHashItems[0].report.browserBinaries[0].sha256 = "";
  missingBrowserHashItems[0].report.results.find((entry) => entry.id === "provenance.browser").details = clone(missingBrowserHashItems[0].report.browserBinaries);
  const missingBrowserHashSummary = evaluateReports(missingBrowserHashItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-sha256-required", !missingBrowserHashSummary.ok && missingBrowserHashSummary.issues.some((issue) => issue.includes("valid SHA256"))]);

  const changedBrowserHashItems = clone(baseItems);
  changedBrowserHashItems[0].report.browserBinaries[0].sha256 = "C".repeat(64);
  changedBrowserHashItems[0].report.results.find((entry) => entry.id === "provenance.browser").details = clone(changedBrowserHashItems[0].report.browserBinaries);
  const changedBrowserHashSummary = evaluateReports(changedBrowserHashItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-sha256-matrix-consistency", !changedBrowserHashSummary.ok && changedBrowserHashSummary.issues.some((issue) => issue.includes("Conflicting browserBinaries"))]);

  const missingFallbackItems = clone(baseItems);
  delete missingFallbackItems.find((item) => item.source === "self://chrome/mp4").report.browserReceiverFallback;
  const missingFallbackSummary = evaluateReports(missingFallbackItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-fallback-top-level-required", !missingFallbackSummary.ok && missingFallbackSummary.issues.some((issue) => issue.includes("missing top-level browserReceiverFallback"))]);

  const tamperedFallbackItems = clone(baseItems);
  const tamperedFallbackReport = tamperedFallbackItems.find((item) => item.source === "self://chrome/mp4").report;
  tamperedFallbackReport.results.find((entry) => entry.id === "page.browser-fallback.launch").details.pageInputBinding.windowHandle = 999999;
  const tamperedFallbackSummary = evaluateReports(tamperedFallbackItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-fallback-result-cross-check", !tamperedFallbackSummary.ok && tamperedFallbackSummary.issues.some((issue) => issue.includes("page.browser-fallback.launch.details does not match"))]);

  const missingLeaseItems = clone(baseItems);
  const missingLeaseReport = missingLeaseItems.find((item) => item.source === "self://msedge/hls").report;
  delete missingLeaseReport.browserReceiverFallback.receiverLease.release;
  syncSelfTestFallbackResultDetails(missingLeaseReport);
  const missingLeaseSummary = evaluateReports(missingLeaseItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-fallback-lease-evidence", !missingLeaseSummary.ok && missingLeaseSummary.issues.some((issue) => issue.includes("lease release evidence is incomplete"))]);

  const remoteBaseUrlItems = clone(baseItems);
  const remoteReport = remoteBaseUrlItems[0].report;
  remoteReport.baseUrl = "http://192.168.1.8:4545";
  remoteReport.runtimeLink.listener.baseUrl = remoteReport.baseUrl;
  remoteReport.runtimeLink.snapshots.forEach((snapshot) => { snapshot.listener.baseUrl = remoteReport.baseUrl; });
  remoteReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(remoteReport.runtimeLink);
  const remoteBaseUrlSummary = evaluateReports(remoteBaseUrlItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-loopback-base-url", !remoteBaseUrlSummary.ok && remoteBaseUrlSummary.issues.some((issue) => issue.includes("BaseUrl is not an HTTP(S) loopback URL"))]);

  const changedRuntimeItems = clone(baseItems);
  const changedRuntimeReport = changedRuntimeItems[0].report;
  changedRuntimeReport.runtimeLink.snapshots[1].sidecar.processes[0].processCreationFileTime = "133700000000009999";
  changedRuntimeReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(changedRuntimeReport.runtimeLink);
  const changedRuntimeSummary = evaluateReports(changedRuntimeItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-identity-stability", !changedRuntimeSummary.ok && changedRuntimeSummary.issues.some((issue) => issue.includes("identity changed between provenance snapshots"))]);

  const rawRemoteListenerItems = clone(baseItems);
  const rawRemoteListenerReport = rawRemoteListenerItems[0].report;
  const firstListener = rawRemoteListenerReport.runtimeLink.snapshots[0].listener;
  for (const collection of [firstListener.listeners, firstListener.allowedListeners, firstListener.matchedListeners]) {
    collection[0].localAddress = "192.168.1.8";
  }
  rawRemoteListenerReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(rawRemoteListenerReport.runtimeLink);
  const rawRemoteListenerSummary = evaluateReports(rawRemoteListenerItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-snapshot-raw-listener", !rawRemoteListenerSummary.ok && rawRemoteListenerSummary.issues.some((issue) => issue.includes("snapshot 1 listener raw socket evidence violates"))]);

  const duplicateSnapshotTimeItems = clone(baseItems);
  const duplicateSnapshotTimeReport = duplicateSnapshotTimeItems[0].report;
  duplicateSnapshotTimeReport.runtimeLink.snapshots[1].capturedAt = duplicateSnapshotTimeReport.runtimeLink.snapshots[0].capturedAt;
  duplicateSnapshotTimeReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(duplicateSnapshotTimeReport.runtimeLink);
  const duplicateSnapshotTimeSummary = evaluateReports(duplicateSnapshotTimeItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-snapshot-time-order", !duplicateSnapshotTimeSummary.ok && duplicateSnapshotTimeSummary.issues.some((issue) => issue.includes("distinct increasing capture times"))]);

  const detachedRuntimeBinaryItems = clone(baseItems);
  const detachedRuntimeBinaryReport = detachedRuntimeBinaryItems[0].report;
  detachedRuntimeBinaryReport.runtimeLink.sidecar.processes[0].executablePath = "C:\\Tampered\\caatv-server.exe";
  detachedRuntimeBinaryReport.runtimeLink.snapshots[1].sidecar.processes[0].executablePath = "C:\\Tampered\\caatv-server.exe";
  detachedRuntimeBinaryReport.sidecar = clone(detachedRuntimeBinaryReport.runtimeLink.sidecar);
  detachedRuntimeBinaryReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(detachedRuntimeBinaryReport.runtimeLink);
  const detachedRuntimeBinarySummary = evaluateReports(detachedRuntimeBinaryItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-process-binary-link", !detachedRuntimeBinarySummary.ok && detachedRuntimeBinarySummary.issues.some((issue) => issue.includes("sidecar process executable does not match"))]);

  const duplicateRuntimeBinaryItems = clone(baseItems);
  const duplicateRuntimeBinaryReport = duplicateRuntimeBinaryItems[0].report;
  duplicateRuntimeBinaryReport.sidecar.binaries.push(clone(duplicateRuntimeBinaryReport.sidecar.binaries[0]));
  duplicateRuntimeBinaryReport.runtimeLink.sidecar = clone(duplicateRuntimeBinaryReport.sidecar);
  duplicateRuntimeBinaryReport.runtimeLink.snapshots[1].sidecar = clone(duplicateRuntimeBinaryReport.sidecar);
  duplicateRuntimeBinaryReport.results.find((entry) => entry.id === "provenance.runtime-link").details = clone(duplicateRuntimeBinaryReport.runtimeLink);
  const duplicateRuntimeBinarySummary = evaluateReports(duplicateRuntimeBinaryItems, { nowMs, maxAgeHours: 24 });
  cases.push(["runtime-binary-exactly-one", !duplicateRuntimeBinarySummary.ok && duplicateRuntimeBinarySummary.issues.some((issue) => issue.includes("sidecar must have exactly one binary identity"))]);

  const duplicateNsisViewItems = clone(baseItems);
  const duplicateNsisReport = duplicateNsisViewItems[0].report;
  duplicateNsisReport.nsisInstall.evidence.registryQueries[2] = clone(duplicateNsisReport.nsisInstall.evidence.registryQueries[1]);
  duplicateNsisReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(duplicateNsisReport.nsisInstall);
  const duplicateNsisViewSummary = evaluateReports(duplicateNsisViewItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-registry-view-unique", !duplicateNsisViewSummary.ok && duplicateNsisViewSummary.issues.some((issue) => issue.includes("duplicate registry query hklm-64"))]);

  const outsideUninstallItems = clone(baseItems);
  const outsideUninstallReport = outsideUninstallItems[0].report;
  outsideUninstallReport.nsisInstall.evidence.uninstallExecutable = "C:\\Windows\\uninstall.exe";
  outsideUninstallReport.nsisInstall.evidence.matches[0].uninstallString = '"C:\\Windows\\uninstall.exe"';
  outsideUninstallReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(outsideUninstallReport.nsisInstall);
  const outsideUninstallSummary = evaluateReports(outsideUninstallItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-uninstall-inside-install-location", !outsideUninstallSummary.ok && outsideUninstallSummary.issues.some((issue) => issue.includes("outside InstallLocation"))]);

  const traversalUninstallItems = clone(baseItems);
  const traversalUninstallReport = traversalUninstallItems[0].report;
  traversalUninstallReport.nsisInstall.evidence.uninstallExecutable = "C:\\Program Files\\CAATV\\..\\..\\Windows\\uninstall.exe";
  traversalUninstallReport.nsisInstall.evidence.matches[0].uninstallString = '"C:\\Program Files\\CAATV\\..\\..\\Windows\\uninstall.exe"';
  traversalUninstallReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(traversalUninstallReport.nsisInstall);
  const traversalUninstallSummary = evaluateReports(traversalUninstallItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-uninstall-traversal", !traversalUninstallSummary.ok && traversalUninstallSummary.issues.some((issue) => issue.includes("outside InstallLocation"))]);

  const wrongUninstallNameItems = clone(baseItems);
  const wrongUninstallNameReport = wrongUninstallNameItems[0].report;
  const wrongUninstallName = `${wrongUninstallNameReport.nsisInstall.evidence.installLocation}\\uninstall-old.exe`;
  wrongUninstallNameReport.nsisInstall.evidence.uninstallExecutable = wrongUninstallName;
  wrongUninstallNameReport.nsisInstall.evidence.matches[0].uninstallString = `"${wrongUninstallName}"`;
  wrongUninstallNameReport.nsisInstall.evidence.uninstallNameMatches = true;
  wrongUninstallNameReport.nsisInstall.assessment.uninstallNameMatches = true;
  wrongUninstallNameReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(wrongUninstallNameReport.nsisInstall);
  const wrongUninstallNameSummary = evaluateReports(wrongUninstallNameItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-uninstall-exact-name", !wrongUninstallNameSummary.ok && wrongUninstallNameSummary.issues.some((issue) => issue.includes("expected NSIS uninstall name"))]);

  const registryPathMismatchItems = clone(baseItems);
  const registryPathMismatchReport = registryPathMismatchItems[0].report;
  registryPathMismatchReport.nsisInstall.evidence.matches[0].registryPath = "Microsoft.PowerShell.Core\\Registry::HKEY_CURRENT_USER\\Software\\Microsoft\\Windows\\CurrentVersion\\Uninstall\\CAATV Desktop";
  registryPathMismatchReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(registryPathMismatchReport.nsisInstall);
  const registryPathMismatchSummary = evaluateReports(registryPathMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-registration-view-path", !registryPathMismatchSummary.ok && registryPathMismatchSummary.issues.some((issue) => issue.includes("registration path is outside"))]);

  const shellOutsideItems = clone(baseItems);
  const shellOutsideReport = shellOutsideItems[0].report;
  shellOutsideReport.nsisInstall.evidence.shellPath = "C:\\Windows\\caatv-desktop-shell.exe";
  shellOutsideReport.results.find((entry) => entry.id === "provenance.nsis-install").details = clone(shellOutsideReport.nsisInstall);
  const shellOutsideSummary = evaluateReports(shellOutsideItems, { nowMs, maxAgeHours: 24 });
  cases.push(["nsis-shell-inside-install-location", !shellOutsideSummary.ok && shellOutsideSummary.issues.some((issue) => issue.includes("desktop shell is outside InstallLocation"))]);

  const cleanupMultisetItems = clone(baseItems);
  const cleanupMultisetReport = cleanupMultisetItems.find((item) => item.source === "self://chrome/hls").report;
  const cleanup = cleanupMultisetReport.browserReceiverFallback.mediaCleanup;
  const secondInitial = clone(cleanup.initial.processes[0]);
  secondInitial.processId = 3999;
  secondInitial.processCreationFileTime = "133700000000003999";
  cleanup.initial.processes.push(secondInitial);
  cleanup.identityCount = 2;
  cleanup.results.push(clone(cleanup.results[0]));
  syncSelfTestFallbackResultDetails(cleanupMultisetReport);
  const cleanupMultisetSummary = evaluateReports(cleanupMultisetItems, { nowMs, maxAgeHours: 24 });
  cases.push(["fallback-cleanup-identity-multiset", !cleanupMultisetSummary.ok && cleanupMultisetSummary.issues.some((issue) => issue.includes("handle every initial process identity exactly once"))]);

  const pageRebindStateItems = clone(baseItems);
  const pageRebindStateReport = pageRebindStateItems.find((item) => item.source === "self://msedge/mp4").report;
  pageRebindStateReport.browserReceiverFallback.pageRebindStatus.active = false;
  syncSelfTestFallbackResultDetails(pageRebindStateReport);
  const pageRebindStateSummary = evaluateReports(pageRebindStateItems, { nowMs, maxAgeHours: 24 });
  cases.push(["page-rebind-active-state", !pageRebindStateSummary.ok && pageRebindStateSummary.issues.some((issue) => issue.includes("active loaded/presented page session"))]);

  const pageProfileMismatchItems = clone(baseItems);
  const pageProfileMismatchReport = pageProfileMismatchItems.find((item) => item.source === "self://chrome/mp4").report;
  const mismatchedPageProfile = "C:\\Other\\caatv-cast-page";
  pageProfileMismatchReport.browserReceiverFallback.pageSelectedWindow.profilePath = mismatchedPageProfile;
  pageProfileMismatchReport.browserReceiverFallback.pageSelectedWindow.commandLine = `"${pageProfileMismatchReport.browserReceiverFallback.pageSelectedBrowserPath}" --user-data-dir="${mismatchedPageProfile}"`;
  syncSelfTestFallbackResultDetails(pageProfileMismatchReport);
  const pageProfileMismatchSummary = evaluateReports(pageProfileMismatchItems, { nowMs, maxAgeHours: 24 });
  cases.push(["page-profile-full-path", !pageProfileMismatchSummary.ok && pageProfileMismatchSummary.issues.some((issue) => issue.includes("page window/binding profile does not match"))]);

  const pagePreconditionTamperItems = clone(baseItems);
  const pagePreconditionTamperReport = pagePreconditionTamperItems.find((item) => item.source === "self://chrome/mp4").report;
  pagePreconditionTamperReport.results.find((entry) => entry.id === "page.browser-fallback.precondition").details.baseUrl = "http://192.168.1.8:4545";
  const pagePreconditionTamperSummary = evaluateReports(pagePreconditionTamperItems, { nowMs, maxAgeHours: 24 });
  cases.push(["page-fallback-precondition-evidence", !pagePreconditionTamperSummary.ok && pagePreconditionTamperSummary.issues.some((issue) => issue.includes("does not prove the exact local browser selection"))]);

  const expiredLeaseItems = clone(baseItems);
  const expiredLeaseReport = expiredLeaseItems.find((item) => item.source === "self://msedge/dash").report;
  expiredLeaseReport.browserReceiverFallback.receiverLease.acquire.expiresAt = "2000-01-01T00:00:00.000Z";
  syncSelfTestFallbackResultDetails(expiredLeaseReport);
  const expiredLeaseSummary = evaluateReports(expiredLeaseItems, { nowMs, maxAgeHours: 24 });
  cases.push(["fallback-lease-expiry-order", !expiredLeaseSummary.ok && expiredLeaseSummary.issues.some((issue) => issue.includes("timestamps are invalid or out of order"))]);

  const releaseOrderItems = clone(baseItems);
  const releaseOrderReport = releaseOrderItems.find((item) => item.source === "self://chrome/dash").report;
  releaseOrderReport.results.find((entry) => entry.id === "media.browser-fallback.lease-release").at = "2000-01-01T00:00:00.000Z";
  const releaseOrderSummary = evaluateReports(releaseOrderItems, { nowMs, maxAgeHours: 24 });
  cases.push(["fallback-lease-release-order", !releaseOrderSummary.ok && releaseOrderSummary.issues.some((issue) => issue.includes("timestamps are invalid or out of order"))]);

  const tinyMediaWindowItems = clone(baseItems);
  const tinyMediaWindowReport = tinyMediaWindowItems.find((item) => item.source === "self://chrome/hls").report;
  tinyMediaWindowReport.browserReceiverFallback.selectedWindow.rect.width = 1;
  tinyMediaWindowReport.browserReceiverFallback.selectedWindow.rect.height = 1;
  const tinyWindowDetails = tinyMediaWindowReport.results.find((entry) => entry.id === "media.display.window").details;
  tinyWindowDetails.assessment.window.rect.width = 1;
  tinyWindowDetails.assessment.window.rect.height = 1;
  syncSelfTestFallbackResultDetails(tinyMediaWindowReport);
  const tinyMediaWindowSummary = evaluateReports(tinyMediaWindowItems, { nowMs, maxAgeHours: 24 });
  cases.push(["fallback-media-display-coverage", !tinyMediaWindowSummary.ok && tinyMediaWindowSummary.issues.some((issue) => issue.includes("does not satisfy the media display coverage contract"))]);

  const missingExpectedBrowserItems = clone(baseItems);
  const missingExpectedBrowserReport = missingExpectedBrowserItems.find((item) => item.source === "self://chrome/dash").report;
  missingExpectedBrowserReport.browserBinaries = missingExpectedBrowserReport.browserBinaries.filter((browser) => browser.name !== "chrome");
  missingExpectedBrowserReport.results.find((entry) => entry.id === "provenance.browser").details = clone(missingExpectedBrowserReport.browserBinaries);
  const missingExpectedBrowserSummary = evaluateReports(missingExpectedBrowserItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-expected-role-required", !missingExpectedBrowserSummary.ok && missingExpectedBrowserSummary.issues.some((issue) => issue.includes("expected browser chrome must have exactly one"))]);

  const unsupportedBrowserItems = clone(baseItems);
  unsupportedBrowserItems[0].report.browserBinaries.push({ name: "firefox", path: "C:\\Program Files\\Mozilla Firefox\\firefox.exe", fileVersion: "1", productVersion: "1", error: null });
  unsupportedBrowserItems[0].report.results.find((entry) => entry.id === "provenance.browser").details = clone(unsupportedBrowserItems[0].report.browserBinaries);
  const unsupportedBrowserSummary = evaluateReports(unsupportedBrowserItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-role-supported", !unsupportedBrowserSummary.ok && unsupportedBrowserSummary.issues.some((issue) => issue.includes("unsupported name=firefox"))]);

  const relativeBrowserPathItems = clone(baseItems);
  relativeBrowserPathItems[0].report.browserBinaries[0].path = "chrome.exe";
  relativeBrowserPathItems[0].report.results.find((entry) => entry.id === "provenance.browser").details = clone(relativeBrowserPathItems[0].report.browserBinaries);
  const relativeBrowserPathSummary = evaluateReports(relativeBrowserPathItems, { nowMs, maxAgeHours: 24 });
  cases.push(["browser-path-absolute", !relativeBrowserPathSummary.ok && relativeBrowserPathSummary.issues.some((issue) => issue.includes("not an absolute canonical Windows path"))]);

  const sortedIdentityItems = clone(baseItems);
  sortedIdentityItems[0].report.browserBinaries.reverse();
  sortedIdentityItems[0].report.results.find((entry) => entry.id === "provenance.browser").details.reverse();
  const sortedIdentitySummary = evaluateReports(sortedIdentityItems, { nowMs, maxAgeHours: 24 });
  cases.push(["sorted-binary-identity", sortedIdentitySummary.ok === true]);

  cases.push(["allowed-mode-skip", passSummary.ok === true && passSummary.reports.some((report) => report.actualMediaType === "hls")]);

  let failures = 0;
  for (const [name, passed] of cases) {
    console.log(`${passed ? "PASS" : "FAIL"} matrix self-test: ${name}`);
    if (!passed) failures += 1;
  }
  return failures === 0 ? 0 : 1;
}

function main() {
  let options;
  try {
    options = parseArgs(process.argv.slice(2));
  } catch (error) {
    console.error(error.message);
    console.error(usage());
    return 2;
  }
  if (options.help) {
    console.log(usage());
    return 0;
  }
  if (options.selfTest) {
    return runSelfTest();
  }
  if (options.inputs.length === 0) {
    console.error("At least one report file or directory is required.");
    console.error(usage());
    return 2;
  }

  let files;
  try {
    files = collectInputFiles(options.inputs);
  } catch (error) {
    console.error(error.message);
    return 2;
  }
  const loaded = loadReports(files);
  const summary = evaluateReports(loaded.reports, { maxAgeHours: options.maxAgeHours, loadIssues: loaded.issues });
  if (!options.jsonOnly) printHuman(summary);
  const json = `${JSON.stringify(summary, null, 2)}\n`;
  if (options.jsonOutput) {
    const outputPath = path.resolve(options.jsonOutput);
    fs.mkdirSync(path.dirname(outputPath), { recursive: true });
    fs.writeFileSync(outputPath, json, "utf8");
    if (!options.jsonOnly) console.log(`Machine JSON: ${outputPath}`);
  }
  if (options.jsonOnly || !options.jsonOutput) {
    if (!options.jsonOnly) console.log("\nMachine JSON");
    process.stdout.write(json);
  }
  return summary.ok ? 0 : 1;
}

process.exitCode = main();
