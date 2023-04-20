// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import IconButton from '@mui/material/IconButton';
import Menu from '@mui/material/Menu';
import MenuItem from '@mui/material/MenuItem';
import MenuIcon from '@mui/icons-material/Menu';
import PopupState, { bindTrigger, bindMenu } from 'material-ui-popup-state';
import { Typography } from '@mui/material';
import { useNavigate, useParams } from 'react-router-dom';

export const horizontalAlign = {
  display: 'flex',
  alignItems: 'center',
};

export default function ComponentToggler() {
  const navigate = useNavigate();
  const params = useParams();

  const closePopup = (popupState) => {
    popupState.close();
  };
  const updateView = (component) => {
    navigate('/' + params.supportedView + '/component/' + component);
  };
  return (
    <div style={horizontalAlign}>
      <PopupState variant="popover" popupId="demo-popup-menu">
        {(popupState) => (
          <React.Fragment>
            <IconButton color="inherit" {...bindTrigger(popupState)} style={{ marginRight: '8px' }}>
              <MenuIcon></MenuIcon>
            </IconButton>
            <Menu {...bindMenu(popupState)}>
              <MenuItem onClick={() => {
                closePopup(popupState);
                updateView('Blink>CSS');
              }} value="2">Blink&gt;CSS</MenuItem>
              <MenuItem onClick={() => {
                closePopup(popupState);
                updateView('UI Browser');
              }} value="2">UI&gt;Browser</MenuItem>
            </Menu>
          </React.Fragment>
        )}
      </PopupState>
      <Typography style={{ width: '200px' }}variant='h6'> {params.component} </Typography>
    </div>
  );
}
