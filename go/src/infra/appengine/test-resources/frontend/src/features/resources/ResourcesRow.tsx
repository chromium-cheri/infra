// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
import { useState } from 'react';
import ArrowDropDownIcon from '@mui/icons-material/ArrowDropDown';
import { Button, TableCell, TableRow } from '@mui/material';
import { TestDateMetricData, MetricType, TestMetricsArray } from '../../api/resources';
import styles from './ResourcesRow.module.css';
import VariantRow from './VariantRow';

function ResourcesRow(testDateMetricData : TestDateMetricData) {
  const [isOpen, setIsOpen] = useState(false);
  function loadMetricRow(metric : Map<string, TestMetricsArray>) {
    let numRuns = 0;
    let numFailures = 0;
    let avgRuntime = 0;
    let totalRuntime = 0;
    let avgCores = 0;
    let runTimeCount = 0;
    metric.forEach((data, _) => {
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
    const rotate = isOpen ? 'rotate(0deg)' : 'rotate(270deg)';
    return (
      <>
        <TableCell component="th" scope="row" className={styles.noPadding}>
          {
          testDateMetricData.variants.length != 0 ? (
            <Button
              data-testid="clickButton"
              onClick={() => setIsOpen(!isOpen)}
              className={styles.noPadding}
              style={{ transform: rotate }}
            >
              <ArrowDropDownIcon></ArrowDropDownIcon>
            </Button>
          ) : null
          }
          {testDateMetricData.test_name}
        </TableCell>
        <TableCell align="right"></TableCell>
        <TableCell align="right">{numRuns}</TableCell>
        <TableCell align="right">{numFailures}</TableCell>
        <TableCell align="right">{avgRuntime}s</TableCell>
        <TableCell align="right">{totalRuntime}s</TableCell>
        <TableCell align="right">{avgCores}</TableCell>
      </>
    );
  }
  return (
    <>
      <TableRow
        className={styles.slimRows}
        data-testid="tableRowTest"
        key={testDateMetricData.test_id}
      >
        {loadMetricRow(testDateMetricData.metrics)}
      </TableRow>
      {
        isOpen ? (
        testDateMetricData.variants.map((variant, idx) =>
          <TableRow
            key={idx}
            data-testid="variantRowTest"
          >
            <VariantRow
              {
                ...{
                  metric: variant.metrics,
                  builder: variant.builder,
                  suite: variant.suite,
                }
              }
            />
          </TableRow>) ) : null
      }
    </>
  );
}

export default ResourcesRow;
