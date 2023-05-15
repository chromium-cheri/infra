// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render } from '@testing-library/react';
import { TestMetricsArray, fetchTestDateMetricData } from '@/api/resources';
import ResourcesRow from './ResourcesRow';

const fetchedMetrics = fetchTestDateMetricData();

const testDateMetricData = {
  test_id: fetchedMetrics[0].test_id,
  test_name: fetchedMetrics[0].test_name,
  file_name: fetchedMetrics[0].file_name,
  metrics: new Map<string, TestMetricsArray>(),
  variants: Array(1),
};

describe('when rendering the ResourcesRow', () => {
  it('should render the TableRow', () => {
    const { getByTestId } = render(
        <table>
          <tbody>
            <ResourcesRow {...testDateMetricData}/>
          </tbody>
        </table>,
    );
    const tableRow = getByTestId('tableRowTest');
    expect(tableRow).toBeInTheDocument();
  });
});
