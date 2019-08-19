// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * gapi-loader.js provides a method for loading gapi.js asynchronously.
 *
 * gapi.js docs:
 * https://developers.google.com/identity/sign-in/web/reference
 * (we load gapi.js via the chops-signin module)
 */

import * as signin from '@chopsui/chops-signin';

const GAPI_CLIENT_ID_DEV =
  '52759169022-6918fl1hd1qoul985cs1ohgedeb8c9a0.apps.googleusercontent.com';
const GAPI_CLIENT_ID_PROD =
  '679746765624-tqaakho939p2mc7eb65t4ecrj3gj08rt.apps.googleusercontent.com';

const GAPI_CLIENT_ID = (() => {
  if (location.hostname === 'localhost') {
    return GAPI_CLIENT_ID_DEV;
  } else if (location.hostname.includes('dev')) {
    // TODO(CL): see if there's a better way to see if we're in dev or staging
    return GAPI_CLIENT_ID_DEV;
  } else if (location.hostname.includes('staging')) {
    // TODO(CL): see if there's a better way to see if we're in dev or staging
    return GAPI_CLIENT_ID_DEV;
  } else {
    return GAPI_CLIENT_ID_PROD;
  }
})();

// loadGapi loads window.gapi and returns a logged in user object or null.
export default async function loadGapi() {
  // Prevent gapi.js from being loaded multiple times.
  if (window.__gapiLoadStarted) {
    return;
  }
  window.__gapiLoadStarted = true;

  signin.init(GAPI_CLIENT_ID);
  return await signin.getUserProfileAsync();
}
