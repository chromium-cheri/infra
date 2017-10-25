const ACTIVITY_TABLE_REQUEST = 'ACTIVITY_TABLE_REQUEST'
const ACTIVITY_TABLE_RESPONSE_SUCCESS = 'ACITIVITY_TABLE_RESPONSE_SUCCESS'
const ACTIVITY_TABLE_RESPONSE_ERROR = 'ACTIVITY_TABLE_RESPONSE_ERROR'

const DAY_DETAILS_REQUEST = 'DAY_DETAILS_REQUEST'
const DAY_DETAILS_RESPONSE_SUCCESS = 'DAY_DETAILS_RESPONSE_SUCCESS'
const DAY_DETAILS_RESPONSE_ERROR = 'DAY_DETAILS_RESPONSE_ERROR'

const DEFAULT_STATE = {
  // The current selected username
  username: undefined,

  // The current selected day
  day: undefined,

  isFetchingActivityTable: false,
  activityTableError: undefined,
  // username -> Map(day -> guid)
  activityTables: {},

  isFetchingDayDetail: false,
  dayDetailError: undefined,
  // guid -> Object{clsCommitted, bugsOpened, bugsUpdated, bugsClosed}
  dayDetails: {},
};

function reduxAjax({path, body, requestType, successType, errorType}) {
  fetch(path, {
    method: 'POST',
    body: JSON.stringify(body),
  }).then(response => {
    this.dispatch({
      type: successType,
      response,
    });
  }).catch(error => {
    this.dispatch({
      type: errorType,
      error,
    });
  });

  return Object.assign({}, body, {type: requestType});
}

function activityTableRequest(state, action) {
  return Object.assign({}, state, {
    username: action.username,
    isFetchingActivityTable: true,
  });
}

function activityTableResponseSuccess(state, action) {
  const activityTables = {};
  const dayDetails = {};
  // TODO transform action.response into activityTables and dayDetails
  return Object.assign({}, state, {
    isFetchingActivityTable: false,
    activityTableError: undefined,
    activityTables: Object.assign(
      {}, state.activityTables, activityTables),
    dayDetails: Object.assign(
      {}, state.dayDetails, dayDetails),
  });
}

function activityTableResponseError(state, action) {
  return Object.assign({}, state, {
    isFetchingActivityTable: false,
    activityTableError: action.error,
  });
}

function dayDetailsRequest(state, error) {
  return Object.assign({}, state, {
    day: action.day,
    isFetchingDayDetail: true,
  });
}

function dayDetailsResponseSuccess(state, action) {
  const dayDetails = {};
  // TODO transform action.response into dayDetails
  return Object.assign({}, state, {
    isFetchingDayDetail: false,
    dayDetailError: undefined,
    dayDetails: Object.assign(
      {}, state.dayDetails, dayDetails),
  });
}

function dayDetailsResponseError(state, action) {
  return Object.assign({}, state, {
    isFetchingDayDetail: false,
    dayDetailError: action.error,
  });
}

function rootReducer(state, action) {
  switch (action.type) {
    case ACTIVITY_TABLE_REQUEST:
      return activityTableRequest(state, action);
    case ACTIVITY_TABLE_RESPONSE_SUCCESS:
      return activityTableResponseSuccess(state, action);
    case ACTIVITY_TABLE_RESPONSE_ERROR:
      return activityTableResponseError(state, action);
    case DAY_DETAILS_REQUEST:
      return dayDetailsRequest(state, action);
    case DAY_DETAILS_RESPONSE_SUCCESS:
      return dayDetailsResponseSuccess(state, action);
    case DAY_DETAILS_RESPONSE_ERROR:
      return dayDetailsResponseError(state, action);
    default:
      // Something strange and terrible has happened.
      // Hit the big red reset button.
      return DEFAULT_STATE;
  }
}

