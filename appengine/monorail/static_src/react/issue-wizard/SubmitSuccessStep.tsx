 // Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {makeStyles} from '@material-ui/styles';

const userStyles = makeStyles({
  content: {
    fontSize: '15px',
    marginBottom: '15px',
  }
});

type Props = {
  link: string
}
export default function SubmitSuccessStep({link} : Props): React.ReactElement {
  const classes = userStyles();

  return (
    <>
    <h1>Well done!</h1>
    <div className={classes.content}>
      <div>Your issue has successfully submitted! Thank you for your contribution to maintaining Chrome.</div>
      <div>Click <a href={link}>here</a> to see your filed bug.</div>
    </div>
    <img src='/static/images/dog.png'/>
    </>
  );
}
