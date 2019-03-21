// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {MrBlockerTable} from './mr-blocker-table.js';


let element;

suite('mr-blocker-table', () => {
  setup(() => {
    element = document.createElement('mr-blocker-table');
    document.body.appendChild(element);
  });

  teardown(() => {
    document.body.removeChild(element);
  });

  test('initializes', () => {
    assert.instanceOf(element, MrBlockerTable);
  });
});
