importScripts('https://storage.googleapis.com/workbox-cdn/releases/4.2.0/workbox-sw.js');

async function prpcKey({request}) {
  const body = await request.clone().text();
  return `${request.url}#${body}`;
}
const prpcStrategy = new workbox.strategies.CacheFirst({
  cacheName: 'prpc',
  plugins: [{cacheKeyWillBeUsed: prpcKey}],
});
workbox.routing.registerRoute(/.*prpc\/.*/, prpcStrategy, 'POST');
