// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
import {assert} from 'chai';
import {MrGridTile} from './mr-grid-tile';

let element;

describe('mr-grid-tile', () => {
  beforeEach(() => {
    element = document.createElement('mr-grid-tile');
    document.body.appendChild(element);
  });

  afterEach(() => {
    document.body.removeChild(element);
  });

  it('initializes', () => {
    assert.instanceOf(element, MrGridTile);
  });

  it('check display of issue properties', async () => {
    await element.updateComplete;

    const summary = 'Testing summary of an issue.';
    let testIssue = {
      projectName: 'Monorail',
      localId: '2345',
      statusRef: {status: 'Accepted'},
      summary: summary,
    };
    element.issue = testIssue;
    await element.updateComplete;
    const tileLink = element.shadowRoot.querySelector('a').getAttribute('href');
    const tileSummary =
      element.shadowRoot.querySelector('.summary').textContent;

    assert.equal(tileLink, `/p/Monorail/issues/detail?id=2345`);
    assert.equal(tileSummary.trim(), summary);

    testIssue = {
      projectName: 'Monorail',
      localId: '456',
      summary: summary,
    };
    element.issue = testIssue;
    await element.updateComplete;
    const tileStatus =
      element.shadowRoot.querySelector('.status').textContent;
    const tileId =
      element.shadowRoot.querySelector('.ids').textContent;

    assert.equal(tileStatus, '');
    assert.equal(tileId.trim(), '456');
  });
});
