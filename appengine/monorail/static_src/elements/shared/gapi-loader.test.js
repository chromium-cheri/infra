// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import sinon from 'sinon';
import {assert} from 'chai';
import loadGapiClient from './gapi-loader';

describe('loadGapiClient', () => {
  beforeEach(() => {
    for (const key of ['gapi', '__handleGapiLoad', '__gapiLoadPromise']) {
      window[key] = undefined;
    }
    sinon.stub(document.body, 'appendChild');
  });

  afterEach(() => {
    document.body.appendChild.restore();
  });

  it('Returns a promise', () => {
    assert.instanceOf(loadGapiClient(), Promise);
  });

  it('Only loads script once even after multiple invocations', () => {
    loadGapiClient();
    loadGapiClient();
    loadGapiClient();

    sinon.assert.calledOnce(document.body.appendChild);
  });

  it('Returns a resolved promise if gapi already exists.', async () => {
    window.gapi = 'rutabaga';
    const actual = await loadGapiClient();
    assert.equal(actual, 'rutabaga');
  });

  it('Chains promises if a load request is already in air.', async () => {
    // Send 1st request to start loading and create the global promise.
    loadGapiClient();

    window.gapi = 'rutabaga';
    setTimeout(window.__handleGapiLoad, 10);

    // 2nd request should resolve when 1st returns.
    const actual = await loadGapiClient();

    assert.equal(actual, 'rutabaga');
  });
});
