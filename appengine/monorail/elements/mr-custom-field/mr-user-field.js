'use strict';

/**
 * `<mr-user-field>`
 *
 * The widget for editing an user.
 *
 */
class MrUserField extends Polymer.Element {
  static get is() {
    return 'mr-user-field';
  }

  static get properties() {
    return {
      multi: {
        type: Boolean,
        value: false,
      },
      initialValues: {
        type: Array,
        value: () => [],
      },
    };
  }

  focus() {
  }

  reset() {
  }

  getValuesAdded() {
  }

  getValuesRemoved() {
  }

  getValues() {
  }

  getValue() {
    return this._getInput().getValue();
  }
}

customElements.define(MrUserField.is, MrUserField);
