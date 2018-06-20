'use strict';

/**
 * `<mr-approval-page>`
 *
 * The main entry point for a given launch issue.
 *
 */
class MrApprovalPage extends ReduxMixin(Polymer.Element) {
  static get is() {
    return 'mr-approval-page';
  }

  static get properties() {
    return {
      issueId: {
        type: Number,
        computed: '_computeIssueId(queryParams.id)',
        observer: '_issueIdChanged',
      },
      gates: Array,
      loginUrl: String,
      logoutUrl: String,
      queryParams: Object,
      user: String,
      _userMenuItems: {
        type: Array,
        computed: '_computeUserMenuItems(_user, loginUrl, logoutUrl)',
      },
    };
  }

  _issueIdChanged(id) {
    if (!id) return;
    this.dispatch({
      type: UPDATE_ISSUE_ID,
      issueId: id,
    });

    const message = {
      trace: {token: window.CS_env.token},
      issue_ref: {
        project_name: window.CS_env.projectName,
        local_id: id,
      },
    };
    window.prpcClient.call(
      'monorail.Issues', 'GetIssue', message
    ).then((resp) => {
      console.log(resp);
      this.dispatch({
        type: UPDATE_ISSUE_DATA,
        issue: resp.issue,
      });
    }, (error) => {
      console.error(error);
    });
  }

  _computeIssueId(id) {
    return id * 1;
  }

  _computeUserMenuItems(user, loginUrl, logoutUrl) {
    return [
      {text: 'Switch accounts', url: loginUrl},
      {separator: true},
      {text: 'Profile', url: `/u/${user}`},
      {text: 'Updates', url: `/u/${user}/updates`},
      {text: 'Settings', url: '/hosting/settings'},
      {text: 'Saved queries', url: `/u/${user}/queries`},
      {text: 'Hotlists', url: `/u/${user}/hotlists`},
      {separator: true},
      {text: 'Sign out', url: logoutUrl},
    ];
  }
}

customElements.define(MrApprovalPage.is, MrApprovalPage);
