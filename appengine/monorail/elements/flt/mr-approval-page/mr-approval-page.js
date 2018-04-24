'use strict';

/**
 * `<mr-approval-page>` ....
 *
 * The main entry point for a given launch issue.
 *
 */
class MrApprovalPage extends Polymer.Element {
  static get is() {
    return 'mr-approval-page';
  }

  static get properties() {
    return {
      gates: Array,
    };
  }
}

customElements.define(MrApprovalPage.is, MrApprovalPage);
