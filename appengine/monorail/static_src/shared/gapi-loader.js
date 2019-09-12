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

const BUGANIZER_SCOPE = 'https://www.googleapis.com/auth/buganizer';

// loadGapi loads window.gapi and returns a logged in user object or null.
export default function loadGapi() {
  // Validate client_id exists.
  if (!CS_env.gapi_client_id) {
    throw new Error('Cannot find gapi.js client id');
  }

  // Prevent gapi.js from being loaded multiple times.
  if (window.__gapiLoadPromise) {
    return window.__gapiLoadPromise;
  }
  window.__gapiLoadPromise = new Promise(async function(resolve, reject) {
    console.log('loadGapi() inner: starting out dude')
    signin.init(CS_env.gapi_client_id, ['client'], [BUGANIZER_SCOPE]);
    console.log('loadGapi() inner: signin.init returned')
    const prof = await signin.getUserProfileAsync();
    console.log('loadGapi() inner: got profile', prof)
    if (prof) {
      resolve(prof);
    } else {
      reject(prof);
    }
  });
  return window.__gapiLoadPromise;

  /*
  // DEBUGGGING: Return early if already auth'd?
  const userProfile = await signin.getUserProfileAsync()
  if (userProfile) {
    console.log('loadGapi(): isSignedIn, returning profile')
    return userProfile;
  }
  console.log('loadGapi(): no userProfile?')
  */


  // TODO: IN THE MIDDLE OF trying to figure out why gapi.client.load doesn't
  // return...
  //gapi.auth.authorize({client_id: CLIENT_ID, scope: SCOPES, immediate: false},
    //handleAuthResult);

  // TODO(CL): Also pass b/ scopes? And extra libraries?

  // return await signin.getUserProfileAsync();
  //return prof
}
