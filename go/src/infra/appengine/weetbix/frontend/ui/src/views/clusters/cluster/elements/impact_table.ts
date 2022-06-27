// Copyright 2022 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {
  customElement,
  html,
  LitElement,
  property,
} from 'lit-element';
import { Ref } from 'react';

import { Cluster, Counts } from '../../../../services/cluster';

const metric = (counts: Counts | undefined): string => {
  if (counts) {
    return counts.nominal || '0';
  }
  return '';
};

@customElement('impact-table')
export class ImpactTable extends LitElement {
  @property({ attribute: false })
    currentCluster!: Cluster;

  @property({ attribute: false })
    ref: Ref<ImpactTable> | null = null;

  render() {
    const presubmitRunsFailed = this.currentCluster.impact.find((i) => i.metric == 'USER_CLS_FAILED_PRESUBMIT');
    const criticalFailureExonerated = this.currentCluster.impact.find((i) => i.metric == 'CRITICAL_FAILURES_EXONERATED');
    const failures = this.currentCluster.impact.find((i) => i.metric == 'FAILURES');

    return html`
    <table data-testid="impact-table">
        <thead>
            <tr>
                <th></th>
                <th>1 day</th>
                <th>3 days</th>
                <th>7 days</th>
            </tr>
        </thead>
        <tbody class="data">
            <tr>
                <th>User Cls Failed Presubmit</th>
                <td class="number">${metric(presubmitRunsFailed?.oneDay)}</td>
                <td class="number">${metric(presubmitRunsFailed?.threeDay)}</td>
                <td class="number">${metric(presubmitRunsFailed?.sevenDay)}</td>
            </tr>
            <tr>
                <th>Presubmit-Blocking Failures Exonerated</th>
                <td class="number">${metric(criticalFailureExonerated?.oneDay)}</td>
                <td class="number">${metric(criticalFailureExonerated?.threeDay)}</td>
                <td class="number">${metric(criticalFailureExonerated?.sevenDay)}</td>
            </tr>
            <tr>
                <th>Total Failures</th>
                <td class="number">${metric(failures?.oneDay)}</td>
                <td class="number">${metric(failures?.threeDay)}</td>
                <td class="number">${metric(failures?.sevenDay)}</td>
            </tr>
        </tbody>
    </table>`;
  }
}
