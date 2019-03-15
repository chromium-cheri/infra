// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {combineReducers} from 'redux';
import {createReducer, createRequestReducer} from './redux-helpers.js';

// Actions
const FETCH_START = 'user/FETCH_START';
const FETCH_SUCCESS = 'user/FETCH_SUCCESS';
const FETCH_FAILURE = 'user/FETCH_FAILURE';

const FETCH_HOTLISTS_START = 'user/FETCH_HOTLISTS_START';
const FETCH_HOTLISTS_SUCCESS = 'user/FETCH_HOTLISTS_SUCCESS';
const FETCH_HOTLISTS_FAILURE = 'user/FETCH_HOTLISTS_FAILURE';

const FETCH_PREFS_START = 'user/FETCH_PREFS_START';
const FETCH_PREFS_SUCCESS = 'user/FETCH_PREFS_SUCCESS';
const FETCH_PREFS_FAILURE = 'user/FETCH_PREFS_FAILURE';

// Reducers
const userReducer = createReducer(null, {
  [FETCH_SUCCESS]: (_user, action) => {
    return {...action.user, groups: action.groups || []};
  },
  [FETCH_HOTLISTS_SUCCESS]: (user, action) => {
    return {...user, hotlists: action.hotlists};
  },
  [FETCH_PREFS_SUCCESS]: (user, action) => {
    return {...user, prefs: action.prefs};
  },
});

const requestsReducer = combineReducers({
  // Request for getting backend metadata related to a user, such as
  // which groups they belong to and whether they're a site admin.
  fetchUser: createRequestReducer(FETCH_START, FETCH_SUCCESS, FETCH_FAILURE),
  // Request for getting a user's hotlists.
  fetchUserHotlists: createRequestReducer(
    FETCH_HOTLISTS_START, FETCH_HOTLISTS_SUCCESS, FETCH_HOTLISTS_FAILURE),
  // Request for getting a user's prefs.
  fetchUserPrefs: createRequestReducer(
    FETCH_PREFS_START, FETCH_PREFS_SUCCESS, FETCH_PREFS_FAILURE),
});

export const reducer = combineReducers({
  currentUser: userReducer,
  requests: requestsReducer,
});

// Selectors
export const currentUser = (state) => state.user.currentUser;

// Action Creators
export const fetch = (displayName) => async (dispatch) => {
  dispatch({type: actionType.FETCH_START});

  const message = {
    userRef: {displayName},
  };

  try {
    const resp = await Promise.all([
      window.prpcClient.call(
        'monorail.Users', 'GetUser', message),
      window.prpcClient.call(
        'monorail.Users', 'GetMemberships', message),
    ]);

    dispatch({
      type: actionType.FETCH_SUCCESS,
      user: resp[0],
      groups: resp[1].groupRefs,
    });
    dispatch(fetchHotlists(displayName));
    dispatch(fetchPrefs());
  } catch (error) {
    dispatch({
      type: actionType.FETCH_FAILURE,
      error,
    });
  };
};

export const fetchHotlists = (displayName) => async (dispatch) => {
  dispatch({type: actionType.FETCH_HOTLISTS_START});

  try {
    const resp = await window.prpcClient.call(
      'monorail.Features', 'ListHotlistsByUser', {user: {displayName}});

    const hotlists = (resp.hotlists || []);
    hotlists.sort((hotlistA, hotlistB) => {
      return hotlistA.name.localeCompare(hotlistB.name);
    });
    dispatch({
      type: actionType.FETCH_HOTLISTS_SUCCESS,
      hotlists,
    });
  } catch (error) {
    dispatch({
      type: actionType.FETCH_HOTLISTS_FAILURE,
      error,
    });
  };
};

export const fetchPrefs = () => async (dispatch) => {
  dispatch({type: actionType.FETCH_PREFS_START});

  try {
    const resp = await window.prpcClient.call(
      'monorail.Users', 'GetUserPrefs', {});

    const prefs = new Map((resp.prefs || []).map((pref) => {
      return [pref.name, pref.value];
    }));
    dispatch({
      type: actionType.FETCH_PREFS_SUCCESS,
      prefs,
    });
  } catch (error) {
    dispatch({
      type: actionType.FETCH_PREFS_FAILURE,
      error,
    });
  };
};

export const setPrefs = (newPrefs) => ({
  type: actionType.FETCH_USER_PREFS_SUCCESS,
  prefs: newPrefs,
});
