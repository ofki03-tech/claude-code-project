// שומר עותק של המשחק בטלפון. קודם מנסים להביא גרסה חדשה, ובלי אינטרנט משתמשים בעותק.
const CACHE = 'fox-game';
const FILES = ['./', 'manifest.webmanifest', 'icon-180.png', 'icon-192.png', 'icon-512.png'];

self.addEventListener('install', e => {
  self.skipWaiting();
  e.waitUntil(caches.open(CACHE).then(c => c.addAll(FILES)));
});
self.addEventListener('activate', e => e.waitUntil(self.clients.claim()));
self.addEventListener('fetch', e => {
  if (e.request.method !== 'GET') return;
  e.respondWith((async () => {
    const cache = await caches.open(CACHE);
    try {
      const fresh = await fetch(e.request);
      if (fresh.ok || fresh.type === 'opaque') e.waitUntil(cache.put(e.request, fresh.clone()));
      return fresh;
    } catch {
      return (await cache.match(e.request)) || (e.request.mode === 'navigate' && await cache.match('./')) || Response.error();
    }
  })());
});
