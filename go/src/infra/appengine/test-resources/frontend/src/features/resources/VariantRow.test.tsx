// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render } from "@testing-library/react";
import VariantRow, { VariantRowArgs } from "./VariantRow";

const variantRowArgs: VariantRowArgs = {
    metric: new Map(),
    builder: 'builder',
    suite: 'suite',
};

describe('when rendering the VariantRow', () => {
    it('should render the TableCell with variantRowCellTest id', () => {
      const { getByTestId } = render(
        <table>
          <tbody>
            <tr>
                <VariantRow {...variantRowArgs}/>
            </tr>
          </tbody>
        </table>
      );
      const variantCellRow = getByTestId('variantRowCellTest');
      expect(variantCellRow).toBeInTheDocument();
    });
  });