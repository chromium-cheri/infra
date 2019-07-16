// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * A utility for loading gapi.js.
 */

const GLOBAL_GAPI_HANDLER = '__handleGapiLoad';
const GLOBAL_GAPI_PROMISE = '__gapiLoadPromise';

// loadGapiClient returns a gapi.js client. If the script hasn't been included
// on the page yet, it inserts the script into the document.
export default function loadGapiClient() {
  if (window.gapi) {
    return Promise.resolve(window.gapi);
  } else if (window[GLOBAL_GAPI_PROMISE]) {
    // If a load request is already running, wait for it to finsh and
    // forward its resolution to the current request.
    return window[GLOBAL_GAPI_PROMISE];
  }

  window[GLOBAL_GAPI_PROMISE] = new Promise((resolve) => {
    // Set the gapi.js global script load callback to resolve this promise.
    window[GLOBAL_GAPI_HANDLER] = resolve;

    // TODO(jeffcarp): Attempt API auth here when ready.
  });
  _insertGapiScript();
  return window[GLOBAL_GAPI_PROMISE];
}

function _insertGapiScript() {
  // Insert the gapi.js script into the DOM. It can only be loaded via
  // script tag.
  const script = document.createElement('script');
  script.src = 'https://apis.google.com/js/client.js?onload=';
  script.src += GLOBAL_GAPI_HANDLER;
  script.type = 'text/javascript';
  script.nonce = document.querySelector('script').nonce;
  document.body.appendChild(script);
}
