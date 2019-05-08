// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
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
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog before prefs load', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = false;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog if already dismissed', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedPrivacyDialog = true;
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees no privacy dialog if dismissal pref set', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedPrivacyDialog = true;
    element.prefs = new Map([['privacy_click_through', 'true']]);
    assert.isFalse(element._showPrivacyDialog);
  });

  test('signed in user sees privacy dialog if dismissal pref missing', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedPrivacyDialog = false;
    element.prefs = new Map();
    assert.isTrue(element._showPrivacyDialog);
  });

  test('anon does not see corp mode dialog', () => {
    assert.isFalse(element._showCorpModeDialog);
  });

  test('signed in user sees no corp mode dialog before prefs load', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = false;
    assert.isFalse(element._showCorpModeDialog);
  });

  test('signed in user sees no corp mode dialog if already dismissed', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedCorpModeDialog = true;
    assert.isFalse(element._showCorpModeDialog);
  });

  test('signed in user sees no corp mode dialog if dismissal pref set', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedCorpModeDialog = false;
    element.prefs = new Map([['corp_mode_click_through', 'true']]);
    assert.isFalse(element._showCorpModeDialog);
  });

  test('non-corp user sees no corp mode dialog', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedCorpModeDialog = false;
    element.prefs = new Map();
    assert.isFalse(element._showCorpModeDialog);
  });

  test('signed in corp user sees corp mode dialog if dismissal pref missing', () => {
    element.userDisplayName = 'user@example.com';
    element.prefsLoaded = true;
    element.dismissedCorpModeDialog = false;
    element.prefs = new Map([['public_issue_notice', 'true']]);
    assert.isTrue(element._showCorpModeDialog);
  });
});
