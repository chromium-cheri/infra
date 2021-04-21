// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';
import {assert} from 'chai';
import {fireEvent, render} from '@testing-library/react';

import {ReactAutocomplete} from './ReactAutocomplete.tsx';

describe.only('ReactAutocomplete', () => {
  it('renders', async () => {
    const {container} = render(<ReactAutocomplete label="cool" options={[]} />);

    assert.isNotNull(container.querySelector('input'));
  });

  it('filterOptions label matching', async () => {
    const {container} = render(<ReactAutocomplete
      label="cool"
      getOptionLabel={() => 'option 1 label'}
      options={['option 1']}
    />);

    const input = container.querySelector('input');
    assert.isNotNull(input);
    if (!input) return;

    assert.strictEqual(input?.value, '');
    fireEvent.change(input, {target: {value: 'lab'}});
    assert.strictEqual(input?.value, 'lab');
    fireEvent.keyDown(input, {key: 'Enter', code: 'Enter'});
    assert.strictEqual(input?.value, 'option 1 label');
  })

  it('filterOptions description matching', async () => {
    const {container} = render(<ReactAutocomplete
      label="cool"
      options={[]}
    />);
  })

  it('filterOptions no match', async () => {
    const {container} = render(<ReactAutocomplete
      label="cool"
      getOptionLabel={() => 'penguins'}
      options={[]}
    />);

    const input = container.querySelector('input');
    assert.isNotNull(input);
    if (!input) return;

    assert.strictEqual(input?.value, '');
    fireEvent.change(input, {target: {value: 'foobar'}});
    assert.strictEqual(input?.value, 'foobar');
    fireEvent.click(input, {button: 1});
    fireEvent.keyDown(input, {key: 'Enter', code: 'Enter'});
    assert.strictEqual(input?.value, 'foobar');
  })
});
