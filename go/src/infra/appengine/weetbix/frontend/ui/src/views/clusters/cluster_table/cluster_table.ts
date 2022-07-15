/* eslint-disable @typescript-eslint/indent */
/* eslint-disable @typescript-eslint/no-inferrable-types */

export {}
// Copyright 2021 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
/*
import { LitElement, html, customElement, property, css, state } from 'lit-element';
import '@material/mwc-checkbox';
import '@material/mwc-formfield';
import '@material/mwc-icon/mwc-icon';
import '@material/mwc-list/mwc-list-item';
import '@material/mwc-select';
import {TextField} from '@material/mwc-textfield';

import { linkToCluster } from '../../../tools/urlHandling/links';

// ClusterTable lists the clusters tracked by Weetbix.
@customElement('cluster-table')
export class ClusterTable extends LitElement {

    @property()
    project = '';

    @property({ type: Number })
    days: number = 1;

    @property()
    impactFilter: ImpactType = 'preWeetbix';

    @property({ type: Boolean })
    residual: boolean = true;

    @property()
    sortBy: MetricName = 'presubmitRejects';

    @property()
    filter: string = '';

    @property({ type: Boolean })
    sortAscending: boolean = false;

    @state()
    clusters: Cluster[] | undefined;

    @state()
    filterHelpExpanded = false;

    connectedCallback() {
        super.connectedCallback()
        // Update filters to match the querystring without saving them.
        const searchParams = new URLSearchParams(window.location.search);
        if (searchParams.has('q')) {
            this.filter = searchParams.get('q') || '';
        }
        if (searchParams.has('sortby')) {
            this.sortBy = searchParams.get('sortby') as MetricName || 'presubmitRejects' ;
        }
        this.fetch();
    }

    onDaysChanged() {
        const item = this.shadowRoot!.querySelector('#days [selected]');
        if (item) {
            this.days = parseInt(item.getAttribute('value') || '1');
            this.requestUpdate();
        }
    }

    onImpactFilterChanged() {
        const item = this.shadowRoot!.querySelector('#impact-filter [selected]');
        if (item) {
            this.impactFilter = (item.getAttribute('value') || 'preWeetbix') as ImpactType;
            this.requestUpdate();
    updateSearch() {
        const newSearchParams = new URLSearchParams({
            ...(!this.filter ? {} : { q: this.filter }),
            ...(this.sortBy === 'presubmitRejects' ? {} : { sortBy: this.sortBy }),
          });
          let newSearchParamsStr = newSearchParams.toString();
          newSearchParamsStr = newSearchParamsStr ? '?' + newSearchParamsStr : '';
          const location = window.location;
          const newUrl = `${location.protocol}//${location.host}${location.pathname}${newSearchParamsStr}`;
          window.history.replaceState(null, '', newUrl);
    }
        
    
    fetch() {
        this.updateSearch();
        this.clusters = undefined;
        let query = `sortBy=${encodeURIComponent(this.sortBy)}`
        if (this.sortAscending) {
            query += '&sortAscending=true'
        }
        if (this.filter) {
            query += `&filter=${encodeURIComponent(this.filter)}`;
        }
        // TODO(mwarton): Set page query string with current parameters to fetch.
        fetch(`/api/projects/${encodeURIComponent(this.project)}/clusters?${query}`)
        .then(r => r.json())
        .then(clusters => {
            this.clusters = clusters || [];
            this.requestUpdate();
        });
    }

    sort(metric: MetricName) {
        if (metric === this.sortBy) {
            this.sortAscending = !this.sortAscending;
        } else {
            this.sortBy = metric;
            this.sortAscending = false;
        }
        this.fetch();
    }

    filterSubmitted() {
        const filterEl: TextField | null | undefined = this.shadowRoot?.querySelector('.filter');    
        if (!filterEl) {
            return;
        }
        if (filterEl.value != this.filter) {
            this.filter = filterEl.value;
            this.fetch();
        }
    }

    filterHelp() {
        return html`
        <div class="help-container">
            <div class="help">
                <p>Searching supports a subset of <a href="https://google.aip.dev/160">AIP-160 filtering</a>.<p>
                <p>A bare value is searched for in the columns test_id and failure_reason.  Values are case-sensitive. E.g. <b>ninja</b> or <b>"test failed"</b></p>
                <p>You can use AND, OR and NOT (case sensitive) logical operators, along with grouping. '-' is equivalent to NOT. Multiple bare values are considered to be AND separated.  These are equivalent: <b>hello world</b> and <b>hello AND world</b>.
                More examples: <b>a OR b</b> or <b>a AND NOT(b or -c)</b></p>
                <p>You can search particular columns with '=', '!=' and ':' (has) operators. The right hand side of the operator must be a simple value. E.g. <b>test_id:telemetry</b>, <b>-failure_reason:Timeout</b> or <b>ingested_invocation_id="build-8822963500388678513"</b></p>
                <p>Supported columns to search on:
                <ul>
                <li>test_id</li>
                <li>failure_reason</li>
                <li>realm</li>
                <li>ingested_invocation_id</li>
                <li>cluster_algorithm</li>
                <li>cluster_id</li>
                <li>variant_hash</li>
                <li>test_run_id</li>
                <li>presubmit_run_owner</li>
                </ul>
                </p>
            </div>
        </div>
        `;
    }
   
    render() {        
        // TODO(mwarton): Better loading/no clusters found behaviour.
        const clusterLink = (cluster: Cluster): string => {
            return linkToCluster(this.project, cluster.clusterId);
        };
        const metric = (c: Cluster, metric: MetricName): number => {
            let counts: Counts;
            switch (metric) {
                case 'presubmitRejects':
                    counts = this.days === 1 ? c.presubmitRejects1d : (this.days === 3 ? c.presubmitRejects3d : c.presubmitRejects7d);
                    break;
                case 'failures':
                    counts = this.days === 1 ? c.failures1d : (this.days === 3 ? c.failures3d : c.failures7d);
                    break;
                case 'testRunFailures':
                    counts = this.days === 1 ? c.testRunFailures1d : (this.days === 3 ? c.testRunFailures3d : c.testRunFailures7d);
                    break;
                default:
                    throw new Error('no such metric: ' + metric);
            }
            switch (this.impactFilter) {
                case 'nominal':
                    return this.residual ? counts.residual : counts.nominal;
                case 'preWeetbix':
                    return this.residual ? counts.residualPreWeetbix : counts.preWeetbix;
                case 'preExoneration':
                    return this.residual ? counts.residualPreExoneration : counts.preExoneration;
                default:
                    throw new Error('no such impact filter: ' + this.impactFilter);
            }
        };
        const sortedClusters = [...this.clusters];
        sortedClusters.sort((c1, c2) => {
            const m1 = metric(c1, this.sortMetric);
            const m2 = metric(c2, this.sortMetric);
            return this.ascending ? m1 - m2 : m2 - m1;
        });
        return html`
        <div id="container">
            <h1>Clusters in project ${this.project}</h1>
            <mwc-select id="days" outlined label="Time Scale" @change=${() => this.onDaysChanged()}>
                <mwc-list-item selected value="1">1 Day</mwc-list-item>
                <mwc-list-item value="3">3 Days</mwc-list-item>
                <mwc-list-item value="7">7 Days</mwc-list-item>
            </mwc-select>
            <mwc-select id="impact-filter" outlined label="Impact" @change=${() => this.onImpactFilterChanged()}>
                <mwc-list-item value="nominal">Actual Impact</mwc-list-item>
                <mwc-list-item selected value="preWeetbix">Without Weetbix Exoneration</mwc-list-item>
                <mwc-list-item value="preExoneration">Without All Exoneration</mwc-list-item>
            </mwc-select>
            <mwc-formfield label="Exclude impact already counted against Bug Clusters from Suggested Clusters">
                <mwc-checkbox checked class="child" @change=${() => {this.residual = !this.residual; this.requestUpdate();}} ?checked=${this.residual}></mwc-checkbox>
            </mwc-formfield>
        }
        return html`
        <div id="container">
            <h1>Bug clusters in project ${this.project} in last 24 hours</h1>
            <div class="search-area">
                <mwc-textfield label="Search" outlined class="filter" icon="search" value=${this.filter} @keypress=${(e: KeyboardEvent) => {
                    if (e.key == 'Enter') {
                        this.filterSubmitted();
                    } else {
                        this.filter = (e.target as HTMLInputElement).value;
                    }
                }}></mwc-textfield>
                <div>
                    <mwc-button ?outlined=${!this.filterHelpExpanded} ?raised=${this.filterHelpExpanded} icon="help_outline" label="Help" @click=${() => this.filterHelpExpanded = !this.filterHelpExpanded}></mwc-button>
                    ${this.filterHelpExpanded ? this.filterHelp() : ''}
                </div>
            </div>
            <table>
                <thead>
                    <tr>
                        <th>Bug</th>
                        <th>Cluster</th>
                        <th class="sortable" @click=${() => this.sort('presubmitRejects')}>
                            Presubmit Runs Failed
                            ${this.sortBy === 'presubmitRejects' ? html`<mwc-icon>${this.sortAscending ? 'expand_less' : 'expand_more'}</mwc-icon>` : null}
                        </th>
                        <th class="sortable" @click=${() => this.sort('ingestedInvocationFailures')}>
                            Invocations Failed
                            ${this.sortBy === 'ingestedInvocationFailures' ? html`<mwc-icon>${this.sortAscending ? 'expand_less' : 'expand_more'}</mwc-icon>` : null}
                        </th>
                        <th class="sortable" @click=${() => this.sort('testRunFailures')}>
                            Test Runs Failed
                            ${this.sortBy === 'testRunFailures' ? html`<mwc-icon>${this.sortAscending ? 'expand_less' : 'expand_more'}</mwc-icon>` : null}
                        </th>
                        <th class="sortable" @click=${() => this.sort('failures')}>
                            Unexpected Failures
                            ${this.sortBy === 'failures' ? html`<mwc-icon>${this.sortAscending ? 'expand_less' : 'expand_more'}</mwc-icon>` : null}
                        </th>
                    </tr>
                </thead>
                <tbody>
                    ${this.clusters !== undefined && this.clusters.map(c => html`
                    <tr>
                        <td class="bug">
                            ${c.bugLink ? html`<a href="${c.bugLink.url}">${c.bugLink.name}</a>` : null}
                        </td>
                        <td class="failure-reason" data-cy="cluster-link">
                            <a class="cluster-link" ?data-suggested=${!c.clusterId.algorithm.startsWith('rules')} href=${clusterLink(c)}>
                                ${c.title}
                            </a>
                        </td>
                        <td class="number">
                            <a class="cluster-link" href=${clusterLink(c)}>
                                ${c.presubmitRejects}
                            </a>
                        </td>
                        <td class="number">
                            <a class="cluster-link" href=${clusterLink(c)}>
                                ${c.ingestedInvocationFailures}
                            </a>
                        </td>
                        <td class="number">
                            <a class="cluster-link" href=${clusterLink(c)}>
                                ${c.testRunFailures}
                            </a>
                        </td>
                        <td class="number">
                            <a class="cluster-link" href=${clusterLink(c)}>
                                ${c.failures}
                            </a>
                        </td>
                    </tr>`)}
                </tbody>
            </table>
            ${this.clusters === undefined ? 'Loading...' : null}
        </div>`;
    }
    static styles = [css`
        #container {
            margin: 20px 14px;
        }
        #impact-filter {
            width: 280px;
        }
        h1 {
            font-size: 18px;
            font-weight: normal;
        }
        .search-area {
            display: flex;
            align-items: center;
            gap: 20px;
        }
        mwc-button[raised] {
            color: #fff;
        }
        .filter {
            width: 100%;
            --mdc-shape-small: 28px;
        }      
        .help-container {
            position: relative;
            max-width: 600px;
            margin: 0 0 20px auto;
        }  
        .help {
            border: solid 1px var(--divider-color);
            background-color: var(--block-background-color);
            padding: 20px;
            width: 600px;
            position: absolute;
            right: 0;
        }
        table {
            border-collapse: collapse;
            max-width: 100%;
        }
        th {
            font-weight: normal;
            color: var(--greyed-out-text-color);
            text-align: left;
            font-size: var(--font-size-small);
        }
        th.sortable {
            cursor: pointer;
        }
        td, th {
            padding: 4px;
            max-width: 80%;
        }
        td.number {
            text-align: right;
        }
        td a.cluster-link {
            display: block;
            text-decoration: none;
            color: inherit;
        }
        tbody tr:hover {
            background-color: var(--light-active-color);
        }
        .bug a {
            font-size: var(--font-size-small);
        }
        .bug a:hover {
            text-decoration: underline;
        }
        .failure-reason {
            word-break: break-all;
            font-size: var(--font-size-small);
        }
        a[data-suggested] {
            font-style: italic;
        }
        .empty {
            margin: 50px auto;
            max-width: 600px;
            font-size: 24px;
        }
        `];
}

type ImpactType = 'nominal' | 'preWeetbix' | 'preExoneration';

type MetricName = 'presubmitRejects' | 'ingestedInvocationFailures' | 'testRunFailures' | 'failures';

// Cluster is the cluster information sent by the server.
interface Cluster {
    clusterId: ClusterId;
    title: string;
    bugLink: BugLink;
    presubmitRejects: number;
    ingestedInvocationFailures: number;
    testRunFailures: number;
    failures: number;
}

interface BugLink {
    name: string;
    url: string;
}

interface ClusterId {
    algorithm: string;
    id: string;
}

interface Counts {
    nominal: number;
    preWeetbix: number;
    preExoneration: number;
    residual: number;
    residualPreWeetbix: number;
    residualPreExoneration: number;
}
*/