'use strict';

/**
 * `<mr-comments>`
 *
 * Display Monorail comments in a dense and compact way. Currently used by the
 * feature launch tracking page.
 *
 */
class MrComments extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-comments';
  }

  static get properties() {
    return {
      commentsShownCount: {
        type: Number,
        value: 2,
      },
      comments: {
        type: Array,
        value: [],
      },
      headingLevel: {
        type: Number,
        value: 4,
      },
      issuePermissions: {
        type: Array,
        statePath: 'issuePermissions',
      },
      user: {
        type: String,
        statePath: 'user',
      },
      _commentsHidden: {
        type: Boolean,
        value: true,
      },
      _commentsHiddenCount: {
        type: Number,
        computed: '_computeCommentsHiddenCount(commentsShownCount, comments.length)',
      },
      _hideToggle: {
        type: Boolean,
        value: false,
        computed: '_computeHideToggle(_commentsHiddenCount)',
      },
    };
  }

  toggleComments() {
    this._commentsHidden = !this._commentsHidden;
  }

  _computeCommentHidden(commentsHidden, commentsHiddenCount, index) {
    return commentsHidden && index < commentsHiddenCount;
  }

  _computeCommentsHiddenCount(shownCount, numComments) {
    return Math.max(numComments - shownCount, 0);
  }

  _computeHideToggle(hiddenCount) {
    return hiddenCount <= 0;
  }

  _computeCommentToggleVerb(commentsHidden) {
    return commentsHidden ? 'Show' : 'Hide';
  }

  _offerDelete(issuePermissions, comment, user) {
    issuePermissions = issuePermissions || [];
    console.log(issuePermissions);
    console.log(comment);
    console.log(user);
    if (issuePermissions.includes('deleteany')) {
      return true;
    }
    if (issuePermissions.includes('deleteown')
        && comment.commenter.displayName === user.email) {
      return true;
    }
    return false;
  }

  _pluralize(count, baseWord, pluralWord) {
    pluralWord = pluralWord || `${baseWord}s`;
    return count == 1 ? baseWord : pluralWord;
  }

  _showDiff(comment) {
    return comment.descriptionNum || comment.amendments;
  }

  _deleteComment(comment) {
    window.prpcCall('monorail.Issues', 'DeleteIssueComment', {
        issueRef: {
            projectName: comment.projectName,
            localId: comment.localId,
        },
        sequenceNum: comment.sequenceNum,
        delete: true,
    });
  }
}
customElements.define(MrComments.is, MrComments);
