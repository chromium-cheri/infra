import datetime
import base64
import json
import urllib

from monorail_api import IssueTrackerAPI
from monorail_api import Issue
from libs import time_util

COMPONENT_MAP_URL = (
    'https://storage.googleapis.com/chromium-owners/component_map.json')


def BugAlreadyExistsForId(bug_id):
  """Returns True if the bug exists and is open on monorail."""
  if bug_id is None:
    return False

  issue = IssueTrackerAPI('chromium').getIssue(bug_id)
  if issue is None:
    return False
  if issue.updated:
    print time_util.GetUTCNow() - issue.updated
  # Issue is open or is less than 24 hours old.
  return (issue.open or
          time_util.GetUTCNow() - issue.updated < datetime.timedelta(days=1))


def BugAlreadyExistsForLabel(test_name):
  """Returns True if the bug with the given label exists on monorail."""
  assert test_name
  encoded_test_name = base64.b64encode(test_name)

  issues = IssueTrackerAPI('chromium').getIssues('label:%s' % encoded_test_name)
  if issues is None:
    return False

  open_issues = [issue for issue in issues if issue.open]
  if open_issues is not None and len(open_issues) > 0:
    return True

  most_recent_update = max([issue.updated for issue in issues])

  return time_util.GetUTCNow() - most_recent_update < datetime.timedelta(days=1)


def CreateBugForTest(test_name, subject, body, assignee, component):
  """Creates a bug with the given information.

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

  IssueTrackerAPI('chromium').create(issue)
  return issue.id


def GetPathToComponentMap():
  reponse = urllib.urlopen(COMPONENT_MAP_URL)
  data = json.loads(response.read())
  return data['dir-to-component']


def FindComponentForCulprit(culprit):

  pass


def FindAsigneeForCulprit(culprit):
  pass
