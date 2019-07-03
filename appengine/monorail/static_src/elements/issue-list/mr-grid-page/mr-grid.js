// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html} from 'lit-element';
import {extractIssueHeadings} from './extract-grid-data.js';

const extractAnyHeadings = extractIssueHeadings.extractAnyHeadings;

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

  updated(changedProperties) {
    if (changedProperties.has('xAttr') || changedProperties.has('yAttr') ||
      changedProperties.has('issues')) {
      this.xHeadings = this.extractGridHeadings(this.xAttr);
      this.yHeadings = this.extractGridHeadings(this.yAttr);
    }
  }

  extractGridHeadings(attribute) {
    // TODO(juliacordero): write functions to extract from custom fields
    let headers = [];
    if (attribute) {
      headers = extractAnyHeadings(this.issues, attribute);
    } else {
      if (!headers.includes('All')) {
        headers.push('All');
      }
    }
    return headers;
  }
};
customElements.define('mr-grid', MrGrid);
