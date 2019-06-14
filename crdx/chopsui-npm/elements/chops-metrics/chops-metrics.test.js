// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {register, mark, measure} from './chops-metrics.js';

suite('chops-metrics');

test('handler', async () => {
  mark('testStart');
  mark('testEnd');
  register({
    mark: {
      testStart(mark) {
      },
      testEnd(mark) {
      },
    }
  });
});
