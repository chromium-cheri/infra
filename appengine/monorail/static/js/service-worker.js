/* Copyright 2019 The Chromium Authors. All rights reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */

importScripts('https://storage.googleapis.com/workbox-cdn/releases/4.2.0/workbox-sw.js');

async function prpcKey({request}) {
  // CacheFirst calls cacheWrapper.match (which calls this function) then
  // fetch(request) (which dirties request.body so that request.clone() would
  // fail) then cacheWrapper.put (which calls this function again).
  // This function can only call request.clone() to get the post body before
  // fetch(). Store the key on the request object so that we don't need to get
  // the post body when called via cacheWrapper.put.

  if (request._prpcKey) return request._prpcKey;

  const authorization = request.headers.has('Cookie') ?
    'PRIVATE' : 'PUBLIC';
  const body = await request.clone().json();
  const key = [
    authorization, request.url, JSON.stringify(body),
  ].join('|').replace(/[{}:#"']/g, '|');
  request._prpcKey = key;
  console.log(key);
  return key;
}

const prpcRegExp = /https:\/\/[_\-a-zA-Z0-9.]+\/prpc\/.*/;
const prpcStrategy = new workbox.strategies.CacheFirst({
  cacheName: 'prpc',
  plugins: [
    {cacheKeyWillBeUsed: prpcKey},
    new workbox.expiration.Plugin({
      maxAgeSeconds: 24 * 60 * 60,
    }),
  ],
});

workbox.routing.registerRoute(prpcRegExp, prpcStrategy, 'POST');
