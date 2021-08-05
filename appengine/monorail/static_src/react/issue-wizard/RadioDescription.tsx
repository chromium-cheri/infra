// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {withStyles, makeStyles} from '@material-ui/core/styles';
import {blue, grey} from '@material-ui/core/colors';
import Radio, {RadioProps} from '@material-ui/core/Radio';

/**
 * `<RadioDescription />`
 *
 * React component for radio buttons and their descriptions
 * on the landing step of the Issue Wizard.
 *
 *  @return ReactElement.
 */
const BlueRadio = withStyles({
  root: {
    color: blue[400],
    '&$checked': {
      color: blue[600],
    },
  },
  checked: {},
})((props: RadioProps) => <Radio color="default" {...props} />);

const useStyles = makeStyles({
  flex: {
    display: 'flex',
    justifyContent: 'space-between',
  },
  container: {
    width: '320px',
    height: '150px',
    position: 'relative',
    display: 'inline-block',
  },
  text: {
    position: 'absolute',
    display: 'inline-block',
    left: '55px',
  },
  title: {
    marginTop: '7px',
    fontSize: '20px',
    color: grey[900],
  },
  subheader: {
    fontSize: '16px',
    color: grey[800],
  },
  line: {
    position: 'absolute',
    bottom: 0,
    width: '300px',
    left: '20px',
  }
});

export default function RadioDescription({radioValue, setRadioValue} : {radioValue: string, setRadioValue: Function}) {
  const classes = useStyles();

  const handleChange = (event: React.ChangeEvent<HTMLInputElement>) => {
    setRadioValue(event.target.value);
  };

  return (
    <div className={classes.flex}>
      <div className={classes.container}>
        <BlueRadio
          checked={radioValue === 'End User'}
          onChange={handleChange}
          value='End User'
          inputProps={{ 'aria-label': 'End User' }}
        />
        <div className={classes.text}>
          <p className={classes.title}>End User</p>
          <p className={classes.subheader}>I am a user trying to do something on a website.</p>
        </div>
        <hr color={grey[200]}className={classes.line}/>
      </div>
      <div className={classes.container}>
        <BlueRadio
          checked={radioValue === 'Web Developer'}
          onChange={handleChange}
          value='Web Developer'
          inputProps={{ 'aria-label': 'Web Developer' }}
        />
        <div className={classes.text}>
          <p className={classes.title}>Web Developer</p>
          <p className={classes.subheader}>I am a web developer trying to build something.</p>
        </div>
        <hr color={grey[200]}className={classes.line}/>
      </div>
      <div className={classes.container}>
        <BlueRadio
          checked={radioValue === 'Chromium Contributer'}
          onChange={handleChange}
          value='Chromium Contributer'
          inputProps={{ 'aria-label': 'Chromium Contributer' }}
        />
        <div className={classes.text}>
          <p className={classes.title}>Chromium Contributer</p>
          <p className={classes.subheader}>I know about a problem in specific tests or code.</p>
        </div>
        <hr color={grey[200]}className={classes.line}/>
      </div>
    </div>
    );
  }