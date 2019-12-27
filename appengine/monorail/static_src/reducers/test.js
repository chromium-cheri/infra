/**
 * @fileoverview Minimal reducer setup for testing.
 */

import {compose, createStore} from 'redux';

function rootReducer(state = {boolean: false}, action) {
  if (action.type === 'MAKE_TRUE') {
    return {boolean: true};
  }
  return state;
}


// For debugging with the Redux Devtools extension:
// https://chrome.google.com/webstore/detail/redux-devtools/lmhkpmbekcpmknklioeibfkpmmfibljd/
const composeEnhancers = window.__REDUX_DEVTOOLS_EXTENSION_COMPOSE__ || compose;
export const store = createStore(rootReducer, composeEnhancers());
