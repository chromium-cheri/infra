// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {ChopsAutocomplete} from
  'elements/chops/chops-autocomplete/chops-autocomplete';
import {connectStore} from 'elements/reducers/base.js';
import * as user from 'elements/reducers/user.js';

/**
 * `<mr-autocomplete>` displays a single chip.
 *
 */
export class MrAutocomplete extends connectStore(ChopsAutocomplete) {
  static get properties() {
    return {
      ...ChopsAutocomplete.properties,
      /**
       * String for the type of autocomplete.
       * Valid values: 'project'
       */
      type: {type: String},
      /**
       * Object where the keys are 'type' values and each value is an object
       * with the format {strings, docDict, replacer}.
       */
      stores: {type: Object},
    };
  }

  constructor() {
    super();
    this.type = '';
    this.stores = {};
  }

  stateChanged(state) {
    const userProjects = user.user(state).projects;
    const {ownerOf = [], memberOf = [], contributorTo = []} = userProjects;

    const strings = [...ownerOf, ...memberOf, ...contributorTo];
    this.stores = {
      'project': {strings},
    };
  }

  update(changedProperties) {
    if (changedProperties.has('type') || changedProperties.has('stores')) {
      if (this.type in this.stores) {
        const props = this.stores[this.type];

        this.strings = props.strings || [];
        this.docDict = props.docDict || {};
        this.replacer = props.replacer;
      } else {
        // Clear autocomplete if there's no data for it.
        this.strings = [];
        this.docDict = {};
        this.replacer = null;
      }
    }

    super.update(changedProperties);
  }
}
customElements.define('mr-autocomplete', MrAutocomplete);
