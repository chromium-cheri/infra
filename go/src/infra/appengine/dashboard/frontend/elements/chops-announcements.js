// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {html} from '@polymer/polymer/lib/utils/html-tag.js';
import {PolymerElement} from '@polymer/polymer/polymer-element.js';


export class ChopsAnnouncements extends PolymerElement {
  static get template() {
    return html`
      <iron-ajax
      id="createAnnouncementsAjax"
      url="/prpc/dashboard.ChopsServiceStatus/CreateAnnouncement"
      method="POST"
      content-type="application/json"
      accept="json"
      json-prefix=")]}'"
      on-response="printstuff"
      handle-as="json"
      last-response="{{annResponse}}"
      ></iron-ajax>
      <button on-click="makeRequest">hey</button>
    `;
  }

  static get is() { return 'chops-announcements'; }

  ready() {
    super.ready();
    this.makeRequest();
  }

  static get properties() {
    return {
      annResponse: Object,
    }
  }

  printstuff() {
    console.log(this.annResponse);
  }

  makeRequest() {
    let body = {
      startTime: 1234,
      messageContent: 'message chicken',
      creator: 'jojwang',
      platforms: [
	{name: 'monorail'},
	{name: 'gerrit'},
      ]
    };
    this.$.createAnnouncementsAjax.body = JSON.stringify(body);
    this.$.createAnnouncementsAjax.generateRequest();
    console.log(body);
  }
}
customElements.define(ChopsAnnouncements.is, ChopsAnnouncements);
