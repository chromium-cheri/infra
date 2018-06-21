// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

'use strict';

import { LitElement, html } from '@polymer/lit-element/lit-element.js';
import { request } from './prpc.js';

class TriciumFeedback extends LitElement {

  static get properties() {
    return {
      category: String,
      content: String,
      error: String,
    };
  }

  _render({category, content, error}) {
    if (!content && !error) {
      this._refresh(category);
    }
    return html`
      <pre>${content}</pre>
      <p style="color:red">${error}</p>
    `;
  }

  _refresh(category) {
    request('Feedback', {category: category}).then((data) => {
      this.content = JSON.stringify(data, null, 2);
    }).catch((error) => {
      this.error = error.message;
    });
  }

}

customElements.define('tricium-feedback', TriciumFeedback);
