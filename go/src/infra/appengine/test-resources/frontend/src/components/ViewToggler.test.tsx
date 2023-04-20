// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import { MemoryRouter } from 'react-router-dom';
import ViewToggler from './ViewToggler';

describe('when rendering the ViewToggler', () => {
  it('should render the correct views to navigate through', () => {
    render(
        <MemoryRouter>
            <ViewToggler></ViewToggler>
        </MemoryRouter>
    );
    expect(screen.getByText('COVERAGE')).toBeInTheDocument();
    expect(screen.getByText('RESOURCES')).toBeInTheDocument();
    expect(screen.getByText('FLAKINESS')).toBeInTheDocument();
  });
});
