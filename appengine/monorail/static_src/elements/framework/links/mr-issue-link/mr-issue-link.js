// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {LitElement, html, css} from 'lit-element';
import {ifDefined} from 'lit-html/directives/if-defined';
import {issueRefToString, issueRefToUrl} from 'shared/converters.js';
//import {fromShortlink} from 'shared/federated.js';
import '../../mr-dropdown/mr-dropdown.js';
import '../../../help/mr-cue/mr-cue.js';

/**
 * `<mr-issue-link>`
 *
 * Displays a link to an issue.
 *
 */
export class MrIssueLink extends LitElement {
  static get styles() {
    return css`
      a[is-closed] {
        text-decoration: line-through;
      }
      mr-cue {
        margin: 0;
        font-size: var(--chops-main-font-size);
      }
      mr-dropdown {
        width: var(--chops-main-font-size);
        --mr-dropdown-icon-font-size: var(--chops-main-font-size);
        --mr-dropdown-menu-min-width: 100px;
      }
    `;
  }

  render() {
    let fedRefInfo;
    if (this.issue && this.issue.extIdentifier) {
      fedRefInfo = html`
        <mr-dropdown icon="info_outline" menuAlignment="left">
          <mr-cue
            cuePrefName="federated_reference"
            nondismissible>
          </mr-cue>
        </mr-dropdown>
      `;
    }
    return html`
      <a
        id="bugLink"
        href=${issueRefToUrl(this.issue, this.queryParams)}
        title=${ifDefined(this.issue && this.issue.summary)}
        ?is-closed=${this.isClosed}
      >${this._linkText}</a>
      ${fedRefInfo}
    `;
  }

  static get properties() {
    return {
      // The issue being viewed. Falls back gracefully if this is only a ref.
      issue: {type: Object},
      text: {type: String},
      // The global current project name. NOT the issue's project name.
      projectName: {type: String},
      queryParams: {type: Object},
      short: {type: Boolean},
    };
  }

  constructor() {
    super();

    this.issue = {};
    this.queryParams = {};
    this.short = false;
  }

  /*
  connectedCallback() {
    super.connectedCallback();

    // TODO(CL): Make this less hacky
    this.federatedReferenceIsOpen = null;

    if (this.issue && this.issue.extIdentifier) {
      this.federatedReference = fromShortlink(this.issue.extIdentifier);
      // TODO(CL): There may be a better place for this?
      // TODO(CL): Unit test.
      // If this is a federated reference, load rich annotation data.
      this.federatedReference.isOpen().then((isOpen) => {
        console.log('wth', isOpen)
        this.federatedReferenceIsOpen = isOpen;
        this.requestUpdate();
      });
    } else {
      this.federatedReference = null;
    }
  }
  */

  click() {
    const link = this.shadowRoot.querySelector('a');
    if (!link) return;
    link.click();
  }

  get isClosed() {
    /*
    // TODO(CL): Reflect loaded fedref
    if (this.federatedReferenceIsOpen !== null) {
      return !this.federatedReferenceIsOpen;
    }
    */

    if (!this.issue || !this.issue.statusRef) return false;

    return this.issue.statusRef.meansOpen === false;
  }

  get _linkText() {
    const {projectName, issue, text, short, federatedReference} = this;
    if (text) return text;

    if (issue && federatedReference) {
      return issue.extIdentifier;
    }

    const prefix = short ? '' : 'Issue ';

    return prefix + issueRefToString(issue, projectName);
  }
}

customElements.define('mr-issue-link', MrIssueLink);
