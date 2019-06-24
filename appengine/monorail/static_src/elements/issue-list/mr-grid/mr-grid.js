// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import './mr-grid-dropdown';
import {prpcClient} from 'prpc-client-instance.js';

// Define our component class.
// (Could be something like MrGrid.)
// Must define any properties and render function.
export class MrGrid extends LitElement {
  render() {
    return html`
    <mr-grid-dropdown> </mr-grid-dropdown>
      `;
  }

  static get properties() {
    return {
      projectName: {type: String},
      issueEntryUrl: {type: String},
      queryParams: {type: Object},
      userDisplayName: {type: String},
      issueList: {type: Object},
    };
  };

  constructor() {
    super();
  };

  static get styles() {
    // define css file.
  };

  connectedCallback() {
    super.connectedCallback();

    // Remove question mark at the start.
    const queryString = window.location.search.substring(1);
    this.queryParams = qs.parse(queryString);
  }

  updated(changedProperties) {
    if (changedProperties.has('projectName') ||
      changedProperties.has('queryParams')) {
      this._fetchListIssues(this.queryParams, this.projectName);
    }
  }

  async _fetchListIssues(queryParams, projectName) {
    const issueList = await prpcClient.call(
      'monorail.Issues', 'ListIssues', {
        query: queryParams.q,
        canned_query: queryParams.can,
        project_names: [projectName],
        pagination: {},
        group_by_spec: queryParams.groupby,
        sort_spec: queryParams.sort,
      }
    );
    this.issueList = issueList;
  }
};

customElements.define('mr-grid', MrGrid);

// End of file must call define() - ie "customElements.define('mr-app', MrApp)".
