// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react'
import OutlinedInput from "@material-ui/core/OutlinedInput";
type Props = {
  question: string,
  updateAnswers: Function,
}

// TODO:(yuxuan) add the style
export default function InputTypeCustomQuestion(props: Props): React.ReactElement {
  const {question, updateAnswers} = props;
  const [answer, setAnswer] = React.useState('');
  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    setAnswer(e.target.value);
    updateAnswers(e.target.value);
  };
  return (
    <>
      <h3>{question}</h3>
      <OutlinedInput
        id="component-outlined"
        value={answer}
        onChange={handleChange}
      />
    </>
  );
}
