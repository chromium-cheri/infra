// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

/**
 * `<chops-chip>`
 *
 * This element shows a Material-esque chip UI widget.
 *
 * @customElement
 * @polymer
 */
export class ChopsChip extends PolymerElement {
  static get template() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <style>
        :host {
          display: inline-flex;
          padding: 0.1em 8px;
          line-height: 140%;
          margin: 0 2px;
          border-radius: 16px;
          background: var(--chops-blue-gray-50);
          align-items: center;
          font-size: var(--chops-main-font-size);
          outline: none;
        }
        :host(:focus) {
          background: var(--chops-primary-accent-bg);
        }
        :host([hidden]) {
          display: none;
        }
        button {
          border-radius: 50%;
          cursor: pointer;
          background: 0;
          border: 0;
          padding: 0;
          margin-right: -6px;
          margin-left: 4px;
          display: inline-flex;
          align-items: center;
          justify-content: center;
          transition: background-color 0.2s ease-in-out;
        }
        button[hidden] {
          display: none;
        }
        button:hover {
          background: var(--chops-gray-300);
        }
        i.material-icons {
          font-size: 14px;
          color: var(--chops-primary-icon-color);
          user-select: none;
        }
      </style>
      <slot></slot>
      <template is="dom-if" if="[[icon]]">
        <button
          on-click="clickIcon"
        ><i class="material-icons">[[icon]]</i></button>
      </template>
    `;
  }

  static get is() {
    return 'chops-chip';
  }

  static get properties() {
    return {
      icon: {
        type: String,
      },
      focusable: {
        type: Boolean,
        reflectToAttribute: true,
      },
      tabindex: {
        type: String,
        reflectToAttribute: true,
        computed: '_computeTabIndex(focusable)',
      },
    };
  }

  clickIcon(e) {
    this.dispatchEvent(new CustomEvent('click-icon'));
  }

  _computeTabIndex(focusable) {
    return focusable ? '0' : undefined;
  }
}
customElements.define(ChopsChip.is, ChopsChip);
