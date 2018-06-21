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
      },
      issueLoaded: {
        type: Boolean,
        statePath: 'issueLoaded',
      },
      projectName: {
        type: String,
      },
      fetchingIssue: {
        type: Boolean,
        statePath: 'fetchingIssue',
      },
      fetchIssueError: {
        type: String,
        statePath: 'fetchIssueError',
      },
      gates: Array,
      loginUrl: String,
      logoutUrl: String,
      queryParams: Object,
      token: {
        type: String,
        statePath: 'token',
        observer: '_tokenChanged',
      },
      user: String,
      _userMenuItems: {
        type: Array,
        computed: '_computeUserMenuItems(_user, loginUrl, logoutUrl)',
      },
    };
  }

  static get observers() {
    return [
      '_issueIdChanged(issueId, projectName)',
    ];
  }

  _issueIdChanged(id, projectName) {
    if (!id || !projectName || projectName === '') return;

    this.dispatch({
      type: UPDATE_ISSUE_REF,
      issueId: id,
      project_name: projectName,
    });

    this.dispatch({type: FETCH_ISSUE_START});

    const message = {
      trace: {token: this.token},
      issue_ref: {
        project_name: projectName,
        local_id: id,
      },
    };
    window.prpcClient.call(
      'monorail.Issues', 'GetIssue', message
    ).then((resp) => {
      this.dispatch({
        type: FETCH_ISSUE_SUCCESS,
        issue: resp.issue,
      });
    }, (error) => {
      this.dispatch({
        type: FETCH_ISSUE_FAILURE,
        error,
      });
    });
  }

  _tokenChanged(token) {
    this.dispatch({
      type: UPDATE_TOKEN,
      token,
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
