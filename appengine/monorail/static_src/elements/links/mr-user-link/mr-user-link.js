// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import {ReduxMixin} from '../../redux/redux-mixin.js';

/**
 * `<mr-user-link>`
 *
 * Displays a link to a user profile.
 *
 */
export class MrUserLink extends ReduxMixin(PolymerElement) {
  static get template() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons"
            rel="stylesheet">
      <style>
        :host {
          display: inline-block;
        }
        i.inline-warning {
          font-size: var(--chops-icon-font-size);
          color: #FF6F00;
          vertical-align: bottom;
          cursor: pointer;
        }
      </style>
      <template is="dom-if" if="[[_availability]]">
        <i
          id="availability"
          class="material-icons inline-warning"
          title="[[_availability]]"
        >warning</i>
      </template>
      <template is="dom-if" if="[[_userId]]">
        <a id="userLink" href\$="/u/[[_userId]]" title\$="[[_email]]">
          [[_email]]</a>
      </template>
    `;
  }
  static get is() {
    return 'mr-user-link';
  }

  static get properties() {
    return {
      userRef: Object,
      referencedUsers: Object,
      showAvailability: Boolean,
      _availability: String,
      _email: String,
      _userId: String,
    };
  }

  static get observers() {
    return [
      '_computeProperties(userRef, referencedUsers, showAvailability)',
    ];
  }

  static mapStateToProps(state, element) {
    return {
      referencedUsers: state.referencedUsers,
    };
  }

  _computeProperties(userRef, referencedUsers, showAvailability) {
    if (!userRef) return {};
    this._email = userRef.displayName;
    this._userId = userRef.userId;
    if (showAvailability && referencedUsers) {
      const user = referencedUsers.get(userRef.displayName) || {};
      this._availability = user.availability;
    }
  }
}
customElements.define(MrUserLink.is, MrUserLink);
