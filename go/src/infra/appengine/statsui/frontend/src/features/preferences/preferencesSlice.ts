import { createSlice, PayloadAction } from '@reduxjs/toolkit';

import { AppState } from '../../app/store';

const localStorageKey = 'prefs';

export interface PreferencesState {
  numPeriods?: number;
  dataSources: { [name: string]: DataSourcePreferences };
}

export interface DataSourcePreferences {
  metrics?: string[];
}

const initialState: PreferencesState = {
  numPeriods: 4,
  dataSources: {},
};

export interface UpdateDataSourcePreferences {
  dataSource: string;
  metrics?: string[];
}

export const selectPreferences = (state: AppState): PreferencesState =>
  state.preferences;

const preferencesSlice = createSlice({
  name: 'preferences',
  initialState,
  reducers: {
    updatePreferencesNumPeriods(state, action: PayloadAction<number>) {
      state.numPeriods = action.payload;
    },
    updatePreferencesDataSourceMetrics(
      state,
      action: PayloadAction<UpdateDataSourcePreferences>
    ) {
      if (action.payload.dataSource in state.dataSources) {
        state.dataSources[action.payload.dataSource].metrics =
          action.payload.metrics;
      } else {
        state.dataSources[action.payload.dataSource] = {
          metrics: action.payload.metrics,
        };
      }
    },
  },
});

export const {
  updatePreferencesNumPeriods,
  updatePreferencesDataSourceMetrics,
} = preferencesSlice.actions;

export default preferencesSlice.reducer;

export function savePreferences(state: PreferencesState): void {
  const jsonPreferences = JSON.stringify(state);
  localStorage.setItem(localStorageKey, jsonPreferences);
}

export function loadPreferences(): PreferencesState | undefined {
  const jsonPreferences = localStorage.getItem(localStorageKey);
  try {
    if (jsonPreferences === null) return undefined;
    return JSON.parse(jsonPreferences) as PreferencesState;
  } catch (e) {
    return undefined;
  }
}
