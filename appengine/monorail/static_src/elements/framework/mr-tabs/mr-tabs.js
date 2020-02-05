// Copyright 2020 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import 'shared/typedef.js';

/**
 * `<mr-tabs>`
 *
 * A Material Design tabs strip. https://material.io/components/tabs/
 *
 */
export class MrTabs extends LitElement {
  /** @override */
  static get styles() {
    return css`
      ul {
        display: flex;
        list-style: none;
        margin: 0;
        padding: 0;
      }
      li.selected {
        color: var(--chops-primary-accent-color);
      }
      li:not(.selected) {
        color: var(--chops-choice-color);
      }
      li:hover {
        background: var(--chops-primary-accent-bg);
        color: var(--chops-primary-accent-color);
      }
      a {
        color: inherit;
        text-decoration: none;

        display: inline-block;
        line-height: 40px;
        padding: 0 24px;

        position: relative;
      }
      i.material-icons {
        vertical-align: middle;
      }
      li.selected span.nav-indicator {
        background: var(--chops-primary-accent-color);
        height: 2px;

        position: absolute;
        bottom: 0;
        left: 0;
        right: 0;
      }
    `;
  }

  /** @override */
  render() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <ul>
        ${this.items.map(this._renderItem.bind(this))}
      </ul>
    `;
  }

  /**
   *
   * @param {MenuItem} item
   * @param {number} index
   * @return {TemplateResult}
   */
  _renderItem(item, index) {
    const selected = index === this.selected;
    return html`
      <li class=${selected ? 'selected' : ''}>
        <a href=${item.url}>
          <i class="material-icons" ?hidden=${item.icon === undefined}
              >${item.icon}</i>
          ${item.text}
          <span class="nav-indicator"></span>
        </a>
      </li>
    `;
  }

  /** @override */
  static get properties() {
    return {
      items: {type: Array},
      selected: {type: Number},
    };
  }

  /** @override */
  constructor() {
    super();

    // TODO(dtu)
    /** @type {Array<MenuItem>} */
    this.items = [];
    this.selected = 0;
  }
}

customElements.define('mr-tabs', MrTabs);
