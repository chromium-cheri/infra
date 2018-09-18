'use strict';

/**
 * `<mr-date-field>`
 *
 * The widget for editing an date.
 *
 */
class MrDateField extends MrEditField {
  static get is() {
    return 'mr-date-field';
  }

  static get properties() {
    return {
      multi: {
        type: Boolean,
        value: false,
      },
      slots: {
        type: Number,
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

customElements.define(MrDateField.is, MrDateField);
