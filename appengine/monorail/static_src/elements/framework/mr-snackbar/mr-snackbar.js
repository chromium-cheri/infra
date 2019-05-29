// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

const DEFAULT_TIMEOUT = 10;

/**
 * `<mr-snackbar>`
 *
 * A container for showing messages in a snackbar.
 *
 */
export class MrSnackbar extends LitElement {
  static get styles() {
    return css`
      :host {
        position: fixed;
        bottom: 1em;
        left: 1em;
        align-items: center;
        background-color: #333;
        border-radius: 6px;
        color: hsla(0, 0%, 100%, .87);
        display: flex;
        font-size: var(--chops-large-font-size);
        padding: 16px;
      }
      :host([hidden]) {
        visibility: hidden;
      }
      i.material-icons {
        cursor: pointer;
        margin-left: 8px;
      }
    `;
  }

  static get properties() {
    return {
      timeout: {
        type: Number,
      },
      hidden: {
        type: Boolean,
        reflect: true,
      }
    };
  }

  constructor() {
    super();
    this.timeout = DEFAULT_TIMEOUT;
  }

  updated(changedProperties) {
    if (changedProperties.has('hidden') && !this.hidden) {
      setTimeout(this.close.bind(this), this.timeout * 1000);
    }
  }

  render() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <slot></slot>
      <i class="material-icons" @click=${this.close}>close</i>
    `;
  }

  close() {
    this.hidden = true;
  }
}

customElements.define('mr-snackbar', MrSnackbar);
