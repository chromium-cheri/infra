// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {prpcClient} from 'prpc.js';

import 'announcements-table.js';

export class ChopsAnnouncements extends LitElement {
  static get properties() {
    return {
      isTrooper: { type: Boolean },
      liveAnnouncements: { type: Array },
    };
  }
  constructor() {
    super();
    //this.liveAnnouncements = [
    //  {
//	creator: "user:jojwang@google.com",
//	endTime: "0001-01-01T00:00:00Z",
//	id: "5633840764682240",
//	messageContent: "dog dog chicken poop",
//	platforms: [{name: "gerrit"}],
//	startTime: "2019-05-28T23:41:18.637847Z",
  //    },
    //  {
//	creator: "user:jojwang@google.com",
//	endTime: "0001-01-01T00:00:00Z",
//	id: "5672335298265088",
//	messageContent: "Poop poop poop",
//	platforms: [{name: "gerrit"}],
//	startTime: "2019-05-28T23:40:50.473853Z",
  //    },
    //  {
//	creator: "user:jojwang@google.com",
//	endTime: "0001-01-01T00:00:00Z",
//	id: "5737447002472448",
//	messageContent: "Poop poop chicken",
//	platforms: [{name: "gerrit"}],
//	startTime: "2019-05-28T23:41:04.476517Z",
  //    },
    //]
    this._fetchLiveAnnouncements();
  }
  static get styles() {
    return css`
      .round-icon {
        border-radius: 25px;
        display: table;
        width: 48px;
        height: 24px;
        margin: 2px;
      }
      .round-icon p {
        display: table-cell;
        text-align: center;
        vertical-align: middle;
        font-size: .7em;
        color: white;
        font-weight: bolder;
      }
      .live {
        background-color: red;
      }
    `;
  }
  render() {
    return html`
      <div class="round-icon live"><p>LIVE</p></div>
      <announcements-table
        .isTrooper="${this.isTrooper}"
        .announcements="${this.liveAnnouncements}"
        @announcements-changed=${this._fetchLiveAnnouncements}
      ></announcements-table>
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

  async _fetchLiveAnnouncements() {
    const fetchLiveMessage = {
      retired: false,
    };
    const resp = await prpcClient.call(
	'dashboard.ChopsAnnouncements', 'SearchAnnouncements', fetchLiveMessage);
    this.liveAnnouncements = resp.announcements;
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
