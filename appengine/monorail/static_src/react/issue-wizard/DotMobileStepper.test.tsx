// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {render} from '@testing-library/react';
import {assert} from 'chai';

import DotMobileStepper from './DotMobileStepper.tsx';

describe('DotMobileStepper', () => {
  it('renders', async () => {
    const {container} = render(<DotMobileStepper />);

    // this is checking the buttons for the stepper rendered
    const count = document.querySelectorAll('button').length;
    assert.equal(count, 2)
  });
});