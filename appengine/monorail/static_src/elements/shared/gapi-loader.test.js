// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import sinon from 'sinon';
import * as signin from '@chopsui/chops-signin';
import loadGapi from './gapi-loader.js';

describe('loadGapi', () => {
  beforeEach(() => {
    sinon.stub(signin, 'getUserProfileAsync');
  });

  it('only loads gapi once when called multiple times', () => {
    loadGapi();
    sinon.assert.calledOnce(signin.getUserProfileAsync);

    loadGapi();
    loadGapi();
    sinon.assert.calledOnce(signin.getUserProfileAsync);
  });
});
