// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {createTheme} from '@material-ui/core/styles';
import {makeStyles} from '@material-ui/styles';
import {spacing} from '@material-ui/system'
import AppBar from '@material-ui/core/AppBar';
import Toolbar from '@material-ui/core/Toolbar';
import Typography from '@material-ui/core/Typography'



const theme = {
  spacing: 8,
}

const useStyles = makeStyles({
  root: {
    width: '100%',
    flexGrow: 1,
  },
}, {defaultTheme: theme});

export default function Header() {
  const classes = useStyles();

  let text;

  return (
    <>
    <AppBar sx={{bgcolor: "white"}}>
      <Toolbar sx={{margin: '20px 20px'}}>
        <img src='/static/images/chromium.svg' width='=40' height='40'/>
        <Typography variant="h5" component="div" color="black"> Bugs</Typography>
      </Toolbar>
    </AppBar>
    <Toolbar />
    </>
  );


}