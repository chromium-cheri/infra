// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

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
        display: block;
      }
      .fadeout {
        align-items: center;
        animation: 10s fadeout;
        background-color: #333;
        border-radius: 6px;
        color: hsla(0,0%,100%,.87);
        display: flex;
        font-size: var(--chops-large-font-size);
        padding: 16px;
        visibility: hidden;
      }
      @keyframes fadeout {
        from { visibility: visible; }
        to { visibility: hidden; }
      }
      i.material-icons {
        cursor: pointer;
        margin-left: 8px;
      }
    `;
  }

  render() {
    return html`
      <div class="fadeout">
        <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
        <slot></slot>
        <i class="material-icons" @click=${this._close}>close</i>
      </div>
    `;
  }

  _close() {
    this.shadowRoot.querySelector('.fadeout').style.display = 'none';
  }
}

customElements.define('mr-snackbar', MrSnackbar);
