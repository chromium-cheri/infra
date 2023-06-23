// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { fireEvent, screen, within } from '@testing-library/react';
import { Test } from '../context/MetricsContext';
import { MetricType } from '../../api/resources';
import { renderWithContext } from '../../utils/testUtils';
import ResourcesTable from './ResourcesTable';
import { act } from 'react-dom/test-utils';

const mockMetrics: Map<MetricType, number> = new Map<MetricType, number>(
    [
      [MetricType.NUM_RUNS, 1],
      [MetricType.NUM_FAILURES, 2],
      [MetricType.AVG_RUNTIME, 3],
      [MetricType.TOTAL_RUNTIME, 4],
      [MetricType.AVG_CORES, 5],
    ],
);

function createDummyTest(testId: string) {
    return {
        testId: testId,
        testName: 'testName',
        fileName: 'fileName',
        metrics: mockMetrics,
        variants: [
          {
            suite: 'suite',
            builder: 'builder',
            metrics: mockMetrics,
          },
          {
            suite: 'suite',
            builder: 'builder',
            metrics: mockMetrics,
          },
        ],
      };
}

var tests: Test[] = []

for (let i = 1; i < 25; i++) {
    tests.push(createDummyTest(String(i)));
}

// function _testingComponent() {
//   const [search] = useSearchParams();
//   const rowsPerPage = search.get(ROWS_PER_PAGE);
//   const page = search.get(PAGE);
//   const period = search.get(DATE);
//   const filter = search.get(FILTER);
//   const sort = search.get(SORT_BY);
//   const ascending = search.get(ASCENDING);
//   return (
//     <>
//       <div>{'rowsPerPage-' + rowsPerPage}</div>
//       <div>{'page-' + page}</div>
//       <div>{'period-' + period}</div>
//       <div>{'filter-' + filter}</div>
//       <div>{'sort-' + sort}</div>
//       <div>{'ascending-' + ascending}</div>
//     </>
//   );
// }

describe('when rendering the ResourcesTable', () => {
  it('should render the TableContainer correctly', async () => {
    await act(async () => {
        renderWithContext(
            <>
                <ResourcesTable/>
            </>,
        tests,
        false,
    );
    })
    // Establish that Header Texts Exist Correctly.
    expect(screen.getByTestId('tableBody')).toBeInTheDocument();
    expect(screen.getByText('Test Suite')).toBeInTheDocument();
    expect(screen.getByText('# Runs')).toBeInTheDocument();
    expect(screen.getByText('# Failures')).toBeInTheDocument();
    expect(screen.getByText('Avg Runtime')).toBeInTheDocument();
    expect(screen.getByText('Total Runtime')).toBeInTheDocument();
    expect(screen.getByText('Avg Cores')).toBeInTheDocument();
    
    // Assert that we are on the first page and the table loaded correctly.
    expect(screen.getByText(/1–5 of more than 5/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /rows per page: 5/i })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /day/i })).toBeInTheDocument();
  });

  it('sorting by metrics should work properly', async () => {
    await act(async () => {
        renderWithContext(
            <>
                <ResourcesTable/>
            </>,
        tests,
        false,
    );
    })
    // Assert default sort is by test name and is ascending order.
    const testNameButton = screen.getByRole('button', {
        name: /test/i
      });
    within(testNameButton).getByTestId('ArrowDownwardIcon');
    fireEvent.click(testNameButton);
    // Assert that Ascending/Descending has swapped
    within(testNameButton).getByTestId('ArrowUpwardIcon');

    // Assert that clicking a different sort type updates previous sorts
    const numRunsButton = screen.getByRole('button', {
        name: /# runs/i
      });
    fireEvent.click(numRunsButton);
    within(numRunsButton).getByTestId('ArrowDownwardIcon');
    expect(within(numRunsButton).getByTestId('ArrowDownwardIcon').ariaHidden).toBeFalsy;
    expect(within(testNameButton).getByTestId('ArrowDownwardIcon').ariaHidden).toBeTruthy;

  });

  it('should paginate correctly between pages', async() => {
    await act(async () => {
        renderWithContext(
            <>
                <ResourcesTable/>
            </>,
        tests,
        false,
    );
    })
    // Assert proper behavior for next page and first page
    const rightPagination = screen.getByTestId('KeyboardArrowRightIcon')
    fireEvent.click(rightPagination);
    expect(screen.getByText(/6–10 of more than 10/i)).toBeInTheDocument();
    const leftPagination = screen.getByTestId('KeyboardArrowLeftIcon')
    fireEvent.click(leftPagination);
    expect(screen.getByText(/1–5 of more than 5/i)).toBeInTheDocument();
    expect(leftPagination.ariaHidden).toBeTruthy;
    const rows = screen.getByRole('button', {
        name: /rows per page: 5/i
    })
    fireEvent.click(rows);
    // const option = screen.getByRole('option', {
    //     name: /10/i
    // })
    // fireEvent.click(option);
    fireEvent.change(rows, {target: {rowsPerPage : 10}});
    screen.debug(undefined, Infinity);
    // expect(screen.getByText(/1–10 of more than 10/i)).toBeInTheDocußment();
  });
//   it('should update calendar appropriately depending on Period view', async() => {
//     await act(async () => {
//         renderWithContext(
//             <>
//                 <ResourcesTable/>
//             </>,
//         tests,
//         false,
//     );
//     })
//     const row = screen.getByRole('row', {
//         name: /4 5 6 7 8 9 10/i
//       });
      
//     within(row).getByRole('gridcell', {
//         name: /8/i
//     });
//   });
});
  