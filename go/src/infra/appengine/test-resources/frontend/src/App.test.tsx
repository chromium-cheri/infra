// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import App from './App';

jest.mock('./pages/LandingPage', () => {
  const LandingPage = () => <div data-testid="landing-page" />;
  return LandingPage;
});

describe('when rendering the application', () => {
  it('should render the metrics page', () => {
    render(<App />);
    expect(screen.getByTestId('landing-page')).toBeInTheDocument();
  });
});
