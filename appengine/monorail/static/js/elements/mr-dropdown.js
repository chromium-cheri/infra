// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is govered by a BSD-style
// license that can be found in the LICENSE file or at
// https://developers.google.com/open-source/licenses/bsd

export default class MrDropdown extends HTMLElement {
  // Important: do not use this element to display user-generated input.

  static is() {
    return 'mr-dropdown';
  }

  constructor() {
    super();

    // Set up DOM.
    const shadowRoot = this.attachShadow({mode: 'open'});
    shadowRoot.appendChild(this._template().content.cloneNode(true));

    // Set up event handlers.
    this.anchorEl = shadowRoot.getElementById('anchor');
    this.anchorTextEl = shadowRoot.getElementById('anchor-text');
    this.anchorTextEl.innerText = this.getDisplayText();
    this.anchorEl.addEventListener('click', () => this.anchorClicked());
    this._populateMenu();

    // Close menu if user clicks elsewhere.
    // TODO(CL): does this functionality need to be controlled by a bool like it was?
    window.addEventListener('click', (event) => {
      // Exit if the click is inside the menu.
      if (this === event.target
          || this.shadowRoot === event.target
          || this.shadowRoot.contains(event.target)) {
        return;
      }
      this.closeMenu()
    });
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

  // TODO(CL) Unit test these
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

  _populateMenu() {
    const menu = this.shadowRoot.getElementById('menu');
    this.getItems().forEach(item => {
      let itemEl;
      if (item.separator) {
        itemEl = document.createElement('hr');
      } else {
        itemEl = document.createElement('a');
        itemEl.setAttribute('href', item.url);
        itemEl.innerText = item.text;
      }
      menu.appendChild(itemEl);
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
          --iron-icon-fill-color: hsl(0, 0%, 66%);
        }
        :host(:not([opened])) #menu {
          display: none;
          visibility: hidden;
        }
        #anchor {
          width: 100%;
          height: 100%;
          font-weight: bold;
          color: #00c;
        }
        #anchor:hover {
          cursor: pointer;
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
        .expand-more-icon {
          pointer-events: none;
          display: inline;
          width: 20px;
          height: 20px;
          vertical-align: middle;
        }
      </style>
      <div id="menu"></div>
      <div id="anchor">
        <span id="anchor-text"></span>
        <svg class="expand-more-icon" viewBox="0 0 24 24" preserveAspectRatio="xMidYMid meet" focusable="false"><g><path d="M16.59 8.59L12 13.17 7.41 8.59 6 10l6 6 6-6z"></path></g></svg>
      </div>
    `;
    return tmpl;
  }

}

window.customElements.define(MrDropdown.is(), MrDropdown);
