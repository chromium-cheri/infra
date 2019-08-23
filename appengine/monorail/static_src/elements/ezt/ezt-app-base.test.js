// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {EztAppBase} from './ezt-app-base.js';


let element;

describe('ezt-app-base', () => {
  beforeEach(() => {
    element = document.createElement('ezt-app-base');
    document.body.appendChild(element);
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, EztAppBase);
  });
});
