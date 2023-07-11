// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { useContext } from 'react';
import { MetricsContext } from '../context/MetricsContext';
import ResourcesTableTimeline from './ResourcesTableTimeline';
import ResourcesTable from './ResourcesTable';

// We will use this to toggle between different tables
function ResourcesTableToggler() {
  const { isTimelineView } = useContext(MetricsContext);
  if (isTimelineView) {
    return (
      <ResourcesTableTimeline/>
    );
  }
  return (
    <ResourcesTable/>
  );
}

export default ResourcesTableToggler;
