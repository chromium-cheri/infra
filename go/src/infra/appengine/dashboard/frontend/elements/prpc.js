// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@chopsui/prpc-client/prpc-client.js';

export default class PrpcClient {
  constructor() {
    this.prpcClient = new window.chops.rpc.PrpcClient ({
      insecure: Boolean(location.hostname === 'localhost'),
      fetchImpl: (url, options) => {
        options.credentials = 'same-origin';
        return fetch(url, options);
      },
    });
  }

  call(service, method, message) {
    const headers = {};
    return this.prpcClient.call(service, method, message, headers);
  }
}
