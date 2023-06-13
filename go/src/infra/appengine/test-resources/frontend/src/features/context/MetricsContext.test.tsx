/* Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
*/

import { render, screen } from '@testing-library/react';
import { useContext } from 'react';
import MetricsContext, { MetricsContextProvider } from './MetricsContext';

const TestingComponent = () => {
  const { tests, lastPage, api } = useContext(MetricsContext);
  return (
    <>
      <p>{String(tests)}</p>
      <p>{String(lastPage)}</p>
      <p>{String(api.updatePage)}</p>
      <p>{String(api.updateFilter)}</p>
      <p>{String(api.updateDate)}</p>
      <p>{String(api.updatePeriod)}</p>
      <p>{String(api.updateRowsPerPage)}</p>
      <p>{String(api.updateComponent)}</p>
    </>
  );
};

describe('<MetricsContext />', () => {
  it('provide expected MetricsContext to child elements', () => {
    render(
        <MetricsContextProvider>
          <TestingComponent/>
        </MetricsContextProvider>,
    );
    const testObj = screen.queryByText('object');
    expect(testObj).not.toBeInTheDocument();
    screen.findByText('false');
    screen.findByText('newPage');
    screen.findByText('newFilter');
    screen.findByText('newDate');
    screen.findByText('newPeriod');
    screen.findByText('newRowsPerPage');
    screen.findByText('newComponent');
  });
});
