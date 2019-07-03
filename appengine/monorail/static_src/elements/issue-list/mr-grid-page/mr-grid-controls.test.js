// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import sinon from 'sinon';
import {assert} from 'chai';
import {MrGridControls} from './mr-grid-controls';

let element;

describe('mr-grid-controls', () => {
  beforeEach(() => {
    element = document.createElement('mr-grid-controls');
    document.body.appendChild(element);
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, MrGridControls);
  });

  it('selection creates url params', async () => {
    await element.updateComplete;
    const dropdownRows = element.shadowRoot.querySelectorAll('.rows')[0];
    const dropdownCols = element.shadowRoot.querySelectorAll('.cols')[0];
    const stub = sinon.stub(element, '_newUrlParams');
    const event = document.createEvent('Event');
    event.initEvent('change');
    const rowsSelection = dropdownRows.shadowRoot.querySelectorAll('select')[0];
    const colsSelection = dropdownCols.shadowRoot.querySelectorAll('select')[0];
    rowsSelection.value = 'Status';
    rowsSelection.dispatchEvent(event);
    sinon.assert.calledWith(stub, sinon.match('y=Status'));
    colsSelection.value = 'Blocking';
    colsSelection.dispatchEvent(event);
    sinon.assert.calledWith(stub, sinon.match('y=Status&x=Blocking'));
  });
});
