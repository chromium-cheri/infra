'use strict';

import { PolymerElement, html } from '@polymer/polymer/polymer-element.js';
import '@polymer/polymer/lib/elements/dom-if.js';
import '@polymer/iron-ajax/iron-ajax.js'
import '@polymer/app-route/app-route.js'
import '@polymer/app-layout/app-layout.js'

import './tricium-header.js'
import './tricium-run.js'

class TriciumApp extends PolymerElement {

  static get properties () {
    return {
      route: Object,
      _mainPageActive: Boolean,
      _runPageActive: Boolean,
      _runPageData: Object,
    };
  }

  constructor() {
    super();
    // Extra set up here.
  }

  static get template() {
    return html`
      <header>
        <h1>Tricium</h1>
      </header>

      <app-location route="{{route}}"></app-location>

      <app-route
        route="{{route}}"
        pattern="/"
        active="{{_mainPageActive}}">
      </app-route>

      <app-route
        route="{{route}}"
        pattern="/run/:runID"
        data="{{_runPageData}}"
        active="{{_runPageActive}}">
      </app-route>

      <template is="dom-if" if="[[_mainPageIsActive]]">
        <img id="mascot" src="/static/images/tri.png">
      </template>
      <template is="dom-if" if="[[_runPageActive]]">
        <tricium-run run-id="[[_runPageData.runID]]"></tricium-run>
      </template>
    `;
  }
}

customElements.define('tricium-app', TriciumApp);
