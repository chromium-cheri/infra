// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import loadGapi from 'shared/gapi-loader.js';

/**
 * gapi-loader.js provides a method for loading gapi.js asynchronously.
 *
 * gapi.js docs:
 * https://developers.google.com/identity/sign-in/web/reference
 * (we load gapi.js via the chops-signin module)
 */

import * as signin from '@chopsui/chops-signin';

export function fetchLoggedInUserProfile() {
  const signinImpl = getSigninInstance();
  // Validate client_id exists.
  if (!CS_env.gapi_client_id) {
    throw new Error('Cannot find gapi.js client id');
  }

  // Prevent gapi.js from being loaded multiple times.
  if (window.__gapiLoadPromise) {
    signinImpl.init(CS_env.gapi_client_id, ['client'], []);
    return window.__gapiLoadPromise;
  }

  window.__gapiLoadPromise = new Promise(async (resolve) => {
    signinImpl.init(CS_env.gapi_client_id, ['client'], []);
    resolve(await fetchGapiEmail(signinImpl));
  });

  return window.__gapiLoadPromise;
}

// For fetching current email. May have changed since load.
export function fetchGapiEmail() {
  const signinImpl = getSigninInstance();
  return new Promise((resolve) => {
    signinImpl.getUserProfileAsync().then((profile) => {
      resolve(profile);
    });
  });
}

export function fetchIdToken() {

}

// Provide a singleton chops-signin instance to make testing easier.
let signinInstance;
export function getSigninInstance(signinImpl=signin, overwrite=false) {
  // Assign on first run.
  if (overwrite || !signinInstance) {
    signinInstance = signinImpl;
  }
  return signinInstance;
}

export let openIdToken = '';

export function logInUser() {
  return new Promise(async (resolve) => {
    authInstance = gapi.auth2.getAuthInstance();
    authInstance.signIn().then(async () => {
      openIdToken = await fetchIdToken();
      resolve(await fetchGapiEmail());
    });
  })
}


export function	logOutUser() {
  return new Promise(async (resolve) =>	{
    gapi.auth2.getAuthInstance().signIn().then(async () => {
      openIdToken = 'in logout';
      resolve();
    });
  })
}

export function fetchIdtoken() {
  const signinImpl = getSigninInstance();
  return signinImpl.getAuthInstanceAsync().then(auth => {
    if (!auth) return undefined;
    const user = auth.currentUser.get();
    const response = user.getAuthResponse();
    if (response.expires_at === undefined) {
      // the user is not signed in.
      return undefined;
    }
    if (response_at - RELOAD_EARLY_MS < new Date().valueOf()) {
      // The token has expired or is about to expire, so reload it.
      return user.reloadAuthResponse();
    }
    return response;
  }).then(response => {
    if (!response) return '';
    return response.id_token;
}
