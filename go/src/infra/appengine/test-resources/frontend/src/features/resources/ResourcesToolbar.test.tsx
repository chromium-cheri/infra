/* Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
*/

import { act, screen } from '@testing-library/react';
import { renderWithContext } from '../../utils/testUtils';
import ResourcesToolbar from './ResourcesToolbar';
import MetricsContext, { States } from '../context/MetricsContext';
import { useContext } from 'react';
import userEvent from '@testing-library/user-event';

const TestingComponent = () => {
    const { states } = useContext(MetricsContext);
    return (
        <>
        <div>{String('page-' + states.page)}</div>
        <div>{String('rowsPerPage-' + states.rowsPerPage)}</div>
        <div>{String('filter-' + states.filter)}</div>
        <div>{String('date-' + states.date)}</div>
        <div>{String('period-' + states.period)}</div>
        <div>{String('sortby-' + states.sort)}</div>
        <div>{String('ascending-' + states.ascending)}</div>
        </>
    );
}

const states: States = {
    page: 12,
    rowsPerPage: 25,
    filter: 'filter',
    date: 'date',
    period: '0',
    sort: '0',
    ascending: 'true',
}

describe('when rendering the ResourcesTableToolbar', () => {
  it('should render toolbar elements', () => {
    renderWithContext(<ResourcesToolbar/>, { states: states, lastPage: false});
    expect(screen.getByTestId('CalendarIcon')).toBeInTheDocument();
    expect(screen.getByRole('textbox', {
      name: /date/i,
    })).toBeInTheDocument();
    expect(screen.getByTestId('formControlTest')).toBeInTheDocument();
    expect(screen.getByTestId('textFieldTest')).toBeInTheDocument();
  });
});

describe('when interacting with toolbar elements', () => {
    it('it should update MetricContext correctly', async () => {

        await act(async () => {
            renderWithContext(<>
                <ResourcesToolbar/>
                <TestingComponent/>
            </>
               , { states }
            );
          });
        screen.debug();
        const filterText = screen.getByTestId('textFieldTest');
        
        await act(async() => {
            userEvent.type(filterText, 'tesert');
        })

        screen.debug();
    });
});
