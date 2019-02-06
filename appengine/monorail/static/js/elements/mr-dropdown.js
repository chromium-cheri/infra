// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

/**
 * `<mr-dropdown>`
 *
 * General dropdown menu for Monorail.
 *
 */
class MrDropdown extends HTMLElement {
  static get is() {
    return 'mr-dropdown';
  }

  static get opened() {
    return this.hasAttribute('opened');
  }

  static set opened(val) {
    if (val) {
      this.setAttribute('opened', '');
    } else {
      this.removeAttribute('opened');
    }
  }

  constructor() {
    super();

    this.text = '';
    this.items = [];
    this.icon = '';

    this._boundCloseOnOutsideClick = this._closeOnOutsideClick.bind(this);
    this._boundOnClickItem = this._onClickItem.bind(this);

    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));
  }

  connectedCallback() {
    super.connectedCallback();
    window.addEventListener('click', this._boundCloseOnOutsideClick, true);

    // NOTE: Unlike Polymer, these attributes will not dynamically
    // change if the variables change. Lit-element adds property
    // watching features which wuill make this more convenient
    // once we migrate.
    this.shadowRoot.querySelector('.text-container').textContent = this.text;
    this.shadowRoot.querySelector('.icon-container').textContent = this.icon;

    this._appendMenuItems(this.items);
    this.watch('items', (id, oldItems, newItems) => {
      this._appendMenuItems(newItems);
      return newItems;
    });
  }

  disconnectedCallback() {
    super.disconnectedCallback();
    window.removeEventListener('click', this._boundCloseOnOutsideClick,
      true);
    this.unwatch('items');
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

  _appendMenuItems(items) {
    const menuItems = document.createDocumentFragment();
    items.forEach((item, i) => {
      if (item.separator) {
        menuItems.appendChild(document.createElement('hr'));
      } else {
        const link = document.createElement('a');

        // WARNING: This href is NOT sanitized. Only put content
        // we really, really trust in these links.
        link.href = item.url;
        link.onlick = this._boundOnClickItem;
        link.dataset.idx = i;
        menuItems.appendChild(link);
      }
    });
    this.shadowRoot.querySelector('.menu').appendChild(menuItems);
  }

  _onClickItem(e) {
    const idx = e.target.dataset.idx;
    if (idx !== undefined && this.items[idx].handle) {
      this.items[idx].handler();
    }
    this.close();
  }

  _closeOnOutsideClick(evt) {
    if (!this.opened) return;

    const hasMenu = evt.composedPath().find(
      (node) => {
        return node.classList && (
          node.classList.contains('menu') ||
          node.classList.contains('anchor')
        );
      }
    );
    if (hasMenu) return;

    this.close();
  }

  _template() {
    const tmpl = document.createElement('template');
    // Warning: do not interpolate any variables into the below string.
    // Also don't use innerHTML anywhere other than in this specific scenario.
    tmpl.innerHTML = `
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons"
            rel="stylesheet">
      <style>
        :host {
          position: relative;
          display: inline-block;
          cursor: pointer;
          height: 100%;
        }
        :host(:not([opened])) .menu {
          display: none;
          visibility: hidden;
        }
        i.material-icons {
          display: inline-block;
          color: hsl(0, 0%, 39%);
          margin: 2px;
        }
        .anchor {
          width: 100%;
          height: 100%;
          display: flex;
          align-items: center;
          justify-content: center;
        }
        .menu {
          position: absolute;
          min-width: 120%;
          right: 0px;
          top: 98%;
          display: block;
          background: white;
          border: 1px solid hsl(0, 0%, 80%);
          z-index: 10;
          box-shadow: 2px 3px 8px 0px hsla(0, 0%, 0%, 0.3);
        }
        .menu hr {
          width: 96%;
          margin: 0.25em 2%;
          border: 0;
          height: 1px;
          background: hsl(0, 0%, 80%);
        }
        .menu a {
          box-sizing: border-box;
          text-decoration: none;
          font-size: 16px;
          white-space: nowrap;
          display: block;
          width: 100%;
          padding: 0.25em 8px;
          transition: 0.2s background ease-in-out;
        }
        .menu a:hover {
          background: hsl(0, 0%, 90%);
        }
      </style>
      <div class="anchor" onclick="toggle">
        <i class="material-icons expand-icon icon-container"></i>
        <span class="text-container"></span>
      </div>
      <div class="menu"></div>
    `;
    return tmpl;
  }
}

customElements.define(MrDropdown.is, MrDropdown);
