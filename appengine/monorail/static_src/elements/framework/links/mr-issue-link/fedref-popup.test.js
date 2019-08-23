// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import './fedref-popup.js';

let element;

// TODO(CL): update these when design is locked down

describe.only('fedref-popup', () => { // DEBUGGING OMG OMG
  beforeEach(async () => {
    element = document.createElement('fedref-popup');
    document.body.appendChild(element);

    await element.updateComplete;
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  describe('the popup', () => {
    it('starts out closed', () => {
      assert.isNull(element.shadowRoot.querySelector('.popup'));
    });

    it('opens when clicked', async () => {
      element.shadowRoot.querySelector('.info-icon').click();
      await element.updateComplete;

      assert.isNotNull(element.shadowRoot.querySelector('.popup'));
    });

    it('closes when (x) is clicked', async () => {
      element.shadowRoot.querySelector('.info-icon').click();
      await element.updateComplete;

      assert.isNotNull(element.shadowRoot.querySelector('.popup'));

      element.shadowRoot.querySelector('.close-icon').click();
      await element.updateComplete;

      assert.isNull(element.shadowRoot.querySelector('.popup'));
    });
  });
});
