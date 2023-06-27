/* Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
*/

import { act, screen } from '@testing-library/react';
import { renderWithContext } from '../../utils/testUtils';
import ResourcesToolbar from './ResourcesToolbar';
import MetricsContext, { Params } from '../context/MetricsContext';
import { useContext } from 'react';
import userEvent from '@testing-library/user-event';

const TestingComponent = () => {
    const { params } = useContext(MetricsContext);
    return (
        <>
        <div>{String('page-' + params.page)}</div>
        <div>{String('rowsPerPage-' + params.rowsPerPage)}</div>
        <div>{String('filter-' + params.filter)}</div>
        <div>{String('date-' + params.date)}</div>
        <div>{String('period-' + params.period)}</div>
        <div>{String('sortby-' + params.sort)}</div>
        <div>{String('ascending-' + params.ascending)}</div>
        </>
    );
}

const params: Params = {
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
    renderWithContext(<ResourcesToolbar/>, { params: params, lastPage: false});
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
               , { params }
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
