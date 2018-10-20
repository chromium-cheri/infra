// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd

// TODO make this happen
import './mr-dropdown.js';

class MrAccountDropdown extends HTMLElement {

  static is() {
    return 'mr-account-dropdown';
  }

  constructor() {
    super();

    // Set up DOM.
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));

    // References to DOM nodes for convenience.
    this.signInEl = shadowRoot.querySelector('#sign-in');

    this.email = this.getAttribute('email');
    if (this.email) {
      // TODO: make dropdown visible
    } else {
      this.signInEl.style.visibility = 'visible';
    }
  }

  _template(currentIndex, totalCount, prevUrl, nextUrl) {
    const tmpl = document.createElement('template');
    // Warning: do not interpolate any variables into the below string.
    // Also don't use innerHTML anywhere other than in this specific scenario.
    tmpl.innerHTML = `
      <style>
        :host {
          margin: 0 4px;
          color: #0000cc;
        }
        #sign-in a {
          font-weight: bold;
        }
      </style>

      <mr-dropdown style="visibility: hidden;">
      </mr-dropdown>

      <div id="sign-in" style="visibility: hidden;">
        <a href="">Sign in</a>
      </div>
    `;
    return tmpl;
  }

}

window.customElements.define(MrAccountDropdown.is(), MrAccountDropdown);
