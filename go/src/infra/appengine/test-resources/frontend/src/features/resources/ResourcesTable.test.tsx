// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { MetricContext, Api } from '../context/MetricContext';
import { mockMetricsWithData } from '../../utils/testUtils';
import ResourcesTable from './ResourcesTable';

// Mock api. We will just test if they are called.
const api : Api = {
  updatePage: () => {
    // do nothing.
  },
  updateFilter: () => {
    // do nothing.
  },
  updateDate: () => {
    // do nothing.
  },
  updatePeriod: () => {
    // do nothing.
  },
  updateRowsPerPage: () => {
    // do nothing.
  },
  updateComponent: () => {
    // do nothing.
  },
  initialize: () => {
    // do nothing.
  },
};

const testMetricsResponse = {
  tests: [
    {
      'testId': '1',
      'testName': 'test_name_1',
      'fileName': 'file_name_1',
      'metrics': mockMetricsWithData,
      'variants': [
        {
          'suite': 'suite',
          'builder': 'builder',
          'metrics': mockMetricsWithData,
        },
      ],
    },
  ],
  last_page: false,
};


describe('when rendering the ResourcesTable', () => {
  it('should render the TableContainer', () => {
    const spy = jest.spyOn(api, 'initialize');
    render(
        <BrowserRouter>
          <MetricContext.Provider value= {{ testMetricsResponse, api }}>
            <ResourcesTable />
          </MetricContext.Provider>
        </BrowserRouter>,
    );
    expect(spy).toBeCalledTimes(1);
    expect(screen.getByTestId('tableBody')).toBeInTheDocument();
    expect(screen.getByText('Test Suite')).toBeInTheDocument();
    expect(screen.getByText('# Runs')).toBeInTheDocument();
    expect(screen.getByText('# Failures')).toBeInTheDocument();
    expect(screen.getByText('Avg Runtime')).toBeInTheDocument();
    expect(screen.getByText('Total Runtime')).toBeInTheDocument();
    expect(screen.getByText('Avg Cores')).toBeInTheDocument();
  });
});
