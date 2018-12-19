'use strict';

class MrUpdateIssueHotlists extends ReduxMixin(Polymer.Element) {
  static get is() {
    console.log('mr-update-issue-hotlists');
    return 'mr-update-issue-hotlists';
  }

  static get properties() {
    return {
      issueHotlists: {
        type: Array,
        statePath: 'issueHotlists',
      },
    };
  }
}

customElements.define(MrUpdateIssueHotlists.is, MrUpdateIssueHotlists);
