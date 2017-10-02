import datetime

from monorail_api import IssueTrackerAPI
from libs import time_util

issue_tracker_api = IssueTrackerAPI()


def BugAlreadyExistsForId(self, bug_id):
  """Returns True if the bug exists and is open on monorail."""
  if bug_id is None:
    return False

  issue = issue_tracker_api.getIssue(bug_id)
  if issue is None:
    return False

  # Issue is open or is less than 24 hours old.
  return (issue.open or
          time_util.GetUTCNow() - issue.updated < datetime.timedelta(days=1))


def BugAlreadyExistsForLabel(self, test_name):
  """Returns True if the bug with the given label exists on monorail."""
  assert test_name
  encoded_test_name = base64.b64encode(test_name)

  issues = issue_tracker_api.getIssues('chromium',
                                       'label:%s' % encoded_test_name)
  if issues is None:
    return False

  open_issues = [issue.open for issue in issues]
  if open_issues is not None and len(open_issues) > 0:
    return False

  most_recent_update = max([issue.updated for issue in issues])

  return time_util.GetUTCNow() - most_recent_update < datetime.timedelta(days=1)


def CreateBugForTest(test_name, subject, body, assignee, component):
  """Creates a bug with the given information
  Returns:
    (int) id of the bug that was filed.
  """
  assert test_name
  assert subject
  assert body
  encoded_test_name = base64.b64encode(test_name)

  issue = Issue()
  issue.summary = subject
  issue.description = body
  issue.project_id = 'chromium'
  issue.labels = [encoded_test_name, 'Test-Findit-Verified']
  if assignee is not None:
    issue.owner = assignee
  if component is not None:
    issue.components = [component]

  issue_tracker_api.create(issue)
  return issue.id
