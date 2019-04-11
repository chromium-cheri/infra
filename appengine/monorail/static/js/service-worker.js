importScripts('https://storage.googleapis.com/workbox-cdn/releases/4.2.0/workbox-sw.js');

workbox.routing.registerRoute(
  /\/prpc\/.*/,
  new workbox.strategies.CacheFirst({
    cacheName: 'prpc',
    // TODO include request payload in cache key
  }));
