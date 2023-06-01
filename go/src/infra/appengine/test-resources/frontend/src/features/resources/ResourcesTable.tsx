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
import { useContext, useEffect } from 'react';
import MetricContext from '../../context/MetricContext';
import { MetricType, Period, SortType, fetchTestMetrics } from '../../api/resources';
import ResourceRow from './ResourcesRow';

function ResourcesTable() {
  const metricsCtx = useContext(MetricContext);
  // todo(rgw) This will be updated to use dynamic variables once we
  // implement filters, pagination and component changes
  useEffect(() => {
    fetchTestMetrics({
      'component': 'Blink',
      'period': Period.DAY,
      'dates': ['2023-05-30'],
      'metrics': [
        MetricType.NUM_RUNS,
        MetricType.AVG_RUNTIME,
        MetricType.TOTAL_RUNTIME,
        MetricType.NUM_FAILURES,
        // MetricType.AVG_CORES,
      ],
      'page_offset': 1,
      'page_size': 5,
      'sort': { metric: SortType.SORT_NAME, ascending: true },
    }).then((resp) => {
      metricsCtx?.setMetrics(resp);
      console.error(resp);
    });
  }, [JSON.stringify(metricsCtx)]);
  return (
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
      </Table>
    </TableContainer>
  );
}

export default ResourcesTable;
