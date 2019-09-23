// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import sinon from 'sinon';
import loadGapi from './gapi-loader.js';

describe.only('loadGapi', () => {
  let profileToReturn;
  beforeEach(() => {
    window.CS_env = {gapi_client_id: 'rutabaga'};
    // Pre-load gapi with a fake signin object to prevent loading the
    // real gapi.js.
    profileToReturn = {
      getEmail: () => 'rutabaga@rutabaga.com',
    };
    loadGapi({
      init: () => {},
      getUserProfileAsync: () => Promise.resolve({}),
    });
  });

  afterEach(() => {
    delete window.CS_env;
  });

  it('errors out if no client_id', () => {
    window.CS_env.gapi_client_id = undefined;
    assert.throws(() => loadGapi());
  });

  it('returns the same promise when called multiple times', () => {
    const callOne = loadGapi();
    const callTwo = loadGapi();

    assert.strictEqual(callOne, callTwo);
    assert.instanceOf(callOne, Promise);
  });

  it('returns nothing for non-allowed domains', () => {
    const profile = loadGapi();
    assert.equal(profile, null);
  });

  it('returns a profile for allowed domains', () => {
    profileToReturn = {
      getEmail: () => 'rutabaga@google.com',
    };
    const profile = loadGapi();
    assert.equal(profile, profileToReturn);
  });
});
