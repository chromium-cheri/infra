// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, render } from '@testing-library/react';
import { MetricType, TestMetricsArray, TestVariantData } from '../../api/resources';
import MockMetrics from '../../utils/MockMetrics.json';
import ResourcesRow, { AggregatedMetrics, aggregateMetrics } from './ResourcesRow';

const mockMetricsWithData: Map<string, TestMetricsArray> =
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
            '2012-01-03': {
              'data': [
                {
                  metricType: 'NUM_RUNS' as MetricType,
                  metricValue: 4,
                },
                {
                  metricType: 'NUM_FAILURES' as MetricType,
                  metricValue: 4,
                },
                {
                  metricType: 'AVG_RUNTIME' as MetricType,
                  metricValue: 20,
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

const mockMetricWithFalseMetricType: Map<string, TestMetricsArray> =
new Map<string, TestMetricsArray>(
    Object.entries(
        {
          '2012-01-02': {
            'data': [
              {
                metricType: MetricType[MetricType.NUM_RUNS] as unknown as MetricType,
                metricValue: 2,
              },
              {
                metricType: 'NOT A REAL METRIC TYPE' as unknown as MetricType,
                metricValue: 2,
              },
            ],
          },
        },
    ),
);

const aggregatedResults: AggregatedMetrics = {
  avgCores: 2,
  avgRuntime: 11,
  numFailures: 6,
  numRuns: 6,
  totalRuntime: 4,
};

const mockVariant: TestVariantData[] = [
  {
    suite: 'suite',
    builder: 'builder',
    metrics: mockMetricsWithData,
  },
];

const testDateMetricData = {
  testId: MockMetrics[0].test_id,
  testName: MockMetrics[0].test_name,
  fileName: MockMetrics[0].file_name,
  metrics: mockMetricsWithData,
  variants: mockVariant,
};


describe('when rendering the ResourcesRow', () => {
  it('should render the TableRow and VariantRow', () => {
    const { getByTestId } = render(
        <table>
          <tbody>
            <ResourcesRow {...testDateMetricData}/>
          </tbody>
        </table>,
    );
    const button = getByTestId('clickButton');
    fireEvent.click(button);
    const tableRow = getByTestId('tableRowTest');
    const variantRow = getByTestId('variantRowTest');
    expect(variantRow).toBeInTheDocument();
    expect(tableRow).toBeInTheDocument();
  });
});

describe('when calling aggregateMetrics', () => {
  it('should return an object with correct aggregation', () => {
    expect(aggregateMetrics(mockMetricsWithData)).toEqual(aggregatedResults);
  });
  it('should throw an error if false metricType', () => {
    expect(() => aggregateMetrics(mockMetricWithFalseMetricType)).toThrow('No metric type found for data - ');
  });
});
