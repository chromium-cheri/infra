// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import ReactDOM from 'react-dom';

export function IssueWizard() {
  return (
    <p>Welcome to the new issue wizard</p>
  );
}

export function renderWizard(mount: HTMLElement) {
  console.log(mount);
  ReactDOM.render(<IssueWizard />, mount);
}
