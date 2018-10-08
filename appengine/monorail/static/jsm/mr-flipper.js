// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd

import {html, render} from '/node_modules/lit-html/lit-html.js';

class MrFlipper extends HTMLElement {

  static is() {
    return 'mr-flipper';
  }

  constructor() {
    super();

    this.currentIndex = null;
    this.totalCount = null;
    this.prevUrl = null;
    this.nextUrl = null;

    // Set up DOM.
    this.attachShadow({mode: 'open'});
    this._updateTemplate();

    this.fetchFlipperData();
  }

  // Eventually this should be replaced with pRPC.
  async fetchFlipperData() {
    const options = {
      credentials: 'include',
      method: 'GET',
    };
    const response = await fetch(`detail/flipper${location.search}`, options);
    const responseBody = await response.text();
    let responseData;
    try {
      // Strip XSSI prefix from response.
      responseData = JSON.parse(responseBody.substr(5));
    } catch {
      return;
    }

    // Add one to index since it's 1-indexed in the UI.
    this.currentIndex = responseData.cur_index + 1;
    this.totalCount = responseData.total_count;
    if (responseData.prev_url) {
      this.prevUrl = responseData.prev_url;
    }
    if (responseData.next_url) {
      this.nextUrl = responseData.next_url;
    }

    this._updateTemplate();
  }

  _updateTemplate() {
    const template = this._template(this.currentIndex, this.totalCount,
        this.prevUrl, this.nextUrl);
    render(template, this.shadowRoot);
  }

  _template(currentIndex, totalCount, prevUrl, nextUrl) {
    const showCounts = Boolean(currentIndex && totalCount);
    let prevUrlEl;
    if (prevUrl) {
      prevUrlEl = html`<a href="${prevUrl}" title="Prev">&lsaquo; Prev</a>`;
    }
    let nextUrlEl;
    if (nextUrl) {
      nextUrlEl = html`<a href="${nextUrl}" title="Next">Next &rsaquo;</a>`;
    }

    return html`
      <style>
        .pagination {
          text-align: center;
          display: flex;
        }
        .pagination div {
          flex: 1;
          white-space: nowrap;
          padding: 0 2px;
        }
        @media (max-width: 960px) {
          .pagination {
            display: block;
          }
        }
      </style>

      <div class="pagination">
        <div>
          ${prevUrlEl}
        </div>
        <div class="counts"
          style="visibility: ${showCounts ? 'visible' : 'hidden'};">
          <span>${currentIndex} of ${totalCount}</span>
        </div>
        <div>
          ${nextUrlEl}
        </div>
      </div>
    `;
  }

}

window.customElements.define(MrFlipper.is(), MrFlipper);
