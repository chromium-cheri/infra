# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue
from model.flake.detection.flake_occurrence import (
    CQFalseRejectionFlakeOccurrence)

_DEFAULT_DISPLAY_SIZE = 500
_PAGE_SIZE = 100
_OCCURRENCE_SIZE = 4


class ListDetectedFlakes(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):
    cursor = None
    more = True
    entity_count = 0

    flakes_data = []

    flake_query = Flake.query()
    while more and entity_count <= (_DEFAULT_DISPLAY_SIZE - _PAGE_SIZE):
      flakes, cursor, more = flake_query.fetch_page(
          _PAGE_SIZE, start_cursor=cursor)
      entity_count += len(flakes)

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

    data = {'flakes_data': flakes_data}
    return {'template': 'flake/detection/list_flakes.html', 'data': data}
