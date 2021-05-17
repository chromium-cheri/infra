import dataSourceReducer, {actions} from './dataSourcesSlice';

// Tests the updateCurrent reducer
describe('updateCurrent', () => {
  it('updates current', () => {
    const action = actions.updateCurrent('test');
    const state = dataSourceReducer(undefined, action);

    expect(state.current).toEqual(action.payload)
  });
});
