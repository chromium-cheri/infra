// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { MetricType, TestVariantData, TestMetricsArray } from '@/api/resources';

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
