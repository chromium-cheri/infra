# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import math

from waterfall.flake import flake_constants


def _Bisect(data_points, algorithm_settings):
  """Bisects a regression range or returns a culprit.

  Args:
    data_points (list): A list of data points sorted in ascending order by
        run point number expected to contain at least one stable point
        followed by a flaky point somewhere later in the list.
    algorithm_settings (dict): The pramaters used during analysis.

  Returns:
    (int, int): The next point to run and suspected run point number. If the
        next run number is determined, there will be no suspected point and vice
        versa.
  """
  lower_bound, upper_bound = _GetBisectRange(data_points, algorithm_settings)
  next_commit_position = BisectPoint(lower_bound, upper_bound)

  if next_commit_position == lower_bound:
    return None, upper_bound

  return next_commit_position, None


def _DetermineNextCommitPosition(data_points, algorithm_settings):
  """Determines the next numerical point to check flakiness on.

    1. When no lower bound is known yet, use a quadratically-increasing step
       size based on the distance in commit position of the previous data point,
       starting from 1.
    2. When both a lower and upper bound are known, which occurs when a stable
       and a flaky point are identified, use a sequential search backward from
       the later point (biased from the right side to avoid identifying an
       obsolete culprit).
    3. When two data points shows a flaky test is newly-added, bisect to find
       when it was added.

  Args:
    data_points (list): A list of DataPoints that have already fully been
        analyzed, sorted in reverse order by commit position.
    algorithm_settings (dict): A dict of parameters for lookback algorithm.

  Returns:
    (int, int): A tuple representing the next calculated commit position
        to analyze based on the flakiness trend in data_points, and a
        culprit commit position that flakiness was returned in. Returns
        (None, culprit_commit_position) if a culprit has been identified,
        (next_commit_position, None) if further analysis is needed, or
        (None, None) if no findings or unreproducible. At no point should
        (next_commit_position, culprit_culprit_commit_position) be returned.
  """
  lower_flake_threshold = algorithm_settings.get('lower_flake_threshold')
  upper_flake_threshold = algorithm_settings.get('upper_flake_threshold')

  flakes_in_a_row = 0
  next_commit_position = None

  for i, current_data_point in enumerate(data_points):
    pass_rate = current_data_point.pass_rate
    commit_position = current_data_point.commit_position

    if _TestDoesNotExist(pass_rate):
      if flakes_in_a_row > 0:
        # The test doesn't exist. Bisect the range between the nonexistent
        # point and when the earliest known flaky point to find when the test
        # was introduced.
        previous_data_point = data_points[i - 1]
        bisect_data_points = [
            current_data_point,  # Lower bound.
            previous_data_point  # Upper bound.
        ]
        return _Bisect(bisect_data_points, algorithm_settings)
      else:
        # No flaky region has been identified, no findings.
        return None, None

    if IsStable(pass_rate, lower_flake_threshold, upper_flake_threshold):
      if flakes_in_a_row > 0:
        # A regression range (stable data point --> flaky data point) has been
        # identified. Restart the search on that smaller range only.
        previous_data_point = data_points[i - 1]

        # If the previous point and this one are adjacent, the culprit is found.
        if previous_data_point.commit_position - commit_position == 1:
          return None, previous_data_point.commit_position

        # Restart search, but from the earliest known flaky commit position.
        return previous_data_point.commit_position - 1, None
      else:
        # Stable/not reproducible.
        return None, None

    # Test is flaky at the current data point.
    flakes_in_a_row += 1

  # Further analysis is neeed.
  if flakes_in_a_row == 1:
    next_step_size = 1
  else:
    previous_data_point = data_points[-2]

    # Data points are assumed to be sorted in reverse order.
    assert previous_data_point.commit_position > commit_position

    # Exponential search using a quadraticially increasing step size.
    step_size = previous_data_point.commit_position - commit_position
    next_step_size = _NextHighestSquare(step_size)

  next_commit_position = commit_position - next_step_size

  return next_commit_position, None


def _GetBisectRange(data_points, algorithm_settings):
  """Gets the latest lower/upper bounds to bisect.

  Args:
    data_points (list): A list of data points within a range sorted in ascending
        order by commit position.
    algorithm_settings (dict): The parameter settings used for analysis to help
        determine a flaky vs stable data point.

  Returns:
    lower_bound (int), upper_bound (int): The run number of the latest stable
        data_point and run number of the earliest subsequent flaky data point.
  """
  assert len(data_points) >= 2
  lower_flake_threshold = algorithm_settings.get('lower_flake_threshold')
  upper_flake_threshold = algorithm_settings.get('upper_flake_threshold')
  assert not IsStable(data_points[-1].pass_rate, lower_flake_threshold,
                      upper_flake_threshold)

  latest_stable_index = 0
  for i, data_point in enumerate(data_points):
    if IsStable(data_point.pass_rate, lower_flake_threshold,
                upper_flake_threshold):
      latest_stable_index = i

  return (data_points[latest_stable_index].commit_position,
          data_points[latest_stable_index + 1].commit_position)


def _NextHighestSquare(n):
  """Takes an integer and returns the next highest square number.

  Args:
    n (int): Any integer.

  Returns:
    (int): The nearest square number larger than n. For example, input 1 returns
        4, input 4 returns 9, input 10 returns 16.
  """
  return int(math.pow(math.floor(math.sqrt(n) + 1), 2))


def _ShouldRunBisect(lower_bound, upper_bound):
  """Determines whether or not bisect should be run."""
  return lower_bound is not None and upper_bound is not None


def _TestDoesNotExist(pass_rate):
  return pass_rate == flake_constants.PASS_RATE_TEST_NOT_FOUND


def BisectPoint(lower_bound, upper_bound):
  assert upper_bound >= 0
  assert lower_bound >= 0
  assert upper_bound >= lower_bound
  return lower_bound + (upper_bound - lower_bound) / 2


def GetNextCommitPosition(data_points,
                          algorithm_settings,
                          lower_bound_commit_position,
                          upper_bound_commit_position):
  """Determines the next point to analyze to be handled by the caller."""
  if _ShouldRunBisect(lower_bound_commit_position, upper_bound_commit_position):
    # If the algorithm is being called with explicit upper/lower bounds, use
    # bisect.
    return _Bisect(data_points, algorithm_settings)

  # Allow the algorithm to decide what to do.
  return _DetermineNextCommitPosition(data_points, algorithm_settings)


def IsFullyStable(pass_rate):
  """Determines whether a pass rate is fully stable.

      Fully stable data points have pass rates that are -1 (nonexistent
      test), 0%, or 100%.

  Args:
    pass_rate (float): A data point's pass rate.

  Returns:
    Boolean whether the pass rate is fully stable, which disallows tolerances
        in the analysis' lower/upper flake thresholds.
  """
  assert pass_rate is not None
  return (pass_rate < flake_constants.EPSILON or
          pass_rate > 1 - flake_constants.EPSILON)


def IsStable(pass_rate, lower_flake_threshold, upper_flake_threshold):
  """Determind whether a pass rate is stable, with tolerances.

    Flake Analyzer should allow for a slight tolerance when determining a test
    is flaky or stable, for example 98% passing or above and 2% or below are
    still considered stable. If this tolerance is not to be used, use
    IsFullyStable instead which ensures 100% and 0% as the thresholds.

  Args:
    pass_rate (float): A floating point value between 0 and 1 to check whether
        it is within tolerable bounds.
    lower_flake_threshold (float): The lower bound value a pass rate must be
        under to be considered stable. Should be between 0 and 1.
    upper_flake_threshold (float): the upper bound value a pass rate must be
        over in order to be considered stable. Shoul be between 0 and 1 and
        greater than upper_flake_threshold.
  """
  assert upper_flake_threshold > lower_flake_threshold
  return pass_rate < lower_flake_threshold or pass_rate > upper_flake_threshold

