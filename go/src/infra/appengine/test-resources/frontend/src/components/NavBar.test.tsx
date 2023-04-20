// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import NavBar from './NavBar';

jest.mock('./ComponentToggler', () => {
    const ComponentToggler = () => <div data-testid="Component-page" />;
    return ComponentToggler;
  });

jest.mock('./ViewToggler', () => {
    const ViewToggler = () => <div data-testid="ViewToggler-page" />;
    return ViewToggler;
  });

describe('when rendering the navbar', () => {
    it('should render the ComponentToggler and ViewToggler', () => {
      render(<NavBar />);
      expect(screen.getByTestId('Component-page')).toBeInTheDocument();
      expect(screen.getByTestId('ViewToggler-page')).toBeInTheDocument();
    });
  });
  