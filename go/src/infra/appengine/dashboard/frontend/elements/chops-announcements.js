// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import {prpcClient} from 'prpc.js';

export class ChopsAnnouncements extends LitElement {

  rendor() {
    return html`
      <textarea
        id="newMessage"
        on-input="updateButtonDisabled"
        cols="80"
        rows="3"
        placeholder="Create a gerrit announcement"
      ></textarea>
      <div>
        <button
          id="createButton"
          disabled
          on-click="createAnnouncement"
        >ANNOUNCE</button>
      </div>
    `;
  }

  updateButtonDisabled() {
    if (this.$.newMessage.value == "") {
      this.$.createButton.disabled = true;
    } else {
      this.$.createButton.disabled = false;
    }
  }

  createAnnouncement() {
    const message = {
      messageContent: this.$.newMessage.value,
      platforms: [
	{name: 'gerrit'},
      ]
    };
    const callPromise = prpcClient.call(
	'dashboard.ChopsAnnouncements', 'CreateLiveAnnouncement', message)
  }
}

customElements.define('chops-announcements', ChopsAnnouncements);
