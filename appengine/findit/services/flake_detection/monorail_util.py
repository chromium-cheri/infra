# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import datetime

from libs import time_util
from model.flake.detection.flake import Flake
from model.flake.detection.flake_issue import FlakeIssue
"""TODO: doc string, mention that file bug includes both create and update."""

# TODO: Write tests for this monorail utility.

# TODO: write tests to verify.
# Miximum number of issues allowed to be updated per day.
_MAX_UPDATED_ISSUES_PER_DAY = 10

# TODO: write tests to verify.
# Minimum number of issues that are falsely rejected required in order to update
# a bug. The main use case is to filter out flaky tests that are only caused by
# an uncommmitted patch.
# For example, if different patch sets of one issue is falsely rejected x times,
# a bug won't be udpated, it has to be x different issues.
_MIN_REQUIRED_FALSELY_REJECTED_ISSUES = 3

# TODO: comments and tests.
_DAYS_TO_REOPEN_CLOSED_ISSUES = 2

# TODO: comments and tests.
_VALID_FLAKE_WINDOW_HOURS = 24

# TODO: comments and tests.
_ACTIVE_FLAKE_WINDOW_HOURS = 6


def _HasReachedMaxUpdatedIssuesLimit():
  """TODO: comments and tests."""
  utc_one_day_ago = datetime.datetime.utcnow() - datetime.timedelta(days=1)
  num_updated_issues_last_day = FlakeIssue.query(
      FlakeIssue.last_updated_time > utc_one_day_ago).count()
  return num_updated_issues_last_day >= _MAX_UPDATED_ISSUES_PER_DAY


def _FlakeIssueCanBeUpdated(flake_issue_key):
  """TODO: comments and tests."""
  if not flake_issue_key:
    # TODO: add comments.
    return True

  utc_one_day_ago = datetime.datetime.utcnow() - datetime.timedelta(days=1)
  return flake_issue_key.get().last_updated_time > utc_one_day_ago


def _FlakeHasEnoughOccurrences(flake):
  """TODO: comments and tests."""
  utc_one_day_ago = time_util.GetUTCNow() - datetime.timedelta(days=1)
  #unreported_flake_occurrences = FlakeOccurrence.query(
  #  FlakeOccurrence.)


def UpdateBugsForCQFalseRejectionFlakesIfNecessary():
  """TODO: Write comments and tests.

  r1. At most 10 issue updates per day.
  r2. An issue is updated at most once a day.
  r3. At least 3 flake occurrences in order to update a flake.
  r4. At least 1 flake within the past 6 hours.
  """
  if HasReachedMaxUpdatedIssuesLimit():
    logging.info('Monorail issue update per-day limit has reached.')
    return

  flakes = Flake.query().fetch()
  flakes_can_be_updated = [
      flake for flake in flakes if FlakeIssueCanBeUpdated(flake.flake_issue)
  ]
