'use strict';

/**
 * `<mr-compact-comments>` ....
 *
 * Display Monorail comments in a dense and compact way. Currently used by the
 * feature launch tracking page.
 *
 */
class MrCompactComments extends Polymer.Element {
  static get is() {
    return 'mr-compact-comments';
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

  _computeCommentLines(comment) {
    return comment.trim().split(/(\r?\n){2}/);
  }

  _computeHideToggle(hiddenCount) {
    return hiddenCount <= 0;
  }

  // Submitting omments.

  _commentTextFocused() {
    this.$.commentText.classList.add('focused');
  }

  _commentTextBlurred() {
    this.$.commentText.classList.remove('focused');
  }

  _submitComment() {
    this.push('comments', {
      user: 'you@test.com',
      content: this.$.commentText.value,
      date: new Date(),
    });

    this.$.commentText.value = '';
  }
}
customElements.define(MrCompactComments.is, MrCompactComments);
