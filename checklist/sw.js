// Keeps a copy of the page on the phone, so that it opens without internet.
// Raise VERSION whenever a file below changes: phones keep the old copy until then.
const VERSION = "2";
const PREFIX = "scramble-checklist-";
const FILES = ["./", "app.js", "core.js", "words.js", "style.css", "manifest.webmanifest", "icon-180.png", "icon-512.png"];

self.addEventListener("install", (e) => {
  e.waitUntil(caches.open(PREFIX + VERSION).then((cache) => cache.addAll(FILES.map((file) => new Request(file, { cache: "reload" })))));
});

self.addEventListener("activate", (e) => {
  e.waitUntil(caches.keys().then((names) => Promise.all(
    names.filter((name) => name.startsWith(PREFIX) && name !== PREFIX + VERSION).map((name) => caches.delete(name)),
  )));
});

self.addEventListener("fetch", (e) => {
  if (e.request.method !== "GET") return;
  const wanted = e.request.mode === "navigate" ? "./" : e.request;
  e.respondWith(caches.open(PREFIX + VERSION).then((cache) => cache.match(wanted, { ignoreSearch: true })).then((hit) => hit || fetch(e.request)));
});
