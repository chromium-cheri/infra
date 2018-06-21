// Copyright 2018 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

'use strict';

import { LitElement, html } from '@polymer/lit-element/lit-element.js';
import { installRouter } from 'pwa-helpers/router.js';
import '@polymer/app-layout/app-header/app-header.js'
import '@polymer/app-layout/app-toolbar/app-toolbar.js'

import './tricium-feedback.js'
import './tricium-run.js'

class TriciumApp extends LitElement {

  constructor() {
    super();
    this.path = '/';
    installRouter((loc) => {
      this.path = loc.pathname;
    });
  }

  static get properties() {
    return {
      path: String,
      user: String,
    };
  }

  _render(props) {
    return html`
      <style>
        app-toolbar {
          background-color: hsl(221, 67%, 92%);
        }
        .link {
          font-size: 75%;
          margin-right: 10px;
        }
        .title {
          text-decoration: none;
          font-size: 115%;
        }
        [main-title] {
          pointer-events: auto;
          margin-right: 100px;
        }
      </style>
      <app-header reveals slot="header">
        <app-toolbar>
          <div main-title><a href="/" class="title">Tricium</a></div>
          <a href="/rpcexplorer/" class="link" target="_blank">RPC explorer</a>
        </app-toolbar>
      </app-header>
      ${this._renderBody(props.path)}
    `;
  }

  _renderBody(path) {
    if (path.startsWith('/run/')) {
      const runID = path.slice('/run/'.length);
      return html`<tricium-run run$="${runID}"></tricium-run>`;
    }
    if (path.startsWith('/feedback/')) {
      const category = path.slice('/feedback/'.length);
      return html`<tricium-feedback category$="${category}"></tricium-feedback>`;
    }
    return html`<img src="/static/images/tri.png">`;
  }

}

customElements.define('tricium-app', TriciumApp);
