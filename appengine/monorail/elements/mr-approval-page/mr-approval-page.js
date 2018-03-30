'use strict';

class MrApprovalPage extends Polymer.Element {
  static get is() { return 'mr-approval-page'; }

  ready() {
    super.ready();
    console.log("FSDF");
  }
}

customElements.define(MrApprovalPage.is, MrApprovalPage);
