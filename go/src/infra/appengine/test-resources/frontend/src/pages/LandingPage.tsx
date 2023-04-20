// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Navigate, useParams } from 'react-router-dom';
import FlakinessPage from './FlakinessPage';
import CoveragePage from './CoveragePage';
import TestResourcesPage from './TestResourcesPage';


function LandingPage() {
  const params = useParams();
  if (params.supportedView === undefined) {
    return <Navigate replace to='/resources/component/Blink>CSS'/>;
  }
  if (params.supportedView === 'resources') {
    return <TestResourcesPage/>;
  }
  if (params.supportedView === 'flakiness') {
    return <FlakinessPage/>;
  }
  if (params.supportedView === 'coverage') {
    return <CoveragePage/>;
  }
  return (
    <div>
      <p>Unable to find view - {params.supportedView}</p>
    </div>
  );
}

export default LandingPage;
