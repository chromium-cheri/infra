// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {html, LitElement} from 'lit-element';

/**
 * `<mr-u>`
 *
 * The container component for all pages under the /u route
 */
export class MrU extends LitElement {
  /** @override */
  constructor() {
    super();
  }

  /** @override */
  connectedCallBack() {
    super.connectedCallBack();
  }

  /** @override */
  render() {
    return html`Hello world`;
  }
}

customElements.define('mr-u', MrU);
