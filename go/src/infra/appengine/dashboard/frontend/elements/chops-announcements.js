// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {html} from '@polymer/polymer/lib/utils/html-tag.js';
import {PolymerElement} from '@polymer/polymer/polymer-element.js';
import '@polymer/paper-input/paper-textarea.js';

import PrpcClient from 'prpc.js';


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

    // Set up pRPC client.
    this.prpcClient = new PrpcClient();
  }

  static get properties() {
    return {
      annResponse: Object,
      prpcClient: Object,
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
    let message = {
      messageContent: this.$.newMessage.value,
      platforms: [
	{name: 'gerrit'},
      ]
    };
    const callPromise = this.prpcClient.call(
	'dashboard.ChopsServiceStatus', 'CreateLiveAnnouncement', message)
  }
}
customElements.define(ChopsAnnouncements.is, ChopsAnnouncements);
