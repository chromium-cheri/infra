// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import {standardTime, standardTimeShort} from './chops-timestamp-helpers';

/**
 * `<chops-timestamp>` displays a formatted time string in PDT and the relative time.
 *
 * This element shows a time in a human readable form.
 *
 * @customElement
 * @polymer
 * @demo /demo/chops-timestamp_demo.html
 */
export class ChopsTimestamp extends PolymerElement {
  static get template() {
    return html`
      [[_displayedTime]]
    `;
  }

  static get is() {
    return 'chops-timestamp';
  }

  static get properties() {
    return {
      /** The data for the time which can be in any format readable by
       *  Date.parse.
       */
      timestamp: String,
      /** When true, a shorter version of the date will be displayed. */
      short: {
        type: Boolean,
        value: false,
      },
      /** Show the full timestamp on hover. */
      title: {
        type: String,
        reflectToAttribute: true,
        computed: '_renderAbsoluteTime(locale, _date)',
      },
      /** The locale this timestamp should be displayed in. */
      locale: {
        type: String,
        value: 'en-US',
      },
      /** The moment object, which is stored in UTC, to be processed. */
      _date: {
        type: Object,
        computed: '_computeDate(timestamp)',
      },
      /** The displayed time. */
      _displayedTime: {
        type: String,
        computed: '_computeDisplayedTime(locale, _date, short)',
      },
    };
  }

  _computeDate(timestamp) {
    // Check if timestamp is unix time first.
    let unixTime = Number.parseInt(timestamp) * 1000;
    if (Number.isNaN(unixTime)) {
      // Date.parse returns the time in milliseconds.
      unixTime = Date.parse(timestamp);

      if (Number.isNaN(unixTime)) {
        // If Date.parse fails, we have an invalidly timestamp.
        throw 'Timestamp is in an invalid format!';
      }
    }
    return new Date(unixTime);
  }

  _computeDisplayedTime(locale, date, short) {
    if (!date) return;
    if (short) {
      return standardTimeShort(locale, date);
    }
    return standardTime(locale, date);
  }
}
customElements.define(ChopsTimestamp.is, ChopsTimestamp);
