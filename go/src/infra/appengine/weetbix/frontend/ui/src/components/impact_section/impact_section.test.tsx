// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
import '@testing-library/jest-dom';

import fetchMock from 'fetch-mock-jest';
import React from 'react';

import {
    screen
} from '@testing-library/react';

import { renderWithRouterAndClient } from '../../testing_tools/libs/mock_router';
import { getMockCluster } from '../../testing_tools/mocks/cluster_mock';
import ImpactSection from './impact_section';

describe('Test ImpactSection component', () => {
    it('given a project and a rule id, then should load cluster for that rule', async () => {
        renderWithRouterAndClient(
            <ImpactSection />,
            '/p/chromium/rules/123456',
            '/p/:project/rules/:id');

        await screen.findByText('Impact');

        fetchMock.get('/api/projects/chromeos/clusters/rules-v1/648191f9593aca365ba3a7510f95aae5', getMockCluster('123456'));

        await screen.findByTestId('impact-table');

        expect(screen.getByText('1 day')).toBeInTheDocument();
        expect(screen.getByText('3 days')).toBeInTheDocument();
        expect(screen.getByText('7 days')).toBeInTheDocument();
        expect(screen.getByText('User Cls Failed Presubmit')).toBeInTheDocument();
        expect(screen.getByText('Test Runs Failed')).toBeInTheDocument();
        expect(screen.getByText('Unexpected Failures')).toBeInTheDocument();

        await screen.findByTestId('failures-table');
    });
});