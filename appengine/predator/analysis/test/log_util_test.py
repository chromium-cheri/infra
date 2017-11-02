# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from analysis import log_util
from analysis.analysis_testcase import AnalysisTestCase


class LogUtilTest(AnalysisTestCase):

  def testLogging(self):
    """Tests ``info``, ``warning`` and ``error`` functions."""
    log = self.GetMockLog()
    log_util.error(log, 'error_name', 'error_msg')
    self.assertEqual(log.ToDict(),
                     {'error': {'error_name': 'error_msg'}})

    log_util.info(log, 'info_name', 'info_msg')
    self.assertEqual(log.ToDict(),
                     {'error': {'error_name': 'error_msg'},
                      'info': {'info_name': 'info_msg'}})

    log_util.warning(log, 'warning_name', 'warning_msg')
    self.assertEqual(log.ToDict(),
                     {'error': {'error_name': 'error_msg'},
                      'info': {'info_name': 'info_msg'},
                      'warning': {'warning_name': 'warning_msg'}})

    log = None
    log_util.error(log, 'error_name', 'error_msg')
    log_util.info(log, 'info_name', 'info_msg')
    log_util.warning(log, 'warning_name', 'warning_msg')
    self.assertIsNone(log)
