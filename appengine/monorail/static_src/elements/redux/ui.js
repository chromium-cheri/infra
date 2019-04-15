// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {combineReducers} from 'redux';
import {createReducer} from './redux-helpers.js';

// Actions
const CLEAR_DIRTY_FORMS = 'CLEAR_DIRTY_FORMS';
const REPORT_DIRTY_FORM = 'REPORT_DIRTY_FORM';
const REPORT_SPA_ENTRY = 'SPA_ENTRY';
const SET_FOCUS_ID = 'SET_FOCUS_ID';

/* State Shape
{
  dirtyForms: Array,
  focusId: String,
}
*/

// Reducers
const dirtyFormsReducer = createReducer([], {
  [REPORT_DIRTY_FORM]: (state, action) => {
    const newState = [...state];
    const index = state.indexOf(action.name);
    if (action.isDirty && index === -1) {
      newState.push(action.name);
    } else if (!action.isDirty && index !== -1) {
      newState.splice(index, 1);
    }
    return newState;
  },
  [CLEAR_DIRTY_FORMS]: () => [],
});

const focusIdReducer = createReducer(null, {
  [SET_FOCUS_ID]: (_state, action) => action.focusId,
});

const isFirstLoadReducer = createReducer(null, {
  [REPORT_SPA_ENTRY]: (state, _action) => {
    return state === null;
  },
});

export const reducer = combineReducers({
  // Forms to be checked for user changes before leaving the page.
  dirtyForms: dirtyFormsReducer,
  // The ID of the element to be focused, as given by the hash part of the URL.
  focusId: focusIdReducer,
  // True if it's the first time we render a page. Used to decide if we should
  // show a loading message.
  isFirstLoad: isFirstLoadReducer,
});

// Selectors
export const dirtyForms = (state) => state.ui.dirtyForms;
export const isFirstLoad = (state) => state.ui.isFirstLoad;
export const focusId = (state) => state.ui.focusId;

// Action Creators
export const clearDirtyForms = () => ({type: CLEAR_DIRTY_FORMS});

export const setFocusId = (focusId) => {
  return {type: SET_FOCUS_ID, focusId};
};

export const reportDirtyForm = (name, isDirty) => {
  return {type: REPORT_DIRTY_FORM, name, isDirty};
};

export const reportSpaEntry = () => ({type: REPORT_SPA_ENTRY});
