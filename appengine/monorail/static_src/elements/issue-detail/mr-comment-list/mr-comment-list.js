// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import {cache} from 'lit-html/directives/cache.js';
import {LitElement, html, css} from 'lit-element';

import '../../chops/chops-button/chops-button.js';
import './mr-comment.js';
import {connectStore} from 'elements/reducers/base.js';
import * as issue from 'elements/reducers/issue.js';
import * as ui from 'elements/reducers/ui.js';
import {SHARED_STYLES} from 'elements/shared/shared-styles.js';

const ADD_ISSUE_COMMENT_PERMISSION = 'addissuecomment';

/**
 * `<mr-comment-list>`
 *
 * Display a list of Monorail comments.
 *
 */
export class MrCommentList extends connectStore(LitElement) {
  constructor() {
    super();

    this.commentsShownCount = 2;
    this.comments = [];
    this.headingLevel = 4;
    this.quickMode = false;

    this.issuePermissions = [];
    this.focusId = null;

    this._hideComments = true;
  }

  static get properties() {
    return {
      commentsShownCount: {type: Number},
      comments: {type: Array},
      headingLevel: {type: Number},
      quickMode: {type: Boolean},

      issuePermissions: {type: Array},
      focusId: {type: String},

      _hideComments: {type: Boolean},
    };
  }

  stateChanged(state) {
    this.issuePermissions = issue.permissions(state);
    this.focusId = ui.focusId(state);
  }

  updated(changedProperties) {
    super.updated(changedProperties);

    console.log('updated', changedProperties, this._hideComments, this.focusId);
    if (!changedProperties.has('focusId')
        && !changedProperties.has('comments')) {
      return;
    }

    const hiddenCount =
      _hiddenCount(this.comments.length, this.commentsShownCount);
    const commentIndex = this.comments.findIndex((comment) =>
      'c' + comment.sequenceNum === this.focusId);

    if (commentIndex !== -1 && commentIndex < hiddenCount) {
      this._hideComments = false;
    }

    // We have to wait until the comments have been rendered to scroll the
    // focused comment into view. Otherwise it will be pushed back out of view
    // as comments are rendered.
    this.updateComplete.then(() => {
      const comment = this.shadowRoot.querySelector(`#${this.focusId}`);
      if (comment) {
        comment.scrollIntoView();
        // TODO(ehmaldonado): Get the height from the issue header and scroll
        // by that amount.
        window.scrollBy(0, -150);
      }
    });
  }

  static get styles() {
    return [SHARED_STYLES, css`
      button.toggle {
        background: none;
        color: var(--chops-link-color);
        border: 0;
        border-bottom: var(--chops-normal-border);
        border-top: var(--chops-normal-border);
        width: 100%;
        padding: 0.5em 8px;
        text-align: left;
        font-size: var(--chops-main-font-size);
      }
      button.toggle:hover {
        cursor: pointer;
        text-decoration: underline;
      }
      button.toggle[hidden] {
        display: none;
      }
      .edit-slot {
        margin-top: 3em;
      }
    `];
  }

  render() {
    const hiddenCount =
      _hiddenCount(this.comments.length, this.commentsShownCount);

    console.log('render', this._hideComments, this.focusId);

    return html`
      <button @click=${this._toggleHide}
          class="toggle"
          ?hidden=${hiddenCount <= 0}>
        ${this._hideComments ? 'Show' : 'Hide'}
        ${hiddenCount}
        older
        ${hiddenCount == 1 ? 'comment' : 'comments'}
      </button>
      ${cache(this._hideComments ? '' :
        html`${this.comments.slice(0, hiddenCount).map(
          this.renderComment.bind(this))}`)}
      ${this.comments.slice(hiddenCount).map(this.renderComment.bind(this))}
      <div class="edit-slot"
          ?hidden=${!_canAddComment(this.issuePermissions)}>
        <slot></slot>
      </div>
    `;
  }

  renderComment(comment) {
    return html`
      <mr-comment
          .comment=${comment}
          id=c${comment.sequenceNum}
          headingLevel=${this.headingLevel}
          ?highlighted=${'c' + comment.sequenceNum === this.focusId}
          ?quickMode=${this.quickMode}
      ></mr-comment>`;
  }

  _toggleHide() {
    this._hideComments = !this._hideComments;
  }
}

function _hiddenCount(commentCount, commentsShownCount) {
  return Math.max(commentCount - commentsShownCount, 0);
}

function _canAddComment(issuePermissions) {
  return (issuePermissions || []).includes(ADD_ISSUE_COMMENT_PERMISSION);
}

customElements.define('mr-comment-list', MrCommentList);
