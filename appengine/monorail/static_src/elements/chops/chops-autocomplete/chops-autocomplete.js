// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

const DELIMITER_REGEX = /[^a-z0-9]+/i;
const DEFAULT_REPLACER = (input, value) => input.value = value;
const DEFAULT_MAX_COMPLETIONS = 200;

/**
 * `<chops-autocomplete>` shared autocomplete UI code that inter-ops with other code.
 *
 * chops-autocomplete inter-ops with any input element, whether custom or native that
 * can receive change handlers and has a 'value' property which can be read and set.
 *
 * @customElement
 */
export class ChopsAutocomplete extends LitElement {
  static get styles() {
    return css`
      :host {
        position: relative;
      }
      table {
        padding: 0;
        min-width: 100px;
        font-size: var(--chops-main-font-size);
        color: var(--chops-link-color);
        position: absolute;
        top: 90%;
        background: white;
        border: var(--chops-accessible-border);
        z-index: 999;
        box-shadow: 2px 3px 8px 0px hsla(0, 0%, 0%, 0.3);
        border-spacing: 0;
        border-collapse: collapse;
      }
      tr {
        cursor: pointer;
        transition: background 0.2s ease-in-out;
      }
      tr[data-selected] {
        background: var(--chops-blue-100);
      }
      td {
        padding: 0.25em 8px;
        white-space: nowrap;
      }
    `;
  }

  render() {
    const completions = this.completions;
    return html`
      <slot @slotchange=${this._registerInputElement}></slot>
      <table
        ?hidden=${!completions.length}
      >
        <tbody>
          ${completions.map((completion, i) => html`
            <tr
              ?data-selected=${i === this._selectedCompletion}
              data-index=${i}
              data-value=${completion}
              @mouseover=${this._hoverCompletion}
              @mousedown=${this._clickCompletion}
            >
              <td>
                ${this._renderCompletion(completion, this._prefix)}
              </td>
              <td>
                ${completion in this.docDict ? '= ' + this.docDict[completion] : ''}
              </td>
            </tr>
          `)}
        </tbody>
      </table>
    `;
  }

  _renderCompletion(completion, prefix) {
    const matchStart = completion.toLowerCase().indexOf(prefix);
    if (matchStart < 0) return completion;

    const start = completion.substr(0, matchStart);
    const middle = completion.substr(matchStart, prefix.length);
    const end = completion.substr(matchStart + prefix.length);

    return html`${start}<b>${middle}</b>${end}`;
  }

  static get properties() {
    return {
      /**
       * Array of strings for possible autocompletion values.
       */
      strings: {type: Array},
      /**
       * A dictionary containing optional doc strings for each autocomplete
       * string.
       */
      docDict: {type: Object},
      /**
       * An optional function to compute what happens when the user selects a value.
       */
      replacer: {type: Object},
      /**
       * An Array of the currently suggested autcomplte values.
       */
      completions: {type: Array},
      /**
       * Maximum number of completion values that can display at once.
       */
      max: {type: Number},
      _selectedCompletion: {type: Number},
      _prefix: {type: String},
      _forRef: {type: Object},
      _boundFocusHandler: {type: Object},
      _boundNavigateCompletions: {type: Object},
      _boundKeyInputHandler: {type: Object},
    };
  }

  constructor() {
    super();

    this.strings = [];
    this.docDict = {};
    this.completions = [];
    this.max = DEFAULT_MAX_COMPLETIONS;

    this._selectedCompletion = -1;
    this._prefix = '';
    this._boundFocusHandler = this._focusHandler.bind(this);
    this._boundKeyInputHandler = this._keyInputHandler.bind(this);
    this._boundNavigateCompletions = this._navigateCompletions.bind(this);
  }

  disconnectedCallback() {
    super.disconnectedCallback();

    this._disconnectAutocomplete(this._forRef);
  }

  /**
   * Changes the input's value according to the rules of the replacer function.
   *
   * @param {string} value - the value to swap in.
   * @return {undefined}
   */
  completeValue(value) {
    if (!this._forRef) return;

    const replacer = this.replacer || DEFAULT_REPLACER;
    replacer(this._forRef, value);

    this.hideCompletions();
  }

  /**
   * Computes autocomplete values matching the current input in the field.
   *
   * @param {boolean} includeDefault - Whether to include non-matching values.
   * @return {boolean} Whether any completions were found.
   */
  showCompletions(includeDefault) {
    if (!this._forRef) {
      this.hideCompletions();
      return false;
    }
    this._prefix = this._forRef.value.trim().toLowerCase();
    // Always select the first completion by default when recomputing
    // completions.
    this._selectedCompletion = 0;

    const accepted = [];
    const rejected = [];

    this.strings.forEach((s) => {
      const matchStart = s.toLowerCase().indexOf(
        this._prefix.toLocaleLowerCase());
      if (matchStart === 0
          || (matchStart > 0 && s[matchStart - 1].match(DELIMITER_REGEX))) {
        accepted.push(s);
      } else {
        rejected.push(s);
      }
    });

    if (includeDefault) {
      this.completions = [...accepted, ...rejected];
    } else {
      this.completions = accepted;
    }

    if (this.completions > this.max) {
      this.completions = this.completions.silce(0, this.max);
    }

    return !!this.completions.length;
  }

  hideCompletions() {
    this.completions = [];
    this._prefix = '';
    this._selectedCompletion = -1;
  }

  _registerInputElement(e) {
    const nodes = e.target.assignedNodes();

    if (nodes && nodes.length > 0) {
      this._forRef = nodes.find(
        (el) => (el.tagName || '').toUpperCase() === 'INPUT');
      this._connectAutocomplete(this._forRef);
    } else {
      this._forRef = null;
    }
  }

  _hoverCompletion(e) {
    const target = e.currentTarget;

    if (!target.dataset || !target.dataset.index) return;

    const index = Number.parseInt(target.dataset.index);
    if (index >= 0 && index < this.completions.length) {
      this._selectedCompletion = index;
    }
  }

  _clickCompletion(e) {
    e.preventDefault();
    const target = e.currentTarget;
    if (!target.dataset || !target.dataset.value) return;

    this.completeValue(target.dataset.value);
  }

  _focusHandler(e) {
    const target = e.target;

    // Check if the input is focused or not.
    if (target.matches(':focus')) {
      this.showCompletions(true);
    } else {
      this.hideCompletions();
    }
  }

  _navigateCompletions(e) {
    const completions = this.completions;
    if (!completions.length) return;

    switch (e.key) {
      case 'ArrowUp':
        e.preventDefault();
        this._selectedCompletion -= 1;
        if (this._selectedCompletion < 0) {
          this._selectedCompletion = completions.length - 1;
        }
        break;
      case 'ArrowDown':
        e.preventDefault();
        this._selectedCompletion += 1;
        if (this._selectedCompletion >= completions.length) {
          this._selectedCompletion = 0;
        }
        break;
      case 'Enter':
      case 'Tab':
        e.preventDefault();
        if (this._selectedCompletion >= 0
            && this._selectedCompletion <= completions.length) {
          this.completeValue(completions[this._selectedCompletion]);
        }
        break;
    }
  }

  _keyInputHandler(e) {
    if (['Enter', 'Tab', 'ArrowUp', 'ArrowDown'].includes(e.key)) return;
    this.showCompletions();
  }

  _connectAutocomplete(node) {
    if (!node) return;

    node.addEventListener('keyup', this._boundKeyInputHandler);
    node.addEventListener('keydown', this._boundNavigateCompletions);
    node.addEventListener('focus', this._boundFocusHandler);
    node.addEventListener('blur', this._boundFocusHandler);
  }

  _disconnectAutocomplete(node) {
    if (!node) return;

    node.removeEventListener('keyup', this._boundKeyInputHandler);
    node.removeEventListener('keydown', this._boundNavigateCompletions);
    node.removeEventListener('focus', this._boundFocusHandler);
    node.removeEventListener('blur', this._boundFocusHandler);
  }
}
customElements.define('chops-autocomplete', ChopsAutocomplete);
