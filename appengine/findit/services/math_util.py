# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for math calculations."""

from math import sqrt
from scipy.stats import norm

from dto.float_range import FloatRange
from libs import floating_point_util


def CalculatePercentOverlapInIntervals(range_1, range_2):
  """Measures the percent overlap between two floating point intervals.

  Args:
    range_1 (FloatRange): The first floating point range to compare.
    range_2 (FloatRange): The second floating point range to compare.

  Returns:
    (float): The percentage of range_2 that range_1 overlaps.
  """
  assert range_1.upper >= range_1.lower, (
      'Usage: ({}, {}) not in the expected format'.format(
          range_1.lower, range_1.upper))
  assert range_2.upper >= range_2.lower, (
      'Usage: ({}, {}) not in the expected format'.format(
          range_2.lower, range_2.upper))

  if range_2.lower >= range_1.upper or range_1.lower >= range_2.upper:
    # Both ranges are out of each others' bounds.
    return 0.0

  if floating_point_util.AlmostEquals(range_2.upper, range_2.lower):
    # Range 2 is a single point covered by range 1 entirely.
    return 1.0

  range_2_interval = range_2.upper - range_2.lower

  return (range_1.upper - range_2.lower) / range_2_interval


def WilsonScoreConfidenceInterval(successes, iterations, alpha):
  """Determines the possible range a pass rate is likely to span.

  Args:
    successess (int): The number of times a test was measured to have passed.
    iterations (int): The number of times the test was run.
    alpha (float): The confidence level of uncertainty of the result. For
        example, a confidence level of 95% would have an alpha of 5%, or 0.05.
  Returns:
    (FloatRange): The lower and upper bounds of possible pass rates that the
        measured pass rate is likely to span given alpha.
  """
  assert iterations, 'Usage: iterations must be > 0'
  assert alpha > 0, 'Usage: Alpha must be > 0'

  z = norm.ppf(1 - alpha)

  pass_rate = float(successes) / iterations

  center = (pass_rate + z**2 / (2 * iterations)) / (1 + z * z / iterations)
  distance = (z / (1 + z * z / iterations)
             ) * sqrt(pass_rate * (1 - pass_rate) / iterations + z * z /
                      (4 * iterations * iterations))
  return FloatRange(lower=(center - distance), upper=(center + distance))
