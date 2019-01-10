
import { LOCATION_CHANGE } from '../actions/navigation';

const initialState = {
  pathname: '/',
  search: '',
  hash: '',
};

// Consider renaming this. Routing and navigation are distinct concerns and
// this reducer kind of conflates the two.
export const routerReducer = (state = initialState, action) => {
  switch (action.type) {
    case LOCATION_CHANGE:
      return {
        ...state,
        ...action.payload
    };
    default:
      return state;
  }
};
