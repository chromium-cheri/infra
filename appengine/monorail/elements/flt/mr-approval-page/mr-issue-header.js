'use strict';

/**
 * `<mr-issue-header>`
 *
 * The header for a given launch issue.
 *
 */
class MrIssueHeader extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-issue-header';
  }

  static get properties() {
    return {
      created: {
        type: Object,
        value: () => {
          return new Date();
        },
      },
      issueId: {
        type: Number,
        observer: '_issueIdChanged',
      },
      reporter: {
        type: String,
        value: 'reporter@chromium.org',
      },
      summary: {
        type: String,
        statePath: 'summary',
      },
      you: String,
      _flipperCount: {
        type: Number,
        value: 20,
      },
      _flipperIndex: {
        type: Number,
        computed: '_computeFlipperIndex(issueId, _flipperCount)',
      },
      _nextId: {
        type: Number,
        computed: '_computeNextId(issueId)',
      },
      _prevId: {
        type: Number,
        computed: '_computePrevId(issueId)',
      },
    };
  }

  _issueIdChanged(id) {
    this.dispatch({
      type: UPDATE_ID,
      id: id,
    });
  }

  _computeFlipperIndex(i, count) {
    return i % count + 1;
  }

  _computeNextId(id) {
    return id + 1;
  }

  _computePrevId(id) {
    return id - 1;
  }
}

customElements.define(MrIssueHeader.is, MrIssueHeader);
