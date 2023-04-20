// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import ResourcesTable from './ResourcesTable';

jest.mock('@mui/material/TableContainer', () => {
    const TableContainer = () => <div data-testid="Table-page" />;
    return TableContainer;
  });

describe('when rendering the ResourcesTable', () => {
    it('should render the TableContainer', () => {
      render(<ResourcesTable />);
      expect(screen.getByTestId('Table-page')).toBeInTheDocument();
    });
  });
  