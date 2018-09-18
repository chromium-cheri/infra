'use strict';

/**
 * `<mr-url-field>`
 *
 * The widget for editing an url.
 *
 */
class MrUrlField extends Polymer.Element {
  static get is() {
    return 'mr-url-field';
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

customElements.define(MrUrlField.is, MrUrlField);
