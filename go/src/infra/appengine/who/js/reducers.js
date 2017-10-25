function activityTableRequestReducer(state, action) {
  switch(action.type) {
    case ACTIVITY_TABLE_REQUEST:
      return Object.assign({}, state, {'isFetching': true})
    default:
      return state
  }
}

function activityTableResponseSuccessReducer(state, action) {
  switch(action.type) {
    case ACTIVITY_TABLE_RESPONSE_SUCCESS:
      return Object.assign({}, state, {'isFetching': false})
    default:
      return state
  }
}

function activityTableResponseErrorReducer(state, action) {
  switch(action.type) {
    case ACTIVITY_TABLE_RESPONSE_ERROR:
      return Object.assign({}, state, {'isFetching': false, 'error': action.error})
    default:
      return state
  }
}

function dayDetailsRequestReducer(state, action) {
  switch(action.type) {
    case DAY_DETAILS_REQUEST:
      return Object.assign({}, state, {'isFetching': true})
    default:
      return state
  }
}

function dayDetailsResponseSuccessReducer(state, action) {
  switch(action.type) {
    case DAY_DETAILS_RESPONSE_SUCCESS:
      return Object.assign({}, state, {'isFetching': false})
    default:
      return state
  }
}

function dayDetailsResponseErrorReducer(state, action) {
  switch(action.type) {
    case DAY_DETAILS_RESPONSE_ERROR:
      return Object.assign({}, state, {'isFetching': false, 'error': action.error})
    default:
      return state
  }
}