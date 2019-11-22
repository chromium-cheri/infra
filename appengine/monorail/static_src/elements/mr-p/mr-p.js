// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import page from 'page';
import qs from 'qs';

import {getServerStatusCron} from 'shared/cron.js';
import 'elements/framework/mr-site-banner/mr-site-banner.js';
import {store, connectStore} from 'reducers/base.js';
import * as project from 'reducers/project.js';
import * as issue from 'reducers/issue.js';
import * as user from 'reducers/user.js';
import * as ui from 'reducers/ui.js';
import * as sitewide from 'reducers/sitewide.js';
import {arrayToEnglish} from 'shared/helpers.js';
import 'elements/framework/mr-header/mr-header.js';
import 'elements/framework/mr-keystrokes/mr-keystrokes.js';
import 'elements/help/mr-cue/mr-cue.js';
import {cueNames} from 'elements/help/mr-cue/cue-helpers.js';

import {SHARED_STYLES} from 'shared/shared-styles.js';

/**
 * `<mr-p>`
 *
 * The container component for all pages under the /p route
 *
 */
export class MrP extends connectStore(LitElement) {
  /** @override */
  static get styles() {
    return [
      SHARED_STYLES,
      css`
        :host {
          display: block;
          padding-top: var(--monorail-header-height);
          margin-top: -1px; /* Prevent a double border from showing up. */
        }
        main {
          border-top: var(--chops-normal-border);
        }
      `,
    ];
  }

  /** @override */
  render() {
    return html`
      <mr-keystrokes
        .projectName=${this.projectName}
        .issueId=${this.queryParams.id}
        .queryParams=${this.queryParams}
        .issueEntryUrl=${this.issueEntryUrl}
      ></mr-keystrokes>
      <mr-header
        .projectName=${this.projectName}
        .userDisplayName=${this.userDisplayName}
        .issueEntryUrl=${this.issueEntryUrl}
        .loginUrl=${this.loginUrl}
        .logoutUrl=${this.logoutUrl}
      ></mr-header>
      <mr-site-banner></mr-site-banner>
      <mr-cue
        cuePrefName=${cueNames.SWITCH_TO_PARENT_ACCOUNT}
        .loginUrl=${this.loginUrl}
        centered
        nondismissible
      ></mr-cue>
      <mr-cue
        cuePrefName=${cueNames.SEARCH_FOR_NUMBERS}
        centered
      ></mr-cue>
      <main>${this._renderPage()}</main>
    `;
  }

  _renderPage() {
    if (this.page === 'detail') {
      return html`
        <mr-issue-page
          .projectName=${this.projectName}
          .queryParams=${this.queryParams}
          .userDisplayName=${this.userDisplayName}
          .loginUrl=${this.loginUrl}
        ></mr-issue-page>
      `;
    } else if (this.page === 'grid') {
      return html`
        <mr-grid-page
          .projectName=${this.projectName}
          .queryParams=${this.queryParams}
          .userDisplayName=${this.userDisplayName}
        ></mr-grid-page>
      `;
    } else if (this.page === 'list') {
      return html`
        <mr-list-page
          .projectName=${this.projectName}
          .queryParams=${this.queryParams}
          .userDisplayName=${this.userDisplayName}
        ></mr-list-page>
      `;
    }
  }

  /** @override */
  static get properties() {
    return {
      /**
       * Backend-generated URL for the page the user is redirected to
       * for filing issues. This functionality is a bit complicated by the
       * issue wizard which redirects non-project members to an
       * authentiation flow for a separate App Engine app for the chromium
       * project.
       */
      issueEntryUrl: {type: String},
      /**
       * Backend-generated URL for the page the user is directed to for login.
       */
      loginUrl: {type: String},
      /**
       * Backend-generated URL for the page the user is directed to for logout.
       */
      logoutUrl: {type: String},
      /**
       * If the user is within a project page, this will be a string with
       * the name of the project the user is currently viewing.
       */
      projectName: {type: String},
      /**
       * The display name of the currently logged in user.
       */
      userDisplayName: {type: String},
      /**
       * The search parameters in the user's current URL.
       */
      queryParams: {type: Object},
      /**
       * A list of forms to check for "dirty" values when the user navigates
       * across pages.
       */
      dirtyForms: {type: Array},
      /**
       * App Engine ID for the current version being viewed.
       */
      versionBase: {type: String},
      /**
       * A String identifier for the page that the user is viewing.
       */
      page: {type: String},
      projectName: {type: String},
    };
  }

  /** @override */
  constructor() {
    super();
    this.queryParams = {};
    this.dirtyForms = [];
    this.projectName = '';
  }

  /** @override */
  stateChanged(state) {
    this.dirtyForms = ui.dirtyForms(state);
    this.queryParams = sitewide.queryParams(state);
  }

  /** @override */
  updated(changedProperties) {
    if (changedProperties.has('projectName')) {
      store.dispatch(project.fetch(this.projectName));
    }
  }

  /** @override */
  connectedCallback() {
    super.connectedCallback();

    // TODO(zhangtiff): Figure out some way to save Redux state between
    // page loads.

    // page doesn't handle users reloading the page or closing a tab.
    window.onbeforeunload = this._confirmDiscardMessage.bind(this);

    // Start a cron task to periodically request the status from the server.
    getServerStatusCron.start();

    page.base('/p');
    page('*', this._universalRouteHandler.bind(this));
    // Ultimately the list of projects should live under /p/ instead /hosting
    // page('/', this._loadProjectListPage.bind(this));

    // This assumes /detail, /list, /grid, or /chart
    page('/:project/issues/:mode', this._loadProject.bind(this), this._loadPage.bind(this));
    page();
  }

  // Functionality that runs on every single route change.
  _universalRouteHandler(ctx, next) {
    // Do anything that ALL /p/ routes need.
    const params = qs.parse(ctx.querystring);

    // Make sure queryPrams are not case sensitive.
    const lowerCaseParams = {};
    Object.keys(params).forEach((key) => {
      lowerCaseParams[key.toLowerCase()] = params[key];
    });
    ctx.query = lowerCaseParams;

    store.dispatch(sitewide.setQueryParams(ctx.query));
    next();
  }

  _loadProject(ctx, next) {
    this.projectName = ctx.params.project;
    next();
  }

  async _loadPage(ctx, next) {
    // Ideally we don't support /list?mode=chart, but people may have
    // bookmarked the old pages. Worth running an experiment to find out.
    const mode = ctx.params.mode === 'list' ?
        (ctx.query.mode ? ctx.query.mode : 'list') :
        ctx.params.mode;
    switch (mode) {
      case 'detail':
        store.dispatch(issue.setIssueRef(
          Number.parseInt(this.queryParams.id), this.projectName));
        await import(/* webpackChunkName: "mr-issue-page" */ '../issue-detail/mr-issue-page/mr-issue-page.js');
        this.page = 'detail';
        break;
      case 'grid':
        await import(/* webpackChunkName: "mr-grid-page" */ '../issue-list/mr-grid-page/mr-grid-page.js');
        this.page = 'grid';
        break;
      case 'list':
      default:
        await import(/* webpackChunkName: "mr-list-page" */ '../issue-list/mr-list-page/mr-list-page.js');
        this.page = 'list';
        break;
    }
  }

  _confirmDiscardMessage() {
    if (!this.dirtyForms.length) return null;
    const dirtyFormsMessage =
      'Discard your changes in the following forms?\n' +
      arrayToEnglish(this.dirtyForms);
    return dirtyFormsMessage;
  }
}

customElements.define('mr-p', MrP);
