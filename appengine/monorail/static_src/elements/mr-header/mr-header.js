// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import '../mr-dropdown/mr-dropdown.js';
import '../mr-dropdown/mr-account-dropdown.js';
import './mr-search-bar.js';

/**
 * `<mr-header>`
 *
 * The header for Monorail.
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
        mr-dropdown, mr-search-bar, a {
          /* A bit of padding to make the test feel a bit better aligned. */
          padding-top: 2px;
        }
        mr-search-bar {
          flex-grow: 2;
          max-width: 1000px;
        }
        i.material-icons {
          color: var(--chops-primary-icon-color);
        }
        .main-link {
          padding: 0;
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
        text="[[projectName]]"
        items="[[_projectDropdownItems]]"
        menu-alignment="left"
      ></mr-dropdown>
      <mr-dropdown
        items="[[_projectSettingsItems]]"
        menu-alignment="left"
      >
        <i class="material-icons" title="Project settings">settings</i>
      </mr-dropdown>
      <mr-search-bar
        project-name="[[projectName]]"
        user-display-name="[[userDisplayName]]"
      ></mr-search-bar>
      <a href\$="/p/[[projectName]]/issues/searchtips">
        <i class="material-icons" title="Search tips">help_outline</i>
      </a>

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
