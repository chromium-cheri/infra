// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@testing-library/jest-dom';

import fetchMock from 'fetch-mock-jest';
import React from 'react';

import {
    fireEvent,
    screen,
    waitFor
} from '@testing-library/react';

import { Rule } from '../../../services/rules';
import { noopStateChanger } from '../../../testing_tools/functions';
import { renderWithRouterAndClient } from '../../../testing_tools/libs/mock_router';
import { mockFetchAuthState } from '../../../testing_tools/mocks/authstate_mock';
import {
    mockFetchProjectConfig
} from '../../../testing_tools/mocks/project_config_mock';
import { createDefaultMockRule } from '../../../testing_tools/mocks/rule_mock';
import BugEditDialog from './bug_edit_dialog';

afterEach(() => fetchMock.reset());

describe('Test BugEditDialog component', () => {
    it('given a bug, then should display details', async () => {
        mockFetchProjectConfig();
        renderWithRouterAndClient(
            <BugEditDialog
                open
                rule={createDefaultMockRule()}
                setOpen={noopStateChanger}
            />,
            '/p/chromium',
            '/p/:project',
        );

        await screen.findByText("Save");

        expect(screen.getByText("Save")).toBeInTheDocument();
        expect(screen.getByText("Cancel")).toBeInTheDocument();
        expect(screen.getByText("Bug number")).toBeInTheDocument();
    });

    it('when changing bug details, then should update rule', async () => {
        mockFetchProjectConfig();
        mockFetchAuthState();
        renderWithRouterAndClient(
            <BugEditDialog
                open
                rule={createDefaultMockRule()}
                setOpen={noopStateChanger}
            />,
            '/p/chromium',
            '/p/:project',
        );

        await screen.findByText("Save");
        fireEvent.change(screen.getByTestId("bug-number"), { target: { value: '6789' } });

        const updatedRule: Rule = {
            ...createDefaultMockRule(),
            bug: {
                id: 'chromium/6789',
                linkText: 'new-bug',
                system: 'monorail',
                url: 'http://linktobug',
            }
        };
        fetchMock.get('', (updatedRule), {
            headers: {
                "X-Prpc-Grpc-Code": "0"
            }
        });
        fireEvent.click(screen.getByText("Save"));
        await waitFor(() => fetchMock.mock.calls.length === 3);
        expect(fetchMock.mock.calls.length).toEqual(3);
        expect(screen.getByTestId("bug-number")).toHaveValue("6789");
    });
});