from monorail_api import IssueTrackerAPI

self.issue_tracker_api = IssueTrackerAPI()


def BugAlreadyExistsForId(self, bug_id):
  """Returns True if the bug exists and is open on monorail."""
  if not bug_id:
    return False


def BugAlreadyExistsForLabel(self, test_name):
  """Returns True if the bug with the given label exists on monorail."""
  assert test_name
  encoded_test_name = base64.b64encode(test_name)