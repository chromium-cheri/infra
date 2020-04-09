// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

import {SHARED_STYLES} from 'shared/shared-styles.js';

import './mr-dropdown.js';

/**
 * `<mr-account-dropdown>`
 *
 * Account dropdown menu for Monorail.
 *
 */
export class MrAccountDropdown extends LitElement {
  /** @override */
  static get styles() {
    return css`
        :host {
          position: relative;
          display: inline-block;
          height: 100%;
          font-size: inherit;
        }
        a {
          font-size: inherit;
          color: var(--chops-link-color);
          text-decoration: none;
          display: flex;
          align-items: center;
          justify-content: center;
          height: 100%;
          padding: 0 4px;
          flex-grow: 0;
          flex-shrink: 0;
        }
    `;
  }

  /** @override */
  render() {
    return html`
      ${!this.userDisplayName ?
          html`<a href="#" @click=${this._logInUser}>Sign in</a>` :
          html`
	    <mr-dropdown
              .text=${this.userDisplayName}
              .items=${this.items}
              .icon="arrow_drop_down"
            ></mr-dropdown>`}
    `;
  }

  /** @override */
  static get properties() {
    return {
      userDisplayName: String,
    };
  }

  _logInUser() {
    this.dispatchEvent(new CustomEvent('logIn', {
      bubbles: true,
      composed:	true,
    }));
  }

  _logOutUser() {
    this.dispatchEvent(new CustomEvent('logOut', {
      bubbles: true,
      composed:	true,
    }));
  }

  get items() {
    return [
      {text: 'Switch accounts', url: `#`, handler: () => this._logInUser()},
      {separator: true},
      {text: 'Profile', url: `/u/${this.userDisplayName}`},
      {text: 'Updates', url: `/u/${this.userDisplayName}/updates`},
      {text: 'Settings', url: '/hosting/settings'},
      {text: 'Saved queries', url: `/u/${this.userDisplayName}/queries`},
      {text: 'Hotlists', url: `/u/${this.userDisplayName}/hotlists`},
      {separator: true},
      {text: 'Sign out', url: `#`, handler: () => this._logOutUser()},
    ];
  }
}

customElements.define('mr-account-dropdown', MrAccountDropdown);
