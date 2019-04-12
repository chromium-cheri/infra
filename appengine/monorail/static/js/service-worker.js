/* Copyright 2019 The Chromium Authors. All rights reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */

importScripts('https://storage.googleapis.com/workbox-cdn/releases/4.2.0/workbox-sw.js');

async function prpcKey({request}) {
  const body = await request.clone().text();
  return `${request.url}#${body}`;
}
const prpcStrategy = new workbox.strategies.CacheFirst({
  cacheName: 'prpc',
  plugins: [{cacheKeyWillBeUsed: prpcKey}],
});
workbox.routing.registerRoute(/^\/?prpc\/.*/, prpcStrategy, 'POST');
