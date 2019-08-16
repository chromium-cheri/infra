// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * gapi-loader.js provides a method for loading gapi.js asynchronously.
 */

import * as signin from '@chopsui/chops-signin';

// TODO(CL): Replace with prod client ID
const GAPI_CLIENT_ID =
  '52759169022-6918fl1hd1qoul985cs1ohgedeb8c9a0.apps.googleusercontent.com';

// loadGapi loads window.gapi and returns a logged in user object or null.
export default async function loadGapi() {
  // Prevent gapi.js from being loaded multiple times.
  if (window.__gapiLoadStarted) {
    return;
  }
  window.__gapiLoadStarted = true;

  console.log('loading gapi') // TODO(CL): Remove
  signin.init(GAPI_CLIENT_ID);
  return await signin.getUserProfileAsync();
}
