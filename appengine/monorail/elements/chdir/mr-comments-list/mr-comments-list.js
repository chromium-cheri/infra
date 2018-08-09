'use strict';
/**
 * `<mr-comments-list>`
 *
 * The list of comments for a Monorail Polymer profile.
 *
 */
class MrCommentList extends Polymer.Element {
  static get is() {
    return 'mr-comments-list';
  }

  static get properties() {
    return {
      user: {
        type: String,
      },
      viewedUserId: {
        type: Number,
      },
      token: String,
    }
  }

}
customElements.define(MrCommentList.is, MrCommentList)
