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
      _menuItems: {
        type: Array,
        value: [
          {text: 'Switch accounts', url: '/'},
          {separator: true},
          {text: 'Profile', url: '/u/${user}'},
          {text: 'Updates', url: '/u/${user}/updates'},
          {text: 'Settings', url: '/hosting/settings'},
          {text: 'Saved queries', url: '/u/${user}/queries'},
          {text: 'Hotlists', url: '/u/${user}/hotlists'},
          {separator: true},
          {text: 'Sign out', url: 'logoutUrl'},
        ],
      },
    };
  }

}

customElements.define(MrAccountDropdown.is, MrAccountDropdown);
