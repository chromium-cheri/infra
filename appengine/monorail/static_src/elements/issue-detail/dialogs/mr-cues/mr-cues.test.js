// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import sinon from 'sinon';
import {MrCues} from './mr-cues.js';
import page from 'page';

let element;

suite('mr-cues', () => {
  setup(() => {
    element = document.createElement('mr-cues');
    document.body.appendChild(element);

    sinon.stub(page, 'call');
  });

  teardown(() => {
    document.body.removeChild(element);

    page.call.restore();
  });

  test('initializes', () => {
    assert.instanceOf(element, MrCues);
  });

  test('stateChanged', () => {
    const state = {user: {currentUser:
      {prefs: new Map(), prefsLoaded: false}}};
    element.stateChanged(state);
    assert.deepEqual(element.prefs, new Map());
    assert.isFalse(element.prefsLoaded);
  });

  test('anon does not see privacy dialog', () => {
    element.userDisplayName = '';
    element.prefs = new Map();
    element.prefsLoaded = true;
    element.dismissedDialog = false;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog before prefs load', () => {
    element.userDisplayName = 'user@example.com';
    element.prefs = new Map();
    element.prefsLoaded = false;
    element.dismissedDialog = false;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog if already dismissed', () => {
    element.userDisplayName = 'user@example.com';
    element.prefs = new Map();
    element.prefsLoaded = true;
    element.dismissedDialog = true;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog if dismissal pref set', () => {
    element.userDisplayName = 'user@example.com';
    element.prefs = new Map([['privacy_click_through', 'true']]);
    element.prefsLoaded = true;
    element.dismissedDialog = false;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees privacy dialog if dismissal pref missing', () => {
    element.userDisplayName = 'user@example.com';
    element.prefs = new Map();
    element.prefsLoaded = true;
    element.dismissedDialog = false;
    assert.isTrue(element._showPrivacyDialog);
  });

  test('show or close privacy dialog', async () => {
    await element.updateComplete;
    const getterStub = sinon.stub(element, '_showPrivacyDialog');
    const dialog = element.shadowRoot.querySelector('chops-dialog');

    getterStub.get(() => true);
    element.requestUpdate();
    await element.updateComplete;

    assert.isTrue(dialog.opened);

    getterStub.get(() => false);
    element.requestUpdate();
    await element.updateComplete;

    assert.isFalse(dialog.opened);

    getterStub.restore();
  });
});
