# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
from collections import defaultdict
import datetime
import logging

from google.appengine.ext import ndb

from gae_libs import appengine_util
from libs import time_util
from model.flake.detection.flake import Flake
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)
from model.flake.detection.flake_issue import FlakeIssue

# Maximum number of Monorail issues allowed to be created or updated per day.
_CREATE_OR_UPDATE_ISSUES_PER_DAY_LIMIT = 10

# Minimum number of falsely rejected changes that are required in order to
# report the flake. Note that it has to be x different changes, different patch
# sets of the same change are only counted once, and the reason is to filter
# out flaky tests that are caused by a specific uncommitted change.
_MIN_REQUIRED_FALSELY_REJECTED_CHANGES = 3

# Length of window to tell if a flake is still active. The main use cause is to
# filter out flakes that were fixed and is no longer active anymore.
_ACTIVE_FLAKE_WINDOW_HOURS = 6


def _IssueWasCreatedOrUpdatedLastDay(flake_issue_key):
  """Returns True if the issue was created or updated within the past day.

  Args:
    flake_issue_key: Key of a FlakeIssue Model entity.
  """
  if not flake_issue_key:
    return False

  utc_one_day_ago = datetime.datetime.utcnow() - datetime.timedelta(days=1)
  return flake_issue_key.get().last_updated_time > utc_one_day_ago


def _FlakeHasEnoughOccurrences(flake_occurrences):
  """Returns True if a flake has enough occurrences to worth reporting.

  A flake has enough occurrences if:
    rule 1. The occurrences cover at least 3 different changes.
    rule 2. At least 1 occurrence is still active.

  Args:
    flake_occurrences: A list of occurrence that share the same parent flake,
                       and caller is responsible for making sure of it.
  """
  change_ids = [occurrence.gerrit_change_id for occurrence in flake_occurrences]
  unique_change_ids = set(change_ids)
  if len(unique_change_ids) < _MIN_REQUIRED_FALSELY_REJECTED_CHANGES:
    return False

  active_window_boundary = time_util.GetUTCNow() - datetime.timedelta(
      hours=_ACTIVE_FLAKE_WINDOW_HOURS)
  for occurrence in flake_occurrences:
    if occurrence.time_happened > active_window_boundary:
      return True

  return False


def _GetFlakesWithEnoughOccurrences():
  """Queries Datastore and returns flakes that has enough occurrences.

  The most intuitive algorithm is to fetch all flakes first, and then for each
  flake, fetch its recent and unreported flake occurrences, but it has
  performance implications when there are a lot of flakes (too many RPC calls)
  because a large number of calls are wasted on flakes that don't even have any
  recent and unreported flake occurrence.

  So, instead, this algorithm first fetches all recent and unreported flake
  occurrences, and then by looking up their parents to figure out the subset of
  flakes that need to be fetched.

  Returns:
    A list of tuples whose first element is a flake entity and second element is
    a list of corresponding recent and unreported occurrences.
  """
  utc_one_day_ago = datetime.datetime.utcnow() - datetime.timedelta(days=1)
  query = CQFalseRejectionFlakeOccurrence.query()
  query = query.filter(
      CQFalseRejectionFlakeOccurrence.time_happened > utc_one_day_ago)
  query = query.filter(
      CQFalseRejectionFlakeOccurrence.has_been_reported_to_monorail == False)
  flake_occurrences = query.fetch()

  logging.info(
      'There are %d recent and unreported cq false rejection occurrences.' %
      len(flake_occurrences))

  flake_key_to_occurrences = defaultdict(lambda: [])
  for occurrence in flake_occurrences:
    flake_key_to_occurrences[occurrence.key.parent()].append(occurrence)

  flake_keys = flake_key_to_occurrences.keys()
  flakes = ndb.get_multi(flake_keys)

  flakes_with_enough_occurrences = [
      flake for flake in flakes
      if _FlakeHasEnoughOccurrences(flake_key_to_occurrences[flake.key])
  ]

  # Cannot use a dictionary because Model is not immutable.
  flake_and_occurrences_tuples = []
  for flake in flakes_with_enough_occurrences:
    flake_and_occurrences_tuples.append((flake,
                                         flake_key_to_occurrences[flake.key]))

  return flake_and_occurrences_tuples


def GetFlakesNeedToReportToMonorail():
  """Creates or updates bugs for detected flakes.

  ONLY create or update a bug if:
    rule 1. Has NOT reached _CREATE_OR_UPDATE_ISSUES_PER_DAY_LIMIT.
    rule 2. The bug wasn't created or updated within the past day.

  Returns:
    A list of tuples whose first element is a flake entity and second element is
    a list of corresponding recent and unreported occurrences.
  """
  utc_one_day_ago = datetime.datetime.utcnow() - datetime.timedelta(days=1)
  num_updated_issues_last_day = FlakeIssue.query(
      FlakeIssue.last_updated_time > utc_one_day_ago).count()
  if num_updated_issues_last_day >= _CREATE_OR_UPDATE_ISSUES_PER_DAY_LIMIT:
    logging.info('Issues created or updated during the past 24 hours has '
                 'reached the limit.')

  flake_tuples = _GetFlakesWithEnoughOccurrences()

  # An issue can be updated at most once per day avoid noises.
  flake_tuples_to_report = [
      flake_tuple for flake_tuple in flake_tuples
      if not _IssueWasCreatedOrUpdatedLastDay(flake_tuple[0].flake_issue_key)
  ]

  flake_tuples_to_report = flake_tuples_to_report[:min(
      len(flake_tuples), _CREATE_OR_UPDATE_ISSUES_PER_DAY_LIMIT -
      num_updated_issues_last_day)]
  logging.info('There are %d flakes whose issues will be created or updated.' %
               len(flake_tuples_to_report))

  return flake_tuples_to_report
