// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { BrowserRouter, Route, Routes } from 'react-router-dom';
import NavBar from './components/NavBar';
import TestResourcesPage from './pages/TestResourcesPage';

const App = () => {
  return (
    <div className="App">
      <BrowserRouter>
        <NavBar/>
        <Routes>
          <Route path="/" element={<> <TestResourcesPage/></>}>
          </Route>
          <Route path="/:ViewToggler/:MetricToggler" element={<> <TestResourcesPage/></>}>
          </Route>
        </Routes>
      </BrowserRouter>
    </div>
  );
};

export default App;
