// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';
import {ReduxMixin, actionCreator, actionType} from '../redux/redux-mixin.js';
import AutoRefreshPrpcClient from '../../prpc.js';

/**
 * `<mr-comment-content>`
 *
 * Displays text for a comment.
 *
 */
export class EztDummyElement extends ReduxMixin(PolymerElement) {
  static get template() {
    return html``;
  }
  static get is() {
    return 'ezt-dummy-element';
  }
  static get properties() {
    return {
      comments: Array,
      projectName: String,
      _dummyProperty: {
        type: Boolean,
      },
    };
  }
  static get observers() {
    return [
      '_fetchCommentReferences(comments, projectName)',
    ];
  }
  static mapStateToProps(state, element) {
    return {
      commentReferences: state.commentReferences,
    };
  }
  _fetchCommentReferences(comments, projectName) {
    // window.prpcClient is not defined yet, but we need it to fetch the comment
    // references for autocomplete.
    window.prpcClient = new AutoRefreshPrpcClient(
      window.CS_env.token, window.CS_env.tokenExpiresSec);
    // mr-comment-content relies on projectName being set on the redux state.
    this.dispatchAction({
      type: actionType.UPDATE_ISSUE_REF,
      projectName,
    });
    // fetch the comment references.
    actionCreator.fetchCommentReferences(
      this.dispatchAction.bind(this), comments, projectName);
  }
}
customElements.define(EztDummyElement.is, EztDummyElement);
