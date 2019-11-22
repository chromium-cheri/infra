// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import {prpcClient} from 'prpc-client-instance.js';
import {resetState, store} from 'reducers/base.js';
import sinon from 'sinon';

import {MrP} from './mr-p.js';

let element;

describe('mr-p', () => {
  beforeEach(() => {
    sinon.stub(prpcClient, 'call').returns(Promise.resolve({}));
    store.dispatch(resetState());
    element = document.createElement('mr-p');
    document.body.appendChild(element);
    element.formsToCheck = [];
  });

  afterEach(() => {
    document.body.removeChild(element);
    prpcClient.call.restore();
  });

  it('initializes', () => {
    assert.instanceOf(element, MrP);
  });

  it('_universalRouteHandler parses queryParams', () => {
    const ctx = {querystring: 'q=owner:me&colspec=Summary'};
    const next = sinon.stub();
    element._universalRouteHandler(ctx, next);

    assert.deepEqual(element.queryParams, {q: 'owner:me', colspec: 'Summary'});
  });

  it('_universalRouteHandler ignores case for queryParams keys', () => {
    const ctx = {querystring: 'Q=owner:me&ColSpeC=Summary&x=owner'};
    const next = sinon.stub();
    element._universalRouteHandler(ctx, next);

    assert.deepEqual(
        element.queryParams, {q: 'owner:me', colspec: 'Summary', x: 'owner'});
  });

  describe('_loadProject', () => {
    it('sets projectName based on ctx.params.project', async () => {
      element._loadProject({params: {project: 'chromium'}}, sinon.stub());
      assert.equal(element.projectName, 'chromium');
    });

    it('calls next', async () => {
      const next = sinon.stub();
      element._loadProject({params: {project: 'chromium'}}, next);
      sinon.assert.calledOnce(next);
    });
  });

  describe('_loadPage', () => {
    it('bases page on ctx.params.mode', async () => {
      await element._loadPage({
        query: {id: '234'},
        params: {project: 'chromium', mode: 'detail'},
      });
      assert.equal(element.page, 'detail');
    });

    it('sets page based on query.mode if params.mode is list', async () => {
      await element._loadPage({
        query: {id: '234', mode: 'detail'},
        params: {project: 'chromium', mode: 'list'},
      });
      assert.equal(element.page, 'detail');
    });

    it('defaults page to list', async () => {
      await element._loadPage({
        query: {id: '234', mode: 'detail'},
        params: {project: 'chromium', mode: 'list_new'},
      });
      assert.equal(element.page, 'list');
    });

    it('renders one page element at a time', async () => {
      await element._loadPage({
        query: {id: '234'},
        params: {project: 'chromium', mode: 'detail'},
      });
      await element.updateComplete;

      // Check that only one page element is rendering at a time.
      const main = element.shadowRoot.querySelector('main');
      assert.equal(main.children.length, 1);
    });

    it('renders issue page', async () => {
      element.projectName = 'chromium';
      element.queryParams = {id: '234'};
      await element._loadPage({
        params: {project: 'chromium', mode: 'detail'},
      });
      await element.updateComplete;

      const issuePage = element.shadowRoot.querySelector('mr-issue-page');
      assert.isDefined(issuePage, 'issue page is defined');
      assert.equal(issuePage.issueRef.projectName, 'chromium');
      assert.equal(issuePage.issueRef.localId, 234);
    });

    it('loads list page', async () => {
      element.projectName = 'chromium';
      await element._loadPage({
        params: {mode: 'list'},
        query: {},
      });
      await element.updateComplete;

      const listPage = element.shadowRoot.querySelector('mr-list-page');
      assert.isDefined(listPage, 'list page is defined');
      assert.equal(listPage.projectName, 'chromium');
    });

    it('_loadListPage loads grid page', async () => {
      element.projectName = 'chromium';
      element.queryParams = {mode: 'grid'};
      await element._loadPage({
        params: {mode: 'grid'},
      });
      await element.updateComplete;

      const gridPage = element.shadowRoot.querySelector('mr-grid-page');
      assert.isDefined(gridPage, 'grid page is defined');
      assert.equal(gridPage.projectName, 'chromium');
    });
  });
});
