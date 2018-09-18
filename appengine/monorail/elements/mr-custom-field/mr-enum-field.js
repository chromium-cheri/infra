'use strict';

/**
 * `<mr-enum-field>`
 *
 * The widget for editing an enum.
 *
 */
class MrEnumField extends Polymer.Element {
  static get is() {
    return 'mr-enum-field';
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
      // For enum fields, the possible options that you have. Each entry is a
      // label type with an additional optionName field added.
      options: {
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

  _optionInValues(values, optionName) {
    return values.includes(optionName);
  }
}

customElements.define(MrEnumField.is, MrEnumField);
