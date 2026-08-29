import { readFileSync, existsSync } from "node:fs";
import { resolve } from "node:path";
import { spawnSync } from "node:child_process";

const root = resolve(import.meta.dirname, "..");
const checks = [];

function file(path) {
  const absolute = resolve(root, path);
  if (!existsSync(absolute)) throw new Error(`missing ${path}`);
  return readFileSync(absolute, "utf8");
}

function includes(path, patterns) {
  const content = file(path);
  for (const pattern of patterns) {
    if (!content.includes(pattern)) {
      throw new Error(`${path} is missing ${JSON.stringify(pattern)}`);
    }
  }
  checks.push(`${path}: ${patterns.length} contract checks`);
}

includes("internal/app/mdns.go", [
  '"proto":  "caatv"',
  '"path":   "/remote"',
  '"api":    "/api/bootstrap"',
  '"ver":    "2"',
]);

includes("mobile/android/app/src/main/AndroidManifest.xml", [
  "android.permission.INTERNET",
  "android.permission.CHANGE_WIFI_MULTICAST_STATE",
  "android.permission.ACCESS_LOCAL_NETWORK",
  'android:usesCleartextTraffic="true"',
]);
includes("mobile/android/app/src/main/java/com/zeiion/caatv/mobile/ReceiverDiscovery.kt", [
  'SERVICE_TYPE = "_caatv._tcp."',
  "NsdManager.PROTOCOL_DNS_SD",
  "createMulticastLock",
  'attributes["id"]',
]);
includes("mobile/android/app/src/main/java/com/zeiion/caatv/mobile/MainActivity.kt", [
  'addJavascriptInterface(NativeBridge(), "CAATVNative")',
  "@JavascriptInterface",
  "reconnectLastReceiver()",
  "onShowFileChooser",
  "RippleDrawable",
  "minHeight = dp(48)",
]);

includes("mobile/ios/project.yml", [
  "NSLocalNetworkUsageDescription",
  "NSBonjourServices:",
  "- _caatv._tcp",
  "NSAllowsLocalNetworking: true",
]);
includes("mobile/ios/Sources/ReceiverDiscovery.swift", [
  'searchForServices(ofType: "_caatv._tcp."',
  "NetServiceBrowserDelegate",
  'values["id"]',
]);
includes("mobile/ios/Sources/ReceiverWebView.swift", [
  "window.CAATVNative.openDevicePicker",
  "caatvDevicePicker",
]);
includes("mobile/ios/Sources/ContentView.swift", [
  "NavigationStack",
  "Section(\"附近设备\")",
  ".frame(minHeight: 44)",
  ".accessibilityLabel",
]);
includes("ui/static/assets/remote-v2.js", [
  "window.CAATVNative?.openDevicePicker",
  "openNativePicker.call(window.CAATVNative)",
  "function iconSVG(name)",
  'aria-label="向上"',
  'data-action="display_mode_extend"',
  'data-action="browser_reopen_tab"',
  'class="remote-queue"',
  'foregroundWindow?.process',
]);
includes("ui/static/assets/remote-v2.css", [
  "--bg: #0b0b0c",
  "min-height: 44px",
  "border-top: 1px solid var(--border)",
  ".dpad .dpad-ok",
  ".remote-control-group",
  "-webkit-line-clamp: 2",
  "@media (prefers-reduced-motion: reduce)",
]);
includes("ui/static/sw.js", [
  'caatv-shell-v38',
  'remote-v2.css?v=38',
  'remote-v2.js?v=38',
]);

const syntax = spawnSync(
  process.execPath,
  ["--check", resolve(root, "ui/static/assets/remote-v2.js")],
  { encoding: "utf8" },
);
if (syntax.status !== 0) {
  throw new Error(syntax.stderr || syntax.stdout || "remote-v2.js syntax check failed");
}
checks.push("remote-v2.js: node --check");

for (const check of checks) console.log("PASS", check);
console.log(`Mobile contract verification passed (${checks.length} groups).`);
