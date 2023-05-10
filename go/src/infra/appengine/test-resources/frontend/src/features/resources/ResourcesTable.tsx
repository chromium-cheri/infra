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
import { MetricType, TestDateMetricData, fetchTestDateMetricData } from '../../api/resources';

function ResourcesTable() {
  const metrics = useContext(MetricContext);
  const renderTable = (metricsArr : TestDateMetricData[]) => {
    return (
      <TableBody>
        {metricsArr.map((row) => (
          renderRow(row)
        ))}
      </TableBody>
    );
  };
  const renderRow = (testDateMetricData : TestDateMetricData) => {
    let numRuns = 0;
    let numFailures = 0;
    let avgRuntime = 0;
    let totalRuntime = 0;
    let avgCores = 0;
    testDateMetricData.metrics.forEach((metric) => {
      metric.data.forEach((data) => {
        switch (data.metric_type.toString()) {
          case MetricType[MetricType.NUM_RUNS]:
            numRuns += data.metric_value;
            break;
          case MetricType[MetricType.NUM_FAILURES]:
            numFailures += data.metric_value;
            break;
          case MetricType[MetricType.AVG_RUNTIME]:
            avgRuntime += data.metric_value;
            break;
          case MetricType[MetricType.TOTAL_RUNTIME]:
            totalRuntime += data.metric_value;
            break;
          case MetricType[MetricType.AVG_CORES]:
            avgCores += data.metric_value;
            break;
        }
      });
    });
    return (
      <TableRow
        key={testDateMetricData.test_id}
      >
        <TableCell component="th" scope="row">
          {testDateMetricData.test_name}
        </TableCell>
        <TableCell align="right"></TableCell>
        <TableCell align="right">{numRuns}</TableCell>
        <TableCell align="right">{numFailures}</TableCell>
        <TableCell align="right">{avgRuntime}</TableCell>
        <TableCell align="right">{totalRuntime}</TableCell>
        <TableCell align="right">{avgCores}</TableCell>
      </TableRow>
    );
  };
  useEffect(() => {
    fetchTestDateMetricData().then((fetchedMetric) => {
      metrics?.setMetrics(fetchedMetric);
    });
  }, []); // eslint-disable-line react-hooks/exhaustive-deps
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
        renderTable(metrics.testDateMetricData) : null }
      </Table>
    </TableContainer>
  );
}

export default ResourcesTable;
