// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {issueRefToUrl} from 'elements/shared/converters.js';

export class MrGridTile extends LitElement {
  render() {
    return html`
    <a href=${issueRefToUrl(this.issue, this.queryParams)}>
    <table>
        <div>
          <tr>
            <td class="label">
              <div class="ids">
                ${this.issue.localId}
              </div>
              <div class="status">
                ${this.issue.statusRef.status}
              </div>
            </td>
          </tr>
          <tr>
            <td>
              <div class="summary">
                ${this.issue.summary}
              </div>
            </td>
          </tr>
        </div>
    </table>
    </a>
      `;
  }

  static get properties() {
    return {
      issue: {type: Object},
      queryParams: {type: Object},
    };
  };

  constructor() {
    super();
    if (!this.issue) {
      this.issue = {localId: '', statusRef: {status: ''}, summary: ''};
    }
  };

  static get styles() {
    return css`
      a:link, a:visited{
        text-decoration: none;
        font-size: var(--chops-main-font-size);
        color: var(--chops-gray-800);
        border: 2px solid #f1f1f1;
        border-radius: 6px;
        padding: 1px;
        margin: 3px;
        background: white;
        width: 10em;
        float: left;
        table-layout: fixed;
        overflow: hidden;
      }
      .label {
        display: flex;
      }
      .ids {
        font-size: var(--chops-large-font-size);
        font-weight: 500;
        display: inline-block;
        padding-left: 2em;
      }
      .status {
        display: inline-block;
        font-size: 95%;
        padding-left: 1em;
      }
      tr {
        display: flex;
      }
      .summary {
        height: 5em;
        font-size: 90%;
      }
      a:hover {
        color: var(--chops-blue-700);
      }
    `;
  };
};

customElements.define('mr-grid-tile', MrGridTile);
