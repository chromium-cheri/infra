# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for math calculations."""

from math import sqrt
from scipy.stats import norm

from dto.float_range import FloatRange


def WilsonScoreConfidenceInterval(successes, iterations, alpha):
  """Determines the possible range a pass rate is likely to span.

    https://en.wikipedia.org/wiki/Binomial_proportion_confidence_interval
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

  center = (pass_rate + z**2 / (2 * iterations)) / (1 + z**2 / iterations)
  distance = (z / (1 + z**2 / iterations)) * sqrt(
      pass_rate * (1 - pass_rate) / iterations + z**2 / (4 * iterations**2))
  return FloatRange(lower=(center - distance), upper=(center + distance))
