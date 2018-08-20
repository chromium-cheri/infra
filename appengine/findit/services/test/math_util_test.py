# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from dto.float_range import FloatRange
from services import math_util
from waterfall.test.wf_testcase import WaterfallTestCase


class MathUtilTest(WaterfallTestCase):

  def testCalculatePercentOverlapInIntervals(self):
    self.assertEqual(0.0,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.0, upper=0.0),
                             FloatRange(lower=0.0, upper=0.0)),
                         2))  # Both intervals empty.
    self.assertEqual(0.0,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.0, upper=0.0),
                             FloatRange(lower=0.1, upper=0.9)),
                         2))  # Interval 2 is far to the right of interval 1.
    self.assertEqual(0.0,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=1.0, upper=2.0),
                             FloatRange(lower=0.1, upper=0.9)),
                         2))  # Interval 2 is far to the left of interval 1.
    self.assertEqual(0.0,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.0, upper=1.0),
                             FloatRange(lower=0.0, upper=0.0)),
                         2))  # Intervals just touch.
    self.assertEqual(1.0,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.0, upper=1.0),
                             FloatRange(lower=0.5, upper=0.5)),
                         2))  # Interval 1 spans interval 2.
    self.assertEqual(0.5,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.0, upper=1.0),
                             FloatRange(lower=0.0, upper=2.0)),
                         2))  # Interval 2 spans interval 1.
    self.assertEqual(0.8,
                     round(
                         math_util.CalculatePercentOverlapInIntervals(
                             FloatRange(lower=0.9, upper=0.99),
                             FloatRange(lower=0.95, upper=1.0)),
                         2))  # Interval 1 overlaps 80% of interval 2.

  def testWilsonScoreConfidenceInterval(self):
    interval = math_util.WilsonScoreConfidenceInterval(100, 100, 0.001)
    self.assertEqual(0.9128, round(interval.lower, 4))
    self.assertEqual(1.0, round(interval.upper, 4))
