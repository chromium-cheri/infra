// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useLocation } from 'react-router-dom';
import ResourcesTable from '../components/ResourcesTable';

function TestResourcesPage() {
  const { state } = useLocation();
  const { view, metric } = state ? state : { view: 'Organization View', metric: 'Coverage' };
  return (
    <div>
      <p>{view} {metric}</p>
      <ResourcesTable></ResourcesTable>
    </div>
  );
}

export default TestResourcesPage;
