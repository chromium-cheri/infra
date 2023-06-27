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
import { Button, TableFooter, TablePagination } from '@mui/material';
import { SortType } from '../../api/resources';
import { MetricsContext } from '../context/MetricsContext';
import ResourcesRow from './ResourcesRow';
import styles from './ResourcesTable.module.css';

function ResourcesTable() {
  const { tests, lastPage, api, params } = useContext(MetricsContext);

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

  const handleButtonClick = (event) => {
    if (Number(params.sort) as SortType === event as SortType) {
      if (params.ascending === 'true') {
        api.updateAscending('false');
      } else {
        api.updateAscending('true');
      }
    } else {
      api.updateSort(event);
      api.updateAscending('true');
    }
  };

  return (
    <>
      <TableContainer component={Paper}>
        <Table sx={{ minWidth: 650 }} size="small" aria-label="simple table">
          <TableHead>
            <TableRow className={styles.headerRow}>
              <TableCell component="th" align="left">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(0);
                }
                }
                >
                  Test
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '0' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '0' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
              <TableCell component="th" align="right">
                Test Suite
              </TableCell>
              <TableCell component="th" align="right">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(1);
                }
                }
                >
                  # Runs
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '1' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '1' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
              <TableCell component="th" align="right">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(2);
                }
                }
                >
                  # Failures
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '2' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '2' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
              <TableCell component="th" align="right">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(3);
                }
                }
                >
                  Avg Runtime
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '3' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '3' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
              <TableCell component="th" align="right">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(4);
                }
                }
                >
                  Total Runtime
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '4' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '4' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
              <TableCell component="th" align="right">
                <Button className={styles.filterButtonText} onClick={() => {
                  handleButtonClick(5);
                }
                }
                >
                  Avg Cores
                  {
                  params.ascending === 'true' ?
                    <ArrowDownwardIcon className={String(params.sort) === '5' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={String(params.sort) === '5' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
            </TableRow>
          </TableHead>
          {tests ?
          <TableBody data-testid="tableBody">
            {tests.map((row) => (
              <ResourcesRow
                key={row.testId} {
                  ...{
                    test: row,
                    lastPage: lastPage,
                  }
                }/>
            ))}
          </TableBody> : null
          }
          <TableFooter>
            <TableRow>
              <TablePagination
                data-testid="tableRowTest"
                rowsPerPageOptions={[5, 10, 25, 50]}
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

export default ResourcesTable;
