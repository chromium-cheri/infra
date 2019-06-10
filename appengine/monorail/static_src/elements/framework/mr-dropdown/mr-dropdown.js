// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {ifDefined} from 'lit-html/directives/if-defined';

/**
 * `<mr-dropdown>`
 *
 * Dropdown menu for Monorail.
 *
 */
export class MrDropdown extends LitElement {
  static get styles() {
    return css`
      :host {
        position: relative;
        display: inline-block;
        height: 100%;
        font-size: inherit;
      }
      :host([hidden]) {
        display: none;
        visibility: hidden;
      }
      :host(:not([opened])) .menu {
        display: none;
        visibility: hidden;
      }
      strong {
        font-size: var(--chops-large-font-size);
      }
      i.material-icons {
        font-size: var(--chops-icon-font-size);
        display: inline-block;
        color: var(--chops-primary-icon-color);
        padding: 0 2px;
        box-sizing: border-box;
      }
      .anchor {
        box-sizing: border-box;
        background: none;
        border: none;
        font-size: inherit;
        width: 100%;
        height: 100%;
        display: flex;
        align-items: center;
        justify-content: center;
        cursor: pointer;
        color: var(--chops-link-color);
      }
      .menu.right {
        right: 0px;
      }
      .menu.left {
        left: 0px;
      }
      .menu {
        font-size: var(--chops-large-font-size);
        position: absolute;
        min-width: 120%;
        top: 90%;
        display: block;
        background: white;
        border: var(--chops-accessible-border);
        z-index: 990;
        box-shadow: 2px 3px 8px 0px hsla(0, 0%, 0%, 0.3);
      }
      .menu-item {
        background: none;
        border: none;
        color: inherit;
        box-sizing: border-box;
        text-decoration: none;
        white-space: nowrap;
        display: block;
        width: 100%;
        padding: 0.25em 8px;
        transition: 0.2s background ease-in-out;
      }
      .menu-item[hidden] {
        display: none;
      }
      .menu hr {
        width: 96%;
        margin: 0 2%;
        border: 0;
        height: 1px;
        background: hsl(0, 0%, 80%);
      }
      .menu a {
        cursor: pointer;
        color: var(--chops-link-color);
      }
      .menu a:hover {
        background: hsl(0, 0%, 90%);
      }
      .menu button {
        cursor: pointer;
        color: var(--chops-link-color);
      }
      .menu button:hover {
        background: hsl(0, 0%, 90%);
      }
    `;
  }

  render() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <button class="anchor" @click=${this.toggle} aria-expanded=${this.opened}>
        ${this.text}
        <i class="material-icons expand-icon">${this.icon}</i>
      </button>
      <div class="menu ${this.menuAlignment}">
        ${this.items.map(this._renderItem.bind(this))}
        <slot></slot>
      </div>
    `;
  }

  _renderItem(item, index) {
    if (item.separator) {
      return html`
        <strong ?hidden=${!item.text} class="menu-item">
          ${item.text}
        </strong>
        <hr />
      `;
    } else if (item.href) {
      return html`
        <a href=${ifDefined(item.url)} class="menu-item">
          ${item.text}
        </a>
      `;
    } else {
      return html`
        <button @click=${this._closeAfter(item.handler)} class="menu-item">
          ${item.text}
        </button>
      `;
    }
  }

  constructor() {
    super();

    this.text = '';
    this.items = [];
    this.icon = 'arrow_drop_down';
    this.menuAlignment = 'right';
    this.opened = false;

    this._boundCloseOnOutsideClick = this._closeOnOutsideClick.bind(this);
  }

  static get properties() {
    return {
      text: {type: String},
      items: {type: Array},
      icon: {type: String},
      menuAlignment: {type: String},
      opened: {type: Boolean, reflect: true},
    };
  }

  _closeAfter(handler) {
    return () => {
      handler();
      this.close();
    };
  }

  connectedCallback() {
    super.connectedCallback();
    window.addEventListener('click', this._boundCloseOnOutsideClick, true);
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    window.removeEventListener('click', this._boundCloseOnOutsideClick, true);
  }

  toggle() {
    this.opened = !this.opened;
  }

  open() {
    this.opened = true;
  }

  close() {
    this.opened = false;
  }

  _closeOnOutsideClick(evt) {
    if (!this.opened) return;

    const hasMenu = evt.composedPath().find(
      (node) => {
        return node === this;
      }
    );
    if (hasMenu) return;

    this.close();
  }
}

customElements.define('mr-dropdown', MrDropdown);
