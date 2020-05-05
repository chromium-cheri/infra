// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// TODO(juliacordero): Handle pRPC errors with a FE page

import {LitElement, html, css} from 'lit-element';
import {store, connectStore} from 'reducers/base.js';
import {shouldWaitForDefaultQuery} from 'shared/helpers.js';
import * as issueV0 from 'reducers/issueV0.js';
import * as projectV0 from 'reducers/projectV0.js';
import * as sitewide from 'reducers/sitewide.js';
import 'elements/framework/links/mr-issue-link/mr-issue-link.js';
import '../mr-mode-selector/mr-mode-selector.js';
import '../mr-grid-page/mr-grid.js';

/**
 * <mr-kanban-page>
 *
 * Grid page view containing mr-grid.
 * @extends {LitElement}
 */
export class MrKanbanPage extends connectStore(LitElement) {
  /** @override */
  static get styles() {
    return css `
      :host {
        display: block;
        box-sizing: border-box;
        width: 100%;
        padding: 0.5em 8px;
      }
      .list-controls {
        display: flex;
        align-items: center;
        justify-content: flex-end;
        width: 100%;
        padding: 0.5em 0;
        height: 32px;
      }
      .right-controls {
        flex-grow: 0;
        display: flex;
        align-items: center;
        justify-content: flex-end;
      }
      mr-mode-selector {
        margin-left: 8px;
      }
      progress {
        background-color: white;
        border: 1px solid var(--chops-gray-500);
        width: 40%;
        margin-left: 1%;
        margin-top: 0.5em;
        visibility: visible;
      }
      ::-webkit-progress-bar {
        background-color: white;
      }
      progress::-webkit-progress-value {
        transition: width 1s;
        background-color: var(--chops-blue-700);
      }
      .empty-search {
        text-align: center;
        padding-top: 2em;
      }
    `;
  }

  /** @override */
  render() {
    const displayedProgress = this.progress || 0.02;
    const doneLoading = this.progress === 1;
    const noMatches = this.totalIssues === 0 && doneLoading;
    return html`
      <div class="list-controls">
        <div class="right-controls">
          <mr-mode-selector
            .projectName=${this.projectName}
            .queryParams=${this._queryParams}
            value="kanban"
          ></mr-mode-selector>
        </div>
      </div>
      ${noMatches ? html`
        <div class="empty-search">
          Your search did not generate any results.
        </div>` : html`
        <progress
          title="${Math.round(displayedProgress * 100)}%"
          value=${displayedProgress}
          ?hidden=${doneLoading}
        ></progress>`}
      <br>
      <mr-grid
        .issues=${this.issues}
        .xField=${'Status'}
        .yField=${'Owner'}
        .cellMode=${'tiles'}
        .queryParams=${this._queryParams}
        .projectName=${this.projectName}
        ></mr-grid>
    `;
  }

  /** @override */
  static get properties() {
    return {
      projectName: {type: String},
      _queryParams: {type: Object},
      userDisplayName: {type: String},
      issues: {type: Array},
      progress: {type: Number},
      totalIssues: {type: Number},
      _presentationConfigLoaded: {type: Boolean},
      /**
       * The current search string the user is querying for.
       * Project default if not specified.
       */
      _currentQuery: {type: String},
      /**
       * The current canned query the user is searching for.
       * Project default if not specified.
       */
      _currentCan: {type: String},
    };
  };

  /** @override */
  constructor() {
    super();
    this.issues = [];
    this.progress = 0;
    /** @type {string} */
    this.projectName;
    this._queryParams = {};
    this._presentationConfigLoaded = false;
  };

  /** @override */
  updated(changedProperties) {
    if (changedProperties.has('userDisplayName')) {
      store.dispatch(issueV0.fetchStarredIssues());
    }
    // TODO(zosha): Abort sets of calls to ListIssues when
    // queryParams.q is changed.
    if (this._shouldFetchMatchingIssues(changedProperties)) {
      this._fetchMatchingIssues();
    }
  }

  /**
   * Computes whether to fetch matching issues based on changedProperties
   * @param {Map} changedProperties
   * @return {boolean}
   */
  _shouldFetchMatchingIssues(changedProperties) {
    const wait = shouldWaitForDefaultQuery(this._queryParams);
    if (wait && !this._presentationConfigLoaded) {
      return false;
    } else if (wait && this._presentationConfigLoaded &&
        changedProperties.has('_presentationConfigLoaded')) {
      return true;
    } else if (changedProperties.has('projectName') ||
        changedProperties.has('_currentQuery') ||
        changedProperties.has('_currentCan')) {
      return true;
    }
    return false;
  }

  /** @private */
  _fetchMatchingIssues() {
    store.dispatch(issueV0.fetchIssueList(this.projectName, {
      ...this._queryParams,
      q: this._currentQuery,
      can: this._currentCan,
      maxItems: 500, // 500 items * 12 calls = max of 6,000 issues.
      maxCalls: 12,
    }));
  }

  /** @override */
  stateChanged(state) {
    this.projectName = projectV0.viewedProjectName(state);
    this.issues = (issueV0.issueList(state) || []);
    this.progress = (issueV0.issueListProgress(state) || 0);
    this.totalIssues = (issueV0.totalIssues(state) || 0);
    this._queryParams = sitewide.queryParams(state);
    this._currentQuery = sitewide.currentQuery(state);
    this._currentCan = sitewide.currentCan(state);
    this._presentationConfigLoaded =
      projectV0.viewedPresentationConfigLoaded(state);
  }
};
customElements.define('mr-kanban-page', MrKanbanPage);
