// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {combineReducers} from 'redux';
import {prpcClient} from 'prpc-client-instance.js';

/** @typedef {import('redux').AnyAction} AnyAction */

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

const DELETED_RESOURCE = -1;

const pascalCaseToSnakeCase = (str) => {
  return str.split(MATCH_CAPITALIZED).join('_').toUpperCase();
};

const normalizeResource = (state, {resource}) => {
  const newState = {...state};
  newState[resource.name] = resource;
  return newState;
};

const markResourceAsDeleted = (state, {resource}) => {
  const newState = {...state};
  newState[resource.name] = DELETED_RESOURCE;
  return newState;
};

const normalizeResourceList = (state, {resourceList}) => {
  const newState = {...state};
  resourceList.forEach((resource) => {
    newState[resource.name] = resource;
  });
  return newState;
};

const updateResourceMetadata = (delta) => (state, {resource}) => {
  const newState = {...state};
  newState[resource.name] = {...newState[resource.name], ...delta};
  return newState;
};

const clearNormalizedResource = (state, {resource}) => {
  const newState = {...state};
  delete newState[resource.name];
  return newState;
};


/**
 * Class to handle normalization for a single resource.
 */
export class ResourceDuckSlice {
  /**
   * @param {Object} args
   * @param {PrpcDuckSlice} args.getRpc
   * @param {PrpcDuckSlice} args.listRpc
   * @param {PrpcDuckSlice} args.createRpc
   * @param {PrpcDuckSlice} args.updateRpc
   * @param {PrpcDuckSlice} args.deleteRpc
   */
  constructor({getRpc, listRpc, createRpc, updateRpc, deleteRpc}) {
    this.get = getRpc;
    this.list = listRpc;
    this.create = createRpc;
    this.update = updateRpc;
    this.delete = deleteRpc;
  }

  /**
   * @return {function(any, AnyAction): any}
   */
  get byNameReducer() {
    const actionsToHandlers = {};
    if (this.get) {
      actionsToHandlers[this.get.success] = normalizeResource;
    }
    if (this.create) {
      actionsToHandlers[this.create.success] = normalizeResource;
    }
    if (this.update) {
      actionsToHandlers[this.update.success] = normalizeResource;
    }
    if (this.list) {
      actionsToHandlers[this.list.success] = normalizeResourceList;
    }
    if (this.delete) {
      // TODO: Don't mark on soft delete?
      actionsToHandlers[this.delete.success] = markResourceAsDeleted;
    }
    return createReducer({}, actionsToHandlers);
  }

  /**
   * @return {function(any, AnyAction): any}
   */
  get dirtyReducer() {
    const actionsToHandlers = {};
    if (this.create) {
      actionsToHandlers[this.create.start] = normalizeResource;
      actionsToHandlers[this.create.success] = clearNormalizedResource;
      actionsToHandlers[this.create.failure] = clearNormalizedResource;
    }
    if (this.update) {
      actionsToHandlers[this.update.start] = normalizeResource;
      actionsToHandlers[this.update.success] = clearNormalizedResource;
      actionsToHandlers[this.update.failure] = clearNormalizedResource;
    }
    if (this.delete) {
      actionsToHandlers[this.delete.start] = markResourceAsDeleted;
      actionsToHandlers[this.delete.success] = clearNormalizedResource;
      actionsToHandlers[this.delete.failure] = clearNormalizedResource;
    }
    return createReducer({}, actionsToHandlers);
  }

  /**
   * @return {function(any, AnyAction): any}
   */
  get metadataReducer() {
    const actionsToHandlers = {};
    if (this.create) {
      actionsToHandlers[this.create.start] = updateResourceMetadata(
          {creating: true});
      actionsToHandlers[this.create.success] = updateResourceMetadata(
          {creating: false, loaded: true});
      actionsToHandlers[this.create.failure] = updateResourceMetadata(
          {creating: false});
    }
    if (this.update) {
      actionsToHandlers[this.update.start] = updateResourceMetadata(
          {updating: true});
      actionsToHandlers[this.update.success] = updateResourceMetadata(
          {updating: false});
      actionsToHandlers[this.update.failure] = updateResourceMetadata(
          {updating: false});
    }
    // Etc...
    // How to handle request state for list?
    if (this.delete) {
      actionsToHandlers[this.delete.start] = updateResourceMetadata(
          {deleted: true});
    }
    return createReducer({}, actionsToHandlers);
  }

  /**
   * @return {function(any, AnyAction): any}
   */
  get reducer() {
    return combineReducers({
      byName: this.byNameReducer,
      dirty: this.dirtyReducer,
      metadata: this.metadataReducer,
    });
  }
}

/**
 * Class to create a single Duck Slice for a given pRPC method.
 */
export class PrpcDuckSlice {
  /**
   * @param {string} service
   * @param {string} method
   * @param {Object} args
   * @param {function(Object): Object=} args.responseFormatter
   * @param {function(Object): Object=} args.onStart Formats action payload for
   *   when a request starts, based on the API message.
   */
  constructor(service, method, {
    responseFormatter = (resp) => resp,
    onStart = (_message) => ({}),
  }) {
    this.service = service;
    this.method = method;
    this.responseFormatter = responseFormatter;
    this.onStart = onStart;
  }

  /**
   * @return {string} API method name converted into a prefix for actions.
   */
  get prefix() {
    return `${this.service.toLowerCase()}/${pascalCaseToSnakeCase(
        this.method)}`;
  }

  /**
   * @return {string} Action name for when a request starts.
   */
  get start() {
    return `${this.prefix}_START`;
  }

  /**
   * @return {string} Action name for when a request succeeds.
   */
  get success() {
    return `${this.prefix}_SUCCESS`;
  }

  /**
   * @return {string} Action name for when a request fails.
   */
  get failure() {
    return `${this.prefix}_FAILURE`;
  }

  /**
   * @return {function(any): any} Reducer to handle request state.
   */
  get reducer() {
    return createRequestReducer(this.start, this.success, this.failure);
  }

  /**
   * @return {function(Object): (function(function): Promise<void>)}
   */
  get actionCreator() {
    return (message) => async (dispatch) => {
      dispatch({type: this.start, ...this.onStart(message)});

      try {
        const response = await prpcClient.call('monorail.v3.' + this.service,
            this.method, message);
        dispatch({type: this.success, ...this.responseFormatter(response)});
      } catch (e) {
        dispatch({type: this.failure, error: e.message});
      }
    };
  }
}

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
