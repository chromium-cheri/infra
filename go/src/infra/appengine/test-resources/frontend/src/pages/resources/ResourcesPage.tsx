// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Paper } from '@mui/material';
import { TableContextProvider } from '../../features/context/TableContext';
import { MetricsContextProvider } from '../../features/context/MetricsContext';
import ResourcesToolbar from '../../features/resources/ResourcesToolbar';
import ResourcesSearchParams from '../../features/resources/ResourcesSearchParams';
import ResourcesTableToggler from '../../features/resources/ResourcesTableToggler';

function ResourcesPage() {
  return (
    <TableContextProvider>
      <MetricsContextProvider>
        <ResourcesToolbar/>
        <Paper sx={{ margin: '10px 20px' }}>
          <ResourcesTableToggler/>
        </Paper>
        <ResourcesSearchParams/>
      </MetricsContextProvider>
    </TableContextProvider>
  );
}

export default ResourcesPage;
