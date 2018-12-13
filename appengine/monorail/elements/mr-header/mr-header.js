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
      projectName: String,
      user: String,
      loginUrl: String,
      logoutUrl: String,
      profileUrl: String,
      scriptNonce: String,
      scriptPrefixDir: String,
    };
  }
}

customElements.define(MrHeader.is, MrHeader);
