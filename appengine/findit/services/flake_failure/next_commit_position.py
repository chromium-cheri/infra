# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from libs import analysis_status
from waterfall import waterfall_config
from waterfall.flake import flake_constants


def GetEarliestCommitPosition(lower_bound, upper_bound):
  """Determines the earliest commit position to analyze.

  Args:
    lower_bound (int): The lowest commit position to analyze, or None if no
        pre-determined lower bound is specified.
    upper_bound (int): The highest commit position to analyze.

  Returns:
    (int): The lowest commit position to analyze.
  """
  assert upper_bound > lower_bound

  if lower_bound is not None:
    return lower_bound

  max_commit_positions_to_look_back = (
      waterfall_config.GetCheckFlakeSettings().get(
          'max_commit_positions_to_look_back',
          flake_constants.DEFAULT_MAX_COMMIT_POSITIONS_TO_LOOK_BACK))

  return max(0, upper_bound - max_commit_positions_to_look_back)


def GetNextCommitPositionFromBoundingBuilds(analysis,
                                            lower_bound_build,
                                            upper_bound_build,
                                            requested_commit_position):
  """Rounds a commit position to the nearest un-analyzed build.

  Args:
    analysis (MasterFlakeAnalysis): The analysis whose data points to check.
    lower_bound_build (BuildInfo): The build right before the commit position.
    upper_bound_build (BuildInfo): The earliest build up to or after the commit
        position.
    requested_commit_position (int): The commit position being rounded off.

  Returns:
    (int): The commit position of either the upper bound build, lower bound
        build, or the originally-requested commit position itself.
  """
  if not analysis.FindMatchingDataPointWithCommitPosition(
      upper_bound_build.commit_position):
    # Try the later build first.
    return upper_bound_build.commit_position

  if not analysis.FindMatchingDataPointWithCommitPosition(
      lower_bound_build.commit_position):
    # Try the earlier build.
    return lower_bound_build.commit_position

  # Both the earlier and later builds have already been analyzed.
  # Use the requested commit position.
  return requested_commit_position


def ShouldRunHeuristicAnalysis(analysis,
                               lower_bound_commit_position,
                               upper_bound_commit_position):
  """Determies whether heuristic analysis should be attempted on an analysis.

    Args:
      analysis (MasterFlakeAnalysis): The analysis being run.
      lower_bound_commit_position (int): The lower bound commit position to
         include within the heuristic analysis.
      upper_bound_commit_position (int): The upper bound commit position to
         include within the heuristic analysis.

    Returns:
      bool whether it is appropriate to run heuristic analysis.
  """
  assert analysis
  assert lower_bound_commit_position is not None
  assert upper_bound_commit_position is not None
  assert upper_bound_commit_position > lower_bound_commit_position

  return (
      analysis.heuristic_analysis_status not in [
          analysis_status.SKIPPED,
          analysis_status.COMPLETED,
          analysis_status.ERROR
      ] and
      analysis.FindMatchingDataPointWithCommitPosition(
          lower_bound_commit_position) and
      analysis.FindMatchingDataPointWithCommitPosition(
          upper_bound_commit_position))

