// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { TableCell } from '@mui/material';
import { TestMetricsArray } from '../../api/resources';
import { AggregatedMetrics, aggregateMetrics } from './ResourcesRow';

export type VariantRowProps = {
  metric: Map<string, TestMetricsArray>,
  builder: string,
  suite: string,
};

function VariantRow(variantRowArgs: VariantRowProps) {
  const aggregatedMetrics: AggregatedMetrics = aggregateMetrics(
      new Map(Object.entries(variantRowArgs.metric)),
  );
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
      <TableCell align="right">{aggregatedMetrics.numRuns}</TableCell>
      <TableCell align="right">{aggregatedMetrics.numFailures}</TableCell>
      <TableCell align="right">{aggregatedMetrics.avgRuntime}s</TableCell>
      <TableCell align="right">{aggregatedMetrics.totalRuntime}s</TableCell>
      <TableCell align="right">{aggregatedMetrics.avgCores}</TableCell>
    </>
  );
}

export default VariantRow;
