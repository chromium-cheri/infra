// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {html} from '@polymer/polymer/lib/utils/html-tag.js';
import {PolymerElement} from '@polymer/polymer/polymer-element.js';
import '@polymer/paper-input/paper-textarea.js';


export class ChopsAnnouncements extends PolymerElement {
  static get template() {
    return html`
      <iron-ajax
      id="createAnnouncementsAjax"
      url="/prpc/dashboard.ChopsServiceStatus/CreateLiveAnnouncement"
      method="POST"
      content-type="application/json"
      accept="json"
      json-prefix=")]}'"
      handle-as="json"
      last-response="{{annResponse}}"
      ></iron-ajax>
      <textarea
        id="newMessage"
        on-input="updateButtonDisabled"
        cols="80"
        rows="3"
        placeholder="Create a gerrit announcement"
      ></textarea>
      <div>
        <button id="createButton" disabled on-click="createAnnouncement">ANNOUNCE</button>
      </div>
    `;
  }

  static get is() { return 'chops-announcements'; }

  ready() {
    super.ready();
  }

  static get properties() {
    return {
      annResponse: Object,
    }
  }

  updateButtonDisabled() {
    if (this.$.newMessage.value == "") {
      this.$.createButton.disabled = true;
    } else {
      this.$.createButton.disabled = false;
    }
  }

  createAnnouncement() {
    let body = {
      messageContent: this.$.newMessage.value,
      platforms: [
	{name: 'gerrit'},
      ]
    };
    this.$.createAnnouncementsAjax.body = JSON.stringify(body);
    this.$.createAnnouncementsAjax.generateRequest();
  }
}
customElements.define(ChopsAnnouncements.is, ChopsAnnouncements);
