// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import {
  Autocomplete,
  Chip,
  Divider,
  TextField,
} from '@mui/material';
import { Outlet } from 'react-router-dom';
import { useContext, useState } from 'react';
import { ComponentContext } from '../../features/components/ComponentContext';

function NavBar() {
  const componentCtx = useContext(ComponentContext);
  const [navComps, setNavComps] = useState(componentCtx.components);

  const handleChange = (_, components) => {
    setNavComps(components.filter(
        (component) => component !== 'All Components'));
  };

  const handleDelete = (value) => {
    setNavComps(navComps.filter(
        (component) =>
          component !== value));
  };

  const handleBlur = () => {
    componentCtx.api.updateComponents(navComps);
  };

  function createChip(component: string, isDeletable: boolean) {
    if (isDeletable) {
      return (
        <Chip
          sx={{ 'color': 'white', '& .MuiChip-deleteIcon': {
            color: 'white',
          } }}
          label={component}
          key={component}
          variant="outlined"
          onDelete={() => handleDelete(component)}
        />
      );
    }
    return (
      <Chip
        sx={{ color: 'white' }}
        label={component}
        key={component}
        variant="outlined"
      />
    );
  }

  return (
    <AppBar position='relative'>
      <Toolbar>
        <Autocomplete
          multiple
          limitTags={2}
          data-testid="selectComponents"
          options={componentCtx.allComponents}
          value={navComps.length > 0 ? navComps : ['All Components']}
          onChange={handleChange}
          onBlur={handleBlur}
          renderInput={(params) => (
            <TextField {...params} InputProps={{ ...params.InputProps, style: { color: 'white' } }}/>
          )}
          renderTags={(components) => components.map(
              (component) =>
                component === 'All Components' ? createChip(component, false): createChip(component, true),
          )}
          sx={{ 'minWidth': '250px', 'width': '700px', 'border': 'none', '& fieldset': { border: 'none' },
            '& .MuiSvgIcon-root': {
              color: 'white',
            }, '& .MuiAutocomplete-tag': {
              color: 'white',
            },
          }}
        />
        <Divider orientation="vertical" flexItem />
      </Toolbar>
      <Outlet/>
    </AppBar>
  );
}
export default NavBar;
