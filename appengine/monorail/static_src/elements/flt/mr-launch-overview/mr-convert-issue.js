// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import {ReduxMixin} from '../../redux/redux-mixin.js';
import '../shared/mr-flt-styles.js';

/**
 * `<mr-convert-issue>`
 *
 * This allows a user to update the structure of an issue to that of
 * a chosen project template.
 *
 */
export class MrConvertIssue extends ReduxMixin(PolymerElement) {
  static get template() {
    return html`
    <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
    <style include="mr-flt-styles">
      :host {
        padding: 1em;
          display: block;
          font-size: 12px;
          --mr-edit-field-styles: {
            box-sizing: border-box;
            width: 95%;
            padding: 0.25em 4px;
          };
        }
    </style>
    <h3 class="medium-heading">Convert issue to new template structure</h3>
    <form id="convertIssueForm">
      <template is="dom-if" if="[[projectTemplates.length]]">
      <select id="templateInput">
        <template is="dom-repeat" items="[[projectTemplates]]" as="projTempl">
          <option value="[[projTempl.templateName]]">[[  projTempl.templateName  ]]</option>
        </template>
      </select>
      <template is="dom-if" if="[[error]]">
        <div class="error">[[error]]</div>
      </template>
      <div class="edit-actions">
        <chops-button on-click="discard" class="de-emphasized discard-button" disabled="[[disabled]]">
          <i class="material-icons">close</i>
          Discard changes
        </chops-button>
        <chops-button on-click="save" class="emphasized" disabled="[[disabled]]">
          <i class="material-icons">create</i>
          Convert issue
        </chops-button>
      </div>
    </form>
    `;
  }

  static get is() {
    return 'mr-convert-issue';
  }

  static get properties() {
    return {
      projectTemplates: Array,
      error: String,
    };
  }
}

customElements.define(MrConvertIssue.is, MrConvertIssue);
