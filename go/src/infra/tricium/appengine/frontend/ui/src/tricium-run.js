// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

'use strict';

import { LitElement, html } from '@polymer/lit-element/lit-element.js';
import { request } from './prpc.js';

class TriciumRun extends LitElement {

  static get properties() {
    return {
      run: String,
      content: String,
      error: String,
    };
  }

  _render({run, content, error}) {
    // FIXME: Refresh should ideally be done once on load,
    // once the run ID is available. _render is not really
    // the right place for this.
    if (!content && !error) {
      this._refresh(run);
    }
    return html`
      <pre>${content}</pre>
      <p style="color:red">${error}</p>
    `;
  }

  _refresh(runID) {
    request('Progress', {runId: runID}).then((data) => {
      this.content = JSON.stringify(data, null, 2);
    }).catch((error) => {
      this.error = error.message;
    });
  }

}

customElements.define('tricium-run', TriciumRun);
