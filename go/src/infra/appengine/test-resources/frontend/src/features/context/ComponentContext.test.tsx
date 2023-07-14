// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { act } from 'react-dom/test-utils';
import { fireEvent, render, screen } from '@testing-library/react';
import { Button } from '@mui/material';
import * as Resources from '../../api/resources';
import { ComponentContext, ComponentContextProvider, ComponentContextValue } from './ComponentContext';

async function contextRender(ui: (value: ComponentContextValue) => React.ReactElement, { props } = { props: {} }) {
  await act(async () => {
    render(
        <ComponentContextProvider {... props}>
          <ComponentContext.Consumer>
            {(value) => ui(value)}
          </ComponentContext.Consumer>
        </ComponentContextProvider>,
    );
  },
  );
}

describe('ComponentContext values', () => {
  beforeEach(() => {
    jest.spyOn(Resources, 'listComponents').mockResolvedValue({
      components: ['1', '2', '3'],
    });
  });
  it('allComponents', async () => {
    await contextRender((value) => (
      <>
        <div>components-{value.allComponents[0]}</div>
        <div>components-{value.allComponents[1]}</div>
        <div>components-{value.allComponents[2]}</div>
      </>
    ));
    expect(screen.getByText('components-1')).toBeInTheDocument();
    expect(screen.getByText('components-2')).toBeInTheDocument();
    expect(screen.getByText('components-3')).toBeInTheDocument();
  });
  it('component', async () => {
    await contextRender((value) => (
      <>
        <Button data-testid='updateComponent' onClick={() => value.componentApi.updateComponent('comp')}>{'component-' + value.component}</Button>
      </>
    ), { props: { component: 'blink' } });
    expect(screen.getByText('component-Blink')).toBeInTheDocument();
    await act(async () => {
      fireEvent.click(screen.getByTestId('updateComponent'));
    });
    expect(screen.getByText('component-comp')).toBeInTheDocument();
  });
});
