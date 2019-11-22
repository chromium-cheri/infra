// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {MrU} from './mr-u.js';

let element;

describe('mr-u', () => {
  beforeEach(() => {
    element = document.createElement('mr-u');
    document.body.appendChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, MrU);
  });
});
