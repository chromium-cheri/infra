// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';

export class MrU extends LitElement {
  constructor() {
    super();
    console.log('MrU constructed');
  }

  connectedCallBack() {
    super.connectedCallBack();
    console.log('MrU constructedCallback');
  }

  /** @override */
  render() {
    console.log('MrU rendering');
    return html`Hello world`;
  }
}

customElements.define('mr-u', MrU);