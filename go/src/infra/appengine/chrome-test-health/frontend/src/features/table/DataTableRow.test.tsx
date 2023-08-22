// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, render, screen } from '@testing-library/react';
import { MetricType } from '../../api/resources';
import { Test } from '../resources/tests/TestMetricsContext';
import DataTableRow from './DataTableRow';
import { Column, Row } from './DataTable';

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

const columns: Column[] = [
  {
    name: 'Test',
    width: '1px',
    align: 'left',
    renderer: (_: Column, _1: Row) => {
      return '';
    },
  },
  {
    name: 'Test2',
    width: '1px',
    align: 'left',
    renderer: (_: Column, _1: Row) => {
      return '';
    },
  },
];


describe('when rendering the DataTableRow', () => {
  it('should render a single row', () => {
    const test: Test = {
      id: 'testId',
      name: 'testName',
      fileName: 'fileName',
      metrics: mockMetrics,
      isLeaf: true,
      nodes: [],
    };
    render(
        <table>
          <tbody>
            <DataTableRow row={test} depth={0} columns={columns}/>
          </tbody>
        </table>,
    );
    const tableRow = screen.getByTestId('tablerow-testId');
    expect(tableRow).toBeInTheDocument();
  });
  it('should render expandable rows', () => {
    const test: Test = {
      id: 'testId',
      name: 'testName',
      fileName: 'fileName',
      metrics: mockMetrics,
      isLeaf: false,
      nodes: [
        {
          id: 'v1',
          name: 'suite',
          subname: 'builder',
          metrics: mockMetrics,
          isLeaf: true,
          nodes: [],
        },
        {
          id: 'v2',
          name: 'suite',
          subname: 'builder',
          metrics: mockMetrics,
          isLeaf: true,
          nodes: [],
        },
      ],
    };

    render(
        <table>
          <tbody>
            <DataTableRow row={test} depth={0} columns={columns}/>
          </tbody>
        </table>,
    );
    const testRow = screen.getByTestId('tablerow-testId');
    expect(testRow).toBeInTheDocument();
    expect(testRow.getAttribute('data-depth')).toEqual('0');

    const button = screen.getByTestId('clickButton-testId');
    fireEvent.click(button);

    const v1Row = screen.getByTestId('tablerow-v1');
    expect(v1Row).toBeInTheDocument();
    expect(v1Row.getAttribute('data-depth')).toEqual('1');

    expect(screen.getByTestId('tablerow-v2')).toBeInTheDocument();
  });
  it('should render correct number of columns', async () => {
    const test: Test = {
      id: 'testId',
      name: 'testName',
      fileName: 'fileName',
      metrics: mockMetrics,
      isLeaf: false,
      nodes: [
        {
          id: 'v1',
          name: 'suite',
          subname: 'builder',
          metrics: mockMetrics,
          isLeaf: true,
          nodes: [],
        },
        {
          id: 'v2',
          name: 'suite',
          subname: 'builder',
          metrics: mockMetrics,
          isLeaf: true,
          nodes: [],
        },
      ],
    };
    render(
        <table>
          <tbody>
            <DataTableRow row={test} depth={0} columns={columns}/>
          </tbody>
        </table>,
    );
    expect(screen.getAllByTestId('tableCell')).toHaveLength(2);
  });
});
