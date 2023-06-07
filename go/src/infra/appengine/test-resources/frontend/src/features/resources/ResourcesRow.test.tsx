// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, render } from '@testing-library/react';
import { MetricType, TestMetricsArray } from '../../api/resources';
import { mockMetricsWithData, testDateMetricData } from '../../utils/testUtils';
import ResourcesRow, { formatMetrics } from './ResourcesRow';

const mockMetricWithFalseMetricType: Map<string, TestMetricsArray> =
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
                metricType: 'NOT A REAL METRIC TYPE' as MetricType,
                metricValue: 2,
              },
            ],
          },
        },
    ),
);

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

describe('when calling formatMetrics', () => {
  it('should return 5 table cells for snapshot metrics', () => {
    const formattedMetrics = render(
        <table>
          <tbody>
            <tr>
              { formatMetrics(mockMetricsWithData) }
            </tr>
          </tbody>
        </table>,
    );
    expect(formattedMetrics.getAllByTestId('tableCell')).toHaveLength(5);
  });
  it('should throw an error if false metricType', () => {
    expect(() => formatMetrics(mockMetricWithFalseMetricType)).toThrow('No metric type found for data - ');
  });
});
