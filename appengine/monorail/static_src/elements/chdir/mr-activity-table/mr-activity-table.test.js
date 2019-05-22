// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {MrActivityTable} from './mr-activity-table.js';


let element;

describe('mr-activity-table', () => {
  beforeEach(() => {
    element = document.createElement('mr-activity-table');
    document.body.appendChild(element);
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, MrActivityTable);
  });
});
