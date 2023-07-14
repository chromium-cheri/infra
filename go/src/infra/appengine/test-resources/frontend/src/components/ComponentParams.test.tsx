// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { BrowserRouter, useSearchParams } from 'react-router-dom';
import { act, screen } from '@testing-library/react';
import { renderWithComponentContext } from '../utils/testUtils';
import ComponentParams, { COMPONENT } from './ComponentParams';

const TestingComponent = () => {
  const [search] = useSearchParams();
  return (
    <>
      <div>component-{search.get(COMPONENT)}</div>
    </>
  );
};

describe('when rendering site', () => {
  it('should render url correctly', async () => {
    await act(async () => {
      renderWithComponentContext(
          <>
            <BrowserRouter>
              <ComponentParams/>
              <TestingComponent/>
            </BrowserRouter>
          </>
          , { component: 'Blink' });
    });
    expect(screen.getByText('component-Blink')).toBeInTheDocument();
  });
});
