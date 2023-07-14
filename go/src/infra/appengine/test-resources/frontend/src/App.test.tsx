// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { screen } from '@testing-library/react';
import { act } from 'react-dom/test-utils';
import App from './App';
import { renderWithComponentContext } from './utils/testUtils';

jest.mock('./components/NavBar', () => {
  const LandingPage = () => <div data-testid="Navbar" />;
  return LandingPage;
});

describe('when rendering the application', () => {
  it('should render the navbar component', async () => {
    await act(async () => {
      renderWithComponentContext(<App />, {});
    });
    expect(screen.getByTestId('Navbar')).toBeInTheDocument();
  });
});
