// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(juliacordero): Handle pRPC errors with a FE page

import {LitElement, html, css} from 'lit-element';
import {store, connectStore} from 'elements/reducers/base.js';
import * as issue from 'elements/reducers/issue.js';
import * as project from 'elements/reducers/project.js';
import 'elements/framework/links/mr-issue-link/mr-issue-link.js';
import './mr-grid-controls.js';
import './mr-grid.js';
import { commentsByApprovalName } from '../../reducers/issue.js';


export class MrGridPage extends connectStore(LitElement) {
  render() {
    const doneLoading = this.progress === 1;
    return html`
      <div id="grid-area">
        <mr-grid-controls
          .queryParams=${this.queryParams}
          .customIssueProperties=${this.fields}
          .issueCount=${this.issues.length}>
        </mr-grid-controls>
        <progress
          value=${this.progress}
          ?hidden=${doneLoading}
        ></progress>
        <div
          class="progress"
          ?hidden=${doneLoading}
        >${this.progress * 100}%</div>
        <br>
        <mr-grid
          .issues=${this.issues}
          .xAttr=${this.queryParams.x}
          .yAttr=${this.queryParams.y}
          .cellMode=${this.queryParams.cells ? this.queryParams.cells : 'tiles'}
          .queryParams=${this.queryParams}
          .projectName=${this.projectName}
        ></mr-grid>
      </div>
    `;
  }

  static get properties() {
    return {
      projectName: {type: String},
      issueEntryUrl: {type: String},
      queryParams: {type: Object},
      userDisplayName: {type: String},
      issues: {type: Array},
      fields: {type: Array},
      fetchingIssueList: {type: Boolean},
      progress: {type: Number},
    };
  };

  constructor() {
    super();
    this.issues = [];
    this.fields = [];
    this.fetchingIssueList = false;
    this.progress = 0;
  };

  updated(changedProperties) {
    if (changedProperties.has('projectName') ||
        changedProperties.has('queryParams')) {
      store.dispatch(issue.fetchIssueListData(this.queryParams, this.projectName));
      store.dispatch(project.fetchFieldsList(this.projectName));
    }
  }

  stateChanged(state) {
    this.issues = (issue.issueList(state) || []);
    this.fetchingIssueList =
      issue.requests(state).fetchIssueListData.requesting;
    if (this.fetchingIssueList) {
      this.progress = (issue.issueProgress(state) || 0);
    }
    this.issueCount = (issue.totalIssues(state) || 0);
    this.fields = (project.fieldsList(state) || []);
  }

  static get styles() {
    return css `
    div.progress {
      width: 25%;
      visibility: visible;
      margin-left: 2em;
    }
    progress {
      background-color: white;
      border: 2px solid  var(--chops-blue-300);
      border-radius: .25em;
      width: 25%;
      visibility: visible;
      margin-left: 2em;
    }
    ::-webkit-progress-bar {
      border-radius: .25em;
      background-color: white;
    }
    progress::-webkit-progress-value {
      transition: width 1s;
      background-color: var(--chops-blue-300);
    }
    `;
  }
};
customElements.define('mr-grid-page', MrGridPage);
