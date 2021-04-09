import { createSlice, PayloadAction } from '@reduxjs/toolkit';

import { AppState, AppThunk } from '../../app/store';
import { Period, toTzDate } from '../../utils/dateUtils';
import { Unit } from '../../utils/formatUtils';
import {
  setDataSource,
  setDates,
  setMetrics,
  setNumPeriods,
  setPeriod,
} from '../metrics/metricsSlice';

export interface DataSourcesState {
  current: string;
  available: DataSource[];
  availableMap: { [name: string]: DataSource };
}

export interface DataSource {
  name: string;
  prettyName: string;
  apiDataSource: string;
  sectionName: string;
  metrics: MetricOption[];
  periods: PeriodOption[];
  metricMap: { [name: string]: MetricOption };
}

export interface MetricOption {
  name: string;
  unit: Unit;
  description: string;
  isDefault?: boolean;
  hasSubsections?: boolean;
}

export interface PeriodOption {
  name: string;
  period: Period;
  isDefault?: boolean;
}

const populateMaps = (state: DataSourcesState) => {
  state.available.forEach((dataSource) => {
    state.availableMap[dataSource.name] = dataSource;
    for (const metric of dataSource.metrics) {
      dataSource.metricMap[metric.name] = metric;
    }
  });
  return state;
};

const initialState: DataSourcesState = populateMaps({
  current: '',
  available: [
    {
      name: 'cq-builders',
      apiDataSource: 'cq_builders',
      prettyName: 'CQ Builders',
      sectionName: 'Builders',
      metrics: [
        {
          name: 'P50',
          unit: Unit.Duration,
          description: `Time from create_time to end_time (Pending + Runtime)`,
        },
        {
          name: 'P90',
          isDefault: true,
          unit: Unit.Duration,
          description: `Time from create_time and end_time (Pending + Runtime)`,
        },
        {
          name: 'Count',
          unit: Unit.Number,
          description: `How many times this builder ran`,
        },
        {
          name: 'P50 Runtime',
          unit: Unit.Duration,
          description: `Time from start_time to end_time (actual execution
          time)`,
        },
        {
          name: 'P90 Runtime',
          unit: Unit.Duration,
          description: `Time from start_time to end_time (actual execution
          time)`,
        },
        {
          name: 'P50 Pending',
          unit: Unit.Duration,
          description: `Time from create_time to start_time (builder wait
          time)`,
        },
        {
          name: 'P90 Pending',
          unit: Unit.Duration,
          description: `Time from create_time to start_time (builder wait
          time)`,
        },
        {
          name: 'P50 Phase Runtime',
          unit: Unit.Duration,
          hasSubsections: true,
          description: `Duration of the 4 main builder phases for the "with
          patch" section of the build.  Retries and some phases, such as isolate
          tests, are not included here.`,
        },
        {
          name: 'P90 Phase Runtime',
          isDefault: true,
          unit: Unit.Duration,
          hasSubsections: true,
          description: `Duration of the 4 main builder phases for the "with
          patch" section of the build.  Retries and some phases, such as isolate
          tests, are not included here.`,
        },
        {
          name: 'P50 Slow Tests',
          unit: Unit.Duration,
          hasSubsections: true,
          description: `P50 runtime of slow tests, which is defined as tests
          where the P50 runtime exceeded 5 minutes, or the P90 runtime exceeded
          10 minutes. The runtime is of the slowest shard, so if a test has 4
          shards that ran in 4m, 5m, 6m, and 7m, the duration for that test
          would be 7m.`,
        },
        {
          name: 'P90 Slow Tests',
          unit: Unit.Duration,
          hasSubsections: true,
          description: `P90 runtime of slow tests, which is defined as tests
          where the P50 runtime exceeded 5 minutes, or the P90 runtime exceeded
          10 minutes. The runtime is of the slowest shard, so if a test has 4
          shards that ran in 4m, 5m, 6m, and 7m, the duration for that test
          would be 7m.`,
        },
        {
          name: 'Count Slow Tests',
          unit: Unit.Number,
          hasSubsections: true,
          description: `How many builds had a shard that ran longer than 5
          minutes`,
        },
      ],
      periods: [
        {
          name: 'Day',
          period: Period.Day,
        },
        {
          name: 'Week',
          period: Period.Week,
          isDefault: true,
        },
      ],
      metricMap: {},
    },
  ],
  availableMap: {},
});

const empty: DataSource = {
  name: '',
  apiDataSource: '',
  prettyName: '',
  sectionName: '',
  metrics: [],
  periods: [],
  metricMap: {},
};

export const selectCurrentSource = (state: AppState): DataSource => {
  if (state.dataSources.current === '') return empty;
  return state.dataSources.availableMap[state.dataSources.current];
};

export const selectAvailable = (state: AppState): DataSource[] =>
  state.dataSources.available;

const dataSourcesSlice = createSlice({
  name: 'dataSources',
  initialState,
  reducers: {
    updateCurrent(state, action: PayloadAction<string>) {
      state.current = action.payload;
    },
  },
});

const { updateCurrent } = dataSourcesSlice.actions;

export default dataSourcesSlice.reducer;

export const setCurrent = (
  name: string,
  params: URLSearchParams | undefined = undefined
): AppThunk => async (dispatch, getState) => {
  const state = getState();
  if (!(name in state.dataSources.availableMap)) {
    return;
  }
  if (state.dataSources.current === name) {
    return;
  }

  const dataSource = state.dataSources.availableMap[name];

  let metrics: string[] = [];
  if (params !== undefined && params.has('metric')) {
    metrics = params
      .getAll('metric')
      .filter((metric) => metric in dataSource.metricMap);
  } else if (
    name in state.preferences.dataSources &&
    state.preferences.dataSources[name].metrics !== undefined
  ) {
    metrics = (state.preferences.dataSources[name].metrics as string[]).filter(
      (metric) => metric in dataSource.metricMap
    );
  } else {
    for (const metric of dataSource.metrics) {
      if (metric.isDefault) {
        metrics.push(metric.name);
      }
    }
  }

  let period = dataSource.periods[0].period;
  if (params !== undefined && params.has('period')) {
    period = params.get('period') as Period;
  } else {
    for (const p of dataSource.periods) {
      if (p.isDefault) {
        period = p.period;
      }
    }
  }

  if (params !== undefined && params.has('periods')) {
    const periods = params.get('periods');
    if (periods != null) {
      const numPeriods = parseInt(periods);
      await dispatch(setNumPeriods(numPeriods));
    }
  } else if (state.preferences.numPeriods !== undefined) {
    await dispatch(setNumPeriods(state.preferences.numPeriods));
  }

  let date = new Date();
  if (params !== undefined && params.has('date')) {
    date = toTzDate(params.get('date') as string);
  }

  await dispatch(updateCurrent(name));
  await dispatch(setDataSource(dataSource.apiDataSource));
  await dispatch(setPeriod(period));
  await dispatch(setMetrics(metrics));
  await dispatch(setDates(date));
};
