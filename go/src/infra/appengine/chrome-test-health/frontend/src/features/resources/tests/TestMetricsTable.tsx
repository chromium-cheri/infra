// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import Paper from '@mui/material/Paper';
import { useContext } from 'react';
import { MetricType, SortType } from '../../../api/resources';
import { formatNumber, formatTime } from '../../../utils/formatUtils';
import DataTable, { Column, PaginatorProps, Row } from '../../table/DataTable';
import { Node, TestMetricsContext } from './TestMetricsContext';

function TestMetricsTable() {
  const { data, lastPage, isLoading, api, params, datesToShow } = useContext(TestMetricsContext);

  function constructColumns() {
    const cols: Column[] = [];
    cols.push(
        {
          name: 'Test',
          width: '30%',
          align: 'left',
          isSortedBy: params.sort,
          currentSort: SortType.SORT_NAME,
          ascending: params.ascending,
          onclick: () => {
            if (params.sort === SortType.SORT_NAME) {
              api.updateAscending(!params.ascending);
            } else {
              api.updateSort(SortType.SORT_NAME);
            }
          },
          renderer: (_: Column, row: Row) => {
            return ((row as Node).name);
          },
        },
    );
    cols.push(
        {
          name: 'Test Suite',
          width: '20%',
          align: 'left',
          renderer: (_: Column, row: Row) => {
            return (row as Node).subname ? ((row as Node).subname) || '': '';
          },
        },
    );
    if (params.timelineView) {
      datesToShow.map((date, index) => {
        cols.push(
            {
              name: date,
              width: '120px',
              align: 'right',
              ascending: params.ascending,
              isSortedBy: params.sortIndex,
              currentSort: index,
              onclick: () => {
                if (index === params.sortIndex) {
                  api.updateAscending(!params.ascending);
                } else {
                  api.updateSortIndex(index);
                }
              },
              renderer: (col: Column, row: Row) => {
                return formatNumber(Number((row as Node).metrics.get(col.name)?.get(params.timelineMetric)));
              },
            },
        );
      });
      return cols;
    }

    const columns: [SortType, MetricType, string, (val:any) => string][] = [
      [SortType.SORT_NUM_RUNS, MetricType.NUM_RUNS, '# Runs', formatNumber],
      [SortType.SORT_NUM_FAILURES, MetricType.NUM_FAILURES, '# Failures', formatNumber],
      [SortType.SORT_AVG_RUNTIME, MetricType.AVG_RUNTIME, 'Avg Runtime', formatTime],
      [SortType.SORT_TOTAL_RUNTIME, MetricType.TOTAL_RUNTIME, 'Total Runtime', formatTime],
      [SortType.SORT_AVG_CORES, MetricType.AVG_CORES, 'Avg Cores', formatNumber],
    ];
    {columns.map(([sortType, metricType, name, format]) => (
      cols.push(
          {
            name: name,
            width: '120px',
            align: 'right',
            isSortedBy: params.sort,
            currentSort: sortType,
            ascending: params.ascending,
            onclick: () => {
              if (params.sort === sortType) {
                api.updateAscending(!params.ascending);
              } else {
                api.updateSort(sortType);
              }
            },
            renderer: (_: Column, row: Row) => {
              return format((row as Node).metrics.get(datesToShow[0])?.get(metricType));
            },
          },
      )
    ));}
    return cols;
  }

  const paginatorProps: PaginatorProps = {
    rowsPerPageOptions: [25, 50, 100, 200],
    count: lastPage ? (params.page * params.rowsPerPage): -1,
    rowsPerPage: params.rowsPerPage,
    page: params.page,
    onPageChange: (
        _: React.MouseEvent<HTMLButtonElement> | null,
        newPage: number,
    ) => {
      api.updatePage(newPage);
    },
    onChangeRowsPerPage: (
        event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
    ) => {
      api.updateRowsPerPage(Number(event.target.value));
    },
  };

  return (
    <Paper>
      <DataTable isLoading={isLoading} rows={data} columns={constructColumns()} showPaginator={!params.directoryView} paginatorProps={paginatorProps}/>
    </Paper>
  );
}

export default TestMetricsTable;
