'use strict';

/**
 * `<mr-account-dropdown>`
 *
 * The account dropdown in the top right of the page.
 *
 */
class MrAccountDropdown extends Polymer.Element {
  static get is() {
    return 'mr-account-dropdown';
  }

  static get properties() {
    return {
      email: String,
      loginUrl: String,
      logoutUrl: String,
      profilePath: String,
      _menuItems: {
        type: Array,
        computed: '_computeMenuItems(loginUrl, logoutUrl, profilePath)',
      },
    };
  }

  _computeMenuItems(loginUrl, logoutUrl, profilePath) {
    return [
      {text: 'Switch accounts', url: loginUrl},
      {separator: true},
      {text: 'Profile', url: profilePath},
      {text: 'Updates', url: `${profilePath}updates`},
      {text: 'Settings', url: '/hosting/settings'},
      {text: 'Saved queries', url: `${profilePath}queries`},
      {text: 'Hotlists', url: `${profilePath}hotlists`},
      {separator: true},
      {text: 'Sign out', url: logoutUrl},
    ];
  }

}

customElements.define(MrAccountDropdown.is, MrAccountDropdown);
