// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import {extract} from './extract-headings.js';

const headings = extract.Headings;

export class MrGrid extends LitElement {
  render() {
    return html`
      <p>xHeadings</p>
      ${this.xHeadings.map((heading) => html`
        <p>${heading}</p>`)}
      <p>yHeadings</p>
      ${this.yHeadings.map((heading) => html`
        <p>${heading}</p>`)}
    `;
  }

  static get properties() {
    return {
      xAttr: {type: String},
      yAttr: {type: String},
      xHeadings: {type: Array},
      yHeadings: {type: Array},
      issues: {type: Array},
      issuesToDisplay: {type: Map},
      cellMode: {type: String},
    };
  }

  constructor() {
    super();
    this.xHeadings = [];
    this.yHeadings = [];
  }

  extractGridHeadings(attribute, headers) {
    // TODO(juliacordero): write functions to extract from custom fields
    if (attribute) {
      const extracter = headings.get(attribute);
      headers = extracter(this.issues, headers);
    } else {
      headers.push('All');
    }
  }

  updated(changedProperties) {
    if (changedProperties.has('xAttr') ||
      changedProperties.has('yAttr')) {
      this.makeGridData();
    }
  }

  makeGridData() {
    this.extractGridHeadings(this.xAttr, this.xHeadings);
    this.extractGridHeadings(this.yAttr, this.yHeadings);
  }
};
customElements.define('mr-grid', MrGrid);
