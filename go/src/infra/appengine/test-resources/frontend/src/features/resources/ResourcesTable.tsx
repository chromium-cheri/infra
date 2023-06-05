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
import dayjs from 'dayjs';
import { useContext, useEffect } from 'react';
import { useSearchParams } from 'react-router-dom';
import { FormControl, Grid, InputLabel, MenuItem, Select, TableFooter, TablePagination, TextField } from '@mui/material';
import { DatePicker, LocalizationProvider } from '@mui/x-date-pickers';
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import { formateDate } from '../../utils/formatUtils';
import MetricContext from '../../context/MetricContext';
import { MetricType, SortType, fetchTestMetrics } from '../../api/resources';
import ResourceRow from './ResourcesRow';
import styles from './ResourcesTable.module.css';

const PAGE = 'page';
const ROWS_PER_PAGE = 'rowsPerPage';
const FILTER = 'filter';
const DATE = 'date';
const PERIOD = 'period';

function ResourcesTable() {
  const metricsCtx = useContext(MetricContext);
  const [search, setSearchParams] = useSearchParams();
  const handleChangePage = (
      _: React.MouseEvent<HTMLButtonElement> | null,
      newPage: number,
  ) => {
    // console.error(rowsPerPage);
    search.set(PAGE, String(newPage));
    setSearchParams(search);
  };
  const handleChangeRowsPerPage = (
      event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    search.set(ROWS_PER_PAGE, event.target.value);
    setSearchParams(search);
  };
  const handleTextFieldChange = (event) => {
    search.set(FILTER, event.target.value);
    setSearchParams(search);
  };
  const handleDateChange = (event) => {
    search.set(DATE, formateDate(new Date(event)));
    setSearchParams(search);
  };
  const handlePeriodChange = (event) => {
    search.set(PERIOD, event.target.value);
    setSearchParams(search);
  };
  useEffect(() => {
    if (!search.get(ROWS_PER_PAGE)) {
      search.set(ROWS_PER_PAGE, '5');
      rowsPerPage = 5;
    }
    if (!search.get(PAGE)) {
      search.set(PAGE, '0');
      page = 0;
    }
    if (!search.get(PERIOD)) {
      search.set(PERIOD, '0');
      period = '0';
    }
    if (!search.get(DATE)) {
      search.set(DATE, formateDate(new Date()));
      date = formateDate(new Date());
    }
    setSearchParams(search);
  }, []);

  let filter = search.get(FILTER);
  let page = Number(search.get(PAGE));
  let rowsPerPage = Number(search.get(ROWS_PER_PAGE));
  let date = search.get(DATE);
  let period = search.get(PERIOD);

  useEffect(() => {
    page = Number(search.get(PAGE));
    rowsPerPage = Number(search.get(ROWS_PER_PAGE));
    filter = search.get(FILTER);
    date = search.get(DATE);
    period = search.get(PERIOD);
    fetchTestMetrics({
      'component': 'Blink',
      'period': Number(period),
      'dates': [date],
      'metrics': [
        MetricType.NUM_RUNS,
        MetricType.AVG_RUNTIME,
        MetricType.TOTAL_RUNTIME,
        MetricType.NUM_FAILURES,
        // MetricType.AVG_CORES,
      ],
      'filter': filter,
      'page_offset': page,
      'page_size': rowsPerPage,
      'sort': { metric: SortType.SORT_NAME, ascending: true },
    }).then((resp) => {
      metricsCtx?.setMetrics(resp);
    });
  }, [JSON.stringify(metricsCtx), search]);

  return (
    <>
      <Grid container className={styles.formContainer} gap={3}>
        <Grid item xs={3}>
          <TextField fullWidth label="Filter" variant="standard" onChange={handleTextFieldChange}/>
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
              <MenuItem value={2}>Month</MenuItem>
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
              defaultValue={dayjs(new Date())}
              slotProps={{ textField: { variant: 'standard' } }}
            />
          </LocalizationProvider>
        </Grid>
      </Grid>
      <TableContainer component={Paper}>
        <Table sx={{ minWidth: 650 }} size="small" aria-label="simple table">
          <TableHead>
            <TableRow>
              <TableCell>Test</TableCell>
              <TableCell align="right">Test Suite</TableCell>
              <TableCell align="right"># Runs</TableCell>
              <TableCell align="right"># Failures</TableCell>
              <TableCell align="right">Avg Runtime</TableCell>
              <TableCell align="right">Total Runtime</TableCell>
              <TableCell align="right">Avg Cores</TableCell>
            </TableRow>
          </TableHead>
          {metricsCtx?.testMetricsResponse?.tests ?
          <TableBody>
            {metricsCtx.testMetricsResponse.tests.map((row) => (
              <ResourceRow key={row.testId} {...row}/>
            ))}
          </TableBody> : null
          }
          <TableFooter>
            <TableRow>
              <TablePagination
                data-testid="tableRowTest"
                rowsPerPageOptions={[5, 10, 25, 50]}
                count={metricsCtx?.testMetricsResponse?.lastPage ? metricsCtx?.testMetricsResponse?.tests?.length + (page * rowsPerPage): -1}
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
