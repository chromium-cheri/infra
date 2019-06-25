// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import './mr-grid-controls';

export class MrGridPage extends LitElement {
  render() {
    return html`
      <mr-grid-controls class="controls"></mr-grid-controls>
      `;
  };
};
customElements.define('mr-grid-page', MrGridPage);
