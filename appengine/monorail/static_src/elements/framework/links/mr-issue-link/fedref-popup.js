// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

/**
 * `<fedref-popup>`
 *
 * A small icon and info popup alongside federated references.
 *
 */
export class FedRefPopUp extends LitElement {
  static get styles() {
    return css`
      .info-icon {
        color: #333;
      }
      .info-icon:hover {
        color: #666;
        cursor: pointer;
      }
      .outer {
        position: relative;
      }
      .popup {
        position: absolute;
        top: 0;
        left: -50%;
        width: 100px;
        background-color: var(--chops-yellow-50);
        z-index: 10;
        border: solid 1px var(--chops-orange-200);
        border-radius: 8px;
        padding: 8px;
        font-size: 12px;
      }
      .close-icon {
        float: right;
        display: inline-block;
        font-size: 16px;
      }
      .close-icon:hover {
        color: #999;
        cursor: pointer;
      }
    `;
  }

  render() {
    let popup;
    if (this.popupOpen) {
      popup = html`
        <span class="popup">
          <span
            class="close-icon"
            @click=${this._close}>
            &times;
          </span>
          This is a federated reference to another issue tracker.
        </span>
      `;
    }
    return html`
      <span
        class="outer">
        <span class="info-icon"
          @click=${this._click}>
          &#x1F6C8;
        </span>
        ${popup}
      </span>
    `;
  }

  static get properties() {
    return {
      popupOpen: {type: Boolean},
    };
  }

  constructor() {
    super();
    this.popupOpen = false;
  }

  _click() {
    this.popupOpen = !this.popupOpen;
  }

  _close() {
    this.popupOpen = false;
  }
}

customElements.define('fedref-popup', FedRefPopUp);
