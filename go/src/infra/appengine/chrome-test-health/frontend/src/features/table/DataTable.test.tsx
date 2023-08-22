// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import { MetricType } from '../../api/resources';
import { Node, Test } from '../resources/tests/TestMetricsContext';
import DataTable, { Column, PaginatorProps, Row } from './DataTable';

const mockMetricTypeToNum: Map<MetricType, number> = new Map<MetricType, number>(
    [
      [MetricType.NUM_RUNS, 1],
      [MetricType.NUM_FAILURES, 2],
      [MetricType.AVG_RUNTIME, 3],
      [MetricType.TOTAL_RUNTIME, 4],
      [MetricType.AVG_CORES, 5],
    ],
);

const mockMetrics: Map<string, Map<MetricType, number>> = new Map<string, Map<MetricType, number>>(
    [
      ['2023-01-01', mockMetricTypeToNum],
      ['2023-01-02', mockMetricTypeToNum],
      ['2023-01-03', mockMetricTypeToNum],
    ],
);

const tests: Test[] = [
  {
    id: 'testId',
    name: 'testName',
    fileName: 'fileName',
    metrics: mockMetrics,
    isExpandable: true,
    rows: [
      {
        id: 'v1',
        name: 'suite',
        subname: 'builder',
        metrics: mockMetrics,
        isExpandable: false,
        rows: [],
      } as Node,
      {
        id: 'v1',
        name: 'suite',
        subname: 'builder',
        metrics: mockMetrics,
        isExpandable: false,
        rows: [],
      } as Node,
    ],
  },
  {
    id: 'testId1',
    name: 'testName',
    fileName: 'fileName',
    metrics: mockMetrics,
    isExpandable: true,
    rows: [
      {
        id: 'v1',
        name: 'suite',
        subname: 'builder',
        metrics: mockMetrics,
        isExpandable: false,
        rows: [],
      },
      {
        id: 'v1',
        name: 'suite',
        subname: 'builder',
        metrics: mockMetrics,
        isExpandable: false,
        rows: [],
      },
    ],
  },
];

const columns: Column[] = [
  {
    name: 'Test',
    align: 'left',
    renderer: (_col: Column, _row: Row) => {
      return '';
    },
  },
  {
    name: 'Test2',
    align: 'left',
    renderer: (_col: Column, _row: Row) => {
      return '';
    },
  },
];

describe('when rendering the DataTable', () => {
  it('show no data screen if no data', () => {
    render(
        <DataTable rows={[]} columns={[]}/>,
    );
    expect(screen.getByText('No data available')).toBeInTheDocument();
    expect(screen.queryByTestId('tablePagination')).toBeNull();
  });
  it('show is loading', () => {
    render(
        <DataTable rows={[]} columns={[]} isLoading={true}/>,
    );
    expect(screen.getByText('Loading...')).toBeInTheDocument();
    expect(screen.queryByTestId('loading-bar')).toBeInTheDocument();
  });
  it('display table correctly', () => {
    const paginatorProps: PaginatorProps = {
      rowsPerPage: 5,
      rowsPerPageOptions: [5, 10],
      count: 5,
      page: 0,
      onChangeRowsPerPage(_event) {
        return;
      },
      onPageChange(_, _newPage) {
        return;
      },
    };
    render(
        <DataTable rows={tests} columns={columns} showPaginator={true} paginatorProps={paginatorProps}/>,
    );
    expect(screen.getByTestId('tableBody')).toBeInTheDocument();
    expect(screen.getByTestId('tablerow-testId')).toBeInTheDocument();
    expect(screen.getByTestId('tablerow-testId1')).toBeInTheDocument();
    expect(screen.getAllByTestId('columnHeaderTest')).toHaveLength(2);
    expect(screen.getByTestId('tablePagination')).toBeInTheDocument();
  });
});
