// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import {prpcClient} from 'prpc.js';

export class ChopsAnnouncements extends LitElement {
  render() {
    return html`
      <textarea
        id="newMessage"
        @input="${this.updateButtonDisabled}"
        cols="80"
        rows="3"
        placeholder="Create a gerrit announcement"
      ></textarea>
      <div>
        <button
          id="createButton"
          disabled
          @click="${this.createAnnouncement}"
        >ANNOUNCE</button>
      </div>
    `;
  }



  updateButtonDisabled(e) {
    const button = this.shadowRoot.getElementById('createButton');
    if (this.shadowRoot.getElementById('newMessage').value == '') {
      button.disabled = true;
    } else {
      button.disabled = false;
    }
  }

  createAnnouncement() {
    const message = {
      messageContent: this.shadowRoot.getElementById('newMessage').value,
      platforms: [
        {name: 'gerrit'},
      ],
    };
    prpcClient.call(
      'dashboard.ChopsAnnouncements', 'CreateLiveAnnouncement', message);
  }
}

customElements.define('chops-announcements', ChopsAnnouncements);
