const CACHE_NAME = "caatv-shell-v115";
const STATIC_ASSETS = [
  "/assets/design-system.css?v=115",
  "/",
  "/remote",
  "/host",
  "/desktop",
  "/cast",
  "/manifest.webmanifest",
	"/assets/remote-v2.css?v=115",
	"/assets/hold-seek.js?v=115",
	"/assets/remote-v2.js?v=115",
	"/assets/app.css?v=115",
	"/assets/host.js?v=115",
	"/assets/desktop-v2.css?v=115",
	"/assets/desktop-v2.js?v=115",
	"/assets/cast.js?v=115",
  "/assets/tools.css?v=115",
  "/assets/icon.svg?v=115"
];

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
          .filter((key) => key !== CACHE_NAME)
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

  if (url.pathname.startsWith("/api/") || url.pathname === "/ws") {
    return;
  }

  // HTML must be network-first. A cache-first document kept the entire old
  // interface alive for one launch after an upgrade, even though the new
  // service worker and assets were already installed.
  if (event.request.mode === "navigate") {
    event.respondWith(
      fetch(event.request).then((response) => {
        const clone = response.clone();
        caches.open(CACHE_NAME).then((cache) => cache.put(event.request, clone));
        return response;
      }).catch(() =>
        caches.match(event.request).then((cached) =>
          cached || caches.match(url.pathname)
        )
      )
    );
    return;
  }

  event.respondWith(
    caches.match(event.request).then((cached) => {
      if (cached) {
        return cached;
      }
      return fetch(event.request).then((response) => {
        const clone = response.clone();
        caches.open(CACHE_NAME).then((cache) => cache.put(event.request, clone));
        return response;
      });
    })
  );
});
