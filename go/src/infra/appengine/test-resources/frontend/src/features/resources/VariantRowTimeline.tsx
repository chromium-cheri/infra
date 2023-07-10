// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { TableCell, TableRow } from '@mui/material';
import { useContext } from 'react';
import MetricsContext, { TestVariant } from '../context/MetricsContext';
import styles from './VariantRow.module.css';
import { displayMetrics } from './ResourcesRowTimeline';

export interface VariantRowTimelineProps {
    variant: TestVariant,
    tableKey: number,
}

function VariantRowTimeline(variantRowTimelineProps: VariantRowTimelineProps) {
  const { params } = useContext(MetricsContext);
  return (
    <TableRow
      key={variantRowTimelineProps.tableKey}
      data-testid="variantRowTest"
      className={styles.tableRow}
    >
      <TableCell
        component="td"
        scope="row"
        data-testid="variantRowCellTest"
        className={styles.variantRow}
      >
        {variantRowTimelineProps.variant.builder}
      </TableCell>
      <TableCell component="td" align="right">{variantRowTimelineProps.variant.suite}</TableCell>
      {displayMetrics(variantRowTimelineProps.variant.timelineViewMetrics, params)}
    </TableRow>
  );
}

export default VariantRowTimeline;
