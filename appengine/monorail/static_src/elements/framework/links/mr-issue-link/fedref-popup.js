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
        background-color: yellow;
        z-index: 10;
        border: solid 1px #999;
        border-radius: 8px;
        padding: 4px;
        font-size: 11px;
      }
    `;
  }

  render() {
    // TODO(CL): Add an (x) in the corner
    // TODO(CL): Switch on Buganizer if extRef is Buganizer
    let popup;
    if (this.popupOpen) {
      popup = html`
        <span class="popup">
          This is a federated reference to another issue tracker.
          <br/><br/>
          Googlers: to see bug status <a href="">auth here</a>.
        </span>
      `;
    }
    return html`
      <span
        class="outer"
        @click=${this._click}>
        <span class="info-icon">&#x1F6C8;</span>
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
    console.log('what up')
    this.popupOpen = !this.popupOpen;
  }
}

customElements.define('fedref-popup', FedRefPopUp);
