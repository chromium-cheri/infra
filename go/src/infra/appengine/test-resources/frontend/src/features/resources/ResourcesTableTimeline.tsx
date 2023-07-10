// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { LinearProgress, Paper, Table, TableBody, TableCell, TableContainer, TableFooter, TableHead, TablePagination, TableRow } from '@mui/material';
import { useContext } from 'react';
import MetricsContext from '../context/MetricsContext';
import { Period } from '../../api/resources';
import { formatDate } from '../../utils/formatUtils';
import styles from './ResourcesTable.module.css';
import ResourcesRowTimeline from './ResourcesRowTimeline';
import { tableMessageBoard } from './ResourcesTable';

function ResourcesTableTimeline() {
  const { isLoading, params, tests, lastPage, api } = useContext(MetricsContext);

  function createHeader() {
    const headerArr = [] as JSX.Element[];
    for (let x = 4; x >= 0; x--) {
      headerArr.push(
          <TableCell component="th" align="right">
            {formatDate(new Date(new Date().setDate(new Date(params.date).getDate() - (x * (params.period === Period.DAY ? 1 : 7)))))}
          </TableCell>,
      );
    }
    return headerArr;
  }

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

  return (
    <>
      <TableContainer component={Paper}>
        <LinearProgress sx={{ visibility: isLoading ? 'visible' : 'hidden' }} data-testid='loading-bar'/>
        <Table sx={{ minWidth: 650 }} size="small" aria-label="simple table">
          <TableHead>
            <TableRow className={styles.headerRow}>
              <TableCell component="th" align="left">
                Test
              </TableCell>
              <TableCell component="th" align="right">
                Test Suite
              </TableCell>
              {createHeader()}
            </TableRow>
          </TableHead>
          <TableBody data-testid="tableBody">
            {tests.length > 0 ?
             tests.map((row) => (
               <ResourcesRowTimeline
                 key={row.testId} {
                   ...{
                     test: row,
                   }
                 }/>
             )) : tableMessageBoard(isLoading ? 'Loading...' : 'No data available')}
          </TableBody>
          <TableFooter>
            <TableRow>
              <TablePagination
                data-testid="tableRowTest"
                rowsPerPageOptions={[25, 50, 100, 200]}
                count={lastPage ? (params.page * params.rowsPerPage): -1}
                rowsPerPage={params.rowsPerPage}
                page={params.page}
                onPageChange={handleChangePage}
                onRowsPerPageChange={handleChangeRowsPerPage}
              />
            </TableRow>
          </TableFooter>
        </Table>
      </TableContainer>
    </>
  );
}

export default ResourcesTableTimeline;
