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
import { AdapterDayjs } from '@mui/x-date-pickers/AdapterDayjs';
import { DatePicker, LocalizationProvider } from '@mui/x-date-pickers';
import { FormControl, Grid, InputLabel, MenuItem, Select, TableFooter, TablePagination, TextField } from '@mui/material';
import { useSearchParams } from 'react-router-dom';
import { formatDate } from '../../utils/formatUtils';
import { MetricContext } from '../context/MetricContext';
import { Period } from '../../api/resources';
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
    page = newPage;
    search.set(PAGE, String(newPage));
    setSearchParams(search);
    metricsCtx?.api.updatePage(page);
  };
  const handleChangeRowsPerPage = (
      event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>,
  ) => {
    rowsPerPage = Number(event.target.value);
    search.set(ROWS_PER_PAGE, event.target.value);
    setSearchParams(search);
    metricsCtx?.api.updateRowsPerPage(rowsPerPage);
  };
  const handleTextFieldChange = (event) => {
    filter = event.target.value;
    search.set(FILTER, event.target.value);
    setSearchParams(search);
    metricsCtx?.api.updateFilter(filter || '');
  };
  const handleDateChange = (event) => {
    date = formatDate(new Date(event));
    search.set(DATE, date);
    setSearchParams(search);
    metricsCtx?.api.updateDate(date);
  };
  const handlePeriodChange = (event) => {
    period = Number(event.target.value) as Period;
    search.set(PERIOD, event.target.value);
    setSearchParams(search);
    metricsCtx?.api.updatePeriod(period as Period);
  };

  useEffect(() => {
    metricsCtx?.api.initialize();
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
      period = 0 as Period;
    }
    if (!search.get(DATE)) {
      search.set(DATE, formatDate(new Date()));
      date = formatDate(new Date());
    }
    setSearchParams(search);
  }, []);

  let filter = search.get(FILTER);
  let page = Number(search.get(PAGE));
  let rowsPerPage = Number(search.get(ROWS_PER_PAGE));
  let date = search.get(DATE);
  let period = Number(search.get(PERIOD)) as Period;

  console.error(filter, page, rowsPerPage, date, period);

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
              <TableCell component="th" align="right">Test Suite</TableCell>
              <TableCell component="th" align="right"># Runs</TableCell>
              <TableCell component="th" align="right"># Failures</TableCell>
              <TableCell component="th" align="right">Avg Runtime</TableCell>
              <TableCell component="th" align="right">Total Runtime</TableCell>
              <TableCell component="th" align="right">Avg Cores</TableCell>
            </TableRow>
          </TableHead>
          {metricsCtx?.testMetricsResponse?.tests ?
          <TableBody data-testid="tableBody">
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
                count={metricsCtx?.testMetricsResponse?.last_page ? metricsCtx?.testMetricsResponse?.tests?.length + (page * rowsPerPage): -1}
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
