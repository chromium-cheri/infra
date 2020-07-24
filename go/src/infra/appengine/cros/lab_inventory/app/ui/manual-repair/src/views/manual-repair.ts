// Copyright 2020 The Chromium OS Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@material/mwc-top-app-bar-fixed';

import {customElement, html, LitElement} from 'lit-element';

@customElement('manual-repair')
export class ManualRepair extends LitElement {
  render() {
    return html`
      <div slot="appContent">
        <mwc-top-app-bar-fixed>
          <div slot="title">Manual Repair Records</div>
        </mwc-top-app-bar-fixed>
    </div>
    `;
  }
}
