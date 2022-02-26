// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {makeStyles} from '@material-ui/styles';
import {grey} from '@material-ui/core/colors';

const userStyles = makeStyles({
  greyText: {
    color: grey[600],
  },
  root: {
    width: '100%',
  },
});

type Props = {
  onSubmit: Function,
}

export default function ConfirmationStep(props: Props): React.ReactElement {

  const classes = userStyles();

  return (
    <>
      <h2 className={classes.greyText}>Well done!</h2>
      <h3 className={classes.root}>Your issue has been successfully submitted. Thank you for your contribution to maintaining Chrome.</h3>
      <h3 className={classes.root}>Click here to see your filed bug.</h3>
    </>
  );

}