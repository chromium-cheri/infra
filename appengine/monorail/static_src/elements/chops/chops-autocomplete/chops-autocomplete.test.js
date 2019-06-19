// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {ChopsAutocomplete} from './chops-autocomplete.js';

let element;

describe('chops-autocomplete', () => {
  beforeEach(() => {
    element = document.createElement('chops-autocomplete');
    document.body.appendChild(element);
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, ChopsAutocomplete);
  });
});
