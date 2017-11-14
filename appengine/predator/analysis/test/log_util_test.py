# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from analysis import log_util
from analysis.analysis_testcase import AnalysisTestCase


class LogUtilTest(AnalysisTestCase):

  def testLogging(self):
    """Tests ``info``, ``warning`` and ``error`` functions."""
    log = self.GetMockLog()
    log_util.Logging(log, 'info_name', 'info_msg', 'info',
                     stackdriver_logging=False)
    log_util.Logging(log, 'error_name', 'error_msg', 'error')
    self.assertEqual(
        log.logs,
        [{'level': 'info', 'name': 'info_name', 'message': 'info_msg'},
         {'level': 'error', 'name': 'error_name', 'message': 'error_msg'}])

    log = None
    log_util.Logging(log, 'error_name', 'error_msg', 'error')
    self.assertIsNone(log)
