# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from libs.math import statistics
from waterfall.test.wf_testcase import WaterfallTestCase


class StatisticsTest(WaterfallTestCase):

  def testWilsonScoreConfidenceInterval(self):
    interval = statistics.WilsonScoreConfidenceInterval(100, 100, 0.001)
    self.assertEqual(0.9128, round(interval.lower, 4))
    self.assertEqual(1.0, round(interval.upper, 4))
