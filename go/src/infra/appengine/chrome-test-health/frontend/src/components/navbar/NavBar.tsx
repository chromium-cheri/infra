// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import AppBar from '@mui/material/AppBar';
import Toolbar from '@mui/material/Toolbar';
import {
  Autocomplete,
  AutocompleteChangeReason,
  Divider,
  FilterOptionsState,
  TextField,
} from '@mui/material';
import { Outlet } from 'react-router-dom';
import { useContext, useRef, useState } from 'react';
import { ComponentContext } from '../../features/components/ComponentContext';
import styles from './NavBar.module.css';

function filterComponents(all: string[], state: FilterOptionsState<string>): string[] {
  const pieces = state.inputValue.split(',');
  const fragment = (pieces.pop() || '').trim().toLowerCase();
  return all.filter((cmp) => cmp.toLowerCase().includes(fragment));
}

function sanitizeComponents(current: string, add: string | null = null): string {
  let newComponents = current.split(',');
  if (add !== null && add !== '') {
    newComponents.pop();
    newComponents.push(add);
  }
  newComponents = newComponents.map((c) => c.trim());
  newComponents = newComponents.filter((c, i) => {
    return c !== '' && newComponents.indexOf(c) === i;
  });
  return newComponents.join(', ');
}

function NavBar() {
  const componentCtx = useContext(ComponentContext);
  const [components, setComponents] = useState(componentCtx.components?.join(', ') || '');
  const componentsFieldRef = useRef<HTMLInputElement>(null);

  function onComponentsChange(
      _: React.SyntheticEvent<Element, Event>,
      value: string | null,
      reason: AutocompleteChangeReason,
  ) {
    switch (reason) {
      case 'clear':
        setComponents('');
        break;
      case 'createOption':
        setComponents(sanitizeComponents(value || ''));
        componentsFieldRef.current?.blur();
        break;
      case 'selectOption': {
        const newComponents = sanitizeComponents(
            componentsFieldRef.current?.value || '',
            value,
        );
        setComponents(newComponents);
        break;
      }
    }
  }

  function onComponentsBlur() {
    const components = sanitizeComponents(componentsFieldRef.current?.value || '');
    setComponents(components);
    if (components === '') {
      componentCtx.api.updateComponents([]);
    } else {
      componentCtx.api.updateComponents(components.split(', '));
    }
  }

  return (
    <AppBar position='relative'>
      <Toolbar>
        <Autocomplete
          freeSolo
          data-testid="componentsAutocomplete"
          options={componentCtx.allComponents.filter((f) => (f !== 'Unknown'))}
          value={components}
          onChange={onComponentsChange}
          onBlur={onComponentsBlur}
          filterOptions={filterComponents}
          renderInput={(params) => (
            <TextField {...params}
              variant='standard'
              data-testid="componentsTextField"
              className={styles.componentInput}
              placeholder='All Components'
              inputRef={componentsFieldRef}
              InputProps={{
                disableUnderline: true,
                style: {
                  color: 'white',
                  fontSize: '1.25rem',
                  fontWeight: 400,
                },
                ...params.InputProps,
              }}
              sx={{ input: { '&::placeholder': { opacity: 0.9 } } }}
            />
          )}
          sx={{
            'width': '500px',
            'mr': 2,
            '& .MuiSvgIcon-root': {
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
