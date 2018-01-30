# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Utility functions for processing a flaky test's pass rates."""

from waterfall import waterfall_config
from waterfall.flake import flake_constants


def ArePassRatesConverged(cumulative_pass_rate,
                          cumulative_iterations,
                          partial_pass_count,
                          partial_iterations,
                          margin=flake_constants.CONVERGENCE_PERCENT):
  """Determines if a pass rate has converged to a margin.

  Args:
    cumulative_pass_rate (float): Overall pass rate.
    cumulative_iterations (int): Overall number of iterations ran.
    partial_pass_count (int): A subset of all passes to test if the overall
        pass rate has converged.
    partial_iterations (int): A subset of all iterations to test if the overall
        pass rate has converged.
    margin (float): The margin to determine convergence.

  Returns:
    True if the specified pass rates are within the specified margin.
  """
  if not cumulative_iterations:
    return False

  assert partial_pass_count <= partial_iterations
  assert partial_iterations <= cumulative_iterations

  # Determine the pass rate with vs without partial_pass_count and
  # partial_iterations. If the change change with vs without is within the
  # specified margin, then the pass rates are converged.
  overall_pass_count = int(round(cumulative_pass_rate * cumulative_iterations))
  pass_rate_without_partials = (
      float(overall_pass_count - partial_pass_count) /
      (cumulative_iterations - partial_iterations))

  return abs(pass_rate_without_partials - cumulative_pass_rate) <= margin


def HasSufficientInformationForConvergence(
    pass_rate_at_commit_position, iterations_already_completed,
    previous_pass_count, previous_iterations):

  return (MinimumIterationsReached(iterations_already_completed) and
          ArePassRatesConverged(pass_rate_at_commit_position,
                                iterations_already_completed,
                                previous_pass_count, previous_iterations))


def MinimumIterationsReached(iterations):
  """Determines if a minimum number of iterations has been met.

  Args:
    iterations (int): The number of iterations a data point already ran.

  Returns:
    True if the data point has at least a minimum number of iterations.
  """
  minimum_iterations = waterfall_config.GetCheckFlakeSettings().get(
      'minimum_iterations_required_for_confergence',
      flake_constants.MINIMUM_ITERATIONS_REQUIRED_FOR_CONVERGENCE)

  return iterations >= minimum_iterations


def TestDoesNotExist(pass_rate):
  """Determines whether a pass_rate represents a nonexistent test."""
  return (pass_rate >=
          (flake_constants.PASS_RATE_TEST_NOT_FOUND - flake_constants.EPSILON)
          and pass_rate <=
          (flake_constants.PASS_RATE_TEST_NOT_FOUND + flake_constants.EPSILON))
