// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';
import {ReduxMixin, actionType, actionCreator} from './redux/redux-mixin.js';
import AutoRefreshPrpcClient from '../prpc.js';
import './flt/mr-comments/mr-comments.js';
import './mr-comment-content/mr-description.js';
import './flt/mr-edit-description/mr-edit-description.js';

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
        mr-description {
          display: block;
          padding: 0 12px;
        }
        .comments {
          margin: 1.3em 1em;
          max-width: 80em;
        }
      </style>
      <mr-edit-description id="edit-description"></mr-edit-description>
      <mr-description
        description-list="[[_descriptionList]]"
      ></mr-description>
      <div class="comments">
        <mr-comments
          comments="[[_commentList]]"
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
      initialComments: Array,
      comments: Array,
      issueId: Number,
      projectName: String,
      _commentList: Array,
      _descriptionList: Array,
    };
  }

  static get observers() {
    return [
      '_initialize(projectName, issueId)',
      '_computeCommentsAndDescriptions(comments, initialComments, projectName)',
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

  openEditDescriptionDialog(e) {
    this.shadowRoot.querySelector('#edit-description').open(e);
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

  _computeCommentsAndDescriptions(comments, initialComments, projectName) {
    const commentList = [];
    const descriptionList = [];

    let allComments = comments;
    if (!comments || !comments.length) {
      allComments = initialComments;
    }

    allComments.forEach((comment) => {
      if (comment.sequenceNum) {
        commentList.push(comment);
      }
      if (comment.descriptionNum || !comment.sequenceNum) {
        descriptionList.push(comment);
      }
    });
    this._commentList = commentList;
    this._descriptionList = descriptionList;

    this.dispatchAction({
      type: actionType.FETCH_COMMENTS_SUCCESS,
      allComments,
    });
    actionCreator.fetchCommentReferences(
      this.dispatchAction.bind(this), allComments, projectName);
  }

  _initialize(projectName, issueId) {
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
  }
}
customElements.define(EztComments.is, EztComments);
