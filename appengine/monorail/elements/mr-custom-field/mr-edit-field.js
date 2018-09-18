'use strict';

/**
 * `<mr-edit-field>`
 *
 * A generic edit input in Monorail, with an API that can be extended by other
 * edit fields.
 *
 */
class MrEditField extends Polymer.Element {
  static get is() {
    return 'mr-edit-field';
  }

  static get properties() {
    return {
      delimiter: {
        type: String,
        value: ',',
      },
      multi: {
        type: Boolean,
        value: false,
      },
      initialValues: {
        type: Array,
        value: () => [],
      },
      _initialValue: {
        type: String,
        computed: '_computeInitialValue(initialValues, delimiter)',
      },
    };
  }

  focus() {
    this._getInput().focus();
  }

  reset() {
    const input = Polymer.dom(this.root).querySelector('#editInput');
    input.value = this._initialValue;
  }

  getValuesAdded() {
    if (!this.multi && !this.getValue().length) return [];
    return mrHelpers.arrayDifference(this.getValues(), this.initialValues,
      this._equalsIgnoreCase);
  }

  getValuesRemoved() {
    if (!this.multi && this.getValue().length > 0) return [];
    return mrHelpers.arrayDifference(this.initialValues, this.getValues(),
      this._equalsIgnoreCase);
  }

  getValues() {
    const val = this.getValue();
    if (this.multi) {
      let valueList = val.split(this.delimiter);
      valueList = valueList.map((s) => (s.trim()));
      valueList = valueList.filter((s) => (s.length > 0));
      return valueList;
    }
    return [val];
  }

  getValue() {
    return Polymer.dom(this.root).querySelector('#editInput').value.trim();
  }

  _equalsIgnoreCase(a, b) {
    return a.toLowerCase() === b.toLowerCase();
  }

  _computeInitialValue(values, delimiter) {
    return values.join(delimiter);
  }

  _getInput() {
    return Polymer.dom(this.root).querySelector('#editInput');
  }
}

customElements.define(MrEditField.is, MrEditField);
