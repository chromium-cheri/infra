// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, render } from '@testing-library/react';
import { mockMetrics, resoucresRowProps } from '../../utils/testUtils';
import ResourcesRow, { displayMetrics } from './ResourcesRow';


describe('when rendering the ResourcesRow', () => {
  it('should render the TableRow and VariantRow', () => {
    const { getByTestId, getAllByTestId } = render(
        <table>
          <tbody>
            <ResourcesRow {...resoucresRowProps}/>
          </tbody>
        </table>,
    );
    const button = getByTestId('clickButton');
    fireEvent.click(button);
    const tableRow = getByTestId('tableRowTest');
    const variantRow = getAllByTestId('variantRowTest');
    expect(variantRow).toHaveLength(2);
    expect(tableRow).toBeInTheDocument();
  });
});

describe('when calling formatMetrics', () => {
  it('should return 5 table cells for snapshot metrics', () => {
    const formattedMetrics = render(
        <table>
          <tbody>
            <tr>
              { displayMetrics(mockMetrics) }
            </tr>
          </tbody>
        </table>,
    );
    expect(formattedMetrics.getAllByTestId('tableCell')).toHaveLength(5);
  });
});
