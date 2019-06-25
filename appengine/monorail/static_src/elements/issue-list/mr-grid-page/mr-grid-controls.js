// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import './mr-grid-dropdown';
import './mr-grid-button';

export class MrGridControls extends LitElement {
  render() {
    return html`
    <div class="flex-container">
      <div>
      <div class="rowscols">
        <mr-grid-dropdown
          class="rows"
          .text=${'Rows:'}
          .items=${this.RowItems}
        >
        </mr-grid-dropdown>
        <mr-grid-dropdown
          class="cols"
          .text=${'Cols:'}
          .items=${this.ColItems}
        >
        </mr-grid-dropdown>
      </div>
      <div class="cell-selector">
        <mr-grid-button
          .option1=${'Tiles'}
          .option2=${'IDs'}
          .option3=${'Counts'}
        >
        </mr-grid-button>
      </div>
      </div>
      <div class="view-selector">
        <mr-grid-button
          .option1=${'List'}
          .option2=${'Grid'}
          .option3=${'Chart'}
        >
        </mr-grid-button>
      </div>
    </div>
      `;
  }

  constructor() {
    super();
    this.RowItems = ['None', 'Attachments', 'Blocked', 'BlockedOn', 'Blocking', 'Component', 'Reporter', 'Stars', 'Status', 'Type'];
    this.ColItems = ['None', 'Attachments', 'Blocked', 'BlockedOn', 'Blocking', 'Component', 'Reporter', 'Stars', 'Status', 'Type'];
    this.totalCount = 3;
  };

  static get properties() {
    return {
      RowItems: {type: Array},
      ColItems: {type: Array},
      totalCount: {type: Number},
    };
  };

  static get styles() {
    return css`
      .flex-container {
        display: flex;
        justify-content: space-between;
        margin-top: 20px;
        aign-items: center;
        margin-right: 20px;
      }
      .rows {
        display: inline-block;
        padding-left: 20px;
      }
      .cols {
        display: inline-block;
        padding-left: 20px;
      }
      .rowscols {
        display: inline-block;
      }
      .cell-selector {
        padding-left: 20px;
        display: inline-block;
      }
    `;
  };
};

customElements.define('mr-grid-controls', MrGridControls);
