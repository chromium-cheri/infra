# Copyright 2021 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import time

from model.code_coverage import CoverageReportModifier
from services.code_coverage import gerrit_filter_coverage



# class ExportCoverageMetrics(BaseHandler):
#   PERMISSION_LEVEL = Permission.APP_SELF

def HandleGet(self):
  start_time = time.time()
  modifier_id = int(self.request.get('modifier_id'))
  gerrit_filter_coverage.ExportCoverage(modifier_id, int(start_time))
  minutes = (time.time() - start_time) / 60
  modifier = CoverageReportModifier.Get(modifier_id)
  logging.info(
      'Generating coverage for hashtag:%s author:%s took %.0f minutes',
      modifier.gerrit_hashtag, modifier.author, minutes)
  return {'return_code': 200}
