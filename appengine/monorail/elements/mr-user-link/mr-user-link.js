/* Copyright 2019 The Chromium Authors. All Rights Reserved.
 *
 * Use of this source code is governed by a BSD-style
 * license that can be found in the LICENSE file or at
 * https://developers.google.com/open-source/licenses/bsd
 */
 
import '../../node_modules/@polymer/polymer/polymer-legacy.js';
import { PolymerElement } from '../../node_modules/@polymer/polymer/polymer-element.js';
const $_documentContainer = document.createElement('template');

$_documentContainer.innerHTML = `<dom-module id="mr-user-link">
  <template>
    <template is="dom-if" if="[[userId]]">
      <a id="userLink" href\$="/u/[[userId]]" title\$="[[displayName]]">
        [[displayName]]</a>
    </template>
    <span id="userText" hidden\$="[[userId]]">
      [[displayName]]</span>
  </template>

<dom-module>
</dom-module></dom-module>`;

document.head.appendChild($_documentContainer.content);

/**
 * `<mr-user-link>`
 *
 * Displays a link to a user profile.
 *
 */
class MrUserLink extends PolymerElement {
  static get is() {
    return 'mr-user-link';
  }

  static get properties() {
    return {
      displayName: String,
      userId: String,
    };
  }
}
customElements.define(MrUserLink.is, MrUserLink);
