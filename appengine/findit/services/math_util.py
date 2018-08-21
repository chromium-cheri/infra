# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for math calculations."""

from math import sqrt

from dto.float_range import FloatRange
from libs import floating_point_util
from libs.math import statistics


def CalculateOverlapInIntervals(range_1, range_2):
  """Measures the amount of overlap between two floating point intervals.

  Args:
    range_1 (FloatRange): The first floating point range to compare.
    range_2 (FloatRange): The second floating point range to compare.

  Returns:
    (float): The proportion of range_2 that range_1 overlaps.
  """
  assert range_1.upper >= range_1.lower, (
      'Usage: ({}, {}) Lower bound must be lower than upper bound'.format(
          range_1.lower, range_1.upper))
  assert range_2.upper >= range_2.lower, (
      'Usage: ({}, {}) Lower bound must be lower than upper bound'.format(
          range_2.lower, range_2.upper))

  if range_2.lower >= range_1.upper or range_1.lower >= range_2.upper:
    # Both ranges are out of each others' bounds.
    return 0.0

  if floating_point_util.AlmostEquals(range_2.upper, range_2.lower):
    # Range 2 is a single point covered by range 1 entirely.
    return 1.0

  range_2_interval = range_2.upper - range_2.lower

  # Range 1 can span at most 100% of range 2.
  return min(1.0, (range_1.upper - range_2.lower) / range_2_interval)
