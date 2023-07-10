// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Button, TableCell, TableRow } from '@mui/material';
import { useContext, useState } from 'react';
import { ArrowDropDownIcon } from '@mui/x-date-pickers';
import MetricsContext, { Params, Test } from '../context/MetricsContext';
import { Period } from '../../api/resources';
import { formatDate, formatNumber } from '../../utils/formatUtils';
import styles from './ResourcesRow.module.css';
import VariantRowTimeline from './VariantRowTimeline';

export interface ResourcesRowTimelineProps {
    test: Test,
}

// Display the metrics in TableCell Format
export function displayMetrics(metrics: Map<string, number>, params: Params) {
  console.log(metrics);
  const displayArr = [] as JSX.Element[];
  for (let x = 4; x >= 0; x --) {
    displayArr.push(
        <TableCell data-testid="tableCell" align="right">{formatNumber(metrics.get(formatDate(new Date(new Date().setDate(new Date(params.date).getDate() - (x * (params.period === Period.DAY ? 1 : 7)))))) || 0)}</TableCell>,
    );
  }
  return displayArr;
}


function ResourcesRowTimeline(resourcesRowTimelineProps: ResourcesRowTimelineProps) {
  const { params } = useContext(MetricsContext);
  const [isOpen, setIsOpen] = useState(false);
  const rotate = isOpen ? 'rotate(0deg' : 'rotate(270deg)';

  return (
    <>
      <TableRow
        data-testid="tableRowTest"
        key={resourcesRowTimelineProps.test.testId}
        className={styles.tableRow}
      >
        <TableCell scope="row" className={styles.titleCell}>
          {
          resourcesRowTimelineProps.test.variants.length != 0 ? (
            <Button
              data-testid="clickButton"
              onClick={() => setIsOpen(!isOpen)}
              style={{ transform: rotate }}
              className={styles.btn}
            >
              <ArrowDropDownIcon/>
            </Button>
          ) : null
          }
          {resourcesRowTimelineProps.test.testName}
        </TableCell>
        <TableCell align="right"></TableCell>
        {displayMetrics(resourcesRowTimelineProps.test.timelineViewMetrics, params)}
      </TableRow>
      {
        isOpen ? (
            resourcesRowTimelineProps.test.variants.map((variant, idx) =>
              <VariantRowTimeline {...{ variant: variant, tableKey: idx }} key={idx}/>,
            ) ) : null
      }
    </>
  );
}

export default ResourcesRowTimeline;
