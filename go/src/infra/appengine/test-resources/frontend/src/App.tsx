// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { BrowserRouter, Route, Routes } from 'react-router-dom';
import LandingPage from './pages/LandingPage';
import NavBar from './components/NavBar';

const App = () => {
  return (
    <div className="App">
      <BrowserRouter>
        <Routes>
          <Route path="/" element={<> <NavBar/> <LandingPage/></>}/>
          <Route path="/:supportedView/component/:component" element={<><NavBar/> <LandingPage/></>}/>
        </Routes>
      </BrowserRouter>
    </div>
  );
};

export default App;
