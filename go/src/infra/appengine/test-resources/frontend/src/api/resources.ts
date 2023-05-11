// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import MockMetrics from '../utils/MockMetrics.json';

export interface TestDateMetricData {
  test_id: string,
  test_name: string,
  file_name: string,
  // Note that string represent date in "XX-XX-XXXX format"
  metrics: Map<string, TestMetricsArray>,
  variants: TestVariantData[]
}

export interface TestMetricsArray {
  data: TestMetricsData[]
}

interface TestMetricsData {
  metric_type: MetricType,
  metric_value: number
}

interface TestVariantData {
  suite: string,
  builder: string,
  metrics: Map<string, TestMetricsArray>
}

export enum MetricType {
  NUM_RUNS = 0,
  NUM_FAILURES = 1,
  AVG_RUNTIME = 2,
  TOTAL_RUNTIME = 3,
  AVG_CORES = 4,
}

export async function fetchTestDateMetricData(
): Promise<TestDateMetricData[]> {
  const mockDataArray = Array(MockMetrics.length);
  MockMetrics.forEach((metric) => {
    mockDataArray.push({
      test_id: metric.test_id,
      test_name: metric.file_name,
      metrics: metric.metrics,
    });
  });
  return mockDataArray;
}
