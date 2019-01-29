/* Copyright 2019 The Chromium Authors. All Rights Reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */
 
import '../../node_modules/@polymer/polymer/polymer-legacy.js';
import { PolymerElement } from '../../node_modules/@polymer/polymer/polymer-element.js';
const $_documentContainer = document.createElement('template');

$_documentContainer.innerHTML = `<dom-module id="mr-bug-link">
  <template>
    <style>
      :host([is-closed]) a {
        text-decoration: line-through;
      }
    </style>
    <a id="bugLink" href\$="/p/[[issue.projectName]]/issues/detail?id=[[issue.localId]]" title\$="[[issue.summary]]">
      Issue <template is="dom-if" if="[[!_hideProjectName(projectName, issue.projectName)]]">[[issue.projectName]]:</template>[[issue.localId]]</a>
  </template>

<dom-module>
</dom-module></dom-module>`;

document.head.appendChild($_documentContainer.content);

/**
 * `<mr-bug-link>`
 *
 * Displays a link to a bug.
 *
 */
class MrBugLink extends PolymerElement {
  static get is() {
    return 'mr-bug-link';
  }

  static get properties() {
    return {
      issue: Object,
      isClosed: {
        type: Boolean,
        reflectToAttribute: true,
      },
      projectName: String,
    };
  }

  _hideProjectName(mainProjectName, localProjectName) {
    if (!mainProjectName || !localProjectName) return true;
    return mainProjectName.toLowerCase() === localProjectName.toLowerCase();
  }
}
customElements.define(MrBugLink.is, MrBugLink);
