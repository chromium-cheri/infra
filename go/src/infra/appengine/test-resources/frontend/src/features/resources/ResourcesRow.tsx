// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
import { useState } from 'react';
import ArrowDropDownIcon from '@mui/icons-material/ArrowDropDown';
import { Button, TableCell, TableRow } from '@mui/material';
import { formatNumber, formatTime } from '../../utils/formatUtils';
import { TestDateMetricData, MetricType, TestMetricsArray } from '../../api/resources';
import styles from './ResourcesRow.module.css';
import VariantRow from './VariantRow';

// There are two ways to use formatMetrics. It'll be used for timeline view
// in which we get multiple dates returned. We will format that in a 4 cell
// block to showcase those metrics.
// (TODO - rgw : implement timeline view)
// If there is only one date, we know that we have gotten the snapshot view
// in which we display all the metrics linked to one date.
export function formatMetrics(metrics: Map<string, TestMetricsArray>) {
  if (metrics.size == 1) {
    let numRuns = 0;
    let numFailures = 0;
    let avgRuntime = 0;
    let totalRuntime = 0;
    let avgCores = 0;
    // We are just accessing the singular object in the map. But because it's a map
    // we "loop" anyways.
    metrics.forEach((data) => {
      data.data.forEach((metric) => {
        // Skip if there is no data present or if there is no value returned
        if (Object.keys(metric).length === 0 || metric.metricValue === undefined) {
          return;
        }
        let metricType: MetricType = metric.metricType;
        let metricValue: number = metric.metricValue;
        if (metricValue === undefined) {
          metricValue = 0;
        }
        if (metricType === undefined) {
          metricType = 'NUM_RUNS' as MetricType;
        }
        switch (metricType) {
          case MetricType.NUM_RUNS:
            numRuns += metric.metricValue;
            break;
          case MetricType.NUM_FAILURES:
            numFailures += metric.metricValue;
            break;
          case MetricType.AVG_RUNTIME:
            avgRuntime += metric.metricValue;
            break;
          case MetricType.TOTAL_RUNTIME:
            totalRuntime += metric.metricValue;
            break;
          case MetricType.AVG_CORES:
            avgCores += metric.metricValue;
            break;
          default:
            throw new Error('No metric type found for data - ' + String(metricType));
        }
      });
    });
    return (
      <>
        <TableCell component="td" data-testid="tableCell" align="right">{formatNumber(numRuns)}</TableCell>
        <TableCell component="td" data-testid="tableCell" align="right">{formatNumber(numFailures)}</TableCell>
        <TableCell component="td" data-testid="tableCell" align="right">{formatTime(avgRuntime)}</TableCell>
        <TableCell component="td" data-testid="tableCell" align="right">{formatTime(totalRuntime)}</TableCell>
        <TableCell component="td" data-testid="tableCell" align="right">{formatNumber(avgCores)}</TableCell>
      </>
    );
  } else {
    // TODO - rgw implement timeline view
    return <td>timeline view</td>;
  }
}

function ResourcesRow(testDateMetricData : TestDateMetricData) {
  const [isOpen, setIsOpen] = useState(false);
  const rotate = isOpen ? 'rotate(0deg)' : 'rotate(270deg)';
  return (
    <>
      <TableRow
        data-testid="tableRowTest"
        key={testDateMetricData.testId}
        className={styles.tableRow}
      >
        <TableCell component="td" scope="row" className={styles.titleCell}>
          {
          testDateMetricData.variants.length != 0 ? (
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
          {testDateMetricData.testName}
        </TableCell>
        <TableCell component="td" align="right"></TableCell>
        {formatMetrics(new Map(Object.entries(testDateMetricData.metrics)))}
      </TableRow>
      {
        isOpen ? (
        testDateMetricData.variants.map((variant, idx) =>
          <VariantRow {...{ variant: variant, tableKey: idx }} key={idx}/>,
        ) ) : null
      }
    </>
  );
}

export default ResourcesRow;
