// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { ReactElement } from 'react';
import { MetricsContext, Api, Test, MetricsContextValue, States } from '../features/context/MetricsContext';

export interface OptionalContext {
  tests?: Test[],
  lastPage?: boolean,
  api?: OptionalApi,
  states?: States,
}

export interface OptionalApi {
    // Page navigation
    updatePage: (page: number) => void,
    updateRowsPerPage: (rowsPerPage: number) => void,

    // Filter related Apis
    updateFilter: (filter: string) => void,
    updateDate: (date: string) => void,
    updatePeriod: (period: string) => void,
    updateSort: (sort: string) => void,
    updateAscending: (sort: string) => void,
}

const defaultApi: Api = {
  updatePage: () => {
    // Do nothing
  },
  updateRowsPerPage: () => {
    // Do nothing
  },
  updateFilter: () => {
    // Do nothing
  },
  updateDate: () => {
    // Do nothing
  },
  updatePeriod: () => {
    // Do nothing
  },
  updateSort: () => {
    // Do nothing
  },
  updateAscending: () => {
    // Do nothing
  },
};

const defaultStates: States = {
  page: 0,
  rowsPerPage: 25,
  filter: '',
  date: '2023-05-30',
  period: '0',
  sort: '0',
  ascending: 'true',
};

export function renderWithContext(
    ui: ReactElement,
    opts: OptionalContext,
) {
  const ctx : MetricsContextValue = {
    tests: opts.tests || [],
    lastPage: opts.lastPage || true,
    api: {
      // Page navigation
      updatePage: opts.api?.updatePage || defaultApi.updatePage,
      updateRowsPerPage: opts.api?.updateRowsPerPage || defaultApi.updateRowsPerPage,
      updateFilter: opts.api?.updateFilter || defaultApi.updateFilter,
      updateDate: opts.api?.updateDate || defaultApi.updateDate,
      updatePeriod: opts.api?.updatePeriod || defaultApi.updatePeriod,
      updateSort: opts.api?.updateSort || defaultApi.updateSort,
      updateAscending: opts.api?.updateAscending || defaultApi.updateAscending,
    },
    states: {
      page: opts.states?.page || defaultStates.page,
      rowsPerPage: opts.states?.rowsPerPage || defaultStates.rowsPerPage,
      filter: opts.states?.filter || defaultStates.filter,
      date: opts.states?.date || defaultStates.date,
      period: opts.states?.period || defaultStates.period,
      sort: opts.states?.sort || defaultStates.sort,
      ascending: opts.states?.ascending || defaultStates.ascending,
    },
  };
  render(
      <BrowserRouter>
        <MetricsContext.Provider value= {ctx}>
          {ui}
        </MetricsContext.Provider>
      </BrowserRouter>,
  );
}
