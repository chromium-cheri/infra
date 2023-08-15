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
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward';
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward';
import { Box, Button, LinearProgress } from '@mui/material';
import styles from '../resources/tests/TestMetricsTable.module.css';
import TestMetricsRow from '../resources/tests/TestMetricsRow';
import { Node } from '../resources/tests/TestMetricsContext';

export interface DataTableProps {
  rows: Row[],
  columns: Column[],
  isLoading?: boolean,
  showPaginator?: boolean,
}

export interface Row {
  isExpandable?: boolean,
  id: string,
  data: Node,
}

export interface Column {
  name: string,
  renderer?: (column: Column, row: Row) => JSX.Element,
  width: string,
  align: any,
  isSortedBy?: any,
  currentSort?: any,
  ascending?: boolean,
  onclick?: () => void,
}

function showAscDescArrow(sortedBy: any, currentSort: any, ascending: boolean | undefined) {
  return (
    ascending ?
          <ArrowUpwardIcon className={sortedBy === currentSort ? styles.icon : styles.iconNoShow}/> :
          <ArrowDownwardIcon className={sortedBy === currentSort ? styles.icon : styles.iconNoShow}/>
  )
}

function columnHeader(column: Column): JSX.Element {
  return (
    <TableCell component="th" align={column.align} sx={{ width: column.width }}>
      {!column.onclick ? <p>{column.name}</p> :
      <Button
        className={styles.filterButtonText}
        onClick={ () => {
          {column.onclick ? column.onclick() : null}
        } }
      >
        {column.name}
        {
          column.isSortedBy !== undefined ? showAscDescArrow(column.isSortedBy, column.currentSort, column.ascending) : null
        }
      </Button>
    }
    </TableCell>
  );
}

function messageRow(colSpan: number, message: string): JSX.Element {
  return (
    <TableRow>
      <TableCell colSpan={colSpan} align="center" className={styles.tableMessage}>
        {message}
      </TableCell>
    </TableRow>
  );
}


function DataTable(props: DataTableProps) {
  // const { data, lastPage, isLoading, api, params, datesToShow } = useContext(TestMetricsContext);

  return (
    <>
      <TableContainer component={Paper} sx={{ position: 'relative' }}>
        <LinearProgress sx={{ visibility: props.isLoading ? 'visible' : 'hidden' }} data-testid='loading-bar'/>
        <Box className={styles.loadingDimmer} sx={{ visibility: props.isLoading? 'visible' : 'hidden' }}></Box>
        <Table sx={{ minWidth: 650 }} size="small" aria-label="simple table">
          <TableHead>
            <TableRow className={styles.headerRow}>
              {props.columns.map((column) => columnHeader(column))}
            </TableRow>
          </TableHead>
          <TableBody data-testid="tableBody">
            {props.rows.length > 0 ?
             props.rows.map(
                 (row) => <TestMetricsRow key={row.id} data={row.data} depth={0}/>,
             ) : messageRow(props.columns.length, props.isLoading ? 'Loading...' : 'No data available')}
          </TableBody>
          {/* {params.directoryView ? null : (
          <TableFooter>
            <TableRow>
              <TablePagination
                data-testid="tablePagination"
                rowsPerPageOptions={[25, 50, 100, 200]}
                count={lastPage ? (params.page * params.rowsPerPage): -1}
                rowsPerPage={params.rowsPerPage}
                page={params.page}
                onPageChange={handleChangePage}
                onRowsPerPageChange={handleChangeRowsPerPage}
                showFirstButton
              />
            </TableRow>
          </TableFooter>
          )} */}
        </Table>
      </TableContainer>
    </>
  );
}

export default DataTable;
