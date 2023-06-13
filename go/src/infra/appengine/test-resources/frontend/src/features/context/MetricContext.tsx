// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { createContext, useState } from 'react';
import { FetchTestMetricsResponse, MetricType, Period, SortType, fetchTestMetrics } from '../../api/resources';

type MetricContextProviderProps = {
  children: React.ReactNode
}

interface MetricContextValue {
  testMetricsResponse: FetchTestMetricsResponse | null;
  api: Api
}

export interface Api {
  updatePage: (newPage: number) => void,
  updateFilter: (newFilter: string) => void,
  updateDate: (newDate: string) => void,
  updatePeriod: (newPeriod: Period) => void,
  updateRowsPerPage: (newRowsPerPage: number) => void,
  updateComponent: (newComponent: string) => void,
  initialize: () => void,
}

export const MetricContext = createContext<MetricContextValue
| null>(null);

export const MetricContextProvider = ({ children } : MetricContextProviderProps) => {
  const [testMetricsResponse, setMetrics] = useState<FetchTestMetricsResponse | null>(null);
  const [page, setPage] = useState(0);
  const [filter, setFilter] = useState('');
  const [period, setPeriod] = useState(Period.DAY);
  const [rowsPerPage, setRowsPerPage] = useState(5);
  const [date, setDate] = useState('2023-05-30');
  const [component, setComponent] = useState('Blink');

  function fetchTestMetricsHelper() {
    return fetchTestMetrics({
      'component': component,
      'period': period,
      'dates': [date],
      'metrics': [
        MetricType.NUM_RUNS,
        MetricType.AVG_RUNTIME,
        MetricType.TOTAL_RUNTIME,
        MetricType.NUM_FAILURES,
        // MetricType.AVG_CORES,
      ],
      'filter': filter,
      'page_offset': page,
      'page_size': rowsPerPage,
      'sort': { metric: SortType.SORT_NAME, ascending: true },
    }).then((resp) => {
      setMetrics(resp);
    });
  }

  const api: Api = {
    updatePage: (newPage: number) => {
      setPage(newPage);
      fetchTestMetricsHelper();
    },
    updateFilter: (newFilter: string) => {
      setFilter(newFilter);
      setPage(0);
      fetchTestMetricsHelper();
    },
    updateDate: (newDate: string) => {
      setDate(newDate);
      setPage(0);
      fetchTestMetricsHelper();
    },
    updatePeriod: (newPeriod: Period) => {
      setPeriod(newPeriod);
      setPage(0);
      fetchTestMetricsHelper();
    },
    updateRowsPerPage: (newRowsPerPage: number) => {
      setRowsPerPage(newRowsPerPage),
      fetchTestMetricsHelper();
    },
    updateComponent: (newComponent: string) => {
      setComponent(newComponent),
      fetchTestMetricsHelper();
    },
    initialize: () => {
      fetchTestMetricsHelper();
    },
  };

  return (
    <MetricContext.Provider value={{ testMetricsResponse, api }}>
      { children }
    </MetricContext.Provider>
  );
};

export default MetricContext;
