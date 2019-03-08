// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {MrComment} from './mr-comment.js';
import {flush} from '@polymer/polymer/lib/utils/flush.js';
import {actionType} from '../../redux/redux-mixin.js';


let element;
let clock;

suite('mr-comment', () => {
  setup(() => {
    element = document.createElement('mr-comment');
    document.body.appendChild(element);
    element.comment = {
      canFlag: true,
      localId: 898395,
      canDelete: true,
      projectName: 'chromium',
      commenter: {
        displayName: 'user@example.com',
        userId: '12345',
      },
      content: 'foo',
      sequenceNum: 3,
      timestamp: 1549319989,
    };

    clock = sinon.useFakeTimers();
  });

  teardown(() => {
    document.body.removeChild(element);
    element.dispatchAction({type: actionType.RESET_STATE});

    clock.restore();
  });

  test('initializes', () => {
    assert.instanceOf(element, MrComment);
  });

  test('scrolls to comment', () => {
    flush();

    sinon.stub(element, 'scrollIntoView');

    element.focusId = 'c3';

    // Use a clock to advance time because of a timer hack on scrolling logic.
    clock.tick(2);

    assert.isTrue(element.scrollIntoView.calledOnce);
  });
});
