// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import { Button, Container, Divider, IconButton, Typography } from '@mui/material';
import { Navigate, Outlet, useNavigate, useParams } from 'react-router-dom';
import MenuIcon from '@mui/icons-material/Menu';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import WarningAmberIcon from '@mui/icons-material/WarningAmber';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import styles from './Navbar.module.css';

function NavBar() {
  const params = useParams();
  const navigate = useNavigate();

  const updateMetrics = (newComponent) => {
    navigate('/' + newComponent + '/component/' + params.component);
  };
  if (params.component === undefined) {
    console.error('should hit this once');
    return <Navigate replace to='/resources/component/Blink>CSS'/>;
  }
  return (
    <AppBar position="relative">
      <Container maxWidth={false}>
        <Toolbar style={{ paddingLeft: '0px' }}>
          <div className={styles.horizontalCenter}>
            <IconButton color="inherit" style={{ marginRight: '8px' }}>
              <MenuIcon></MenuIcon>
            </IconButton>
            <Typography className={styles.componentTypography} variant='h6'> {params.component} </Typography>
          </div>
          <Divider orientation="vertical" flexItem />
          <div className={styles.horizontalCenter}>
            <Button
              sx={{ my: 2, color: 'white' }}
            >
              <TaskAltIcon className={styles.coverageButton}/>COVERAGE
            </Button>
            <Divider orientation="vertical" flexItem />
            <Button
              sx={{ my: 2, color: 'white' }}
              onClick={() => {
                updateMetrics('resources');
              }}
            >
              <WarningAmberIcon className={styles.resourcesButton}/>RESOURCES
            </Button>
            <Divider orientation="vertical" flexItem />
            <Button
              sx={{ my: 2, color: 'white' }}
            >
              <ErrorOutlineIcon className={styles.flakinessButton}/>FLAKINESS
            </Button>
          </div>
          <Divider orientation="vertical" flexItem />
        </Toolbar>
      </Container>
      <Outlet/>
    </AppBar>
  );
}
export default NavBar;
