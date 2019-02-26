// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';
import {ReduxMixin, actionCreator, actionType} from './redux/redux-mixin.js';
import AutoRefreshPrpcClient from '../prpc.js';
import './flt/mr-comments/mr-comments.js';

/**
 * `<ezt-comments>`
 *
 * Displays comments on the EZT page.
 *
 */
export class EztComments extends ReduxMixin(PolymerElement) {
  static get template() {
    return html`
      <style>
        .comments {
          margin: 1.3em 1em;
          max-width: 80em;
        }
      </style>
      <div class="comments">
        <mr-comments
          comments="[[_filterComments(comments)]]"
          comments-shown-count="100"
        ></mr-comments>
      </div>
    `;
  }

  static get is() {
    return 'ezt-comments';
  }

  static get properties() {
    return {
      comments: Array,
      issueId: Number,
      projectName: String,
    };
  }

  static get observers() {
    return [
      '_fetchComments(projectName, issueId)',
    ];
  }

  static mapStateToProps(state, element) {
    return {
      comments: state.comments,
    };
  }

  connectedCallback() {
    super.connectedCallback();
    this._onLocationChanged();
    window.onpopstate = this._onLocationChanged.bind(this);
  }

  _onLocationChanged() {
    const hash = window.location.hash.substr(1);
    if (hash) {
      this.dispatchAction({
        type: actionType.SET_FOCUS_ID,
        focusId: hash,
      });
    }
  }

  _filterComments(comments) {
    return (comments || []).filter((comment) => {
      return comment.sequenceNum > 0;
    });
  }

  _fetchComments(projectName, issueId) {
    if (!window.prpcClient) {
      // window.prpcClient is not defined yet, but we need it to fetch the
      // comment references for autocomplete.
      window.prpcClient = new AutoRefreshPrpcClient(
        window.CS_env.token, window.CS_env.tokenExpiresSec);
    }
    // mr-comment-content relies on projectName being set on the redux state.
    this.dispatchAction({
      type: actionType.UPDATE_ISSUE_REF,
      projectName,
      issueId,
    });
    // fetch the comments.
    actionCreator.fetchComments(this.dispatchAction.bind(this), {
      issueRef: {
        projectName,
        localId: issueId,
      },
    });
  }
}
customElements.define(EztComments.is, EztComments);
