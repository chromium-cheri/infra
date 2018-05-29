# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.handlers.base_handler import BaseHandler
from gae_libs.handlers.base_handler import Permission

from services.flake_detection import detect_cq_false_rejection_flakes

class DetecCqFalseRejectiontFlakes(BaseHandler):
  PERMISSION_LEVEL = Permission.APP_SELF

  def HandleGet(self):  # pragma: no cover
    detect_cq_false_rejection_flakes.QueryAndStoreFlakes()

    # TODO(crbug.com/845969): Report and monitor errors of fetching data from
    # Bigquery and possibly set up alerts.
    return {'return_code': 200}