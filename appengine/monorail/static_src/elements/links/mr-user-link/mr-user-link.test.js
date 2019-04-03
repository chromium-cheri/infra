// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert, expect} from 'chai';
import {MrUserLink} from './mr-user-link.js';
import {flush} from '@polymer/polymer/lib/utils/flush.js';


let element;

suite('mr-user-link', () => {
  setup(() => {
    element = document.createElement('mr-user-link');
    element.mapStateToProps = () => {};
    document.body.appendChild(element);
  });

  teardown(() => {
    document.body.removeChild(element);
  });

  test('initializes', () => {
    assert.instanceOf(element, MrUserLink);
  });


  test('no link when no userId', () => {
    flush();

    expect(element.shadowRoot.querySelector('#availability')).be.hidden;
    expect(element.shadowRoot.querySelector('#userLink')).be.hidden;
  });

  test('link when userId', () => {
    element.userRef = {userId: '1234', displayName: 'test@example.com'};
    flush();

    const userLink = element.shadowRoot.querySelector('#userLink');
    expect(element.shadowRoot.querySelector('#availability')).be.hidden;
    expect(userLink).be.visible;
    assert.equal(userLink.textContent.trim(), 'test@example.com');
    assert.isTrue(userLink.href.endsWith('/u/1234'));
  });

  test('show availability', () => {
    element.userRef = {userId: '1234', displayName: 'test@example.com'};
    element.referencedUsers = new Map(
      [['test@example.com', {availability: 'foo'}]]);
    element.showAvailability = true;
    flush();

    const availability = element.shadowRoot.querySelector('#availability');
    expect(element.shadowRoot.querySelector('#userLink')).be.visible;
    expect(availability).be.visible;
    assert.equal(availability.title, 'foo');
  });

  test('dont show availability', () => {
    element.userRef = {userId: '1234', displayName: 'test@example.com'};
    element.referencedUsers = new Map(
      [['test@example.com', {availability: 'foo'}]]);
    flush();

    expect(element.shadowRoot.querySelector('#availability')).be.visible;
    expect(element.shadowRoot.querySelector('#userLink')).be.hidden;
  });
});
