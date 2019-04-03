// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {PolymerElement, html} from '@polymer/polymer';

import '../../chops/chops-chip/chops-chip.js';

const DELIMITER_REGEX = /[,;\s+]/;

/**
 * `<mr-chip-input>`
 *
 * A chip input.
 *
 */
export class MrChipInput extends PolymerElement {
  static get template() {
    return html`
      <style>
        :host {
          display: flex;
          flex-wrap: wrap;
          align-items: center;
          justify-content: flex-start;
          border-bottom: var(--chops-accessible-border);
        }
        :host([hidden]) {
          display: none;
        }
        :host([focused]) {
          border-bottom: 1px solid var(--chops-primary-accent-color);
        }
        .immutable {
          font-style: italic;
        }
        chops-chip {
          flex-grow: 0;
          flex-shrink: 0;
          margin: 4px 0;
          margin-right: 4px;
        }
        input {
          flex-grow: 1;
          border: 0;
          padding: 4px 4px;
          outline: none;
        }
      </style>
      <template is="dom-repeat" items="[[immutableValues]]">
        <chops-chip class="immutable" title$="Derived: [[item]]">
          [[item]]
        </chops-chip>
      </template>
      <template is="dom-repeat" items="[[values]]">
        <chops-chip
          icon="close"
          class$="chip-[[index]]"
          on-click-icon="_removeValue"
          data-index$="[[index]]"
          on-keydown="_interactWithChips"
          on-blur="_changeFocus"
          on-focus="_changeFocus"
          focusable>[[item]]</chops-chip>
      </template>
      <input
        class="add-value"
        placeholder$="[[placeholder]]"
        type$="[[_inputType]]"
        data-ac-type$="[[acType]]"
        autocomplete$="[[autocomplete]]"
        on-keydown="_interactWithChipsFromInput"
        on-keyup="_chipifyNewValues"
        on-blur="_changeFocus"
        on-focus="_changeFocus"
      />
    `;
  }

  static get is() {
    return 'mr-chip-input';
  }

  static get properties() {
    return {
      immutableValues: {
        type: Array,
        value: () => [],
      },
      values: {
        type: Array,
        value: () => [],
        observer: '_fireChange',
      },
      acType: String,
      autocomplete: String,
      placeholder: {
        type: String,
        value: 'Add value...',
      },
      focused: {
        type: Boolean,
        reflectToAttribute: true,
      },
      delimiterRegex: {
        type: Object,
        value: () => DELIMITER_REGEX,
      },
    };
  }

  reset() {
    this._getNewValueInput().value = '';
  }

  focus() {
    this._getNewValueInput().focus();
  }

  getValues() {
    // Make sure to include any values that haven't yet been chipified as well.
    const newValues = this._getNewValues().filter(Boolean);
    return this.values.concat(newValues);
  }

  setValues(values) {
    this.values = values;
    this.reset();
  }

  _removeValue(e) {
    const target = e.target;
    const index = Number.parseInt(target.dataset.index);
    if (index < 0 || index >= this.values.length) return;

    this.splice('values', index, 1);
  }

  _fireChange(e) {
    this.dispatchEvent(new CustomEvent('change'));
  }

  _changeFocus(e) {
    const active = this.shadowRoot.activeElement;
    if (active) {
      this.focused = true;
      this.dispatchEvent(new CustomEvent('focus'));
    } else {
      this.focused = false;
      this.dispatchEvent(new CustomEvent('blur'));
    }
  }

  _interactWithChips(e) {
    const chip = e.target;
    const index = Number.parseInt(chip.dataset.index);
    if (index < 0 || index >= this.values.length) return;

    if (e.key === 'Backspace') {
      // Delete the current chip then focus the one before it.
      this.splice('values', index, 1);

      if (this.values.length > 0) {
        const chipBefore = this._getChipElement(Math.max(0, index - 1));
        chipBefore.focus();
      } else {
        // Move to the input if there are no chips left.
        const input = this._getNewValueInput();
        input.focus();
      }
    } else if (e.key === 'ArrowLeft' && index > 0) {
      const prevChip = this._getChipElement(index - 1);
      prevChip.focus();
    } else if (e.key === 'ArrowRight') {
      if (index >= this.values.length - 1) {
        // Move to the input if there are no chips to the right.
        const input = this._getNewValueInput();
        input.focus();
      } else {
        const nextChip = this._getChipElement(index + 1);
        nextChip.focus();
      }
    }
  }

  _interactWithChipsFromInput(e) {
    const input = e.target;
    const atStartOfInput = input.selectionEnd === input.selectionStart
        && input.selectionStart === 0;
    if (atStartOfInput) {
      if (e.key === 'Backspace') {
        // Delete last chip.
        this.splice('values', this.values.length - 1, 1);

        // Prevent autocomplete menu from opening.
        // TODO(zhangtiff): Remove this when reworking autocomplete as a
        // web component.
        e.stopPropagation();
      } else if (e.key === 'ArrowLeft' && this.values.length) {
        const lastChip = this._getChipElement(this.values.length - 1);
        lastChip.focus();

        // Prevent autocomplete menu from opening.
        // TODO(zhangtiff): Remove this when reworking autocomplete as a
        // web component.
        e.stopPropagation();
      }
    }
  }

  _chipifyNewValues() {
    let pieces = this._getNewValues();
    if (pieces.length > 1) {
      const input = this._getNewValueInput();
      input.value = '';
      pieces = pieces.filter(Boolean);
      this.push('values', ...pieces);
    }
  }

  _getNewValues() {
    const input = this._getNewValueInput();
    return input.value.split(this.delimiterRegex);
  }

  _getChipElement(index) {
    return this.shadowRoot.querySelector(`.chip-${index}`);
  }

  _getNewValueInput() {
    return this.shadowRoot.querySelector('input.add-value');
  }
}

customElements.define(MrChipInput.is, MrChipInput);
