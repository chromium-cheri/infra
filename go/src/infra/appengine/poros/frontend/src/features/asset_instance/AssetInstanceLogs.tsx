// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React, { useEffect } from 'react';
import CloseIcon from '@mui/icons-material/Close';
import Button from '@mui/material/Button';

import RefreshIcon from '@mui/icons-material/Refresh';
import { Box, Typography } from '@mui/material';
import Grid from '@mui/material/Grid';
import { useAppSelector, useAppDispatch } from '../../app/hooks';
import { fetchLogsAsync, hideLogs } from '../utility/utilitySlice';

export function AssetInstanceLogs() {
  let interval: any;
  const logs: string = useAppSelector((state) => state.utility.logs);

  const assetInstanceId: string = useAppSelector(
    (state) => state.utility.activeLogsAssetInstanceId
  );

  const createInterval = () => {
    clearInterval(interval);
    interval = setInterval(async () => {
      await dispatch(fetchLogsAsync({ assetInstanceId: assetInstanceId }));
    }, 30000);
  };

  useEffect(() => {
    createInterval();
    return () => clearInterval(interval);
  }, [assetInstanceId]);

  const dispatch = useAppDispatch();

  const handleCloseClick = () => {
    clearInterval(interval);
    dispatch(hideLogs());
  };

  const handleRefreshClick = async () => {
    await dispatch(fetchLogsAsync({ assetInstanceId: assetInstanceId }));
    createInterval();
  };

  return (
    <Box
      sx={{
        padding: 4,
      }}
    >
      <Grid container>
        <Grid
          item
          style={{
            display: 'flex',
            justifyContent: 'flex-start',
            alignItems: 'left',
          }}
          xs={8}
        >
          <Typography id="form-heading" data-testid="form-heading" variant="h5">
            Deployment Logs for Asset Instance: {assetInstanceId}
          </Typography>
        </Grid>
        <Grid
          item
          style={{
            display: 'flex',
            justifyContent: 'end',
            alignItems: 'right',
          }}
          xs={4}
        >
          <Button
            variant="outlined"
            onClick={handleRefreshClick}
            endIcon={<RefreshIcon />}
          >
            Refresh
          </Button>
          <Button
            variant="outlined"
            onClick={handleCloseClick}
            endIcon={<CloseIcon />}
          >
            Close
          </Button>
        </Grid>

        <Grid container spacing={2} padding={1} paddingTop={5}>
          <Grid item xs={12}>
            <Typography
              paragraph={true}
              padding={2}
              style={{
                maxHeight: 500,
                overflow: 'scroll',
              }}
            >
              {logs}
            </Typography>
          </Grid>
        </Grid>
      </Grid>
    </Box>
  );
}
