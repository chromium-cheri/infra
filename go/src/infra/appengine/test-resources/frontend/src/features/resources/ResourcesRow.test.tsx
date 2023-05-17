// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, render } from '@testing-library/react';
import { MetricType, TestMetricsArray, TestVariantData } from '../../api/resources';
import MockMetrics from '../../utils/MockMetrics.json';
import ResourcesRow from './ResourcesRow';

const mockVariant: TestVariantData[] = [
  {
    suite: 'suite',
    builder: 'builder',
    metrics: new Map<string, TestMetricsArray>(
        Object.entries(
            {
              '01-02-2012': {
                'data': [
                  {
                    metric_type: MetricType.NUM_RUNS,
                    metric_value: 2,
                  },
                ],
              },
            },
        ),
    ),
  },
];

const testDateMetricData = {
  test_id: MockMetrics[0].test_id,
  test_name: MockMetrics[0].test_name,
  file_name: MockMetrics[0].file_name,
  metrics: new Map<string, TestMetricsArray>(
      Object.entries(
          {
            '01-02-2012': {
              'data': [
                {
                  metric_type: MetricType.NUM_RUNS,
                  metric_value: 2,
                },
              ],
            },
          },
      ),
  ),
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
