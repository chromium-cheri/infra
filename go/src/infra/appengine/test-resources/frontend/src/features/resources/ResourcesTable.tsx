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
import { TestDateMetricData, fetchTestDateMetricData } from '../../api/resources';

function ResourcesTable() {
  const metrics = useContext(MetricContext);
  const renderRows = (metricsArr : TestDateMetricData[]) => {
    if (metricsArr == null) {
      return (<p>Loading</p>);
    } else {
      return (
        <TableBody>
          {metricsArr.map((row) => (
            <TableRow
              key={row.test_name}
            >
              <TableCell component="th" scope="row">
                {row.test_name}
              </TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
              <TableCell align="right">{row.test_name}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      );
    }
  };
  useEffect(() => {
    fetchTestDateMetricData().then((fetchedMetric) => {
      metrics?.setMetrics(fetchedMetric);
    });
  }, [metrics]);
  return (
    <TableContainer component={Paper}>
      <Table sx={{ minWidth: 650 }} aria-label="simple table">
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
        {metrics?.testDateMetricData ?
        renderRows(metrics.testDateMetricData) : null }
      </Table>
    </TableContainer>
  );
}

export default ResourcesTable;
