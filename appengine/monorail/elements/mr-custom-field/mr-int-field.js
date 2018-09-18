'use strict';

/**
 * `<mr-int-field>`
 *
 * The widget for editing an int.
 *
 */
class MrIntField extends Polymer.Element {
  static get is() {
    return 'mr-int-field';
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

customElements.define(MrIntField.is, MrIntField);
