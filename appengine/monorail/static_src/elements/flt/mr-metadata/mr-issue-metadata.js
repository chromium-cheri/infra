// Copyright 2019 The Chromium Authors. All rights reserved.
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

import '@polymer/polymer/polymer-legacy.js';
import {PolymerElement, html} from '@polymer/polymer';

import '../../chops/chops-dialog/chops-dialog.js';
import '../../chops/chops-timestamp/chops-timestamp.js';
import {selectors} from '../../redux/selectors.js';
import * as project from '../../redux/project.js';
import {ReduxMixin, actionType, actionCreator} from
  '../../redux/redux-mixin.js';
import * as user from '../../redux/user.js';
import '../../links/mr-user-link/mr-user-link.js';
import '../../links/mr-hotlist-link/mr-hotlist-link.js';
import '../../shared/mr-shared-styles.js';
import './mr-metadata.js';
import './mr-blocker-table.js';
import './mr-update-issue-hotlists.js';

/**
 * `<mr-issue-metadata>`
 *
 * The metadata view for a single issue. Contains information such as the owner.
 *
 */
export class MrIssueMetadata extends ReduxMixin(PolymerElement) {
  static get template() {
    return html`
      <link href="https://fonts.googleapis.com/icon?family=Material+Icons" rel="stylesheet">
      <style include="mr-shared-styles">
        :host {
          box-sizing: border-box;
          padding: 0.25em 8px;
          max-width: 100%;
          display: block;
        }
        h3 {
          display: block;
          font-size: 12px;
          margin: 0;
          line-height: 160%;
          width: 40%;
          height: 100%;
          overflow: ellipsis;
          flex-grow: 0;
          flex-shrink: 0;
        }
        a.label {
          color: hsl(120, 100%, 25%);
          text-decoration: none;
        }
        a.label[data-derived] {
          font-style: italic;
        }
        button.linkify {
          display: flex;
          align-items: center;
          text-decoration: none;
          padding: 0.25em 0;
        }
        button.linkify i.material-icons {
          margin-right: 4px;
          font-size: 20px;
        }
        .bottom-section-cell, .labels-container {
          padding: 0.5em 4px;
          width: 100%;
          box-sizing: border-box;
        }
        .bottom-section-cell {
          display: flex;
          flex-direction: row;
          flex-wrap: nowrap;
          align-items: flex-start;
        }
        .star-line {
          width: 100%;
          text-align: center;
          display: flex;
          align-items: center;
          justify-content: center;
        }
        /* Wrap the star icon around a button for accessibility. */
        .star-line button {
          background: none;
          border: none;
          cursor: pointer;
          padding: 0;
          margin: 0;
          margin-right: 4px;
        }
        .star-line button[disabled] {
          opacity: 0.5;
          cursor: default;
        }
        .star-line i.material-icons {
          color: hsl(120, 5%, 66%);
        }
        .star-line i.material-icons.starred {
          color: cornflowerblue;
        }
      </style>
      <div class="star-line">
        <button on-click="toggleStar" disabled\$="[[!_canStar]]">
          <template is="dom-if" if="[[isStarred]]">
            <i class="material-icons starred" title="You've starred this issue">star</i>
          </template>
          <template is="dom-if" if="[[!isStarred]]">
            <i class="material-icons" title="Click to star this issue">star_border</i>
          </template>
        </button>
        Starred by [[_renderCount(issue.starCount)]] user[[_renderPluralS(issue.starCount)]]
      </div>
      <mr-metadata
        aria-label="Issue Metadata"
        owner="[[issue.ownerRef]]"
        cc="[[issue.ccRefs]]"
        issue-status="[[issue.statusRef]]"
        components="[[_components]]"
        field-defs="[[_fieldDefs]]"
        merged-into="[[_getIssueForRef(blockerReferences, issue.mergedIntoIssueRef)]]"
        modified-timestamp="[[issue.modifiedTimestamp]]"
      ></mr-metadata>

      <div class="labels-container">
        <template is="dom-repeat" items="[[issue.labelRefs]]" as="label">
          <a href\$="/p/[[projectName]]/issues/list?q=label:[[label.label]]" class="label" data-derived\$="[[label.isDerived]]">[[label.label]]</a>
          <br>
        </template>
      </div>

      <template is="dom-if" if="[[sortedBlockedOn.length]]">
        <div class="bottom-section-cell">
          <h3>BlockedOn:</h3>
            <div class="bottom-section-content">
            <template is="dom-repeat" items="[[sortedBlockedOn]]">
              <mr-issue-link
                project-name="[[projectName]]"
                issue="[[_getIssueForRef(blockerReferences, item)]]"
                is-closed$="[[_getIsClosedForRef(blockerReferences, item)]]"
              >
              </mr-issue-link>
              <br />
            </template>
            <button
              class="linkify"
              on-click="openViewBlockedOn"
            >
              <i class="material-icons">list</i>
              View details
            </button>
          </div>
        </div>
        <chops-dialog id="viewBlockedOnDialog">
          <mr-blocker-table
            id="viewBlockedOnTable"
            columns="[[blockedOnTableColumns]]"
            rows="[[blockedOnTableRows]]"
            on-reorder="reorderBlockedOn"
            rerank-enabled="[[blockedOnIssuesRerankEnabled]]"
          >
          </mr-blocker-table>
        </chops-dialog>
      </template>

      <template is="dom-if" if="[[blocking]]">
        <div class="bottom-section-cell">
          <h3>Blocking:</h3>
          <div class="bottom-section-content">
            <template is="dom-repeat" items="[[blocking]]">
              <mr-issue-link
                project-name="[[projectName]]"
                issue="[[_getIssueForRef(blockerReferences, item)]]"
                is-closed$="[[_getIsClosedForRef(blockerReferences, item)]]"
              >
              </mr-issue-link>
              <br />
            </template>
          </div>
        </div>
      </template>

      <template is="dom-if" if="[[user]]">
        <div class="bottom-section-cell">
          <h3>Your Hotlists:</h3>
          <div class="bottom-section-content">
            <template is="dom-if" if="[[hotlistsByRole.user.length]]">
              <template
                is="dom-repeat"
                items="[[hotlistsByRole.user]]"
                as="hotlist"
              >
                <mr-hotlist-link hotlist="[[hotlist]]"></mr-hotlist-link>
                <br />
              </template>
            </template>
            <button
              class="linkify"
              on-click="openUpdateHotlists"
            >
              <i class="material-icons">create</i> Update your hotlists
            </button>
          </div>
        </div>
      </template>
      <chops-dialog id="updateHotlistsDialog">
        <mr-update-issue-hotlists
          id="updateHotlistsForm"
          on-discard="closeUpdateHotlists"
          on-save="saveUpdateHotlists"
        >
        </mr-update-issue-hotlists>
      </chops-dialog>

      <template is="dom-if" if="[[hotlistsByRole.participants.length]]">
        <div class="bottom-section-cell">
          <h3>Participant's Hotlists:</h3>
          <div class="bottom-section-content">
            <template
              is="dom-repeat"
              items="[[hotlistsByRole.participants]]"
              as="hotlist"
            >
              <mr-hotlist-link hotlist="[[hotlist]]"></mr-hotlist-link>
              <br />
            </template>
          </div>
        </div>
      </template>

      <template is="dom-if" if="[[hotlistsByRole.others.length]]">
        <div class="bottom-section-cell">
          <h3>Other Hotlists:</h3>
          <div class="bottom-section-content">
            <template
              is="dom-repeat"
              items="[[hotlistsByRole.others]]"
              as="hotlist"
            >
              <mr-hotlist-link hotlist="[[hotlist]]"></mr-hotlist-link>
              <br />
            </template>
          </div>
        </div>
      </template>
    `;
  }

  static get is() {
    return 'mr-issue-metadata';
  }

  static get properties() {
    return {
      issue: Object,
      issueId: Number,
      projectName: String,
      projectConfig: String,
      isStarred: {
        type: Boolean,
        value: false,
      },
      fetchingIsStarred: Boolean,
      starringIssue: Boolean,
      issueHotlists: Array,
      blockerReferences: Object,
      hotlistsByRole: {
        type: Object,
        computed: '_splitIssueHotlistsByRole(issueHotlists, user, owner, cc)',
      },
      sortedBlockedOn: {
        type: Array,
        computed: '_sortBlockedOn(blockerReferences, blockedOn)',
      },
      blockedOnTableColumns: {
        type: Array,
        value: ['Issue', 'Summary'],
      },
      blockedOnTableRows: {
        type: Array,
        computed: '_blockedOnTableRows(blockerReferences, sortedBlockedOn)',
      },
      blockedOnIssuesRerankEnabled: {
        type: Boolean,
        computed: '_canRerankBlockedOnIssues(issuePermissions)',
      },
      issuePermissions: Object,
      _components: Array,
      _fieldDefs: Array,
      _canStar: {
        type: Boolean,
        computed: '_computeCanStar(fetchingIsStarred, starringIssue)',
      },
      _type: String,
    };
  }

  static mapStateToProps(state, element) {
    return {
      issue: state.issue,
      issueId: state.issueId,
      user: user.user(state),
      projectName: state.projectName,
      projectConfig: project.project(state).config,
      isStarred: state.isStarred,
      fetchingIsStarred: state.requests.fetchIsStarred.requesting,
      starringIssue: state.requests.starIssue.requesting,
      issuePermissions: state.issuePermissions,
      blocking: state.issue.blockingIssueRefs,
      blockedOn: state.issue.blockedOnIssueRefs,
      blockerReferences: state.blockerReferences,
      issueHotlists: state.issueHotlists,
      _components: selectors.componentsForIssue(state),
      _fieldDefs: selectors.fieldDefsForIssue(state),
      _type: selectors.issueType(state),
    };
  }

  toggleStar() {
    if (!this._canStar) return;

    const newIsStarred = !this.isStarred;
    const issueRef = {
      projectName: this.projectName,
      localId: this.issueId,
    };

    this.dispatchAction(actionCreator.starIssue(issueRef, newIsStarred));
  }

  openUpdateHotlists() {
    this.$.updateHotlistsForm.reset();
    this.$.updateHotlistsDialog.open();
  }

  closeUpdateHotlists() {
    this.$.updateHotlistsDialog.close();
  }

  saveUpdateHotlists() {
    const changes = this.$.updateHotlistsForm.changes;
    const issueRef = {
      projectName: this.projectName,
      localId: this.issueId,
    };

    const promises = [];
    if (changes.added.length) {
      promises.push(window.prpcClient.call(
        'monorail.Features', 'AddIssuesToHotlists', {
          hotlistRefs: changes.added,
          issueRefs: [issueRef],
        }
      ));
    }
    if (changes.removed.length) {
      promises.push(window.prpcClient.call(
        'monorail.Features', 'RemoveIssuesFromHotlists', {
          hotlistRefs: changes.removed,
          issueRefs: [issueRef],
        }
      ));
    }
    if (changes.created) {
      promises.push(window.prpcClient.call(
        'monorail.Features', 'CreateHotlist', {
          name: changes.created.name,
          summary: changes.created.summary,
          issueRefs: [issueRef],
        }
      ));
    }

    Promise.all(promises).then((results) => {
      this.dispatchAction(actionCreator.fetchIssueHotlists(issueRef));
      this.dispatchAction(user.fetchHotlists(this.user.email));
      this.$.updateHotlistsDialog.close();
    }, (error) => {
      this.$.updateHotlistsForm.error = error.description;
    });
  }

  openViewBlockedOn(e) {
    this.shadowRoot.querySelector('#viewBlockedOnTable').reset();
    this.shadowRoot.querySelector('#viewBlockedOnDialog').open();
  }

  reorderBlockedOn(e) {
    const src = e.detail.src.cells[0].issue;
    const target = e.detail.target.cells[0].issue;

    const reorderRequest = window.prpcClient.call(
      'monorail.Issues', 'RerankBlockedOnIssues', {
        issueRef: {
          projectName: this.projectName,
          localId: this.issueId,
        },
        movedRef: {
          projectName: src.projectName,
          localId: src.localId,
        },
        targetRef: {
          projectName: target.projectName,
          localId: target.localId,
        },
        splitAbove: e.detail.above,
      });

    reorderRequest.then((response) => {
      this.dispatchAction(actionCreator.fetchIssue({
        issueRef: {
          projectName: this.projectName,
          localId: this.issueId,
        },
      }));
    }, (error) => {
      this.$.viewBlockedOnTable.reset();
      this.$.viewBlockedOnTable.error = error.description;
    });
  }

  _blockedOnTableRows(blockerReferences, blockedOn) {
    return (blockedOn || []).map((blockerRef) => {
      const issue = this._getIssueForRef(blockerReferences, blockerRef);
      const isClosed = this._getIsClosedForRef(blockerReferences, blockerRef);
      const row = {
        draggable: !isClosed,
        cells: [
          {
            type: 'issue',
            projectName: this.projectName,
            issue: this._getIssueForRef(blockerReferences, blockerRef),
            isClosed: Boolean(isClosed),
          },
          {
            type: 'text',
            content: issue.summary,
          },
        ],
      };
      return row;
    });
  }

  _sortBlockedOn(blockerReferences, blockedOn) {
    const open = [];
    const closed = [];
    (blockedOn || []).forEach((ref) => {
      if (this._getIsClosedForRef(blockerReferences, ref)) {
        closed.push(ref);
      } else {
        open.push(ref);
      }
    });
    return open.concat(closed);
  }

  _canRerankBlockedOnIssues(issuePermissions) {
    return (issuePermissions || []).includes('editissue');
  }

  _computeCanStar(fetching, starring) {
    return !(fetching || starring);
  }

  _userIsParticipant(user, owner, cc) {
    if (owner && owner.userId === user.userId) {
      return true;
    }
    return cc && cc.some((ccUser) => ccUser && ccUser.UserId === user.userId);
  }

  _splitIssueHotlistsByRole(issueHotlists, user, owner, cc) {
    const hotlists = {
      user: [],
      participants: [],
      others: [],
    };
    (issueHotlists || []).forEach((hotlist) => {
      if (user && hotlist.ownerRef.userId === user.userId) {
        hotlists.user.push(hotlist);
      } else if (this._userIsParticipant(hotlist.ownerRef, owner, cc)) {
        hotlists.participants.push(hotlist);
      } else {
        hotlists.others.push(hotlist);
      }
    });
    return hotlists;
  }

  _getIssueForRef(blockerReferences, issueRef) {
    const key = this._makeIssueStrKey(issueRef);
    if (!blockerReferences || !blockerReferences.has(key)) return issueRef;
    return blockerReferences.get(key).issue;
  }

  _getIsClosedForRef(blockerReferences, issueRef) {
    const key = this._makeIssueStrKey(issueRef);
    if (!blockerReferences || !blockerReferences.has(key)) return false;
    return blockerReferences.get(key).isClosed;
  }

  _makeIssueStrKey(issueRef) {
    if (!issueRef) return '';
    return `${issueRef.projectName}:${issueRef.localId}`;
  }

  // TODO(zhangtiff): Remove when upgrading to lit-element.
  _renderPluralS(count) {
    return count == 1 ? '' : 's';
  }

  // TODO(zhangtiff): Remove when upgrading to lit-element.
  _renderCount(count) {
    return count ? count : 0;
  }
}

customElements.define(MrIssueMetadata.is, MrIssueMetadata);
