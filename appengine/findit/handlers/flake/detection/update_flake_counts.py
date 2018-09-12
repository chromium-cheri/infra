# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from handlers.flake.detection import constants
from libs import time_util
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)
from model.flake.flake import Flake


@ndb.transactional
def _UpdateFlakeObject(flake_key, false_rejection_count_last_week,
                       impacted_cl_count_last_week):
  flake = flake_key.get()
  flake.false_rejection_count_last_week = false_rejection_count_last_week
  flake.impacted_cl_count_last_week = impacted_cl_count_last_week
  flake.put()


def _UpdateFlakeCounts(flake, start_date):
  """Updates the weekly counts of the flake.

  Args:
    flake(Flake): Object to be updated.
    start_date(datetime): Earliest time to check.
  """
  occurrences = CQFalseRejectionFlakeOccurrence.query(
      ancestor=flake.key).filter(
          CQFalseRejectionFlakeOccurrence.time_happened > start_date).fetch()

  false_rejection_count_last_week = len(occurrences)

  gerrit_cl_ids = set([occurrence.gerrit_cl_id for occurrence in occurrences])
  impacted_cl_count_last_week = len(gerrit_cl_ids)

  _UpdateFlakeObject(
      flake.key,
      false_rejection_count_last_week=false_rejection_count_last_week,
      impacted_cl_count_last_week=impacted_cl_count_last_week)


def _PurgeFlakesCounts(start_date):
  """Resets counts for flakes have not happened since the start_date.

  Args:
    start_date(datetime): Earliest time to check.
  """
  flakes = Flake.query().filter(
      Flake.false_rejection_count_last_week > 0).fetch()

  for flake in flakes:
    if flake.last_occurred_time > start_date:
      continue

    _UpdateFlakeObject(
        flake.key,
        false_rejection_count_last_week=0,
        impacted_cl_count_last_week=0)


class UpdateFlakeCounts(BaseHandler):
  """Updates flakes periodically on statistical fields.

  Currently we only have weekly counts to update. Later we may also maintain
  daily or monthly counts.

  The cron job will:
  1. For flakes have happened in the past week, counts the number of occurrences
    and the number of distinct impacted CLs within past week.
  2. For flakes have counts but not happened in the past week, reset the counts.
    a. This is to simplify the logic for getting ranked flakes. If not purge the
      stale counts, we'll have to query all flakes happened in the past week and
      sort them by false_rejection_count_last_week in memory (in ndb only one
      inequality filter per query is supported.)
  """
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    start_date = time_util.GetDateDaysFromNow(days=constants.DAYS_IN_A_WEEK)
    # Purges counts of flakes have not happened after the start_date.
    _PurgeFlakesCounts(start_date)
    flakes = Flake.query().filter(Flake.last_occurred_time > start_date).fetch()
    for flake in flakes:
      _UpdateFlakeCounts(flake, start_date)
