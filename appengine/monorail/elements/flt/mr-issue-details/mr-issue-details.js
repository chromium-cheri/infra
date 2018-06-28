'use strict';

/**
 * `<mr-issue-details>`
 *
 * This is the main details section for a given issue.
 *
 */
class MrIssueDetails extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-issue-details';
  }

  // TODO(zhangtiff): Replace this with real data.
  static get properties() {
    return {
      comments: {
        type: Array,
        statePath: 'comments',
      },
      _description: {
        type: String,
        computed: '_computeDescription(comments)',
      },
      _comments: {
        type: Array,
        computed: '_filterComments(comments)',
      },
    };
  }

  _filterComments(comments) {
    return comments.filter((c) => (!c.approvalRef && c.sequenceNum));
  }

  _computeDescription(comments) {
    let description = {};
    for (let i = 0; i < comments.length; i++) {
      if (!comments[i].approvalRef && comments[i].descriptionNum) {
        description = comments[i];
      }
    }
    return description;
  }
}
customElements.define(MrIssueDetails.is, MrIssueDetails);
