// // Copyright 2023 The Chromium Authors
// // Use of this source code is governed by a BSD-style license that can be
// // found in the LICENSE file.

// import { render, screen } from '@testing-library/react';
// import ResourcesTable from './ResourcesTable';
// import { BrowserRouter } from 'react-router-dom';
// import { MetricContextProvider } from '../../context/MetricContext';
// import MetricContext from '../../context/MetricContext';
// import { FetchTestMetricsResponse } from '../../api/resources';

// let testMetricsResponse : FetchTestMetricsResponse = {
  
// }

// const setMetrics = (metricResponse : FetchTestMetricsResponse) => {
//   testMetricsResponse = metricResponse;
// }

// describe('when rendering the ResourcesTable', () => {
//   it('should render the TableContainer', () => {
//     render(
//       <BrowserRouter>
//         <MetricContext.Provider value={{ testMetricsResponse, setMetrics }}>
//           <ResourcesTable/>
//         </MetricContext.Provider>
//       </BrowserRouter>
//     );
//     expect(screen.getByText('Test Suite')).toBeInTheDocument();
//     expect(screen.getByText('# Runs')).toBeInTheDocument();
//     expect(screen.getByText('# Failures')).toBeInTheDocument();
//     expect(screen.getByText('Avg Runtime')).toBeInTheDocument();
//     expect(screen.getByText('Total Runtime')).toBeInTheDocument();
//     expect(screen.getByText('Avg Cores')).toBeInTheDocument();
//   });
// });

// describe('when rendering multiple rows', () => {
//   it('should move to next page if multiple pages available', () => {
//     render(
//       <BrowserRouter>
//         <MetricContextProvider>
//           <ResourcesTable/>
//         </MetricContextProvider>
//       </BrowserRouter>
//     );
//     screen.debug();
//   });
// });