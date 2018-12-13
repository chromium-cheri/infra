'use strict';

/**
 * `<mr-header>`
 *
 * The main entry point for a given launch issue.
 *
 */
class MrHeader extends Polymer.Element {
  static get is() {
    return 'mr-header';
  }

  static get properties() {
    return {
      loginUrl: String,
      logoutUrl: String,
      projectName: String,
      user: String,
      profileUrl: String,
    };
  }
}

customElements.define(MrHeader.is, MrHeader);
