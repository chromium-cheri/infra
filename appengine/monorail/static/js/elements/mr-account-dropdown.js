// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd
import MrDropdown from './mr-dropdown.js';

class MrAccountDropdown extends MrDropdown {

  static is() {
    return 'mr-account-dropdown';
  }

  constructor() {
    super();

    this.anchorEl.addEventListener('click', () => {
      if (CS_env.loggedInUserEmail) {
        this.toggle();
      } else {
        window.location = CS_env.login_url;
      }
    });
  }

  getDisplayText() {
    return CS_env.loggedInUserEmail || 'Sign in';
  }

  getItems() {
    return [
      {text: 'Switch accounts', url: CS_env.login_url},
      {separator: true},
      {text: 'Profile', url: CS_env.profileUrl},
      {text: 'Updates', url: `${CS_env.profileUrl}updates`},
      {text: 'Settings', url: '/hosting/settings'},
      {text: 'Saved queries', url: `${CS_env.profileUrl}queries`},
      {text: 'Hotlists', url: `${CS_env.profileUrl}hotlists`},
      {separator: true},
      {text: 'Sign out', url: CS_env.logout_url},
    ];
  }
}

window.customElements.define(MrAccountDropdown.is(), MrAccountDropdown);
