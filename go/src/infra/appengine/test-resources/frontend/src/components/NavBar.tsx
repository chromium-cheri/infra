// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import { Container, Divider } from '@mui/material';
import ViewToggler from './ViewToggler';
import ComponentToggler from './ComponentToggler';

function NavBar() {
  return (
    <AppBar position="static" style={{ paddingLeft: '0px' }}>
      <Container maxWidth={false} style={{ boxShadow: '0 4px 8px 0 rgba(0, 0, 0, 0.2), 0 6px 20px 0 rgba(0, 0, 0, 0.19)' }}>
        <Toolbar style={{ paddingLeft: '0px' }}>
          <ComponentToggler/>
          <Divider orientation="vertical" flexItem />
          <ViewToggler/>
          <Divider orientation="vertical" flexItem />
        </Toolbar>
      </Container>
    </AppBar>
  );
}
export default NavBar;
