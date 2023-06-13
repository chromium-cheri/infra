// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render } from '@testing-library/react';
import { mockTestVariant } from '../../utils/testUtils';
import VariantRow from './VariantRow';

describe('when rendering the VariantRow', () => {
  it('should render the TableCell with variantRowCellTest id', () => {
    const { getByTestId } = render(
        <table>
          <tbody>
            <VariantRow {...{ variant: mockTestVariant, tableKey: 1 }}/>
          </tbody>
        </table>,
    );
    const variantCellRow = getByTestId('variantRowCellTest');
    expect(variantCellRow).toBeInTheDocument();
  });
});
