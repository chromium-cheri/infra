// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd

// Important: do not use this element to display user-generated input.
export default class MrDropdown extends HTMLElement {
  static is() {
    return 'mr-dropdown';
  }

  constructor() {
    super();

    // Set up DOM.
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));

    // Set up event handlers. (TODO(CL): move to connectedC?)
    this.anchorEl = shadowRoot.getElementById('anchor');
    this.anchorTextEl = shadowRoot.getElementById('anchor-text');
    this.anchorTextEl.innerText = this.getDisplayText();
    this.anchorEl.addEventListener('click', () => this.anchorClicked());
    this.menuEl = shadowRoot.getElementById('menu');
    this._populateMenu(this.menuEl);

    this.expandMoreIcon = shadowRoot.getElementById('expand-more-icon');
    if (!this.shouldShowDropdownIcon()) {
      this.expandMoreIcon.style.display = 'none';
    }

    this._boundHandleWindowClick = this._handleWindowClick.bind(this);
  }

  connectedCallback() {
    window.addEventListener('click', this._boundHandleWindowClick, true);
  }

  disconnectedCallback() {
    window.removeEventListener('click', this._boundHandleWindowClick, true);

  }

  // Close dropdown if user clicks elsewhere.
  _handleWindowClick(event) {
    if (!this.menuIsOpen()) return;
    // Exit early if the click is inside the menu.
    if (event.path.includes(this.shadowRoot)) return;

    this.closeMenu();
  }

  // Define your own click listener for anchor in a subclass.
  anchorClicked() {
    this.toggle();
  }

  // Implement in a subclass to add text.
  getDisplayText() {
    return '';
  }

  // Implement in a subclass to add items.
  getItems() {
    return [];
  }

  // Implement in a subclass to control functionality.
  shouldShowDropdownIcon() {
    return true;
  }

  toggle() {
    this.menuIsOpen() ? this.closeMenu() : this.openMenu();
  }

  menuIsOpen() {
    return this.getAttribute('opened') === 'opened';
  }

  openMenu() {
    this.setAttribute('opened', 'opened');
  }

  closeMenu() {
    this.removeAttribute('opened');
  }

  _populateMenu(root) {
    this.getItems().forEach((item) => {
      let itemEl;
      if (item.separator) {
        itemEl = document.createElement('hr');
      } else {
        itemEl = document.createElement('a');
        itemEl.setAttribute('href', item.url);
        itemEl.innerText = item.text;
      }
      root.appendChild(itemEl);
    });
  }

  _template() {
    const tmpl = document.createElement('template');
    // Warning: do not interpolate any variables into the below string.
    // Also don't use innerHTML anywhere other than in this specific scenario.
    tmpl.innerHTML = `
      <style>
        :host {
          position: relative;
          display: inline-block;
          cursor: pointer;
          height: 100%;
        }
        :host(:not([opened])) #menu {
          display: none;
          visibility: hidden;
        }
        #anchor {
          width: 100%;
          height: 100%;
        }
        #anchor:hover {
          cursor: pointer;
        }
        #anchor #anchor-text {
          font-weight: bold;
          color: #00c;
        }
        #anchor #expand-more-icon {
          display: inline-block;
          width: 24px;
          height: 24px;
          color: hsl(0, 0%, 66%);
          font-size: 24px;
          pointer-events: none;
          vertical-align: middle;
        }
        #menu {
          position: absolute;
          min-width: 120%;
          right: 0px;
          top: 98%;
          display: block;
          background: white;
          border: 1px solid hsl(0, 0%, 80%);
          min-height: 50px;
          z-index: 10;
          box-shadow: 2px 3px 8px 0px hsla(0, 0%, 0%, 0.3);
        }
        #menu hr {
          margin: 0;
          border: 0;
          height: 1px;
          background: hsl(0, 0%, 80%);
        }
        #menu a {
          box-sizing: border-box;
          text-decoration: none;
          display: block;
          width: 100%;
          padding: 0.5em 8px;
          transition: 0.2s background ease-in-out;
        }
        #menu a:hover {
          background: hsl(0, 0%, 90%);
        }
      </style>
      <link rel="stylesheet"
        href="https://fonts.googleapis.com/icon?family=Material+Icons"
        media="all">

      <div id="menu"></div>
      <div id="anchor">
        <span id="anchor-text"></span>
        <!-- Icon specified as code point to prevent FOUT. -->
        <i class="material-icons" id="expand-more-icon">&#xe5c5;</i>
      </div>
    `;
    return tmpl;
  }
}

window.customElements.define(MrDropdown.is(), MrDropdown);
