// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useState } from 'react';
import { useQuery } from 'react-query';
import { useParams } from 'react-router-dom';

import Container from '@mui/material/Container';
import LinearProgress from '@mui/material/LinearProgress';
import Paper from '@mui/material/Paper';

import { getClustersService, BatchGetClustersRequest } from '../../services/cluster';
import ErrorAlert from '../error_alert/error_alert';
import FailuresTable from '../failures_table/failures_table';
import ImpactTable from '../impact_table/impact_table';
import { Box, Tab, Tabs, Typography } from '@mui/material';
import FirstFailures from '../first_failures/first_failures';

const ImpactSection = () => {
  const { project, algorithm, id } = useParams();
  const [tab, setTab] = useState('impact');
  let currentAlgorithm = algorithm;
  if (!currentAlgorithm) {
    currentAlgorithm = 'rules-v2';
  }
  const clustersService = getClustersService();
  const { isLoading, isError, data: cluster, error } = useQuery(['cluster', `${currentAlgorithm}:${id}`], async () => {
    const request: BatchGetClustersRequest = {
      parent: `projects/${encodeURIComponent(project || '')}`,
      names: [
        `projects/${encodeURIComponent(project || '')}/clusters/${encodeURIComponent(currentAlgorithm || '')}/${encodeURIComponent(id || '')}`,
      ],
    };

    const response = await clustersService.batchGet(request);

    // eslint-disable-next-line @typescript-eslint/no-non-null-assertion
    return response.clusters![0];
  });

  if (isLoading) {
    return <LinearProgress />;
  }

  if (isError || !cluster) {
    return <ErrorAlert
      errorText={`Got an error while loading the cluster: ${error}`}
      errorTitle="Failed to load cluster"
      showError />;
  }

  return (
    <Paper elevation={3} sx={{ pt: 1, pb: 4 }}>
      <Container maxWidth={false}>
        <Box sx={{ borderBottom: 1, borderColor: 'divider' }}>
          <Tabs value={tab} onChange={(_, newTab) => setTab(newTab)} aria-label="Detail section tabs">
            <Tab value="impact" label="Impact" id="tab-impact" aria-controls="tabpanel-impact" />
            <Tab value="first-failures" label="First Failures" id="tab-first-failures" aria-controls="tabpanel-first-failures" />
            <Tab value="recent-failures" label="Recent Failures" id="tab-recent-failures" aria-controls="tabpanel-recent-failures" />
          </Tabs>
        </Box>
        <TabPanel name="impact" value={tab}>
          <ImpactTable cluster={cluster}></ImpactTable>
        </TabPanel>
        <TabPanel name="first-failures" value={tab}>
          <FirstFailures clusterAlgorithm={currentAlgorithm}
                clusterId={id!}
                project={project!}></FirstFailures>
        </TabPanel>
        <TabPanel name="recent-failures" value={tab}>
          {
            (id && project) && (
              <FailuresTable
                clusterAlgorithm={currentAlgorithm}
                clusterId={id}
                project={project} />
            )
          }
        </TabPanel>
      </Container>
    </Paper>
  );
};

export default ImpactSection;

interface TabPanelProps {
  children?: React.ReactNode;
  name: string;
  value: string;
}

function TabPanel(props: TabPanelProps) {
  const { children, value, name, ...other } = props;

  return (
    <div
      role="tabpanel"
      hidden={value !== name}
      id={`tabpanel-${name}`}
      aria-labelledby={`tab-${name}`}
      {...other}
    >
      {value === name && (
        <Box sx={{ p: 3 }}>
          <Typography>{children}</Typography>
        </Box>
      )}
    </div>
  );
}