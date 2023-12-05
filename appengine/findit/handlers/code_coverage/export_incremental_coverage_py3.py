# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import time

from services.code_coverage import incremental_coverage


# class ExportIncrementalCoverageMetrics(BaseHandler):
#   PERMISSION_LEVEL = Permission.APP_SELF

def HandleGet():
  start_time = time.time()
  incremental_coverage.ExportIncrementalCoverage(int(start_time))
  return {'return_code': 200}
