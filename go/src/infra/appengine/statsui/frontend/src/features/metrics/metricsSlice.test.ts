// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import metricsReducer, {
  actions,
  MetricsData,
  MetricsState,
} from './metricsSlice';
import { Period, toTzDate } from '../../utils/dateUtils';
import MockDate from 'mockdate';

const emptyState: MetricsState = {
  visibleDates: [],
  visibleMetrics: [],
  visibleData: {},

  dataSource: '',
  period: Period.Undefined,
  numPeriods: 1,
  maxDate: '2021-01-02',

  precachePeriods: 0,
  cachedDates: [],
  cachedMetrics: [],
  loadingDates: [],
  loadingMetrics: [],
  cache: {},
};

describe('updateDataSource', () => {
  it('updates state', () => {
    const action = {
      payload: 'testDataSource',
      type: actions.updateDataSource.type,
    };
    const state = metricsReducer(undefined, action);

    expect(state.dataSource).toEqual(action.payload);
  });
});

describe('updatePeriod', () => {
  afterEach(() => {
    MockDate.reset();
  });
  it('updates state', () => {
    MockDate.set(toTzDate('2021-01-02'));

    const action = {
      payload: Period.Day,
      type: actions.updatePeriod.type,
    };
    const state = metricsReducer(undefined, action);

    expect(state.period).toEqual(action.payload);
    expect(state.maxDate).toEqual('2021-01-02');
  });
});

describe('updateNumPeriods', () => {
  it('updates state', () => {
    const action = {
      payload: 4,
      type: actions.updateNumPeriods.type,
    };
    const state = metricsReducer(undefined, action);

    expect(state.numPeriods).toEqual(action.payload);
  });
});

describe('updateVisibleDates', () => {
  it('updates dates but visible data is empty', () => {
    const action = {
      payload: ['2021-01-02', '2021-02-03'],
      type: actions.updateVisibleDates.type,
    };
    const state = metricsReducer(undefined, action);

    expect(state.visibleDates).toEqual(action.payload);
    expect(state.visibleData).toMatchObject({});
  });
});

describe('updateVisibleMetrics', () => {
  it('updates metrics but visible data is empty', () => {
    const action = {
      payload: ['M1', 'M2'],
      type: actions.updateVisibleMetrics.type,
    };
    const state = metricsReducer(undefined, action);

    expect(state.visibleMetrics).toEqual(action.payload);
    expect(state.visibleData).toMatchObject({});
  });
});

describe('calculateVisibleData', () => {
  const cache: MetricsData = {
    A: {
      M1: {
        name: 'M1',
        data: {
          '2021-01-01': 11,
          '2021-01-03': 13,
        },
      },
      M2: {
        name: 'M2',
        data: {
          '2021-01-01': 21,
          '2021-01-02': 22,
        },
      },
      M3: {
        name: 'M3',
        data: {
          '2021-01-02': 32,
          '2021-01-03': 33,
        },
      },
    },
  };
  const expectedVisible: MetricsData = {
    A: {
      M1: {
        name: 'M1',
        data: {
          '2021-01-03': 13,
        },
      },
      M2: {
        name: 'M2',
        data: {
          '2021-01-02': 22,
        },
      },
    },
  };
  it('updateVisibleMetrics', () => {
    const action = {
      payload: ['M1', 'M2'],
      type: actions.updateVisibleMetrics.type,
    };
    const oldState = Object.assign({}, emptyState);
    oldState.visibleDates = ['2021-01-02', '2021-01-03'];
    oldState.cache = cache;
    const newState = metricsReducer(oldState, action);

    expect(newState.visibleMetrics).toEqual(action.payload);
    expect(newState.visibleData).toMatchObject(expectedVisible);
  });
  it('updateVisibleDates', () => {
    const action = {
      payload: ['2021-01-02', '2021-01-03'],
      type: actions.updateVisibleDates.type,
    };
    const oldState = Object.assign({}, emptyState);
    oldState.visibleMetrics = ['M1', 'M2'];
    oldState.cache = cache;
    const newState = metricsReducer(oldState, action);

    expect(newState.visibleDates).toEqual(action.payload);
    expect(newState.visibleData).toMatchObject(expectedVisible);
  });
});
