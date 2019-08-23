// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import '../../mr-dropdown/mr-dropdown.js';
import '../../../help/mr-cue/mr-cue.js';

/**
 * `<fedref-popup>`
 *
 * A small icon and info popup alongside federated references to tell users
 * what they are.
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
    return html`
      <mr-dropdown icon="info_outline">
        <mr-cue
          cuePrefName="federated_reference"
          marginless="true"
          nondismissible="true">
        </mr-cue>
      </mr-dropdown>
    `;
  }
}

customElements.define('fedref-popup', FedRefPopUp);
