# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import base64
import datetime
import json
import urllib

from google.appengine.api import app_identity

from libs import time_util
from monorail_api import IssueTrackerAPI
from monorail_api import Issue


def BugAlreadyExistsForId(bug_id):
  """Returns True if the bug exists and is open on monorail."""
  if bug_id is None:
    return False

  is_staging = app_identity.get_application_id().endswith('-staging')
  issue = IssueTrackerAPI('chromium', use_staging=is_staging).getIssue(bug_id)
  if issue is None:
    return False

  # Issue is open or is less than 24 hours old.
  return (issue.open or
          time_util.GetUTCNow() - issue.updated < datetime.timedelta(days=1))


def BugAlreadyExistsForLabel(test_name):
  """Returns True if the bug with the given label exists on monorail."""
  assert test_name
  encoded_test_name = base64.b64encode(test_name)

  is_staging = app_identity.get_application_id().endswith('-staging')
  issues = IssueTrackerAPI(
      'chromium',
      use_staging=is_staging).getIssues('label:%s' % encoded_test_name)
  if issues is None:
    return False

  open_issues = [issue for issue in issues if issue.open]
  if open_issues is not None and len(open_issues) > 0:
    return True

  most_recent_update = max([issue.updated for issue in issues])

  return time_util.GetUTCNow() - most_recent_update < datetime.timedelta(days=1)


def CreateBugForTest(test_name, subject, body):
  """Creates a bug with the given information.

  Returns:
    (int) id of the bug that was filed.
  """
  assert test_name
  assert subject
  assert body
  encoded_test_name = base64.b64encode(test_name)

  issue = Issue({})
  issue.summary = subject
  issue.description = body
  issue.project_id = 'chromium'
  issue.labels = [encoded_test_name, 'Test-Findit-Verified', 'Chromium-Sheriff']

  is_staging = app_identity.get_application_id().endswith('-staging')
  IssueTrackerAPI('chromium', use_staging=is_staging).create(issue)
  return issue.id