// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {assert} from 'chai';
import sinon from 'sinon';
import * as hotlist from './hotlist.js';
import * as ex from 'shared/test/constants-hotlist.js';
import {prpcClient} from 'prpc-client-instance.js';

let dispatch;

describe('hotlist', () => {
  describe('reducers', () => {
    it('root reducer initial state', () => {
      const actual = hotlist.reducer(undefined, {type: null});
      const expected = {
        hotlists: {},
        hotlistItems: {},
        hotlistRef: null,
        requests: {
          fetch: {
            error: null,
            requesting: false,
          },
        },
      };
      assert.deepEqual(actual, expected);
    });

    it('hotlists updates on FETCH_SUCCESS', () => {
      const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
      const actual = hotlist.hotlistsReducer({}, action);
      assert.deepEqual(actual, ex.HOTLISTS);
    });

    it('hotlistItems updates on FETCH_ITEMS_SUCCESS', () => {
      const action = {
        type: hotlist.FETCH_ITEMS_SUCCESS,
        hotlistRef: ex.HOTLIST_REF,
        items: [ex.HOTLIST_ITEM],
      };
      const actual = hotlist.hotlistItemsReducer({}, action);
      assert.deepEqual(actual, ex.HOTLIST_ITEMS);
    });

    describe('hotlistRef', () => {
      it('updates on SELECT', () => {
        const action = {type: hotlist.SELECT, hotlistRef: ex.HOTLIST_REF};
        const actual = hotlist.hotlistRefReducer(null, action);
        assert.deepEqual(actual, ex.HOTLIST_REF);
      });

      it('updates on FETCH_SUCCESS', () => {
        const state = {owner: {userId: 12345678}, name: 'Hotlist-Name'};
        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        const actual = hotlist.hotlistRefReducer(state, action);
        assert.deepEqual(actual, ex.HOTLIST_REF);
      });

      it('doesn\'t update on FETCH_SUCCESS if different hotlist name', () => {
        const state = {owner: {userId: 12345678}, name: 'Another-Hotlist-Name'};
        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        assert.deepEqual(hotlist.hotlistRefReducer(state, action), state);
      });

      it('doesn\'t update on FETCH_SUCCESS if different hotlist owner', () => {
        const state = {owner: {userId: 87654321}, name: 'Hotlist-Name'};
        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        assert.deepEqual(hotlist.hotlistRefReducer(state, action), state);
      });

      it('doesn\'t update on FETCH_SUCCESS if refs are exactly equal', () => {
        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        const actual = hotlist.hotlistRefReducer(ex.HOTLIST_REF, action);
        assert.deepEqual(actual, ex.HOTLIST_REF);
      });

      it('doesn\'t update on FETCH_SUCCESS if null', () => {
        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        assert.deepEqual(hotlist.hotlistRefReducer(null, action), null);
      });
    });
  });

  describe('selectors', () => {
    it('hotlists', () => {
      const state = {hotlist: {hotlists: ex.HOTLISTS}};
      assert.deepEqual(hotlist.hotlists(state), ex.HOTLISTS);
    });

    it('hotlistItems', () => {
      const state = {hotlist: {hotlistItems: ex.HOTLIST_ITEMS}};
      assert.deepEqual(hotlist.hotlistItems(state), ex.HOTLIST_ITEMS);
    });

    it('hotlistRef', () => {
      const state = {hotlist: {hotlistRef: ex.HOTLIST_REF}};
      assert.deepEqual(hotlist.hotlistRef(state), ex.HOTLIST_REF);
    });

    describe('viewedHotlist', () => {
      it('normal case', () => {
        const state = {hotlist: {
          hotlists: ex.HOTLISTS,
          hotlistRef: ex.HOTLIST_REF,
        }};
        assert.deepEqual(hotlist.viewedHotlist(state), ex.HOTLIST);
      });

      it('no hotlistRef', () => {
        const state = {hotlist: {hotlists: ex.HOTLISTS, hotlistRef: null}};
        assert.deepEqual(hotlist.viewedHotlist(state), null);
      });

      it('hotlist not found', () => {
        const state = {hotlist: {hotlists: {}, hotlistRef: ex.HOTLIST_REF}};
        assert.deepEqual(hotlist.viewedHotlist(state), null);
      });
    });

    describe('viewedHotlistItems', () => {
      it('normal case', () => {
        const state = {hotlist: {
          hotlistItems: ex.HOTLIST_ITEMS,
          hotlistRef: ex.HOTLIST_REF,
        }};
        const actual = hotlist.viewedHotlistItems(state);
        assert.deepEqual(actual, [ex.HOTLIST_ITEM]);
      });

      it('no hotlistRef', () => {
        const state = {hotlist: {
          hotlistItems: ex.HOTLIST_ITEMS,
          hotlistRef: null,
        }};
        assert.deepEqual(hotlist.viewedHotlistItems(state), []);
      });

      it('hotlist not found', () => {
        const state = {hotlist: {
          hotlistItems: {},
          hotlistRef: ex.HOTLIST_REF,
        }};
        assert.deepEqual(hotlist.viewedHotlistItems(state), []);
      });
    });
  });

  describe('action creators', () => {
    beforeEach(() => {
      sinon.stub(prpcClient, 'call');
      dispatch = sinon.stub();
    });

    afterEach(() => {
      prpcClient.call.restore();
    });

    it('select', () => {
      hotlist.select(ex.HOTLIST_REF)(dispatch);
      const action = {type: hotlist.SELECT, hotlistRef: ex.HOTLIST_REF};
      sinon.assert.calledWith(dispatch, action);
    });

    describe('fetch', () => {
      it('success', async () => {
        prpcClient.call.returns(Promise.resolve({hotlist: ex.HOTLIST}));

        await hotlist.fetch(ex.HOTLIST_REF)(dispatch);

        sinon.assert.calledWith(dispatch, {type: hotlist.FETCH_START});

        const args = {hotlistRef: ex.HOTLIST_REF};
        sinon.assert.calledWith(
            prpcClient.call, 'monorail.Features', 'GetHotlist', args);

        const action = {type: hotlist.FETCH_SUCCESS, hotlist: ex.HOTLIST};
        sinon.assert.calledWith(dispatch, action);
      });

      it('failure', async () => {
        prpcClient.call.throws();

        await hotlist.fetch(ex.HOTLIST_REF)(dispatch);

        const action = {type: hotlist.FETCH_FAILURE, error: sinon.match.any};
        sinon.assert.calledWith(dispatch, action);
      });
    });

    describe('fetchItems', () => {
      it('success', async () => {
        prpcClient.call.returns(Promise.resolve({items: [ex.HOTLIST_ITEM]}));

        await hotlist.fetchItems(ex.HOTLIST_REF)(dispatch);

        sinon.assert.calledWith(dispatch, {type: hotlist.FETCH_ITEMS_START});

        const args = {hotlistRef: ex.HOTLIST_REF};
        sinon.assert.calledWith(
            prpcClient.call, 'monorail.Features', 'ListHotlistItems', args);

        const action = {
          type: hotlist.FETCH_ITEMS_SUCCESS,
          hotlistRef: ex.HOTLIST_REF,
          items: [ex.HOTLIST_ITEM],
        };
        sinon.assert.calledWith(dispatch, action);
      });

      it('failure', async () => {
        prpcClient.call.throws();

        await hotlist.fetchItems(ex.HOTLIST_REF)(dispatch);

        const action = {
          type: hotlist.FETCH_ITEMS_FAILURE,
          error: sinon.match.any,
        };
        sinon.assert.calledWith(dispatch, action);
      });
    });
  });
});
