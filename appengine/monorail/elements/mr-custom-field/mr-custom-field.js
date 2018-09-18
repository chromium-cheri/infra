'use strict';

/**
 * `<mr-custom-field>`
 *
 * Given a type and several arguments, this field outputs the correct
 * custom field widget.
 *
 */
class MrCustomField extends Polymer.Element {
  static get is() {
    return 'mr-custom-field';
  }

  static get properties() {
    return {
      type: String,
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
    this._getInput().focus();
  }

  reset() {
    this._getInput().reset();
  }

  getValuesAdded() {
    return this._getInput().getValuesAdded();
  }

  getValuesRemoved() {
    return this._getInput().getValuesRemoved();
  }

  getValues() {
    return this._getInput().getValues();
  }

  getValue() {
    return this._getInput().getValue();
  }

  _fieldIsDate(type) {
    return type === fieldTypes.DATE_TYPE;
  }

  _fieldIsEnum(type) {
    return type === fieldTypes.ENUM_TYPE;
  }

  _fieldIsInt(type) {
    return type === fieldTypes.INT_TYPE;
  }

  _fieldIsStr(type) {
    return type === fieldTypes.STR_TYPE;
  }

  _fieldIsUser(type) {
    return type === fieldTypes.USER_TYPE;
  }

  _fieldIsUrl(type) {
    return type === fieldTypes.URL_TYPE;
  }

  // Uhnfortunately dom-if doesn't have an else function. :(
  _fieldIsOther(type) {
    return !Object.values(fieldTypes).includes(type);
  }

  _getInput() {
    if (this._fieldIsDate(this.type)) {
      return Polymer.dom(this.root).querySelector('#dateField');
    }
    if (this._fieldIsEnum(this.type)) {
      return Polymer.dom(this.root).querySelector('#enumField');
    }
    if (this._fieldIsInt(this.type)) {
      return Polymer.dom(this.root).querySelector('#intField');
    }
    if (this._fieldIsStr(this.type)) {
      return Polymer.dom(this.root).querySelector('#strField');
    }
    if (this._fieldIsUser(this.type)) {
      return Polymer.dom(this.root).querySelector('#userField');
    }
    if (this._fieldIsUrl(this.type)) {
      return Polymer.dom(this.root).querySelector('#urlField');
    }
    return Polymer.dom(this.root).querySelector('#editField');
  }
}

customElements.define(MrCustomField.is, MrCustomField);
