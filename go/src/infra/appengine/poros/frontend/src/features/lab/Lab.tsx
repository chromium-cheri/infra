// Copyright 202 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';

import { useAppSelector, useAppDispatch } from '../../app/hooks';
import { createLabAsync, fetchLabAsync, selectLab } from './labSlice';

export function Lab() {
  const lab = useAppSelector(selectLab);
  const dispatch = useAppDispatch();
  const styles = {
    container: {
      width: 300,
      height: 300,
      margin: '50px auto',
      backgroundColor: 'orange',
      display: 'flex',
      flexDirection: 'column',
      justifyContent: 'center',
      alignItems: 'center',
      fontWeight: 'bold',
    },
  } as const;
  return (
    <div>
      <div>
        <button
          onClick={() =>
            dispatch(fetchLabAsync('5a83a83c-29e6-4ee5-912b-4fa4898fff5b'))
          }
        >
          Update
        </button>
        <span style={styles.container}>{lab.name}</span>
      </div>

      <div>
        <button
          onClick={() =>
            dispatch(createLabAsync({ name: '', description: '' }))
          }
        >
          Create
        </button>
        <span style={styles.container}>{lab.name}</span>
      </div>
    </div>
  );
}
