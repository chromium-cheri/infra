// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd
import MrDropdown from './mr-dropdown.js';

class MrAccountDropdown extends MrDropdown {
  static is() {
    return 'mr-account-dropdown';
  }

  anchorClicked() {
    const loginUrl = this.getAttribute('login-url');
    if (this.getAttribute('logged-in-user-email')) {
      this.toggle();
    } else {
      window.location = loginUrl;
    }
  }

  getDisplayText() {
    return this.getAttribute('logged-in-user-email') || 'Sign in';
  }

  shouldShowDropdownIcon() {
    return Boolean(this.getAttribute('logged-in-user-email'));
  }

  getItems() {
    const loggedInUserEmail = this.getAttribute('logged-in-user-email');
    const loginUrl = this.getAttribute('login-url');
    const logoutUrl = this.getAttribute('logout-url');
    const profileUrl = this.getAttribute('profile-url');
    return [
      {text: 'Switch accounts', url: loginUrl},
      {separator: true},
      {text: 'Profile', url: profileUrl},
      {text: 'Updates', url: `${profileUrl}updates`},
      {text: 'Settings', url: '/hosting/settings'},
      {text: 'Saved queries', url: `${profileUrl}queries`},
      {text: 'Hotlists', url: `${profileUrl}hotlists`},
      {separator: true},
      {text: 'Sign out', url: logoutUrl},
    ];
  }
}

window.customElements.define(MrAccountDropdown.is(), MrAccountDropdown);
