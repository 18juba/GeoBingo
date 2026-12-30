const CACHE_NAME = 'geobingo-static-v2'
const CACHEABLE_PREFIXES = ['/images/board/', '/fonts/', '/images/pwa-']
const CACHEABLE_PATHS = new Set(['/manifest.webmanifest', '/images/globo.png', '/images/group-6.svg'])

self.addEventListener('install', event => {
  event.waitUntil(
    caches.open(CACHE_NAME).then(cache =>
      cache.addAll([
        '/manifest.webmanifest',
        '/fonts/Jersey15-latin.woff2',
        '/images/pwa-192.png',
        '/images/globo.png',
        '/images/group-6.svg',
      ]).catch(() => {}),
    ),
  )
  self.skipWaiting()
})

self.addEventListener('activate', event => {
  event.waitUntil(
    caches.keys().then(keys =>
      Promise.all(keys.filter(key => key !== CACHE_NAME).map(key => caches.delete(key))),
    ).then(() => self.clients.claim()),
  )
})

const REMINDER_TEXTS = {
  pt: 'A cartela de hoje está esperando por você.',
  en: 'Today’s board is waiting for you.',
  es: 'El cartón de hoy te está esperando.',
}

self.addEventListener('push', event => {
  const language = self.navigator.language.slice(0, 2)
  event.waitUntil(self.registration.showNotification('GeoBingo', {
    body: REMINDER_TEXTS[language] || REMINDER_TEXTS.en,
    icon: '/images/pwa-192.png',
    tag: 'daily-board',
  }))
})

self.addEventListener('notificationclick', event => {
  event.notification.close()
  event.waitUntil(
    self.clients.matchAll({ type: 'window' }).then(windows =>
      windows.length > 0 ? windows[0].focus() : self.clients.openWindow('/'),
    ),
  )
})

self.addEventListener('fetch', event => {
  const request = event.request
  if (request.method !== 'GET') return
  const url = new URL(request.url)
  if (url.origin !== self.location.origin) return
  // Never cache dynamic API or session endpoints.
  if (url.pathname.startsWith('/api/')) return

  if (CACHEABLE_PATHS.has(url.pathname) || CACHEABLE_PREFIXES.some(prefix => url.pathname.startsWith(prefix))) {
    event.respondWith(
      caches.match(request).then(cached => {
        if (cached) return cached
        return fetch(request).then(response => {
          if (response.ok) {
            const clone = response.clone()
            void caches.open(CACHE_NAME).then(cache => cache.put(request, clone))
          }
          return response
        })
      }),
    )
  }
})
