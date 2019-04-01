// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {PolymerElement, html} from '@polymer/polymer';

import '../../chops/chops-button/chops-button.js';
import '../../shared/mr-shared-styles.js';


/**
 * `<mr-multi-input>`
 *
 * A multi input that creates one HTML input element per value. This
 * is primarily useful for
 *
 */
export class MrMultiInput extends PolymerElement {
  static get template() {
    return html`
      <style include="mr-shared-styles">
        :host {
          display: grid;
          grid-gap: var(--mr-input-grid-gap);
          grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
        }
        :host([hidden]) {
          display: none;
        }
        .derived {
          font-style: italic;
          color: var(--chops-text-color);
        }
        input {
          @apply --mr-edit-field-styles;
          width: unset;
        }
        chops-button {
          /* Use grid to determine sizing for button, not chops-button styles. */
          margin-left: unset;
          font-size: var(--chops-main-font-size);
          padding: 0 8px;
          text-align: left;
          justify-content: flex-start;
        }
      </style>
      <template is="dom-repeat" items="[[immutableValues]]">
        <div class="derived" title$="Derived: [[item]]">
          [[item]]
        </div>
      </template>
      <template is="dom-repeat" items="[[_multiInputs]]">
        <input
          id$="multi[[index]]"
          class="multi"
          type$="[[type]]"
          aria-label$="[[name]] input #[[index]]"
          value$="[[item]]"
          data-ac-type$="[[acType]]"
          autocomplete$="[[autocomplete]]"
          on-keyup="_onKeyup"
          on-blur="_onBlur"
        />
      </template>
      <chops-button on-click="_addEntry" class="de-emphasized">
        [[addEntryText]]
      </chops-button>
    `;
  }

  static get is() {
    return 'mr-multi-input';
  }

  static get properties() {
    return {
      name: String,
      initialValues: {
        type: Array,
        observer: 'reset',
        value: () => [],
      },
      immutableValues: Array,
      type: {
        type: String,
        value: 'text',
      },
      addEntryText: {
        type: String,
        value: 'Add entry',
      },
      _multiInputs: {
        type: Array,
        value: () => [''],
      },
    };
  }

  reset() {
    this._multiInputs = this.initialValues.concat(['']);
  }

  getValues() {
    const valueList = [];
    this.shadowRoot.querySelectorAll('.multi').forEach((input) => {
      if (input.value) {
        valueList.push(input.value);
      }
    });
    return valueList;
  }

  setValues(values) {
    this.initialValues = values;
    this.reset();
  }

  _addEntry() {
    this.push('_multiInputs', '');
  }

  _onKeyup() {
    this.dispatchEvent(new CustomEvent('change'));
  }

  _onBlur() {
    this.dispatchEvent(new CustomEvent('blur'));
  }
}

customElements.define(MrMultiInput.is, MrMultiInput);
