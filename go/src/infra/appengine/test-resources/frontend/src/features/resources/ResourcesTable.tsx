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
import { useSearchParams } from 'react-router-dom';
import { useContext, useEffect } from 'react';
import { Button, FormControl, Grid, InputLabel, MenuItem, Select, TableFooter, TablePagination, TextField } from '@mui/material';
import { DatePicker, LocalizationProvider } from '@mui/x-date-pickers';
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import ArrowUpwardIcon from '@mui/icons-material/ArrowUpward';
import ArrowDownwardIcon from '@mui/icons-material/ArrowDownward';
import dayjs from 'dayjs';
import { MetricsContext } from '../context/MetricsContext';
import { formatDate } from '../../utils/formatUtils';
import { Period, SortType } from '../../api/resources';
import styles from './ResourcesTable.module.css';
import ResourceRow from './ResourcesRow';

export const PAGE = 'page';
export const ROWS_PER_PAGE = 'rowsPerPage';
export const FILTER = 'filter';
export const DATE = 'date';
export const PERIOD = 'period';
export const SORT_BY = 'sort';
export const ASCENDING = 'ascending';

function ResourcesTable() {
  const { tests, lastPage } = useContext(MetricsContext);
  const [search, setSearchParams] = useSearchParams();


  const handleChangePage = (
      _: React.MouseEvent<HTMLButtonElement> | null,
      newPage: number,
  ) => {
    search.set(PAGE, String(newPage));
    setSearchParams(search);
  };
  const handleChangeRowsPerPage = (
      event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    search.set(ROWS_PER_PAGE, event.target.value);
    setSearchParams(search);
    console.error(page, rowsPerPage);
  };
  const handleTextFieldChange = (event) => {
    search.set(FILTER, event.target.value);
    search.set(PAGE, '0');
    setSearchParams(search);
  };
  const handleDateChange = (event) => {
    search.set(DATE, formatDate(new Date(event)));
    search.set(PAGE, '0');
    setSearchParams(search);
  };
  const handlePeriodChange = (event) => {
    search.set(PERIOD, event.target.value);
    setSearchParams(search);
  };

  useEffect(() => {
    if (!search.get(ROWS_PER_PAGE)) {
      search.set(ROWS_PER_PAGE, '5');
    }
    if (!search.get(PAGE)) {
      search.set(PAGE, '0');
    }
    if (!search.get(PERIOD)) {
      search.set(PERIOD, '0');
    }
    if (!search.get(DATE)) {
      search.set(DATE, formatDate(new Date()));
    }
    if (!search.get(FILTER)) {
      search.set(FILTER, '');
    }
    if (!search.get(SORT_BY)) {
      search.set(SORT_BY, '0');
    }
    if (!search.get(ASCENDING)) {
      search.set(ASCENDING, 'true');
    }
    setSearchParams(search);
  }, []);

  const page = Number(search.get(PAGE));
  const rowsPerPage = Number(search.get(ROWS_PER_PAGE)) ? Number(search.get(ROWS_PER_PAGE)) : 5;
  const period = Number(search.get(PERIOD)) as Period;
  const filter = search.get(FILTER) ? search.get(FILTER) : '';

  const handleButtonClick = (event) => {
    if (Number(search.get(SORT_BY)) as SortType === event as SortType) {
      if (search.get(ASCENDING) === 'true') {
        search.set(ASCENDING, 'false');
      } else {
        search.set(ASCENDING, 'true');
      }
    } else {
      search.set(SORT_BY, event);
      search.set(ASCENDING, 'true');
    }
    setSearchParams(search);
  };

  // If we have week selected as the period, disable everything but Sundays
  const handleShouldDisableDate = (date) => {
    if (search.get(PERIOD) === '1') {
      return date.day() !== 0;
    }
    return false;
  };

  return (
    <>
      <Grid container className={styles.formContainer} gap={3}>
        <Grid item xs={3}>
          <TextField
            fullWidth
            label="Filter"
            variant="standard"
            onChange={handleTextFieldChange}
            value={filter}
          />
        </Grid>
        <Grid item xs={.7}>
          <FormControl fullWidth variant="standard">
            <InputLabel shrink={true}>Period</InputLabel>
            <Select
              value={period}
              label="Period"
              onChange={handlePeriodChange}
            >
              <MenuItem value={0}>Day</MenuItem>
              <MenuItem value={1}>Week</MenuItem>
            </Select>
          </FormControl>
        </Grid>
        <Grid item xs={2}>
          <LocalizationProvider dateAdapter={AdapterDayjs}>
            <DatePicker
              label="Date"
              disableFuture
              onChange={handleDateChange}
              format="YYYY-MM-DD"
              defaultValue={dayjs(search.get(DATE))}
              slotProps={{ textField: { variant: 'standard' } }}
              shouldDisableDate={handleShouldDisableDate}
            />
          </LocalizationProvider>
        </Grid>
      </Grid>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '0' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '0' ? styles.icon : styles.iconNoShow}/>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '1' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '1' ? styles.icon : styles.iconNoShow}/>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '2' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '2' ? styles.icon : styles.iconNoShow}/>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '3' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '3' ? styles.icon : styles.iconNoShow}/>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '4' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '4' ? styles.icon : styles.iconNoShow}/>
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
                  search.get(ASCENDING) === 'true' ?
                    <ArrowDownwardIcon className={search.get(SORT_BY) === '5' ? styles.icon : styles.iconNoShow}/> :
                    <ArrowUpwardIcon className={search.get(SORT_BY) === '5' ? styles.icon : styles.iconNoShow}/>
                  }
                </Button>
              </TableCell>
            </TableRow>

          </TableHead>
          {tests ?
          <TableBody data-testid="tableBody">
            {tests.map((row) => (
              <ResourceRow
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
                count={lastPage ? (page * rowsPerPage): -1}
                rowsPerPage={rowsPerPage}
                page={page}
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
