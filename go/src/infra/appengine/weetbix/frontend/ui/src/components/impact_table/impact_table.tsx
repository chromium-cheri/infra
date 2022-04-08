// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import React from 'react';

import { Cluster, Counts } from '../../services/cluster';
import HelpTooltip from '../help_tooltip/help_tooltip';


const userClsFailedPresubmitTooltipText = 'The number of distinct developer changelists that failed at least one CQ run because of failure(s) in this cluster.';
const testRunsFailedTooltipText = 'The number of invocations (e.g. swarming tasks used to run tests) failed because of failures in this cluster. Invocations are usually expensive to setup and retry, so this is a measure of machine time wasted.';
const unexpectedFailuresTooltipText = 'The total number of test results in this cluster.';

interface Props {
    cluster: Cluster;
}

const ImpactTable = ({ cluster }: Props) => {
    const metric = (counts: Counts): number => {
        return counts.preWeetbix;
    };

    return (
        <table data-testid="impact-table">
            <thead>
                <tr>
                    <th></th>
                    <th>1 day</th>
                    <th>3 days</th>
                    <th>7 days</th>
                </tr>
            </thead>
            <tbody>
                <tr>
                    <th>User Cls Failed Presubmit <HelpTooltip text={userClsFailedPresubmitTooltipText} /></th>
                    <td>{metric(cluster.presubmitRejects1d)}</td>
                    <td>{metric(cluster.presubmitRejects3d)}</td>
                    <td>{metric(cluster.presubmitRejects7d)}</td>
                </tr>
                <tr>
                    <th>Test Runs Failed <HelpTooltip text={testRunsFailedTooltipText} /></th>
                    <td>{metric(cluster.testRunFailures1d)}</td>
                    <td>{metric(cluster.testRunFailures3d)}</td>
                    <td>{metric(cluster.testRunFailures7d)}</td>
                </tr>
                <tr>
                    <th>Unexpected Failures <HelpTooltip text={unexpectedFailuresTooltipText} /></th>
                    <td>{metric(cluster.failures1d)}</td>
                    <td>{metric(cluster.failures3d)}</td>
                    <td>{metric(cluster.failures7d)}</td>
                </tr>
            </tbody>
        </table>
    );
};

export default ImpactTable;