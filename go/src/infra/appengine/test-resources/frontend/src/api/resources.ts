// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

export interface TestDateMetricData {
  test_id: string,
  test_name: string,
  file_name: string,
  date: string,
  metrics: Map<string, TestMetricsArray>,
  variants: TestVariantData[]
}

interface TestMetricsArray {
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
  const mockDataArray = Array(10);
  for (let i = 0; i < mockDataArray.length; i++) {
    mockDataArray[i] = {
      test_id: 'test_id',
      test_name: i,
      file_name: 'file_name',
      date: 'date',
      metrics: new Map<string, TestMetricsArray>(
          [
            [
              '1', {
                data: [
                  {
                    metric_type: MetricType.AVG_CORES, metric_value: 2,
                  },
                ],
              },
            ],
          ],
      ),
      variants: [
        {
          suite: 'suite',
          builder: 'builder',
          metrics: new Map<string, TestMetricsArray>(
              [
                [
                  '1', {
                    data: [
                      {
                        metric_type: MetricType.AVG_CORES, metric_value: 2,
                      },
                    ],
                  },
                ],
              ],
          ),
        },
      ],
    };
  }
  return mockDataArray;
}
