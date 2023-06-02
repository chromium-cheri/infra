// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
import { useState } from 'react';
import ArrowDropDownIcon from '@mui/icons-material/ArrowDropDown';
import { Button, TableCell, TableRow } from '@mui/material';
import { formatTime } from '../../utils/formatUtils';
import { TestDateMetricData, MetricType, TestMetricsArray } from '../../api/resources';
import styles from './ResourcesRow.module.css';
import VariantRow from './VariantRow';

export type AggregatedMetrics = {
  numRuns: number,
  numFailures: number,
  avgRuntime: number,
  totalRuntime: number,
  avgCores: number,
}

export function aggregateMetrics(metric : Map<string, TestMetricsArray>) : AggregatedMetrics {
  let numRuns = 0;
  let numFailures = 0;
  let avgRuntime = 0;
  let totalRuntime = 0;
  let avgCores = 0;
  let coresCount = 0;
  let runTimeCount = 0;
  metric.forEach((data) => {
    data.data.forEach((metric) => {
      // Skip if there is no data present or if there is no value returned
      if (Object.keys(metric).length === 0 || metric.metricValue === undefined) {
        return;
      }
      const metricType: MetricType = metric.metricType;
      // The data returns the an object with no metricType but metricValue
      // So we have to add this weird check here.
      if (metric.metricType === undefined) {
        numRuns += metric.metricValue;
        return;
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
          runTimeCount ++;
          break;
        case MetricType.TOTAL_RUNTIME:
          totalRuntime += metric.metricValue;
          break;
        case MetricType.AVG_CORES:
          avgCores += metric.metricValue;
          coresCount ++;
          break;
        default:
          throw new Error('No metric type found for data - ' + String(metricType));
      }
    });
  });
  if (coresCount !== 0) {
    avgCores = avgCores / coresCount;
    console.error('Did not receive any cores from metric');
  }
  if (runTimeCount !== 0) {
    avgRuntime = avgRuntime / runTimeCount;
    console.error('Did not receive runtime from metric');
  }
  return {
    numRuns: numRuns,
    numFailures: numFailures,
    avgRuntime: avgRuntime,
    totalRuntime: totalRuntime,
    avgCores: avgCores,
  };
}

function ResourcesRow(testDateMetricData : TestDateMetricData) {
  const [isOpen, setIsOpen] = useState(false);
  const aggregatedMetrics: AggregatedMetrics = aggregateMetrics(new Map(Object.entries(testDateMetricData.metrics)));
  const rotate = isOpen ? 'rotate(0deg)' : 'rotate(270deg)';
  return (
    <>
      <TableRow
        data-testid="tableRowTest"
        key={testDateMetricData.testId}
        className={styles.tableRow}
      >
        <>
          <TableCell component="th" scope="row" className={styles.titleCell}>
            {
            testDateMetricData.variants.length != 0 ? (
              <Button
                data-testid="clickButton"
                onClick={() => setIsOpen(!isOpen)}
                style={{ transform: rotate }}
                className={styles.btn}
              >
                <ArrowDropDownIcon></ArrowDropDownIcon>
              </Button>
            ) : null
            }
            {testDateMetricData.testName}
          </TableCell>
          <TableCell align="right"></TableCell>
          <TableCell align="right">{aggregatedMetrics.numRuns}</TableCell>
          <TableCell align="right">{aggregatedMetrics.numFailures}</TableCell>
          <TableCell align="right">{formatTime(aggregatedMetrics.avgRuntime)}</TableCell>
          <TableCell align="right">{formatTime(aggregatedMetrics.totalRuntime)}</TableCell>
          <TableCell align="right">{aggregatedMetrics.avgCores.toFixed(1)}</TableCell>
        </>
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
