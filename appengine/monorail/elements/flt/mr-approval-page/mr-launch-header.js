'use strict';

/**
 * `<mr-launch-header>` ....
 *
 * The header for a given launch issue.
 *
 */
class MrLaunchHeader extends Polymer.Element {
  static get is() {
    return 'mr-launch-header';
  }

  static get properties() {
    return {
      id: {
        type: Number,
        value: 1111,
      },
      summary: {
        type: String,
        value: 'Autofill credit card icons',
      },
    };
  }


  editData() {
    this.$.editDialog.open();
  }
}

customElements.define(MrLaunchHeader.is, MrLaunchHeader);
