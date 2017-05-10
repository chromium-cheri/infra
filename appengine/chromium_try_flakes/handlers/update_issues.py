import datetime
import webapp2

from model.flake import Issue
from common import data_interface, monorail_interface


DAYS_TO_REOPEN_ISSUE = 3


def _recreate_issue(issue):
  new_issue_id = monorail_interface.recreate_issue(
      issue.project, issue.issue_id, issue.flake_types)
  new_issue = Issue(project=issue.project, issue_id=new_issue_id,
                    flake_types=issue.flake_types)
  new_issue.put()
  issue.key.delete()


def _update_issue_with_id(issue, new_project, new_issue_id):
  new_issue = Issue(project=new_project, issue_id=new_issue_id)
  issues = Issue.query(project=new_issue.project,
                       issue_id=new_issue_id).fetch(1)

  if not issues:
    new_issue.flake_types = issue.flake_types
    new_issue.put()
  else:
    new_issue = issues[0]
    new_flake_types = set(new_issue.flake_types)
    for flake_type in issue.flake_types:
      if flake_type not in new_flake_types:
        new_issue.flake_types.append(flake_type)

  issue.key.delete()
  monorail_interface.post_notice(new_issue.project, new_issue.issue_id,
                                 new_issue.flake_types)


def update_issues_ids():
  for issue in Issue.query().fetch():
    monorail_issue = monorail_interface.follow_duplication_chain(issue.project,
                                                                 issue.issue_id)
    if monorail_issue is None:
      # If an issue duplication loop was detected, we re-create the issue.
      _recreate_issue(issue)
      return

    if not monorail_issue.open:
      # If the issue was closed, we do not update it. This allows changes made
      # to reduce flakiness to propagate and take effect. If we still detect
      # flakiness after DAYS_TO_REOPEN_ISSUE days, we will create a new issue.
      now = datetime.datetime.now()
      recent_cutoff = now - datetime.timedelta(days=DAYS_TO_REOPEN_ISSUE)
      if monorail_issue.closed < recent_cutoff:
        _recreate_issue(issue)
      return

    if (issue.issue_id != monorail_issue.id
        or issue.project != monorail_issue.project_id):
      # If after following the duplication chain, we arrive at a new issue we
      # should notify the users that this issue will now be used by Chromium Try
      # Flakes to post information about new flaky failures.
      _update_issue_with_id(issue, monorail_issue.project_id,
                                   monorail_issue.id)


class UpdateIssueIDs(webapp2.RequestHandler):
  def get(self):
    update_issues_ids()
