// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import page from 'page';

import {getServerStatusCron} from 'shared/cron.js';
import {store, connectStore} from 'reducers/base.js';
import * as ui from 'reducers/ui.js';
import * as user from 'reducers/user.js';
import {arrayToEnglish} from 'shared/helpers.js';

/**
 * `<mr-app>`
 *
 * The container component for all pages under the Monorail SPA.
 *
 */
export class MrApp extends connectStore(LitElement) {
  /** @override */
  render() {
    switch (this.childPath) {
      case 'p':
        return html`<mr-p
          .userDisplayName=${this.userDisplayName}
          .issueEntryUrl=${this.issueEntryUrl}
          .loginUrl=${this.loginUrl}
          .logoutUrl=${this.logoutUrl}
          .versionBase=${this.versionBase}>`;
      case 'u':
        return html`<mr-u
          .userDisplayName=${this.userDisplayName}
          .issueEntryUrl=${this.issueEntryUrl}
          .loginUrl=${this.loginUrl}
          .logoutUrl=${this.logoutUrl}
          .versionBase=${this.versionBase}>`;
    }
  }

  /** @override */
  static get properties() {
    return {
      /**
       * First section of the path for children
       */
      childPath: {type: String},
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
       * The display name of the currently logged in user.
       */
      userDisplayName: {type: String},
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
       * A String for the title of the page that the user will see
       * in their browser
       * tab. ie: equivalent to the <title> tag.
       */
      pageTitle: {type: String},
      /**
       * The page.js context for the viewed page is saved for reference
       * in future navigations.
       */
      _currentContext: {type: Object},
    };
  }

  /** @override */
  constructor() {
    super();
    this.dirtyForms = [];
    this._currentContext = {};
    this.childPath = 'p';
  }

  /** @override */
  stateChanged(state) {
    this.dirtyForms = ui.dirtyForms(state);
  }

  /** @override */
  updated(changedProperties) {
    if (changedProperties.has('userDisplayName')) {
      store.dispatch(user.fetch(this.userDisplayName));
    }
    if (changedProperties.has('pageTitle')) {
      // To ensure that changes to the page title are easy to reason about,
      // we want to sync the current pageTitle in the Redux state to
      // document.title in only one place in the code.
      document.title = this.pageTitle;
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

    page('*', this._universalRouteHandler.bind(this));
    // Ultimately the list of projects should live under /p/ instead /hosting
    page('/p', '/p/');
    page('/p/', this._loadMrP.bind(this));
    page('/p/*', this._loadMrP.bind(this));

    page('/u', '/u/');
    page('/u/', this._loadMrU.bind(this));
    page('/u/*', this._loadMrU.bind(this));
    page();
  }

  /**
   * Functionality that runs on every single route change.
   * @param {Object} ctx
   * @param {Function} next
   */
  _universalRouteHandler(ctx, next) {
    // Scroll to the requested element if a hash is present.
    if (ctx.hash) {
      store.dispatch(ui.setFocusId(ctx.hash));
    }

    // We're not really navigating anywhere, so don't do anything.
    if (this._currentContext && this._currentContext.path &&
        ctx.path === this._currentContext.path) {
      Object.assign(ctx, this._currentContext);
      // Set ctx.handled to false, so we don't push the state to browser's
      // history.
      ctx.handled = false;
      return;
    }

    // Check if there were forms with unsaved data before loading the next
    // page.
    const discardMessage = this._confirmDiscardMessage();
    if (!discardMessage || confirm(discardMessage)) {
      // Clear the forms to be checked, since we're navigating away.
      store.dispatch(ui.clearDirtyForms());
    } else {
      Object.assign(ctx, this._currentContext);
      // Set ctx.handled to false, so we don't push the state to browser's
      // history.
      ctx.handled = false;
      // We don't call next to avoid loading whatever page was supposed to
      // load next.
      return;
    }

    this._currentContext = ctx;

    // Increment the count of navigations in the Redux store.
    store.dispatch(ui.incrementNavigationCount());

    next();
  }

  /**
   * load the /p routes
   * @param {Object} ctx
   * @param {Function} next
   */
  async _loadMrP(ctx, next) {
    await import(/* webpackChunkName: "mr-p" */ '../mr-p/mr-p.js');
    this.childPath = 'p';
  }

  /**
   * load the /u routes
   * @param {Object} ctx
   * @param {Function} next
   */
  async _loadMrU(ctx, next) {
    await import(/* webpackChunkName: "mr-u" */ '../mr-u/mr-u.js');
    this.childPath = 'u';
  }

  /**
   * Constructs UI message to confirm discarding change
   * @return {string} [description]
   */
  _confirmDiscardMessage() {
    if (!this.dirtyForms.length) return null;
    const dirtyFormsMessage =
      'Discard your changes in the following forms?\n' +
      arrayToEnglish(this.dirtyForms);
    return dirtyFormsMessage;
  }
}

customElements.define('mr-app', MrApp);
