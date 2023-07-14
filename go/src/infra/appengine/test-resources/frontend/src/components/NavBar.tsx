// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import { Button, Container, Divider, Menu, Typography } from '@mui/material';
import { Outlet, useNavigate, useParams } from 'react-router-dom';
import MenuIcon from '@mui/icons-material/Menu';
import TaskAltIcon from '@mui/icons-material/TaskAlt';
import WarningAmberIcon from '@mui/icons-material/WarningAmber';
import ErrorOutlineIcon from '@mui/icons-material/ErrorOutline';
import MenuItem from '@mui/material/MenuItem';
import { useContext, useState } from 'react';
import { ComponentContext } from '../features/context/ComponentContext';
import styles from './NavBar.module.css';

function NavBar() {
  const params = useParams();
  const navigate = useNavigate();
  const { allComponents, componentApi } = useContext(ComponentContext);
  const updateMetrics = (newComponent : any) => {
    navigate('/' + newComponent + '/component/' + params.component);
  };

  const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null);
  const open = Boolean(anchorEl);
  const handleClick = (event: React.MouseEvent<HTMLButtonElement>) => {
    setAnchorEl(event.currentTarget);
  };
  const handleClose = (component: string) => {
    // Todo - Fix problem where if you click outside it becomes "SyntheticEvent"
    componentApi.updateComponent(component);
    setAnchorEl(null);
  };

  return (
    <Container maxWidth={false}>
      <AppBar>
        <Toolbar>
          <div className={styles.horizontalCenter}>

            <><Button
              id="basic-button"
              aria-controls={open ? 'basic-menu' : undefined}
              aria-haspopup="true"
              aria-expanded={open ? 'true' : undefined}
              onClick={handleClick}
              color='inherit'
            >
              <MenuIcon/>
            </Button>
            <Menu
              id="basic-menu"
              anchorEl={anchorEl}
              open={open}
              onClose={handleClose}
              MenuListProps={{
                'aria-labelledby': 'basic-button',
              }}
            >
              {allComponents.length !== undefined ?
                allComponents.map(
                    (component) =>
                      <MenuItem onClick={() => handleClose( component )} key={component}>{component}</MenuItem>,
                ) : null
              }
            </Menu></>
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
        <Outlet/>
      </AppBar>
    </Container>

  );
}
export default NavBar;
