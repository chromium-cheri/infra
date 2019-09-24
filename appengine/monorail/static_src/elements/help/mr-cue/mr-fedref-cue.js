// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import * as user from 'reducers/user.js';
import * as issue from 'reducers/issue.js';
import 'elements/chops/chops-button/chops-button.js';
import 'elements/chops/chops-dialog/chops-dialog.js';
import {SHARED_STYLES} from 'shared/shared-styles.js';
import {fromShortlink, GoogleIssueTrackerIssue} from 'shared/federated.js';
import {MrCue} from './mr-cue.js';

/**
 * `<mr-fedref-cue>`
 *
 * Displays information and login/logout links for the federated references
 * info popup.
 *
 */
export class MrFedRefCue extends MrCue {
  static get styles() {
    return [SHARED_STYLES, css`
      :host {
        display: block;
        margin: 0;
        padding: 2px 4px 2px 8px;
        background: var(--chops-notice-bubble-bg);
        border: var(--chops-notice-border);
        text-align: center;
        font-size: var(--chops-main-font-size);
      }
      :host([centered]) {
        display: flex;
        justify-content: center;
      }
      :host([hidden]) {
        display: none;
      }
      button[hidden] {
        visibility: hidden;
      }
      i.material-icons {
        font-size: 14px;
      }
      button {
        background: none;
        border: none;
        float: right;
        padding: 2px;
        cursor: pointer;
        border-radius: 50%;
        display: inline-flex;
        align-items: center;
        justify-content: center;
      }
      button:hover {
        background: rgba(0, 0, 0, .2);
      }
    `];
  }

  get message() {
    const fedRef = fromShortlink(this.fedRefShortlink);
    if (fedRef && fedRef instanceof GoogleIssueTrackerIssue) {
      let authLink;
      if (this.user && this.user.gapiEmail) {
        authLink = html`
          <br /><br />
          <a href="#"
            @click=${() => store.dispatch(user.initGapiLogout())}
            >Sign out</a>
          <br />
          <small>(for references only)</small>
        `;
      } else {
        const clickLoginHandler = async () => {
          await store.dispatch(user.initGapiLogin(this.issue));
          // Re-fetch related issues.
          store.dispatch(issue.fetchRelatedIssues(this.issue));
        };
        authLink = html`
          <br /><br />
          Googlers, to enable viewing status & title,
          <a href="#"
            @click=${clickLoginHandler}
            >sign in here</a> with your Google email.
        `;
      }
      return html`
        This references an issue in the ${fedRef.trackerName} issue tracker.
        ${authLink}
      `;
    } else {
      return html`
        This references an issue in another tracker. Status not displayed.
      `;
    }
  }
}

customElements.define('mr-fedref-cue', MrFedRefCue);
