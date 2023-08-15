// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import Table from '@mui/material/Table';
import TableBody from '@mui/material/TableBody';
import TableCell from '@mui/material/TableCell';
import TableContainer from '@mui/material/TableContainer';
import TableHead from '@mui/material/TableHead';
import TableRow from '@mui/material/TableRow';
import Paper from '@mui/material/Paper';
import { useContext } from 'react';
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward';
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward';
import { Button, LinearProgress, TablePagination } from '@mui/material';
import { SortType } from '../../../api/resources';
import DataTable, { Column, Row } from '../../table/DataTable';
import { TestMetricsContext, convertToSortIndex } from './TestMetricsContext';
import TestMetricsRow from './TestMetricsRow';
import styles from './TestMetricsTable.module.css';

function TestMetricsTable() {
  const { data, lastPage, isLoading, api, params, datesToShow } = useContext(TestMetricsContext);

  const row : Row[] = [];
  data.forEach((element) => {
    row.push(
        {
          isExpandable: element.nodes.length > 0,
          id: element.id,
          data: element,
        },
    );
  });

  const handleChangePage = (
      _: React.MouseEvent<HTMLButtonElement> | null,
      newPage: number,
  ) => {
    api.updatePage(newPage);
  };
  const handleChangeRowsPerPage = (
      event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    api.updateRowsPerPage(Number(event.target.value));
  };

  const handleSortType = (event) => {
    if (params.sort === event as SortType) {
      api.updateAscending(!params.ascending);
    } else {
      api.updateSort(event);
    }
  };

  const handleSortDate = (date) => {
    if (date === datesToShow[params.sortIndex]) {
      api.updateAscending(!params.ascending);
    } else {
      api.updateSortIndex(convertToSortIndex(datesToShow, date));
    }
  };

  function sortableColumnLabel(sortType: SortType, colName: string) {
    return (
      <Button
        className={styles.filterButtonText}
        onClick={() => {
          handleSortType(sortType);
        }
        }
      >
        {colName}
        {
        params.ascending ?
          <ArrowUpwardIcon className={params.sort === sortType ? styles.icon : styles.iconNoShow}/> :
          <ArrowDownwardIcon className={params.sort === sortType ? styles.icon : styles.iconNoShow}/>
        }
      </Button>
    );
  }

  function sortableDateColumn(date: string) {
    return (
      <Button
        className={styles.filterButtonText}
        onClick={() => {
          handleSortDate(date);
        }
        }
      >
        {date}
        {
        params.sort !== SortType.SORT_NAME ? (params.ascending ?
        <ArrowUpwardIcon className={datesToShow[params.sortIndex] === date ? styles.icon : styles.iconNoShow}/> :
        <ArrowDownwardIcon className={datesToShow[params.sortIndex] === date ? styles.icon : styles.iconNoShow}/>) :
        null}
      </Button>
    );
  }

  function tableMessageBoard(message: string) {
    return (
      <TableRow>
        <TableCell colSpan={7} align="center" className={styles.tableCellNoData}>
          {message}
        </TableCell>
      </TableRow>
    );
  }

  function displayHeader() {
    if (params.timelineView) {
      return (
        <>
          {datesToShow.map((date) => (
            <TableCell key={date} component="th" align="right" data-testid="timelineHeader"
              sx={{ whiteSpace: 'nowrap', width: '8%', minWidth: '100px', maxWidth: '140px' }}>
              {sortableDateColumn(date)}
            </TableCell>
          ))}
        </>
      );
    }
    const columns: [SortType, string][] = [
      [SortType.SORT_NUM_RUNS, '# Runs'],
      [SortType.SORT_NUM_FAILURES, '# Failures'],
      [SortType.SORT_AVG_RUNTIME, 'Avg Runtime'],
      [SortType.SORT_TOTAL_RUNTIME, 'Total Runtime'],
      [SortType.SORT_AVG_CORES, 'Avg Cores'],
    ];
    return (
      <>
        {columns.map(([sortType, name]) => (
          <TableCell key={name} component="th" align="right"
            sx={{ whiteSpace: 'nowrap', width: '8%', minWidth: '100px', maxWidth: '140px' }}>
            {sortableColumnLabel(sortType, name)}
          </TableCell>
        ))}
      </>
    );
  }
  // function sortableColumnLabel(sortType: SortType, colName: string) {
  //   return (
  //     <Button
  //       className={styles.filterButtonText}
  //       onClick={() => {
  //         handleSortType(sortType);
  //       }
  //       }
  //     >
  //       {colName}
  //       {
  //       params.ascending ?
  //         <ArrowUpwardIcon className={params.sort === sortType ? styles.icon : styles.iconNoShow}/> :
  //         <ArrowDownwardIcon className={params.sort === sortType ? styles.icon : styles.iconNoShow}/>
  //       }
  //     </Button>
  //   );
  // }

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
        },
    );
    cols.push(
        {
          name: 'Test Suite',
          width: '20%',
          align: 'left',
        },
    );
    if (params.timelineView) {
      datesToShow.map((date) => {
        cols.push(
            {
              name: date,
              width: '120px',
              align: 'right',
              onclick: () => {
                if (date === datesToShow[params.sortIndex]) {
                  api.updateAscending(!params.ascending);
                } else {
                  api.updateSortIndex(convertToSortIndex(datesToShow, new Date(date)));
                }
              },
            },
        );
      });
      return cols;
    }
    const columns: [SortType, string][] = [
      [SortType.SORT_NUM_RUNS, '# Runs'],
      [SortType.SORT_NUM_FAILURES, '# Failures'],
      [SortType.SORT_AVG_RUNTIME, 'Avg Runtime'],
      [SortType.SORT_TOTAL_RUNTIME, 'Total Runtime'],
      [SortType.SORT_AVG_CORES, 'Avg Cores'],
    ];
    {columns.map(([sortType, name]) => (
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
          },
      )
    ));}
    return cols;
  }

  return (
    <Paper>
      <TableContainer sx={{
        maxHeight: 'calc(100vh - ' + (params.directoryView ? '164' : '214') + 'px)',
      }}>
        <LinearProgress sx={{ visibility: isLoading ? 'visible' : 'hidden' }} data-testid='loading-bar'/>
        <Table stickyHeader size="small" aria-label="simple table">
          <TableHead>
            <TableRow className={styles.headerRow}>
              <TableCell component="th" align="left" sx={{ width: '30%' }}>
                {sortableColumnLabel(SortType.SORT_NAME, 'Test')}
              </TableCell>
              <TableCell component="th" align="left" sx={{ width: '20%' }}>
                Test Suite
              </TableCell>
              {displayHeader()}
            </TableRow>
          </TableHead>
          <TableBody data-testid="tableBody">
            {data.length > 0 ?
             data.map(
                 (row) => <TestMetricsRow key={row.id} data={row} depth={0}/>,
             ) : tableMessageBoard(isLoading ? 'Loading...' : 'No data available')}
          </TableBody>
        </Table>
      </TableContainer>
      {params.directoryView ? null : (
          <TablePagination
            data-testid="tablePagination"
            rowsPerPageOptions={[25, 50, 100, 200]}
            component="div"
            count={lastPage ? (params.page * params.rowsPerPage): -1}
            rowsPerPage={params.rowsPerPage}
            page={params.page}
            onPageChange={handleChangePage}
            onRowsPerPageChange={handleChangeRowsPerPage}
            showFirstButton
            sx={{ borderTop: 1, borderColor: 'grey.300' }}
          />
      )}
      <DataTable rows={row} columns={constructColumns()}/>
    </Paper>
  );
}

export default TestMetricsTable;
