// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {render} from '@testing-library/react';

import {DropDownMenu} from './DropDownMenu.tsx';

describe('IssueWizard', () => {
  it('renders', async () => {
    const {container} = render(<DropDownMenu />);
  });
});