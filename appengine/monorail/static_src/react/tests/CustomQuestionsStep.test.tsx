// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {assert} from 'chai';
import {render} from '@testing-library/react';
import CustomQuestionsStep from 'react/issue-wizard/CustomQuestionsStep.tsx';
import {CustomQuestionType} from 'react/issue-wizard/IssueWizardTypes.tsx';
import userEvent from '@testing-library/user-event';
import {screen} from '@testing-library/dom';

describe('IssueWizard CustomQuestionsStep', () => {
  it('renders', async () => {
    render(<CustomQuestionsStep questions={[]}/>);
    const stepper = document.getElementById("mobile-stepper")

    assert.isNotNull(stepper);
  });

  it('render InputType Question', async () => {
    const questionList = [{
      type: CustomQuestionType.Input,
      question: "this is a test",
    }]
    const {container} = render(<CustomQuestionsStep questions={questionList}/>);
    const input = container.querySelector('input');
    assert.isNotNull(input);
  })

  it('render TextType Question', async () => {
    const questionList = [{
      type: CustomQuestionType.Text,
      question: "this is a test",
    }]
    const {container} = render(<CustomQuestionsStep questions={questionList}/>);
    const input = container.querySelector('textarea');
    assert.isNotNull(input);
  })

  it('render Selector Question', async () => {
    const questionList = [{
      type: CustomQuestionType.Select,
      question: "this is a test",
      options:['op1', 'op2'],
      subQuestions: null,
    }];
    const {container} = render(<CustomQuestionsStep questions={questionList}/>);

    const form = container.querySelector('form');
    assert.isNotNull(form);

    const options = document.getElementById('outlined-select-category');

    if (!options) {
      throw new Error('Options is undefined');
    }

    userEvent.click(options)

    const count = screen.getAllByTestId('select-menu-item').length;

    assert.equal(count, 2);
  })

  it('select different option and render related subQuestions', async () => {
    const questionList = [{
      type: CustomQuestionType.Select,
      question: "this is a test",
      options:['op1', 'op2'],
      subQuestions: [
        null,
        {
          type: CustomQuestionType.Text,
          question: "input sub question",
        }
      ],
    }];
    const {container} = render(<CustomQuestionsStep questions={questionList}/>);

      //check init a textarea type subQuestion is not rendered
      assert.isNull(container.querySelector('textarea'));

      //open the list and select an option
      const options = document.getElementById('outlined-select-category');
      if (!options) {
        throw new Error('Options is undefined');
      }
      await userEvent.click(options);
      const displayOptionList = screen.getAllByTestId('select-menu-item');
      await displayOptionList[1].click();

      //check the input type subQuestion is rendered
      assert.isNotNull(container.querySelector('textarea'));

  })
});
