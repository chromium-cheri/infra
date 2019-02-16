// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import '../mr-dropdown/mr-dropdown.js';
import '../mr-dropdown/mr-account-dropdown.js';

/**
 * `<mr-header>`
 *
 * The main entry point for a given launch issue.
 *
 */
export class MrHeader extends PolymerElement {
  static get template() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <style>
        :host {
          color: var(--chops-header-text-color);
          box-sizing: border-box;
          background: hsl(221, 67%, 92%);
          font-size: 12px;
          width: 100%;
          height: var(--monorail-header-height);
          display: flex;
          flex-direction: row;
          justify-content: flex-start;
          align-items: center;
          z-index: 800;
          background-color: var(--chops-primary-header-bg);
          border-bottom: var(--chops-normal-border);
          top: 0;
          position: sticky;
          padding: 0 16px;
        }
        a {
          color: var(--chops-link-color);
          text-decoration: none;
          display: flex;
          align-items: center;
          justify-content: center;
          height: 100%;
          padding: 0 8px;
        }
        a[hidden] {
          display: none;
        }
        button {
          border: 0;
          background: 0;
          cursor: pointer;
          display: flex;
          align-items: center;
          justify-content: center;
        }
        form {
          display: flex;
          height: 100%;
          align-items: center;
          justify-content: flex-start;
          flex-direction: row;
          flex-grow: 2;
        }
        mr-dropdown, a, form {
          /*A bit of padding to make the test feel a bit better aligned. */
          padding-top: 2px;
        }
        #searchq {
          width: 50%;
        }
        i.material-icons {
          color: var(--chops-primary-icon-color);
        }
        .hamburger-icon {
          cursor: pointer;
        }
        .main-link {
          padding: 0 8px;
          font-size: 16px;
          margin-right: 8px;
          color: var(--chops-text-color);
        }
        .right-aligned {
          margin-left: auto;
        }
      </style>
      <a href\$="/p/[[projectName]]/" class="main-link">Issues</a>
      <mr-dropdown
        text="Project: [[projectName]]"
        items="[[_projectDropdownItems]]"
        menu-alignment="left"
      ></mr-dropdown>
      <mr-dropdown
        items="[[_projectSettingsItems]]"
        menu-alignment="left"
      >
        <i class="material-icons">settings</i>
      </mr-dropdown>
      <form action\$="/p/[[projectName]]/issues/list" method="GET">
        <select name="can">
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
            <option>Manage project queries...</option>
          </optgroup>
          <optgroup label="My saved queries">
            <option>Manage my saved queries...</option>
          </optgroup>
        </select>
        <input id="searchq" type="text" name="q" value\$="" autocomplete="off" />
        <button type="submit">
          <i class="material-icons">search</i>
        </button>
        <a href\$="/p/[[projectName]]/issues/advsearch">
          Advanced Search
        </a>
        <a href\$="/p/[[projectName]]/issues/searchtips">
          <i class="material-icons">help_outline</i>
        </a>
      </form>

      <template is="dom-if" if="[[userDisplayName]]">
        <mr-account-dropdown
          class="right-aligned"
          user-display-name="[[userDisplayName]]"
          logout-url="[[logoutUrl]]"
          login-url="[[loginUrl]]"
        ></mr-account-dropdown>
      </template>
      <a
        class="right-aligned"
        href\$="[[loginUrl]]"
        hidden\$="[[userDisplayName]]"
      >Sign in</a>
    `;
  }

  static get is() {
    return 'mr-header';
  }

  static get properties() {
    return {
      // TODO(zhangtiff): Make this use permissions from API.
      canAdministerProject: {
        type: Boolean,
        value: true,
      },
      loginUrl: String,
      logoutUrl: String,
      projectName: String,
      userDisplayName: {
        type: String,
        observer: '_userChanged',
      },
      userProjects: Object,
      _projectSettingsItems: {
        type: Array,
        computed: '_computeProjectSettingsItems(projectName, canAdministerProject)',
      },
      _projectDropdownItems: {
        type: Array,
        computed: '_computeProjectDropdownItems(userProjects, loginUrl)',
      },
    };
  }

  _userChanged(displayName) {
    if (!displayName) return;
    // Only fetch projects for logged in users.
    // TODO(zhangtiff): Add this state to Redux. This is left out from
    //   Redux for now because this code is meant to run on non-SPA pages
    //   as well.
    const userProjectsPromise = window.prpcClient.call('monorail.Projects',
      'GetUserProjects', {});
    userProjectsPromise.then((userProjects) => {
      this.userProjects = userProjects;
    });
  }

  _computeProjectDropdownItems(userProjects, loginUrl) {
    if (!userProjects) {
      return [{text: 'Sign in to see your projects', url: loginUrl}];
    }
    let items = [];
    const starredProjects = userProjects.starredProjects || [];
    const projects = (userProjects.ownerOf || [])
      .concat(userProjects.memberOf || [])
      .concat(userProjects.contributorTo || []);

    if (projects.length) {
      projects.sort();
      items.push({text: 'My Projects', separator: true});

      projects.forEach((project) => {
        items.push({text: project, url: `/p/${project}/`});
      });
    }

    if (starredProjects.length) {
      starredProjects.sort();
      items.push({text: 'Starred Projects', separator: true});

      starredProjects.forEach((project) => {
        items.push({text: project, url: `/p/${project}/`});
      });
    }

    if (items.length) {
      items.push({separator: true});
    }

    items.push({text: 'All projects', url: '/hosting/'});
    return items;
  }

  _computeProjectSettingsItems(projectName, canAdministerProject) {
    let items = [
      {text: 'People', url: `/p/${projectName}/people/list`},
      {text: 'Development Process', url: `/p/${projectName}/adminIntro`},
      {text: 'History', url: `/p/${projectName}/updates/list`},
    ];

    if (canAdministerProject) {
      items.push({separator: true});
      items.push({text: 'Administer', url: `/p/${projectName}/admin`});
    }
    return items;
  }
}

customElements.define(MrHeader.is, MrHeader);
