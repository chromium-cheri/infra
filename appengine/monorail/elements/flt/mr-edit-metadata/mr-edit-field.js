/* Copyright 2019 The Chromium Authors. All Rights Reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */
 
import '../../../node_modules/@polymer/polymer/polymer-legacy.js';
import {fieldTypes} from '../../shared/field-types.js';
import '../shared/flt-helpers.js';
import { dom } from '../../../node_modules/@polymer/polymer/lib/legacy/polymer.dom.js';
import { PolymerElement } from '../../../node_modules/@polymer/polymer/polymer-element.js';
const $_documentContainer = document.createElement('template');

$_documentContainer.innerHTML = `<dom-module id="mr-edit-field">
  <template>
    <style>
      :host {
        display: block;
      }
      :host([hidden]) {
        display: none;
      }
      input,
      select {
        @apply --mr-edit-field-styles;
      }
      input[type="checkbox"] {
        width: auto;
        height: auto;
      }
    </style>
    <template is="dom-if" if="[[_fieldIsEnum(type)]]">
      <template is="dom-if" if="[[multi]]">
        <template is="dom-repeat" items="[[options]]" as="option">
          <label title\$="[[option.docstring]]">
            <input class="enum-input" type="checkbox" name\$="[[name]]" value\$="[[option.optionName]]" checked\$="[[_optionInValues(initialValues, option.optionName)]]">
            [[option.optionName]]
          </label>
        </template>
      </template>
      <select id="editSelect" hidden\$="[[multi]]">
        <option value="">----</option>
        <template is="dom-repeat" items="[[options]]" as="option">
          <option value\$="[[option.optionName]]" selected\$="[[_computeIsSelected(_initialValue, option.optionName)]]">
            [[option.optionName]]
            <template is="dom-if" if="[[option.docstring]]">
              - [[option.docstring]]
            </template>
          </option>
        </template>
      </select>
    </template>

    <input id="editInput" value\$="[[_initialValue]]" hidden\$="[[!_fieldIsBasic]]" data-ac-type\$="[[_acType]]" autocomplete\$="[[_computeDomAutocomplete(_acType)]]">
  </template>

<dom-module>
</dom-module></dom-module>`;

document.head.appendChild($_documentContainer.content);

/**
 * `<mr-edit-field>`
 *
 * A single edit input for a fieldDef + the values of the field.
 *
 */
class MrEditField extends PolymerElement {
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
      },
      // For enum fields, the possible options that you have. Each entry is a
      // label type with an additional optionName field added.
      options: {
        type: Array,
        value: () => [],
      },
      _acType: {
        type: String,
        computed: '_computeAcType(acType, type, multi)',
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
        dom(this.root).querySelectorAll('.enum-input').forEach(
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
    const val = this._getInput().value;
    if (this.multi) {
      if (this._fieldIsEnum(this.type)) {
        const checkboxes = Array.from(dom(this.root).querySelectorAll(
          '.enum-input'));
        return checkboxes.filter((c) => c.checked).map((c) => c.value.trim());
      } else {
        let valueList = val.split(this.delimiter);
        valueList = valueList.map((s) => (s.trim()));
        valueList = valueList.filter((s) => (s.length > 0));
        return valueList;
      }
    }
    return [val.trim()];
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
      return dom(this.root).querySelector('#editSelect');
    }
    return dom(this.root).querySelector('#editInput');
  }

  _optionInValues(values, optionName) {
    return values.includes(optionName);
  }

  _computeIsSelected(initialValue, optionName) {
    return initialValue === optionName;
  }

  _computeAcType(acType, type, multi) {
    if (type === fieldTypes.USER_TYPE) {
      return multi ? 'member' : 'owner';
    }
    return acType;
  }

  _computeDomAutocomplete(acType) {
    if (acType) return 'off';
    return '';
  }
}

customElements.define(MrEditField.is, MrEditField);
