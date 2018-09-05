# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs import dashboard_util
from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission
from handlers.flake.detection import flake_detection_utils
from model.flake.flake import Flake

_PAGE_SIZE = 100
_OCCURRENCE_SIZE = 4


class ListDetectedFlakes(BaseHandler):
  PERMISSION_LEVEL = Permission.ANYONE

  def HandleGet(self):

    flakes_data = []

    flake_query = Flake.query()
    flakes, prev_cursor, cursor = dashboard_util.GetPagedResults(
        flake_query,
        order_property=Flake.normalized_test_name,
        cursor=self.request.get('cursor'),
        direction=self.request.get('direction', 'next').strip(),
        page_size=_PAGE_SIZE)

    for flake in flakes:
      flake_dict = flake_detection_utils.GetFlakeInformation(
          flake, _OCCURRENCE_SIZE)
      if flake_dict:
        flake_dict['flake_urlsafe_key'] = flake.key.urlsafe()
        flakes_data.append(flake_dict)

    data = {
        'flakes_data': flakes_data,
        'prev_cursor': prev_cursor,
        'cursor': cursor
    }
    return {'template': 'flake/detection/list_flakes.html', 'data': data}
