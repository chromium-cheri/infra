// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { TableCell } from '@mui/material';
import { MetricType, TestMetricsArray } from '../../api/resources';

export type VariantRowArgs = {
  metric: Map<string, TestMetricsArray>,
  builder: string,
  suite: string,
};

function VariantRow(variantRowArgs: VariantRowArgs) {
  let numRuns = 0;
  let numFailures = 0;
  let avgRuntime = 0;
  let totalRuntime = 0;
  let avgCores = 0;
  let runTimeCount = 0;
  new Map(Object.entries(variantRowArgs.metric)).forEach((data, _) => {
    data.data.forEach((metric) => {
      switch (metric.metric_type) {
        case MetricType.NUM_RUNS:
          numRuns += metric.metric_value;
          break;
        case MetricType.NUM_FAILURES:
          numFailures += metric.metric_value;
          break;
        case MetricType.AVG_RUNTIME:
          avgRuntime += metric.metric_value;
          runTimeCount ++;
          break;
        case MetricType.TOTAL_RUNTIME:
          totalRuntime += metric.metric_value;
          break;
        case MetricType.AVG_CORES:
          avgCores += metric.metric_value;
          break;
      }
    });
  });
  avgRuntime = avgRuntime / runTimeCount;
  return (
    <>
      <TableCell
        component="th"
        scope="row"
        data-testid="variantRowCellTest"
      >
        {variantRowArgs.builder}
      </TableCell>
      <TableCell align="right">{variantRowArgs.suite}</TableCell>
      <TableCell align="right">{numRuns}</TableCell>
      <TableCell align="right">{numFailures}</TableCell>
      <TableCell align="right">{avgRuntime}s</TableCell>
      <TableCell align="right">{totalRuntime}s</TableCell>
      <TableCell align="right">{avgCores}</TableCell>
    </>
  );
}

export default VariantRow;
