// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
// import {prpcClient} from 'prpc-client-instance.js';

// Define our component class.
// Must define any properties and render function.
export class MrGridDropdown extends LitElement {
  render() {
    return html`
    <span
    class="rows-drop-down"
    >Rows:</span>
      <select
      class="drop-down"
      >
      <option value="option1">Option 1</option>
      <option value="option2">Option 2</option>
      <option value="option3">Option 3</option>
      <option value="option4">Option 4</option>
      </select>
      `;
  }

  static get properties() {
    return {
    };
  };

  constructor() {
    super();
  };

  static get styles() {
    // define css file.
    return css`
      .rows-drop-down {
        margin-left: 80px;
        margin-top: 10px;
        font-size: 15px;
      }
      .drop-down{
        font-size: 15px;
        margin-top: 10px;
      }
    `;
  };
};

customElements.define('mr-grid-dropdown', MrGridDropdown);

