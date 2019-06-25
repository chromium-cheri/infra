// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

export class MrGridDropdown extends LitElement {
  render() {
    return html`
    <div class="rows-drop-down">
      ${this.text}
      <select class="drop-down">
        ${(this.items).map((item) => html`
          <option>${item}</option>
        `)}
      </select>
    </div>
      `;
  }

  static get properties() {
    return {
      text: {type: String},
      items: {type: Array},
    };
  };

  constructor() {
    super();
    this.text = 'Select:';
    this.items = ['option1', 'option2'];
  };

  static get styles() {
    // define css file.
    return css`
      .rows-drop-down {
        font-size: 15px;      }
      .drop-down{
        font-size: 15px;
      }
    `;
  };
};

customElements.define('mr-grid-dropdown', MrGridDropdown);

