// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import { render, screen } from '@testing-library/react';
import ComponentToggler from './ComponentToggler';
import { MemoryRouter, Route, Routes } from 'react-router-dom';

describe('when rendering the componentToggler', () => {
  it('should render the correct component', () => {
    render(
        <MemoryRouter initialEntries={['/coverage/component/UI>Browser']}>
            <Routes>
                <Route path="/coverage/component/:component" element={<ComponentToggler/>}>
                </Route>
            </Routes>
        </MemoryRouter>
    );
    expect(screen.getByText('UI>Browser')).toBeInTheDocument();
  });
});
