// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import sinon from 'sinon';
import {flush} from '@polymer/polymer/lib/utils/flush.js';
import {ChopsChip} from './chops-chip.js';

let element;

suite('chops-chip', () => {
  setup(() => {
    element = document.createElement('chops-chip');
    document.body.appendChild(element);
  });

  teardown(() => {
    document.body.removeChild(element);
  });

  test('initializes', () => {
    assert.instanceOf(element, ChopsChip);
  });

  test('icon is visible when defined', () => {
    assert.isNull(element.shadowRoot.querySelector('button'));

    element.icon = 'close';

    flush();

    assert.isNotNull(element.shadowRoot.querySelector('button'));
  });

  test('clicking icon fires event', () => {
    const onClickStub = sinon.stub();

    element.icon = 'close';

    flush();

    element.addEventListener('click-icon', onClickStub);

    assert.isFalse(onClickStub.calledOnce);

    const icon = element.shadowRoot.querySelector('button');
    icon.click();

    assert.isTrue(onClickStub.calledOnce);
  });
});
