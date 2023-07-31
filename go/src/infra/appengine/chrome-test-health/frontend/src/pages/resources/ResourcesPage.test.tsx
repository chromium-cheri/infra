// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import { ReactElement } from 'react';
import * as MetricsContextP from '../../features/context/MetricsContext';
import { Period, SortType } from '../../api/resources';
import { ROWS_PER_PAGE } from '../../features/resources/ResourcesSearchParams';
import ResourcesPage from './ResourcesPage';

export function renderWithBrowserRouter(
    ui: ReactElement,
) {
  render(
      <BrowserRouter>
        {ui}
      </BrowserRouter>,
  );
}

describe('when rendering the ResourcesPage', () => {
  // This is needed to allow us to modify window.location
  Object.defineProperty(window, 'location', {
    writable: true,
    value: { assign: jest.fn() },
  });
  it('should pass in default values', async () => {
    const mockMetricsContext = jest.fn();
    jest.spyOn(MetricsContextP, 'MetricsContextProvider').mockImplementation((props) => {
      return mockMetricsContext(props);
    });
    renderWithBrowserRouter(<ResourcesPage/>);
    expect(mockMetricsContext).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 0,
          rowsPerPage: 50,
          filter: '',
          // Unsure how to do date check for now. It is off by milliseconds
          // date: new Date(Date.now()),
          period: Period.WEEK,
          sort: SortType.SORT_AVG_CORES,
          ascending: false,
          sortIndex: 0,
          timelineView: false,
          directoryView: false,
        }),
    );
  });
  it('should pass in url param values', async () => {
    const mockMetricsContext = jest.fn();
    jest.spyOn(MetricsContextP, 'MetricsContextProvider').mockImplementation((props) => {
      return mockMetricsContext(props);
    });
    // Any base url will work
    const newU = new URL('https://test.com');
    newU.search = new URLSearchParams(
        {
          // using a placeholder param here because params is capturing
          // the entire base url as the first key,value pair
          placeholder: 'placeholder',
          page: '10',
          rows: '500',
          filter: 'filter',
          period: '1',
          sort: '2',
          asc: 'true',
          ind: '2',
          tl: 'true',
          dir: 'true',
        },
    ).toString();
    window.location.search = newU.toString();
    renderWithBrowserRouter(<ResourcesPage/>);
    expect(mockMetricsContext).toHaveBeenCalledWith(
        expect.objectContaining({
          page: 10,
          rowsPerPage: 500,
          filter: 'filter',
          // TODO - rgw Unsure how to do date check for now. It is off by milliseconds
          // date: new Date(Date.now()),
          period: Period.DAY,
          sort: SortType.SORT_NUM_RUNS,
          ascending: true,
          sortIndex: 2,
          timelineView: true,
          directoryView: true,
        }),
    );
  });
  it('should pass in local storage values', async () => {
    const mockMetricsContext = jest.fn();
    window.location.search = '';
    jest.spyOn(MetricsContextP, 'MetricsContextProvider').mockImplementation((props) => {
      return mockMetricsContext(props);
    });
    localStorage.setItem(ROWS_PER_PAGE, '250');
    renderWithBrowserRouter(<ResourcesPage/>);
    expect(mockMetricsContext).toHaveBeenCalledWith(
        expect.objectContaining({
          rowsPerPage: 250,
        }),
    );
  });
});
