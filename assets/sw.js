const CACHE_NAME = 'counter-mini-v3';

const APP_SHELL = [
  '/',
  '/assets/app.js',
  '/assets/about.html',
  '/assets/manifest.json',
  '/assets/icon.svg',
  '/assets/click.mp3',
  '/assets/reset.mp3',
];

self.addEventListener('install', (event) => {
  console.log('[sw] install', CACHE_NAME);
  event.waitUntil(
    (async () => {
      const cache = await caches.open(CACHE_NAME);
      try {
        await cache.addAll(APP_SHELL);
        console.log('[sw] precached', APP_SHELL.length, 'resources');
      } catch (err) {
        console.error('[sw] cache.addAll failed:', err);
        throw err;
      }
      await self.skipWaiting();
      console.log('[sw] skipWaiting done');
    })()
  );
});

self.addEventListener('activate', (event) => {
  console.log('[sw] activate', CACHE_NAME);
  event.waitUntil(
    (async () => {
      const keys = await caches.keys();
      await Promise.all(
        keys.filter((k) => k !== CACHE_NAME).map((k) => {
          console.log('[sw] deleting old cache:', k);
          return caches.delete(k);
        })
      );
      await self.clients.claim();
      console.log('[sw] claimed clients');
    })()
  );
});

self.addEventListener('fetch', (event) => {
  const req = event.request;
  if (req.method !== 'GET') {
    return;
  }
  event.respondWith(handleFetch(req));
});

async function handleFetch(req) {
  const isNavigation = req.mode === 'navigate';
  try {
    const cache = await caches.open(CACHE_NAME);
    const cached = await cache.match(req, { ignoreSearch: isNavigation });
    if (cached) {
      return cached;
    }
    try {
      const res = await fetch(req);
      if (res.ok) {
        const isSameOrigin = req.url.startsWith(self.location.origin);
        const isGoogleFonts = req.url.includes('fonts.googleapis.com') || req.url.includes('fonts.gstatic.com');
        if (isSameOrigin || isGoogleFonts) {
          cache.put(req, res.clone()).catch((err) => console.warn('[sw] cache.put failed:', err));
        }
      }
      return res;
    } catch (netErr) {
      console.warn('[sw] network failed for', req.url, '- serving fallback');
      if (isNavigation) {
        const shell = await cache.match('/');
        if (shell) {
          return shell;
        }
      }
      return new Response('Offline', { status: 503, statusText: 'Service Unavailable' });
    }
  } catch (fatalErr) {
    console.error('[sw] handleFetch fatal error:', fatalErr);
    return new Response('SW error', { status: 500, statusText: 'Service Worker Error' });
  }
}
