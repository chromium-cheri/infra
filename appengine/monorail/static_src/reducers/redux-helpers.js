// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {prpcClient} from 'prpc-client-instance.js';

export const createReducer = (initialState, handlers) => {
  return function reducer(state = initialState, action) {
    if (handlers.hasOwnProperty(action.type)) {
      return handlers[action.type](state, action);
    } else {
      return state;
    }
  };
};

const DEFAULT_REQUEST_KEY = '*';

const MATCH_CAPITALIZED = /(?=[A-Z])/;

const pascalCaseToSnakeCase = (str) => {
  return str.split(MATCH_CAPITALIZED).join('_').toUpperCase();
};

export const createPrpcDuckSlice = (service, method,
    respToSuccess = (resp) => resp) => {
  const prefix = `${service.toLowerCase()}/${pascalCaseToSnakeCase(method)}`;

  const start = `${prefix}_START`;
  const success = `${prefix}_SUCCESS`;
  const failure = `${prefix}_FAILURE`;

  return [
    (message) => async (dispatch) => {
      dispatch({type: start});

      try {
        const response = await prpcClient.call('monorail.v3.' + service,
            method, message);
        dispatch({type: success, ...respToSuccess(response)});
      } catch (e) {
        dispatch({type: failure, error: e.message});
      }
    },
    createRequestReducer(start, success, failure),
    {start, success, failure},
  ];
};

/**
 * Helper to generate a reducer to handle async requests. Actions used by
 * this reducer may specify a "requestKey" parameter to mark two copies of
 * the same request type as duplicate.
 * @param {string} start The action that marks when the request started.
 * @param {string} success The action that marks when the request succeeded.
 * @param {string} failure If the request failed, this action fires.
 * @return {function(any): any} A reducer that handles request actions.
 */
export const createKeyedRequestReducer = (start, success, failure) => {
  return createReducer({}, {
    [start]: (state, {requestKey = DEFAULT_REQUEST_KEY}) => {
      return {
        ...state,
        [requestKey]: {
          requesting: true,
          error: null,
        },
      };
    },
    [success]: (state, {requestKey = DEFAULT_REQUEST_KEY}) =>{
      return {
        ...state,
        [requestKey]: {
          requesting: false,
          error: null,
        },
      };
    },
    [failure]: (state, {requestKey = DEFAULT_REQUEST_KEY, error}) => {
      return {
        ...state,
        [requestKey]: {
          requesting: false,
          error,
        },
      };
    },
  });
};


/**
 * Helper to generate a reducer to handle async requests.
 * @param {string} start The action that marks when the request started.
 * @param {string} success The action that marks when the request succeeded.
 * @param {string} failure If the request failed, this action fires.
 * @return {function(any): any} A reducer that handles request actions.
 */
export const createRequestReducer = (start, success, failure) => {
  return createReducer({requesting: false, error: null}, {
    [start]: (_state, _action) => ({
      requesting: true,
      error: null,
    }),
    [success]: (_state, _action) =>({
      requesting: false,
      error: null,
    }),
    [failure]: (_state, {error}) => ({
      requesting: false,
      error,
    }),
  });
};
