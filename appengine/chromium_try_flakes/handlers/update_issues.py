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
  # We "update" the issue id by deleting the entity and creating another one
  # with the same info and another id.
  issues = Issue.query(project=new_project, issue_id=new_issue_id).fetch(1)

  if not issues:
    new_issue = Issue(project=new_project, issue_id=new_issue_id,
                      flake_types=issue.flake_types)
    new_issue.put()
  else:
    new_issue = issues[0]
    new_issue.flake_types = list(set(issue.flake_types + new_issue.flake_types))

  issue.key.delete()
  monorail_interface.post_notice(new_project, new_issue_id,
                                 new_issue.flake_types)


def update_issue_ids(issue_keys):
  for issue_key in issue_keys:
    issue = issue_key.get()
    monorail_issue = monorail_interface.follow_duplication_chain(
        issue.project, issue.issue_id)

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
    update_issue_ids(Issue.query().fetch(keys_only=True))
