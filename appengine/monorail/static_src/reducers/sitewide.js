// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {combineReducers} from 'redux';
import {createSelector} from 'reselect';
import {createReducer, createRequestReducer} from './redux-helpers.js';
import loadGapi from 'shared/gapi-loader';
import {prpcClient} from 'prpc-client-instance.js';

// Actions
const SET_QUERY_PARAMS = 'SET_QUERY_PARAMS';

// Async actions
const GET_SERVER_STATUS_START = 'GET_SERVER_STATUS_START';
const GET_SERVER_STATUS_SUCCESS = 'GET_SERVER_STATUS_SUCCESS';
const GET_SERVER_STATUS_FAILURE = 'GET_SERVER_STATUS_FAILURE';

const GAPI_LOGIN_START = 'GAPI_LOGIN_START';
export const GAPI_LOGIN_SUCCESS = 'GAPI_LOGIN_SUCCESS';
const GAPI_LOGIN_FAILURE = 'GAPI_LOGIN_FAILURE';

const GAPI_LOGOUT_START = 'GAPI_LOGOUT_START';
const GAPI_LOGOUT_SUCCESS = 'GAPI_LOGOUT_SUCCESS';
const GAPI_LOGOUT_FAILURE = 'GAPI_LOGOUT_FAILURE';

/* State Shape
{
  bannerMessage: String,
  bannerTime: Number,
  readOnly: Boolean,
  gapiIsLoggedIn: Boolean,
  queryParams: Object,
  requests: {
    serverStatus: Object,
  },
}
*/

// Reducers
const bannerMessageReducer = createReducer('', {
  [GET_SERVER_STATUS_SUCCESS]:
    (_state, action) => action.serverStatus.bannerMessage || '',
});

const bannerTimeReducer = createReducer(0, {
  [GET_SERVER_STATUS_SUCCESS]:
    (_state, action) => action.serverStatus.bannerTime || 0,
});

const readOnlyReducer = createReducer(false, {
  [GET_SERVER_STATUS_SUCCESS]:
    (_state, action) => action.serverStatus.readOnly || false,
});

const gapiIsLoggedInReducer = createReducer(false, {
  [GAPI_LOGIN_SUCCESS]: (_state, action) => Boolean(action.profile) || false,
});

const queryParamsReducer = createReducer({}, {
  [SET_QUERY_PARAMS]: (_state, action) => action.queryParams || {},
});

const requestsReducer = combineReducers({
  serverStatus: createRequestReducer(
      GET_SERVER_STATUS_START,
      GET_SERVER_STATUS_SUCCESS,
      GET_SERVER_STATUS_FAILURE),
});

export const reducer = combineReducers({
  bannerMessage: bannerMessageReducer,
  bannerTime: bannerTimeReducer,
  gapiIsLoggedIn: gapiIsLoggedInReducer,
  readOnly: readOnlyReducer,
  queryParams: queryParamsReducer,

  requests: requestsReducer,
});

// Selectors
export const sitewide = (state) => state.sitewide || {};
export const bannerMessage = createSelector(sitewide,
    (sitewide) => sitewide.bannerMessage);
export const bannerTime = createSelector(sitewide,
    (sitewide) => sitewide.bannerTime);
export const readOnly = createSelector(sitewide,
    (sitewide) => sitewide.readOnly);
export const queryParams = createSelector(sitewide,
    (sitewide) => sitewide.queryParams || {});
export const gapiIsLoggedIn = createSelector(sitewide,
    (sitewide) => sitewide.gapiIsLoggedIn);

export const requests = createSelector(sitewide,
    (sitewide) => sitewide.requests || {});

// Action Creators
export const setQueryParams = (params) => {
  return {
    type: SET_QUERY_PARAMS,
    queryParams: params,
  };
};

export const getServerStatus = () => async (dispatch) => {
  dispatch({type: GET_SERVER_STATUS_START});

  try {
    const serverStatus = await prpcClient.call(
        'monorail.Sitewide', 'GetServerStatus', {});

    dispatch({type: GET_SERVER_STATUS_SUCCESS, serverStatus});
  } catch (error) {
    dispatch({type: GET_SERVER_STATUS_FAILURE, error});
  }
};

export const initGapiLogin = () => async (dispatch) => {
  dispatch({type: GAPI_LOGIN_START});

  try {
    await loadGapi();
    gapi.auth2.getAuthInstance().signIn();
    const profile = gapi.auth2.getAuthInstance();

    // TODO(CL): Re-fire fetchFederatedReferences here?
    dispatch({type: GAPI_LOGIN_SUCCESS, profile: profile});
  } catch (error) {
    // TODO(jeffcarp): Pop up a message that signIn failed.
    dispatch({type: GAPI_LOGIN_FAILURE, error});
  }
};

export const initGapiLogout = () => async (dispatch) => {
  dispatch({type: GAPI_LOGOUT_START});

  try {
    await loadGapi();
    gapi.auth2.getAuthInstance().signOut();

    dispatch({type: GAPI_LOGOUT_SUCCESS, gapiIsLoggedIn: false});
  } catch (error) {
    // TODO(jeffcarp): Pop up a message that signOut failed.
    dispatch({type: GAPI_LOGOUT_FAILURE, error});
  }
};
