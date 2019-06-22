// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export const TYPES = {
  RESULT: 'RESULT',
  ERROR: 'ERROR',
  DONE: 'DONE',
};

export class ResultChannelSender {
  constructor(name) {
    this.channel_ = new BroadcastChannel(name);
  }

  async send(asyncIterator) {
    try {
      for await (const payload of asyncIterator) {
        this.channel_.postMessage({type: TYPES.RESULT, payload});
      }
    } catch (err) {
      this.channel_.postMessage({type: TYPES.ERROR, payload: err.message});
    }
    this.channel_.postMessage({type: TYPES.DONE});
    this.channel_.close();
  }
}
