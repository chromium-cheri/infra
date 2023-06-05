// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { TableCell, TableRow } from '@mui/material';
import { formatTime } from '../../utils/formatUtils';
import { TestVariantData } from '../../api/resources';
import { AggregatedMetrics, aggregateMetrics } from './ResourcesRow';
import styles from './VariantRow.module.css';

export interface VariantProps {
  variant: TestVariantData,
  tableKey: number,
}

function VariantRow(variantProps: VariantProps) {
  const aggregatedMetrics: AggregatedMetrics = aggregateMetrics(
      new Map(Object.entries(variantProps.variant.metrics)),
  );
  return (
    <TableRow
      key={variantProps.tableKey}
      data-testid="variantRowTest"
      className={styles.tableRow}
    >
      <TableCell
        component="th"
        scope="row"
        data-testid="variantRowCellTest"
        className={styles.variantRow}
      >
        {variantProps.variant.builder}
      </TableCell>
      <TableCell align="right">{variantProps.variant.suite}</TableCell>
      <TableCell align="right">{aggregatedMetrics.numRuns}</TableCell>
      <TableCell align="right">{aggregatedMetrics.numFailures}</TableCell>
      <TableCell align="right">{formatTime(aggregatedMetrics.avgRuntime)}</TableCell>
      <TableCell align="right">{formatTime(aggregatedMetrics.totalRuntime)}</TableCell>
      <TableCell align="right">{aggregatedMetrics.avgCores}</TableCell>
    </TableRow>
  );
}

export default VariantRow;
