# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs import dashboard_util
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)

_DEFAULT_PAGE_SIZE = 100
_OCCURRENCE_SIZE = 4


def _GetFlakeFilterQuery(flake_query, step_name=None, test_name=None):
  if step_name:
    flake_query = flake_query.filter(Flake.normalized_step_name == step_name)
  if test_name:
    flake_query = flake_query.filter(Flake.normalized_test_name == test_name)

  return flake_query


class ListDetectedFlakes(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):

    # Currently step_name and test_name are both normalized only.
    # TODO(crbug/881028): Search flakes by full step name or test name.
    step_name = self.request.get('step_name').strip()
    test_name = self.request.get('test_name').strip()

    flakes_data = []

    page_size = int(self.request.get(
        'n').strip()) if self.request.get('n') != '' else _DEFAULT_PAGE_SIZE

    flake_query = _GetFlakeFilterQuery(Flake.query(), step_name, test_name)
    flakes, prev_cursor, cursor = dashboard_util.GetPagedResults(
        flake_query,
        order_property=Flake.normalized_test_name,
        cursor=self.request.get('cursor'),
        direction=self.request.get('direction').strip(),
        page_size=page_size)

    for flake in flakes:
      flake_dict = flake.to_dict()

      occurrences_count = CQFalseRejectionFlakeOccurrence.query(
          ancestor=flake.key).order(
              -CQFalseRejectionFlakeOccurrence.time_happened).count()

      if occurrences_count == 0:
        continue

      flake_dict['false_rejection_count'] = occurrences_count

      if flake.flake_issue_key:
        flake_issue = flake.flake_issue_key.get()
        flake_dict['flake_issue'] = flake_issue.to_dict()
        flake_dict['flake_issue']['issue_link'] = FlakeIssue.GetLinkForIssue(
            flake_issue.monorail_project, flake_issue.issue_id)

      flake_dict['flake_urlsafe_key'] = flake.key.urlsafe()
      flakes_data.append(flake_dict)

    data = {
        'flakes_data': flakes_data,
        'prev_cursor': prev_cursor,
        'cursor': cursor,
        'step_name_filter': step_name,
        'test_name_filter': test_name,
    }
    return {'template': 'flake/detection/list_flakes.html', 'data': data}
