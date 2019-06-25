// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import 'elements/chops/chops-button/chops-button.js';

// Three button selection menu.
export class MrGridButton extends LitElement {
  render() {
    return html`
    <div
    class="button"
    >
      <chops-button
      >
      ${this.option1}
      </chops-button>
      <chops-button
      class="button"
      >
      ${this.option2}
      </chops-button>
      <chops-button
      class="button"
      >
      ${this.option3}
      </chops-button>
    </div>
      `;
  }

  static get properties() {
    return {
      option1: {type: String},
      option2: {type: String},
      option3: {type: String},

    };
  };

  constructor() {
    super();
    this.option1 = 'Button';
    this.option2 = 'Button';
    this.option3 = 'Button';
  };

  static get styles() {
    // define css file.
    return css`
      .button {
        font-size: 15px;
      }
    `;
  };
};

customElements.define('mr-grid-button', MrGridButton);
