// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';
import '../mr-dropdown/mr-dropdown.js';

/**
 * `<mr-search-bar>`
 *
 * The searchbar for Monorail.
 *
 */
export class MrSearchBar extends PolymerElement {
  static get template() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <style>
        :host {
          height: 26px;
          --mr-search-bar-background: white;
          --mr-search-bar-border-radius: 4px;
          --mr-search-bar-border: var(--chops-accessible-border);
          --mr-search-bar-chip-color: var(--chops-gray-200);
        }
        #searchq {
          flex-grow: 2;
          min-width: 100px;
        }
        mr-dropdown {
          text-align: right;
          display: flex;
          text-overflow: ellipsis;
          box-sizing: border-box;
          background: var(--mr-search-bar-background);
          border: var(--mr-search-bar-border);
          border-left: 0;
          border-radius: 0 var(--mr-search-bar-border-radius)
            var(--mr-search-bar-border-radius) 0;
          height: 100%;
          align-items: center;
          justify-content: center;
          text-decoration: none;
        }
        button {
          order: -1;
          background: var(--mr-search-bar-background);
          cursor: pointer;
          display: flex;
          align-items: center;
          justify-content: center;
          height: 100%;
          box-sizing: border-box;
          border: var(--mr-search-bar-border);
          border-left: none;
          border-right: none;
          padding: 0 8px;
        }
        form {
          display: flex;
          height: 100%;
          width: 100%;
          align-items: center;
          justify-content: flex-start;
          flex-direction: row;
        }
        i.material-icons {
          font-size: 20px;
          color: var(--chops-primary-icon-color);
        }
        input {
          border: 0;
          border-top: var(--mr-search-bar-border);
          border-bottom: var(--mr-search-bar-border);
          background: var(--mr-search-bar-background);
          height: 100%;
          box-sizing: border-box;
          padding: 0 2px;
        }
        select {
          order: -2;
          text-overflow: ellipsis;
          max-width: 150px;
          min-width: 50px;
          flex-shrink: 1;
          cursor: pointer;
          height: 100%;
          background: var(--mr-search-bar-chip-color);
          padding-left: 4px;
          box-sizing: border-box;
          border: var(--mr-search-bar-border);
          border-radius: var(--mr-search-bar-border-radius) 0 0
            var(--mr-search-bar-border-radius);
        }
      </style>
      <form action\$="/p/[[projectName]]/issues/list" method="GET">
        <select name="can" on-change="_redirectOnSelect">
          <optgroup label="Search within">
            <option value="1">All issues</option>
            <option value="2">Open issues</option>
            <option value="3">Open and owned by me</option>
            <option value="4">Open and reported by me</option>
            <option value="5">Open and starred by me</option>
            <option value="8">Open with comment by me</option>
            <option value="6">New issues</option>
            <option value="7">Issues to verify</option>
          </optgroup>
          <optgroup label="Project queries">
            <option data-href\$="/p/[[projectName]]/adminViews">Manage project queries...</option>
          </optgroup>
          <optgroup label="My saved queries">
            <option data-href\$="/u/[[userDisplayName]]/queries">Manage my saved queries...</option>
          </optgroup>
        </select>
        <input
          id="searchq"
          type="text"
          name="q"
          placeholder\$="Search [[projectName]] issues..."
          value\$="[[initialValue]]"
          autocomplete="off"
        />
        <button type="submit">
          <i class="material-icons">search</i>
        </button>
        <mr-dropdown
          items="[[_searchMenuItems]]"
        ></mr-dropdown>
      </form>
    `;
  }

  static get is() {
    return 'mr-search-bar';
  }

  static get properties() {
    return {
      projectName: String,
      userDisplayName: String,
      initialValue: String,
      _searchMenuItems: {
        type: Array,
        computed: '_computeSearchMenuItems(projectName)',
      },
    };
  }

  _computeSearchMenuItems(projectName) {
    return [
      {
        text: 'Advanced search',
        url: `/p/${projectName}/issues/advsearch`,
      },
      {
        text: 'Search tips',
        url: `/p/${projectName}/issues/searchtips`,
      },
    ];
  }

  _redirectOnSelect(evt) {
    const target = evt.target;
    const option = target.options[target.selectedIndex];

    if (option.dataset.href) {
      window.location.href = option.dataset.href;
    }
  }
}

customElements.define(MrSearchBar.is, MrSearchBar);
