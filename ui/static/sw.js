const CACHE_NAME = "caatv-shell-v23";
const STATIC_ASSETS = [
  "/",
  "/remote",
  "/host",
  "/desktop",
  "/cast",
  "/manifest.webmanifest",
  "/assets/app.css",
  "/assets/app.js",
  "/assets/host.js",
  "/assets/desktop.js",
  "/assets/cast.js",
  "/assets/vendor/hls.min.js",
  "/assets/vendor/dash.mediaplayer.min.js",
  "/assets/icon.svg"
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

  if (event.request.mode === "navigate" && ["/", "/remote"].includes(url.pathname) && url.search) {
    event.respondWith(
      caches.match(url.pathname).then((cached) => cached || fetch(url.pathname))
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
