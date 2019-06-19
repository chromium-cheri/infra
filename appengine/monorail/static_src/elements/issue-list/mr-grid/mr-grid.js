// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
// import {prpcClient} from 'prpc-client-instance.js';

// Define our component class.
// (Could be something like MrGrid.)
// Must define any properties and render function.
export class MrGrid extends LitElement {
  render() {
    return html`
      <p>Hello World!</p>
      `;
  }

  static get properties() {
    return {
      projectName: {type: String},
      issueEntryUrl: {type: String},
      queryParams: {type: Object},
      userDisplayName: {type: String},
    };
  };

  constructor() {
    super();
  };

  static get styles() {
    // define css file.
  };
};

customElements.define('mr-grid', MrGrid);

// End of file must call define() - ie "customElements.define('mr-app', MrApp)".
