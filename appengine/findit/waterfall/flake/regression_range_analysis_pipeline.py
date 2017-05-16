# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.pipeline_wrapper import pipeline

from waterfall import build_util
from waterfall import buildbot


class _CommitPositionRange():

  def __init__(self, earliest_commit_position, latest_commit_position):
    self.earliest_commit_position = earliest_commit_position
    self.latest_commit_position = latest_commit_position

  def ToDict(self):
    return {
        'earliest_commit_position': self.earliest_commit_position,
        'latest_commit_position': self.latest_commit_position
    }


def _BuildNumbersToCommitPositionsDict(data_points):
  """Maps the build numbers in data_points to their commit position ranges.

  Args:
    data_points: A list of DataPoint entities from a MasterFlakeAnalysis.

  Returns:
    A dict mapping the data points with build numbers to their commit position
        ranges as _CommitPositionRange objects.
  """
  build_numbers_to_positions = {}

  for data_point in data_points:
    if data_point.build_number is None:  # Skip try job data points.
      continue
    if (data_point.previous_build_commit_position is not None and
        data_point.commit_position is not None):
      build_numbers_to_positions[data_point.build_number] = (
          _CommitPositionRange(data_point.previous_build_commit_position + 1,
                               data_point.commit_position))

  return build_numbers_to_positions


def _GetBuildCommitPosition(master_name, builder_name, build_number):
  build_info = build_util.GetBuildInfo(master_name, builder_name, build_number)
  if not build_info:  # pragma: no cover
    # Network error.
    raise pipeline.Retry('Failed to get build info for %s/%s' %
                         (master_name, builder_name))

  return build_info.commit_position


def _GetRelativeNearestBuildNumber(builds_to_commit_positions, commit_position):
  """Finds or estimates the nearest build number for a commit_position.

  Args:
    builds_to_commit_positions (dict): A dict representation of an analysis'
        existing data points used to estimate a good starting build number to
        search for the actual nearest build number.
    commit_position (int): The desired commit position to get the nearest
        containing build number.

  Returns:
    (build_number, exact_match). A tuple containing the nearest build number
        from builds_to_commit_positions, and whether or not an exact match was
        found. An exact match is a commit position that is known to be contained
        within an exact build_number so the returned build_number is not an
        estimate but the final result.
  """
  if not builds_to_commit_positions:
    return None, False

  build_numbers = sorted(builds_to_commit_positions.iterkeys(), reverse=True)

  if (commit_position >
      builds_to_commit_positions[build_numbers[0]].latest_commit_position):
    # The nearest build is after the latest commit position in the range.
    return build_numbers[0], False

  if (commit_position <
      builds_to_commit_positions[build_numbers[-1]].earliest_commit_position):
    # The nearest build is before the earliest commit position in the range.
    return build_numbers[-1], False

  # The nearest commit position is within the range of builds already analyzed.
  nearest_build_number = build_numbers[0]
  nearest_commit_range = builds_to_commit_positions[nearest_build_number]

  for build_number in build_numbers:
    # TODO(lijeffrey): Consider using bisect instead of linear search.
    commit_range = builds_to_commit_positions[build_number]

    if (commit_position >= commit_range.earliest_commit_position and
        commit_position <= commit_range.latest_commit_position):
      # An exact build number was found to contain the commit.
      return build_number, True

    # Find the closest build number, which can be in either direction of
    # commit_position.
    if (commit_position - commit_range.latest_commit_position <
        nearest_commit_range.earliest_commit_position - commit_position):
      nearest_build_number = build_number
      nearest_commit_range = builds_to_commit_positions[nearest_build_number]

  # Found the nearest build number to start searching/querying buildbot with.
  # False indicates an exact match was not found within builds already run.
  return nearest_build_number, False


def _GetLatestBuildNumber(master_name, builder_name):
  recent_builds = buildbot.GetRecentCompletedBuilds(
      master_name, builder_name, HttpClientAppengine())
  return recent_builds[0] if recent_builds else None


def _GetNearestBuildNumber(master_name, builder_name, triggering_build_number,
                           start_build_number, commit_position):
  """Finds the nearest build number that contains commit_position.

  Args:
    master_name (str): The name of the master.
    builder_name (str): The name of the builder.
    triggering_build_number (int): The build number that triggered the original
        analysis. Used as a fallback starting point to search if
        start_build_number is None.
    start_build_number (int): The build number to start searching from.
    commit_position (int): The specified commit_position to find the containing
        build number.

  Returns:
    The earliest build number that contains commit_position.
  """
  if start_build_number is None:
    # Fallback to triggering_build_number as a start point should there be
    # no data points to get a better estimate.
    start_build_number = triggering_build_number

  ceiling = _GetLatestBuildNumber(master_name, builder_name)

  if ceiling is None:  # pragma: no cover
    # Likely a network error.
    raise pipeline.Retry('Failed to detect latest build number on %s, %s' %
                         (master_name, builder_name))

  candidate_build_number = start_build_number
  baseline_build_number = start_build_number
  step_size = 1

  candidate_commit_position = _GetBuildCommitPosition(
      master_name, builder_name, candidate_build_number)

  if commit_position == candidate_commit_position:
    return candidate_build_number

  if commit_position > candidate_commit_position:
    # The requested commit position is ahead of the latest build we know of.
    while commit_position > candidate_commit_position:
      baseline_build_number = candidate_build_number
      candidate_build_number = baseline_build_number + step_size

      if candidate_build_number > ceiling:
        candidate_build_number = ceiling
        break

      candidate_commit_position = _GetBuildCommitPosition(
          master_name, builder_name, candidate_build_number)

      step_size += 1

    # Linear search back for the closest build number.
    while candidate_build_number >= baseline_build_number:  # pragma: no branch
      candidate_commit_position = _GetBuildCommitPosition(
          master_name, builder_name, candidate_build_number)

      if candidate_commit_position == commit_position:
        # Exact match.
        return candidate_build_number
      if (candidate_commit_position is None or
          candidate_commit_position > commit_position):
        # The build number does not exist yet or the commit position of the
        # build number contains the commit position. Try getting a tighter
        # bound.
        candidate_build_number -= 1
      else:
        # The build number being examined no longer contains the commit,
        # therefore the build number examined right before this one is the
        # closest.
        return min(candidate_build_number + 1, ceiling)
  else:
    # The requested commit_position is behind the earliest build we know of.
    while candidate_commit_position > commit_position:
      baseline_build_number = candidate_build_number
      candidate_build_number = baseline_build_number - step_size

      if candidate_build_number < 0:
        # Begin linear search forward.
        candidate_build_number = 0
        break

      candidate_commit_position = _GetBuildCommitPosition(
          master_name, builder_name, candidate_build_number)

      step_size += 1

    # Linear search forward for the closest build number.
    while candidate_build_number <= baseline_build_number:  # pragma: no branch
      candidate_commit_position = _GetBuildCommitPosition(
          master_name, builder_name, candidate_build_number)

      if candidate_commit_position >= commit_position:
        return candidate_build_number
      else:
        # Overshot, come back 1 at a time.
        candidate_build_number += 1


def _GetEarliestContainingBuildNumber(commit_position, master_flake_analysis):
  """Gets the earliest build number that contains commit_position.

  Args:
    commit_position (int): The desired commit position to find the nearest
        build number that contains this commit.
    master_flake_analysis (MasterFlakeAnalysis): The original analysis whose
        data points will be used to calculate the nearest build number to
        commit_position.

  Returns:
    The nearest build number (int) that contains commit_position.
  """
  data_points = master_flake_analysis.data_points

  build_numbers_to_commit_positions = _BuildNumbersToCommitPositionsDict(
      data_points)
  relative_nearest_build_number, exact_match = _GetRelativeNearestBuildNumber(
      build_numbers_to_commit_positions, commit_position)

  if exact_match:
    return relative_nearest_build_number
  return _GetNearestBuildNumber(master_flake_analysis.master_name,
                                master_flake_analysis.builder_name,
                                master_flake_analysis.build_number,
                                relative_nearest_build_number,
                                commit_position)

# TODO(lijeffrey): Start a pipline to call into recursive flake pipeline to
# analyze the specified range.
