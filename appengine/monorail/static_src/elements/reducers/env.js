// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {createReducer} from './redux-helpers.js';
import {createSelector} from 'reselect';

// Actions
const SET_TOKEN = 'SET_TOKEN';
const SET_APP_VERSION = 'SET_APP_VERSION';

/* State Shape
{
  token: String,
  tokenExpiresSec: Number,
  appVersion: String
  // TODO: availableAppVersion, to indicate the client may
  // need to refresh to get new client code from the server.
}
*/

// Reducers
export const reducer = createReducer({}, {
  [SET_TOKEN]: (_state, action) => {
    return {..._state,
      token: action.token,
      tokenExpiresSec: action.expiry,
    };
  },
  [SET_APP_VERSION]: (_state, action) => {
    return {..._state, appVersion: action.appVersion};
  },
});

// Selectors
export const env = (state) => state.env;
export const appVersion = createSelector(env, (env) => env.appVersion);
export const appToken = createSelector(env, (env) => env.token);
export const appTokenExpiresSec =
  createSelector(env, (env) => env.appTokenExpiresSec);

// Action Creators
export const setToken = (token, expiry) => {
  return {type: SET_TOKEN, token, expiry};
};

export const setAppVersion = (appVersion) => {
  return {type: SET_APP_VERSION, appVersion};
};
