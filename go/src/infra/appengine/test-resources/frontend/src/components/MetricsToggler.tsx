// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { Button, Divider } from '@mui/material';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import WarningAmberIcon from '@mui/icons-material/WarningAmber';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import { useLocation, useNavigate } from 'react-router-dom';
import { horizontalAlign } from './ViewToggler';

export default function MetricsToggler() {
  const navigate = useNavigate();
  const { state } = useLocation();
  const { view } = state ? state : { view: 'Organization View' };
  const updateMetrics = (newMetric) => {
    navigate('/' + view + '/' + newMetric, { state: { view: view, metric: newMetric } });
  };
  return (
    <div style={horizontalAlign}>
      <Button
        sx={{ my: 2, color: 'white', display: 'block' }}
        style={horizontalAlign}
        onClick={() => {
          updateMetrics('Coverage');
        }}
      >
        <TaskAltIcon style={{ marginRight: '8px', color: 'rgb(168, 218, 181)' }}/>COVERAGE
      </Button>
      <Divider orientation="vertical" flexItem />
      <Button
        sx={{ my: 2, color: 'white', display: 'block' }}
        style={horizontalAlign}
        onClick={() => {
          updateMetrics('Resources');
        }}
      >
        <WarningAmberIcon style={{ marginRight: '8px', color: 'rgb(253, 214, 99)' }}/>RESOURCES
      </Button>
      <Divider orientation="vertical" flexItem />
      <Button
        sx={{ my: 2, color: 'white', display: 'block' }}
        style={horizontalAlign}
        onClick={() => {
          updateMetrics('Flakiness');
        }}
      >
        <ErrorOutlineIcon style={{ marginRight: '8px', color: 'rgb(237 108 2)' }} color='warning'/>FLAKINESS
      </Button>
    </div>
  );
}
