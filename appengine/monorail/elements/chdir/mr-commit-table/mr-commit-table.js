'use strict';

/**
 * `<mr-commit-table>`
 *
 * Table that displays user's commit history.
 *
 */
class MrCommitTable extends Polymer.Element {
  static get is() {
    return 'mr-commit-table';
  }

  static get properties() {
    return {
      commits: {
        type: Array,
        statePath: 'commits',
      },
      commitsLoaded: {
        type: Boolean,
        statePath: 'commitsLoaded',
      },
      fetchingCommits: {
        type: Boolean,
        statePath: 'fetchingCommits',
      },
      user: {
        type: String,
        observer: '_getCommits'
      },
    };
  }

  static get observers() {
    return [];
  }

  _getCommits (user) {

    const message = {
      email: user,
      from_timestamp: 0,
      until_timestamp: 3,
    };

    const getCommits = window.prpcClient.call(
      'monorail.Users', 'GetUserCommits', message
    );

    getCommits.then((resp) => {
      this.commits = resp.userCommits;
      console.log(this.commits);
    }, (error) => {
    });
  }
}

customElements.define(MrCommitTable.is, MrCommitTable);
