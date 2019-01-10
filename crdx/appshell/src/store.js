import {
  createStore,
  compose,
  applyMiddleware,
  combineReducers
} from 'redux';
import thunk from 'redux-thunk';
import { lazyReducerEnhancer } from 'pwa-helpers/lazy-reducer-enhancer.js';

import { appReducer } from './reducers/app';
import { routerReducer } from './reducers/navigation';
import {routerMiddleware} from './actions/navigation';
import { createBrowserHistory } from 'history';

// Create the history object
const history = createBrowserHistory();

// Sets up a Chrome extension for time travel debugging.
// See https://github.com/zalmoxisus/redux-devtools-extension for more information.
const devCompose = window.__REDUX_DEVTOOLS_EXTENSION_COMPOSE__ || compose;

// Initializes the Redux store with a lazyReducerEnhancer (so that you can
// lazily add reducers after the store has been created) and redux-thunk (so
// that you can dispatch async actions). See the "Redux and state management"
// section of the wiki for more details:
// https://github.com/Polymer/pwa-starter-kit/wiki/4.-Redux-and-state-management
export const store = createStore(
  state => state,
  devCompose(
    lazyReducerEnhancer(combineReducers),
    applyMiddleware(routerMiddleware(history), thunk))
);

// Initially loaded reducers.
store.addReducers({
  app: appReducer,
  router: routerReducer
});

// Attach navigation to store.
import { locationChange } from './actions/navigation';

export function startNavigationListener(history, store) {
  // Initial dispatch for the initial page load.
  store.dispatch(locationChange({
    pathname: history.location.pathname,
    search: history.location.search,
    hash: history.location.hash,
  }));

  history.listen((location) => {
    store.dispatch(locationChange({
      pathname: location.pathname,
      search: location.search,
      hash: location.hash,
    }));
  });
}

startNavigationListener(history, store);