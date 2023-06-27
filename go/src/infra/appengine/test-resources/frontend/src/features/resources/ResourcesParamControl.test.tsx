/* Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
*/

import { renderWithContext } from "../../utils/testUtils";
import ResourcesParamControls, { ASCENDING, DATE, FILTER, PAGE, PERIOD, ROWS_PER_PAGE, SORT_BY } from "./ResourcesParamControl";
import { States } from "../context/MetricsContext";
import { useSearchParams } from "react-router-dom";
import { act, screen } from "@testing-library/react";

const TestingComponent = () => {
    const [search] = useSearchParams();
    return (
        <>
        <div>page-{search.get(PAGE)}</div>
        <div>rowsPerPage-{search.get(ROWS_PER_PAGE)}</div>
        <div>filter-{search.get(FILTER)}</div>
        <div>date-{search.get(DATE)}</div>
        <div>period-{search.get(PERIOD)}</div>
        <div>sortby-{search.get(SORT_BY)}</div>
        <div>ascending-{search.get(ASCENDING)}</div>
        </>
    );
}

const states: States = {
    page: 12,
    rowsPerPage: 25,
    filter: 'filter',
    date: 'date',
    period: '2',
    sort: '2',
    ascending: 'true',
}

describe('when rendering the ResourcesTableToolbar', () => {
    it('should render toolbar elements', async () => {
        await act(async () => {
            renderWithContext(<>
                <ResourcesParamControls/>
                <TestingComponent/>
            </>
               , { states }
            );
          });
        expect(screen.getByText('page-12')).toBeInTheDocument();
        expect(screen.getByText('rowsPerPage-25')).toBeInTheDocument();
        expect(screen.getByText('filter-filter')).toBeInTheDocument();
        expect(screen.getByText('date-date')).toBeInTheDocument();
        expect(screen.getByText('period-2')).toBeInTheDocument();
        expect(screen.getByText('sortby-2')).toBeInTheDocument();
        expect(screen.getByText('ascending-true')).toBeInTheDocument();
    });
  });