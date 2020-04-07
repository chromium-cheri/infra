// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

import page from 'page';
import {userNameToId} from 'shared/converters.js';
import 'shared/typedef.js';
import {store, connectStore} from 'reducers/base.js';
import * as hotlist from 'reducers/hotlist.js';
import * as ui from 'reducers/ui.js';
import * as sitewide from 'reducers/sitewide.js';
import * as userV0 from 'reducers/userV0.js';

import 'elements/chops/chops-button/chops-button.js';
import 'elements/hotlist/mr-hotlist-header/mr-hotlist-header.js';

/** Hotlist Settings page */
class _MrHotlistSettingsPage extends LitElement {
  /** @override */
  static get styles() {
    return css`
      :host {
        display: block;
      }
      section {
        margin: 16px 24px;
      }
      h2 {
        font-weight: normal;
      }
      label {
        display: flex;
        flex-direction: column;
      }
      label input,
      label select {
        max-width: 30%;
      }
      label textarea {
        max-width: 40%;
      }
      dt {
        font-weight: bold;
      }
      dd {
        margin: 0;
      }
      div {
        margin: 16px 24px;
      }
      #save-hotlist {
        background: var(--chops-primary-button-bg);
        color: var(--chops-primary-button-color);
      }
    `;
  }

  /** @override */
  render() {
    return html`
      <mr-hotlist-header selected=2></mr-hotlist-header>
      ${this._hotlist ? this._renderPage() : 'Loading...'}
    `;
  }

  /**
   * @return {TemplateResult}
   */
  _renderPage() {
    const defaultColumns = this._hotlist.defaultColumns
        .map((col) => col.column).join(' ');
    // TODO(https://crbug.com/monorail/7451): use `===`.
    if (this._currentUser &&
        userNameToId(this._hotlist.owner.name) == this._currentUser.userId) {
      return this._renderEditableForm(defaultColumns);
    }
    return this._renderViewOnly(defaultColumns);
  }

  /**
   * Render the editable form Settings page.
   * @param {Array<string>} defaultColumns The default columns to be shown.
   * @return {TemplateResult}
   */
  _renderEditableForm(defaultColumns) {
    return html`
      <form id="settingsForm">
        <section>
          <h2>Hotlist Settings</h2>
          <label>Name
            <input id="displayName" size="75"
              value="${this._hotlist.displayName}">
           </label>
          <label>Summary
            <input id="summary" size="75" value="${this._hotlist.summary}">
          </label>
          <label>Description
            <textarea
              id="description"
              rows="20"
              cols="90">${this._hotlist.description}</textarea>
          </label>
        </section>
        <section>
          <h2>Hotlist Defaults</h2>
          <label>Default columns shown in list view
            <input id="defaultColumns" size="75" value="${defaultColumns}">
          </label>
        </section>
        <section>
          <h2>Hotlist Access</h2>
          <label>Who can view this hotlist
            <select id="hotlistPrivacy">
              <option disabled="disabled">Select an access level</option>
              <option
                value="PUBLIC"
                ?selected="${this._hotlist.hotlistPrivacy}">
                Anyone on the Internet
              </option>
              <option
                value="PRIVATE"
                ?selected="${!this._hotlist.hotlistPrivacy}">
                Members only
              </option>
            </select>
          </label>
          <p>
            Individual issues in the list can only be seen by users who can
            normally see them. The privacy status of an issue is considered
            when it is being displayed (or not displayed) in a hotlist.
          </p>
        </section>
        <div>
          <chops-button @click=${this._save} id="save-hotlist">
            Save hotlist
          </chops-button>
          <chops-button @click=${this._delete} id="delete-hotlist">
            Delete hotlist
          </chops-button>
        </div>
      </form>
    `;
  }

  /**
   * Render the view-only Settings page.
   * @param {Array<string>} defaultColumns The default columns to be shown.
   * @return {TemplateResult}
   */
  _renderViewOnly(defaultColumns) {
    return html`
      <section>
        <h2>Hotlist Settings</h2>
        <dl>
          <dt>Name</dt>
          <dd>${this._hotlist.displayName}</dd>
          <dt>Summary</dt>
          <dd>${this._hotlist.summary}</dd>
          <dt>Description</dt>
          <dd>${this._hotlist.description}</dd>
        </dl>
      </section>
      <section>
        <h2>Hotlist Defaults</h2>
        <dl>
          <dt>Default columns shown in list view</dt>
          <dd>${defaultColumns}</dd>
        </dl>
      </section>
      <section>
        <h2>Hotlist Access</h2>
        <dl>
          <dt>Who can view this hotlist</dt>
          <dd>
            ${this._hotlist.hotlistPrivacy ?
              'Anyone on the Internet' : 'Members only'}
          </dd>
        </dl>
        <p>
          Individual issues in the list can only be seen by users who can
          normally see them. The privacy status of an issue is considered
          when it is being displayed (or not displayed) in a hotlist.
      </section>
    `;
  }

  /** @override */
  static get properties() {
    return {
      _currentUser: {type: Object},
      _hotlist: {type: Object},

      /**
       * Whether the hotlist is currently being updated.
       */
      _updatingHotlist: {type: Boolean},
      /**
       * An error response, if one exists.
       */
      _updateError: {type: String},
    };
  }

  /** @override */
  constructor() {
    super();
    /** @type {?HotlistV1} */
    this._hotlist = null;

    // Expose page.js for test stubbing.
    this.page = page;

    /** @type {UserRef} */
    this._currentUser = null;

    /** @type {Boolean} */
    this._updatingHotlist = false;

    /** @type {string} */
    this._updateError = '';
  }

  /** Saves the hotlist, dispatching an action to Redux. */
  async _save() {}

  /** Deletes the hotlist, dispatching an action to Redux. */
  async _delete() {}
};

/** Redux-connected version of _MrHotlistSettingsPage. */
export class MrHotlistSettingsPage
  extends connectStore(_MrHotlistSettingsPage) {
  /** @override */
  stateChanged(state) {
    this._hotlist = hotlist.viewedHotlist(state);
    this._currentUser = userV0.currentUser(state);
    this._updatingHotlist = hotlist.requests(state).update.requesting;

    const error = hotlist.requests(state).update.error;
    this._updateError = error && (error.description || error.message);
  }

  /** @override */
  updated(changedProperties) {
    super.updated(changedProperties);

    if (changedProperties.has('_hotlist') && this._hotlist) {
      const pageTitle = 'Settings - ' + this._hotlist.displayName;
      store.dispatch(sitewide.setPageTitle(pageTitle));
      const headerTitle = 'Hotlist ' + this._hotlist.displayName;
      store.dispatch(sitewide.setHeaderTitle(headerTitle));
    }

    // Show a snackbar once an update completes.
    const isUpdating = this._updatingHotlist;
    const wasUpdating = changedProperties.get('_updatingHotlist');
    if (!isUpdating && wasUpdating) {
      if (!this._updateError) {
        this._showHotlistUpdatedSnackbar();
      }
    }
  }

  // TODO(https://crbug.com/monorail/6933): Remove the need for this wrapper.
  /**
   * Snows a snackbar telling the user they updated the hotlist.
   */
  _showHotlistUpdatedSnackbar() {
    store.dispatch(ui.showSnackbar(
        ui.snackbarNames.HOTLIST_SETTINGS_UPDATED, 'Hotlist Updated.'));
  }

  /** @override */
  async _save() {
    const form = this.shadowRoot.getElementById('settingsForm');
    if (!form) return;

    const updatedHotlist = {...this._hotlist};
    const paths = [];
    const labels = form.querySelectorAll('label');
    labels.forEach((label) => {
      // This is an input, textarea or select.
      const input = /** @type {HTMLInputElement} */ (label.firstElementChild);
      const path = input.id;
      const value = input.value;
      switch (path) {
        case 'displayName':
          updatedHotlist.displayName = value;
          if (value !== this._hotlist.displayName) {
            paths.push(path);
          }
          break;
        case 'summary':
          updatedHotlist.summary = value;
          if (value !== this._hotlist.summary) {
            paths.push(path);
          }
          break;
        case 'description':
          updatedHotlist.description = value;
          if (value !== this._hotlist.description) {
            paths.push(path);
          }
          break;
        case 'defaultColumns':
          const columnsValue = [];
          value.trim().split(' ').forEach((column) => {
            if (column) columnsValue.push({column});
          });
          updatedHotlist.defaultColumns = columnsValue;
          if (JSON.stringify(columnsValue) !==
              JSON.stringify(this._hotlist.defaultColumns)) {
            paths.push(path);
          }
          break;
        case 'hotlistPrivacy':
          updatedHotlist.hotlistPrivacy = value;
          if (value !== this._hotlist.hotlistPrivacy) {
            paths.push(path);
          }
          break;
      };
    });
    if (paths.length > 0) {
      const action = hotlist.update(
          /** @type {Hotlist} */(updatedHotlist), paths.join(','));
      await store.dispatch(action);
    } else {
      console.log('no changes');
      // TODO(andrewjc): add a chops-snackbar?
    }
  }

  /** @override */
  async _delete() {
    if (confirm(
        'Are you sure you want to delete this hotlist? This cannot be undone.')
    ) {
      const action = hotlist.deleteHotlist(this._hotlist.name);
      await store.dispatch(action);

      // TODO(crbug/monorail/7430): Handle an error and add <chops-snackbar>.
      // Note that this will redirect regardless of an error.
      this.page(`/u/${this._currentUser.displayName}/hotlists`);
    }
  }
}

customElements.define('mr-hotlist-settings-page-base', _MrHotlistSettingsPage);
customElements.define('mr-hotlist-settings-page', MrHotlistSettingsPage);
