// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import {connect} from 'pwa-helpers/connect-mixin.js';

import {store} from 'reducers/test.js';

/**
 * `<state-changed-repro>`
 *
 */
export class StateChangedRepro extends connect(store)(LitElement) {
  /** @override */
  render() {
    return html`
      Nothing to see here.
    `;
  }

  /** @override */
  static get properties() {
    return {
      boolean: {type: Boolean},
    };
  }

  /** @override */
  constructor() {
    super();

    this.boolean = false;
  }

  /** @override */
  stateChanged(state) {
    console.log('stateChanged');
    this.boolean = state.boolean;
  }

  /** @override */
  update(changedProperties) {
    console.log('update');
    super.update(changedProperties);
  }

  /** @override */
  updated(changedProperties) {
    console.log('updated');
    store.dispatch({type: 'MAKE_TRUE'});

    if (changedProperties.has('boolean')) {
      const oldBoolean = changedProperties.get('boolean');
      const newBoolean = this.boolean;

      if (!oldBoolean && newBoolean) {
        console.log(oldBoolean);
        console.log(newBoolean);
        console.log('This will happen twice');
      }
    }
  }
}

customElements.define('state-changed-repro', StateChangedRepro);
