import {
  INCREMENT_WHALES,
  DECREMENT_WHALES
} from '../actions/app.js';

const INITIAL_STATE = {
  foo: 'foo',
  whales: 5,
};

export const appReducer = (state = INITIAL_STATE, action) => {
  switch (action.type) {
  case INCREMENT_WHALES:
    return Object.assign({}, state, {whales: state.whales + 1});
  case DECREMENT_WHALES:
    return Object.assign({}, state, {whales: Math.max(0, state.whales - 1)});
  default:
    return state;
  }
};