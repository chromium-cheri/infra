'use strict';

/**
 * `<mr-edit-field>`
 *
 * A single edit input for a fieldDef + the values of the field.
 *
 */
class MrEditField extends Polymer.Element {
  static get is() {
    return 'mr-edit-field';
  }

  static get properties() {
    return {
      // TODO(zhangtiff): Redesign this a bit so we don't need two separate
      // ways of specifying "type" for a field. Right now, "type" is mapped to
      // the Monorail custom field types whereas "acType" includes additional
      // data types such as components, and labels.
      // String specifying what kind of autocomplete to add to this field.
      acType: String,
      delimiter: {
        type: String,
        value: ',',
      },
      type: String,
      multi: {
        type: Boolean,
        value: false,
      },
      name: String,
      initialValues: {
        type: Array,
        value: () => [],
        observer: '_clearExtraFields',
      },
      // For enum fields, the possible options that you have. Each entry is a
      // label type with an additional optionName field added.
      options: {
        type: Array,
        value: () => [],
      },
      _acType: {
        type: String,
        computed: '_computeAcType(acType, type)',
      },
      _initialValue: {
        type: String,
        computed: '_joinValues(initialValues)',
        observer: 'reset',
      },
      // Set to true if a field uses a standard input instead of any sort of
      // fancier edit type.
      _fieldIsBasic: {
        type: Boolean,
        computed: '_computeFieldIsBasic(type)',
        value: true,
      },
    };
  }

  focus() {
    if (this._fieldIsBasic) {
      this._getInput().focus();
    }
  }

  reset() {
    if (!this.isConnected) return;
    this.setValue(this.initialValues);
  }

  setValue(v) {
    if (!Array.isArray(v)) {
      v = [v];
    }
    const input = this._getInput();
    if (this._fieldIsBasic) {
      input.value = this._joinValues(v);
    }
    if (this._fieldIsEnum(this.type)) {
      if (this.multi) {
        Polymer.dom(this.root).querySelectorAll('.enum-input').forEach(
          (checkbox) => {
            checkbox.checked = this._optionInValues(
              v, checkbox.value);
          }
        );
      } else {
        const options = Array.from(input.querySelectorAll('option'));
        input.selectedIndex = options.findIndex((option) => {
          return this._computeIsSelected(this._joinValues(v), option.value);
        });
      }
    }
  }

  getValuesAdded() {
    if (!this.multi && !this.getValue().length) return [];
    return fltHelpers.arrayDifference(this.getValues(), this.initialValues,
      this._equalsIgnoreCase);
  }

  getValuesRemoved() {
    if (!this.multi && this.getValue().length > 0) return [];
    return fltHelpers.arrayDifference(this.initialValues, this.getValues(),
      this._equalsIgnoreCase);
  }

  getValues() {
    if (this.multi) {
      if (this._fieldIsEnum(this.type)) {
        const valueList = [];
        Polymer.dom(this.root).querySelectorAll('.enum-input').forEach((c) => {
          if (c.checked) {
            valueList.push(c.value.trim());
          }
        });
        return valueList;
      } else {
        const valueList = [];
        console.log('LEMUR');
        console.log(Polymer.dom(this.root).querySelector('#multi-grid'));
        Polymer.dom(this.root).querySelectorAll('.multi').forEach((input) => {
          console.log(input);
          const val = input.value.trim();
          if (val.length) {
            valueList.push(val);
          }
        });
        return valueList;
      }
    }
    return [this._getInput().value];
  }

  getValue() {
    return this._getInput().value.trim();
  }

  _equalsIgnoreCase(a, b) {
    return a.toLowerCase() === b.toLowerCase();
  }

  // TODO(zhangtiff): We want to gradually make this list longer as we handle
  // all custom input cases.
  _computeFieldIsBasic(type) {
    return !(this._fieldIsEnum(type));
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

  _joinValues(values) {
    return values.join(',');
  }

  _getInput() {
    if (this._fieldIsEnum(this.type) && !this.multi) {
      return Polymer.dom(this.root).querySelector('#editSelect');
    }
    return Polymer.dom(this.root).querySelector('#editInput');
  }

  _optionInValues(values, optionName) {
    return values.includes(optionName);
  }

  _computeIsSelected(initialValue, optionName) {
    return initialValue === optionName;
  }

  _computeAcType(acType, type) {
    if (type === fieldTypes.USER_TYPE) {
      return 'owner';
    }
    return acType;
  }

  _computeDomAutocomplete(acType) {
    if (acType) return 'off';
    return '';
  }

  _addEntry() {
    const input = document.createElement('input');
    input.classList.add('multi');
    input.classList.add('extra');
    input.dataset.acType = this._acType;
    input.autocomplete = this._computeDomAutocomplete(this._acType);
    input.style = 'width: unset';
    Polymer.dom(this.root).querySelector('#multi-grid').appendChild(input);
  }

  _clearExtraFields() {
    const grid = Polymer.dom(this.root).querySelector('#multi-grid');
    Polymer.dom(this.root).querySelectorAll('.extra').forEach((input) => {
      grid.removeChild(input);
    });
    Polymer.dom(this.root).querySelectorAll('.multi').forEach((input, i) => {
      input.value = this.initialValues[i];
    });
  }
}

customElements.define(MrEditField.is, MrEditField);
