const CACHE_NAME = "caatv-shell-v131";
const STATIC_ASSETS = [
  "/assets/press-controls.js?v=130",
  "/assets/theme.js?v=126",
  "/assets/design-system.css?v=130",
  "/",
  "/remote",
  "/host",
  "/desktop",
  "/cast",
  "/manifest.webmanifest",
	"/assets/remote-v2.css?v=131",
	"/assets/hold-seek.js?v=116",
	"/assets/remote-v2.js?v=131",
	"/assets/app.css?v=126",
	"/assets/host.js?v=130",
	"/assets/desktop-v2.css?v=120",
	"/assets/desktop-v2.js?v=131",
	"/assets/cast.js?v=122",
  "/assets/tools.css?v=116",
  "/assets/icon.png?v=126",
  "/assets/icon-192.png?v=126",
  "/assets/icon-512.png?v=126",
  "/assets/apple-touch-icon.png?v=126"
];
const SHELL_PAGES = new Set(["/", "/remote", "/host", "/desktop", "/cast"]);

// Offline storage is only for our public application shell. Never grow the
// cache with protocol responses, downloaded media, errors or arbitrary URLs.
async function fetchAndCache(request, key) {
  const response = await fetch(request);
  if (response.ok) {
    try {
      const cache = await caches.open(CACHE_NAME);
      await cache.put(key, response.clone());
    } catch {
      // Quota, private browsing and storage failures must not hide a live response.
    }
  }
  return response;
}

async function readCached(key) {
  try {
    const cache = await caches.open(CACHE_NAME);
    return await cache.match(key);
  } catch {
    return undefined;
  }
}

self.addEventListener("install", (event) => {
  event.waitUntil(
    caches.open(CACHE_NAME).then((cache) => cache.addAll(STATIC_ASSETS)).then(() => self.skipWaiting())
  );
});

self.addEventListener("activate", (event) => {
  event.waitUntil(
    caches.keys().then((keys) =>
      Promise.all(
        keys
          .filter((key) => key.startsWith("caatv-shell-") && key !== CACHE_NAME)
          .map((key) => caches.delete(key))
      )
    ).then(() => self.clients.claim())
  );
});

self.addEventListener("fetch", (event) => {
  if (event.request.method !== "GET") {
    return;
  }

  const url = new URL(event.request.url);
  if (url.origin !== self.location.origin) {
    return;
  }

  // HTML must be network-first. A cache-first document kept the entire old
  // interface alive for one launch after an upgrade, even though the new
  // service worker and assets were already installed.
  if (event.request.mode === "navigate" && SHELL_PAGES.has(url.pathname)) {
    event.respondWith(
      fetchAndCache(event.request, url.pathname).catch(() =>
        readCached(url.pathname).then((cached) =>
          cached || new Response("CAATV 暂时离线，请连接接收器后重试。", {
            status: 503, headers: { "Content-Type": "text/plain; charset=utf-8" }
          })
        )
      )
    );
    return;
  }

  const assetKey = url.pathname + url.search;
  if (!STATIC_ASSETS.includes(assetKey) || SHELL_PAGES.has(url.pathname)) return;
  event.respondWith(readCached(assetKey).then(cached => cached || fetchAndCache(event.request, assetKey)));
});
