# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import timedelta

from google.appengine.ext import ndb

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from libs import time_util
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)
from model.flake.flake import Flake

_DAYS_IN_A_WEEK = 7


def _GetFlakesHappenedAfter(start_date):
  """Fetches flakes have happened after start_date.

  Args:
    start_date(datetime): Earliest time to check.

  Returns:
    A list of Flake objects that have happened after start_date.
  """
  return Flake.query().filter(Flake.last_occurred_time > start_date).fetch()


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


class UpdateFlakeCounts(BaseHandler):
  """Updates flakes periodically on statistical fields.

  Currently we only have weekly counts to update. Later we may also maintain
  daily or monthly counts.
  """
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):
    start_date = time_util.GetUTCNow() - timedelta(days=_DAYS_IN_A_WEEK)
    flakes = _GetFlakesHappenedAfter(start_date)
    for flake in flakes:
      _UpdateFlakeCounts(flake, start_date)
