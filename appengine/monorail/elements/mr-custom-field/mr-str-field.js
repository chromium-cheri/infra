'use strict';

/**
 * `<mr-str-field>`
 *
 * The widget for editing a string.
 *
 */
class MrStrField extends Polymer.Element {
  static get is() {
    return 'mr-str-field';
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

customElements.define(MrStrField.is, MrStrField);
