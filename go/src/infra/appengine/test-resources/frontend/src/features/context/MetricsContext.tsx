// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { createContext, useState } from 'react';
import { MetricType, Period, SortType, TestMetricsArray, fetchTestMetrics } from '../../api/resources';
import { formatDate } from '../../utils/formatUtils';

type MetricsContextProviderProps = {
  children: React.ReactNode
}

export interface Test {
  testId: string,
  testName: string,
  fileName: string,
  metrics: Map<MetricType, number>,
  timelineViewMetrics: Map<string, number>;
  variants: TestVariant[],
}

export interface TestVariant {
  suite: string,
  builder: string,
  metrics: Map<MetricType, number>,
  timelineViewMetrics: Map<string, number>,
}

export interface MetricsContextValue {
  tests: Test[],
  lastPage: boolean,
  isLoading: boolean,
  api: Api,
  params: Params,
  isTimelineView: boolean
}

export interface Params {
  page: number,
  rowsPerPage: number,
  filter: string,
  date: Date,
  period: Period,
  sort: SortType,
  ascending: boolean,
}

export interface Api {
  // Page navigation
  updatePage: (page: number) => void,
  updateRowsPerPage: (rowsPerPage: number) => void,

  // Test selection-related APIs
  updateFilter: (filter: string) => void,
  updateDate: (date: Date) => void,
  updatePeriod: (period: Period) => void,
  updateSort: (sort: SortType) => void,
  updateAscending: (ascending: boolean) => void,
  updateTimelineView: (timelineView: boolean) => void,
}

export const MetricsContext = createContext<MetricsContextValue>(
    {
      tests: [],
      lastPage: true,
      api: {
        updatePage: () => {/**/},
        updateRowsPerPage: () => {/**/},
        updateFilter: () => {/**/},
        updateDate: () => {/**/},
        updatePeriod: () => {/**/},
        updateSort: () => {/**/},
        updateAscending: () => {/**/},
        updateTimelineView: () => {/**/},
      },
      params: {
        page: 0,
        rowsPerPage: 0,
        filter: '',
        date: new Date(),
        period: Period.DAY,
        sort: SortType.SORT_NAME,
        ascending: true,
      },
      isLoading: false,
      isTimelineView: false,
    },
);

export function createTimelineViewMetrics(metrics: Map<string, TestMetricsArray>): Map<string, number> {
  const computedMetricsMap = new Map<string, number>();
  let fixedMetricsMap = metrics;

  if (new Map<string, TestMetricsArray>(Object.entries(metrics)).size !== 0) {
    fixedMetricsMap = new Map<string, TestMetricsArray>(Object.entries(metrics));
  }
  fixedMetricsMap.forEach((data, date) => {
    let avgRuntime = 0;
    // Obtain avg_runtime metric
    data.data.forEach((metric) => {
      if (metric.metricType === MetricType.AVG_RUNTIME) {
        avgRuntime = metric.metricValue;
      }
    });
    computedMetricsMap.set(date, avgRuntime);
  });
  return computedMetricsMap;
}

export function createMetricsMap(metrics: Map<string, TestMetricsArray>, date: Date): Map<MetricType, number> {
  let numRuns = 0;
  let numFailures = 0;
  let avgRuntime = 0;
  let totalRuntime = 0;
  let avgCores = 0;
  let fixedMetricsMap = metrics;

  // This is done because for testing, Object.entries on the map gives us an empty array
  // While the counterpart returned from the backend does not give us an empty array
  // despite both arguments being the same type. I will update this if I ever
  // find out the root cause of it. For now, adding this bandaid fix.
  if (new Map<string, TestMetricsArray>(Object.entries(metrics)).size !== 0) {
    fixedMetricsMap = new Map<string, TestMetricsArray>(Object.entries(metrics));
  }
  // Access the date we need  directly
  fixedMetricsMap.get(formatDate(date))?.data.forEach((metric) => {
    let metricType: MetricType = metric.metricType;
    let metricValue: number = metric.metricValue;
    if (metricValue === undefined) {
      metricValue = 0;
    }
    if (metricType === undefined) {
      metricType = 'NUM_RUNS' as MetricType;
    }
    switch (metricType) {
      case MetricType.NUM_RUNS:
        numRuns += metricValue;
        break;
      case MetricType.NUM_FAILURES:
        numFailures += metricValue;
        break;
      case MetricType.AVG_RUNTIME:
        avgRuntime += metricValue;
        break;
      case MetricType.TOTAL_RUNTIME:
        totalRuntime += metricValue;
        break;
      case MetricType.AVG_CORES:
        avgCores += metricValue;
        break;
      default:
        throw new Error('No metric type found for data - ' + String(metricType));
    }
  });

  return new Map<MetricType, number>(
      [
        [MetricType.NUM_RUNS, numRuns],
        [MetricType.NUM_FAILURES, numFailures],
        [MetricType.AVG_RUNTIME, avgRuntime],
        [MetricType.TOTAL_RUNTIME, totalRuntime],
        [MetricType.AVG_CORES, avgCores],
      ],
  );
}

export const MetricsContextProvider = ({ children } : MetricsContextProviderProps) => {
  const [tests, setTests] = useState<Test[]>([]);
  const [lastPage, setLastPage] = useState(false);
  const [isLoading, setIsLoading] = useState(false);
  let [isTimelineView, setTimelineView] = useState(false);
  let [page, setPage] = useState(0);
  let [rowsPerPage, setRowsPerPage] = useState(50);
  let [filter, setFilter] = useState('');
  // Sets date to yesterday
  let [date, setDate] = useState(new Date(Date.now() - 86400000));
  let [period, setPeriod] = useState(Period.DAY);
  let [sort, setSort] = useState(SortType.SORT_NAME);
  let [ascending, setAscending] = useState(true);

  let loadingCount = 0;

  function computeDates(): string[] {
    const computedDates = [] as string[];
    if (isTimelineView) {
      for (let x = 4; x >= 0; x--) {
        const newDate = formatDate(new Date(new Date().setDate(new Date(date).getDate() - (x * (period === Period.DAY ? 1 : 7)))));
        computedDates.push(newDate);
      }
    } else {
      computedDates.push(formatDate(new Date(new Date().setDate(new Date(date).getDate()))));
    }
    return computedDates;
  }

  function fetchTestMetricsHelper() {
    setIsLoading(true);
    loadingCount++;
    return fetchTestMetrics({
      'component': 'Blink',
      'period': Number(period) as Period,
      'dates': computeDates(),
      'metrics': [
        MetricType.NUM_RUNS,
        MetricType.AVG_RUNTIME,
        MetricType.TOTAL_RUNTIME,
        MetricType.NUM_FAILURES,
        // MetricType.AVG_CORES,
      ],
      'filter': filter,
      'page_offset': page * rowsPerPage,
      'page_size': rowsPerPage,
      'sort': { metric: Number(sort) as SortType, ascending: ascending },
    }).then((resp) => {
      const tests: Test[] = [];
      // Populate Test
      if (resp.tests !== undefined) {
        for (const testDateMetricData of resp.tests) {
          const metrics = testDateMetricData.metrics;
          const testVariants: TestVariant[] = [];
          // Construct variants
          for (const testVariant of testDateMetricData.variants) {
            testVariants.push({
              suite: testVariant.suite,
              builder: testVariant.builder,
              metrics: createMetricsMap(testVariant.metrics, date),
              timelineViewMetrics: isTimelineView ? createTimelineViewMetrics(testVariant.metrics): new Map<string, number>(),
            });
          }
          const newTest: Test = {
            testId: testDateMetricData.testId,
            testName: testDateMetricData.testName,
            fileName: testDateMetricData.fileName,
            metrics: createMetricsMap(metrics, date),
            timelineViewMetrics: isTimelineView ? createTimelineViewMetrics(metrics) : new Map<string, number>(),
            variants: testVariants,
          };
          tests.push(newTest);
        }
      }
      setTests(tests);
      setLastPage(resp.lastPage);
      loadingCount--;
      setIsLoading(loadingCount !== 0);
    }).catch((error) => {
      loadingCount--;
      setIsLoading(loadingCount !== 0);
      throw error;
    });
  }

  const api: Api = {
    updatePage: (newPage: number) => {
      page = newPage;
      fetchTestMetricsHelper();
      setPage(newPage);
    },
    updateRowsPerPage: (newRowsPerPage: number) => {
      rowsPerPage = newRowsPerPage;
      fetchTestMetricsHelper();
      setRowsPerPage(newRowsPerPage);
    },
    updateFilter: (newFilter: string) => {
      page = 0;
      filter = newFilter;
      fetchTestMetricsHelper();
      setFilter(newFilter);
      setPage(0);
    },
    updateDate: (newDate: Date) => {
      date = newDate;
      page = 0;
      fetchTestMetricsHelper();
      setDate(newDate);
      setPage(0);
    },
    updatePeriod: (newPeriod: Period) => {
      period = newPeriod;
      page = 0;
      fetchTestMetricsHelper();
      setPeriod(newPeriod);
      setPage(0);
    },
    updateSort: (newSort: SortType) => {
      sort = newSort;
      page = 0;
      fetchTestMetricsHelper();
      setSort(newSort);
      setPage(0);
    },
    updateAscending: (newAscending: boolean) => {
      ascending = newAscending;
      page = 0;
      fetchTestMetricsHelper();
      setAscending(newAscending);
      setPage(0);
    },
    updateTimelineView: (newTimelineview: boolean) => {
      isTimelineView = newTimelineview;
      setTimelineView(newTimelineview);
      fetchTestMetricsHelper();
    },
  };

  const params: Params = { page, rowsPerPage, filter, date, period, sort, ascending };

  return (
    <MetricsContext.Provider value={{ tests, lastPage, isLoading, api, params, isTimelineView }}>
      { children }
    </MetricsContext.Provider>
  );
};

export default MetricsContext;
