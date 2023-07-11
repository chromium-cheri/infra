// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, screen } from "@testing-library/react";
import { MetricType, Period, SortType } from "../../api/resources";
import { Params, Test } from "../context/MetricsContext";
import ResourcesRowTimeline, { ResourcesRowTimelineProps } from "./ResourcesRowTimeline";
import { renderWithContext } from "../../utils/testUtils";


const mockMetrics: Map<MetricType, number> = new Map<MetricType, number>(
    [
      [MetricType.NUM_RUNS, 1],
      [MetricType.NUM_FAILURES, 2],
      [MetricType.AVG_RUNTIME, 3],
      [MetricType.TOTAL_RUNTIME, 4],
      [MetricType.AVG_CORES, 5],
    ],
);

const mockTimelineMetrics: Map<string, number> = new Map<string, number>(
    [
        ['2023-01-02', 5],
        ['2023-01-03', 5],
        ['2023-01-04', 5],
        ['2023-01-05', 5],
        ['2023-01-06', 5],
    ]
);


const test: Test = {
    testId: 'testId',
    testName: 'testName',
    fileName: 'fileName',
    metrics: mockMetrics,
    variants: [
      {
        suite: 'suite1',
        builder: 'builder',
        metrics: mockMetrics,
        timelineViewMetrics: mockTimelineMetrics,
      },
    ],
    timelineViewMetrics: mockTimelineMetrics,
  
  };

const resourcesRowTimelineProps: ResourcesRowTimelineProps = {
    test: test,
  };

  const params: Params = {
    page: 12,
    rowsPerPage: 25,
    filter: 'filter',
    date: new Date(),
    period: Period.DAY,
    sort: SortType.SORT_NAME,
    ascending: true,
  };

describe('when rendering the ResourcesRow', () => {
    it('should render the TableRow and VariantRow', () => {
      renderWithContext(<ResourcesRowTimeline {...resourcesRowTimelineProps}/>, {params:params});
      const button = screen.getByTestId('clickButton');
      fireEvent.click(button);
      const tableRow = screen.getByTestId('tableRowTest');
      const variantRow = screen.getAllByTestId('variantRowTest');
      expect(variantRow).toHaveLength(1);
      expect(tableRow).toBeInTheDocument();
    });
});