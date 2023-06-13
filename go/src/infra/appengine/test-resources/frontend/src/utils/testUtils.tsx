// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { ResourcesRowProps } from '../features/resources/ResourcesRow';
import { MetricType, TestVariantData, TestMetricsArray } from '../api/resources';
import { Api, Test } from '../features/context/MetricsContext';

export const mockMetricsWithData: Map<string, TestMetricsArray> =
  new Map<string, TestMetricsArray>(
      Object.entries(
          {
            '2012-01-02': {
              'data': [
                {
                  metricType: 'NUM_RUNS' as MetricType,
                  metricValue: 2,
                },
                {
                  metricType: 'NUM_FAILURES' as MetricType,
                  metricValue: 2,
                },
                {
                  metricType: 'AVG_RUNTIME' as MetricType,
                  metricValue: 2,
                },
                {
                  metricType: 'TOTAL_RUNTIME' as MetricType,
                  metricValue: 2,
                },
                {
                  metricType: 'AVG_CORES' as MetricType,
                  metricValue: 2,
                },
              ],
            },
          },
      ),
  );

export const mockVariant: TestVariantData[] = [
  {
    suite: 'suite',
    builder: 'builder',
    metrics: mockMetricsWithData,
  },
];

export const testDateMetricData = {
  testId: 'testId',
  testName: 'testName',
  fileName: 'fileName',
  metrics: mockMetricsWithData,
  variants: mockVariant,
};

export const mockMetrics: Map<MetricType, number> = new Map<MetricType, number>(
    [
      [MetricType.NUM_RUNS, 1],
      [MetricType.NUM_FAILURES, 2],
      [MetricType.AVG_RUNTIME, 3],
      [MetricType.TOTAL_RUNTIME, 4],
      [MetricType.AVG_CORES, 5],
    ],
);

export const mockTestVariant = {
  suite: 'suite',
  builder: 'builder',
  metrics: mockMetrics,
};

export const test: Test = {
  testId: 'testId',
  testName: 'testName',
  fileName: 'fileName',
  metrics: mockMetrics,
  variants: [
    {
      suite: 'suite',
      builder: 'builder',
      metrics: mockMetrics,
    },
    {
      suite: 'suite',
      builder: 'builder',
      metrics: mockMetrics,
    },
  ],
};

export const tests: Test[] = [
  test,
];

// Mock api. We will just test if they are called.
export const mockApi : Api = {
  updatePage: () => {
    // do nothing.
  },
  updateFilter: () => {
    // do nothing.
  },
  updateDate: () => {
    // do nothing.
  },
  updatePeriod: () => {
    // do nothing.
  },
  updateRowsPerPage: () => {
    // do nothing.
  },
  updateComponent: () => {
    // do nothing.
  },
};

export const resoucresRowProps: ResourcesRowProps = {
  test: test,
  lastPage: false,
  api: mockApi,
};
