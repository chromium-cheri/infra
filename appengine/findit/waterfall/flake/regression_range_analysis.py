# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from waterfall import build_util


class _CommitRange():

  def __init__(self, earliest_commit, latest_commit):
    self.earliest_commit = earliest_commit
    self.latest_commit = latest_commit

  def ToDict(self):
    return {
        'earliest_commit': self.earliest_commit,
        'latest_commit': self.latest_commit
    }


def _GetBuildNumbersToCommitPositionsDict(data_points):
  """Maps the build numbers in data_points to their commit position ranges.

  Args:
    data_points: A list of DataPoint entities from a MasterFlakeAnalysis.

  Returns:
    A dict mapping the data points with build numbers to their commit position
        ranges as _commitRange objects.
  """
  build_numbers_to_positions = {}

  for data_point in data_points:
    if data_point.build_number is None:  # Skip try job data points.
      continue
    if (data_point.previous_build_commit_position is not None and
        data_point.commit_position is not None):
      build_numbers_to_positions[data_point.build_number] = _CommitRange(
          data_point.previous_build_commit_position + 1,
          data_point.commit_position)

  return build_numbers_to_positions


def _GetCommitPosition(master_name, builder_name, build_number):
  build_info = build_util.GetBuildInfo(master_name, builder_name, build_number)
  if not build_info:
    return None

  return build_info.commit_position


def _GetRelativeNearestBuildNumber(builds_to_commits, commit):
  """Gets the earliest build number for a commit from builds_to_commits."""
  if not builds_to_commits:
    return None, False

  build_numbers = sorted(builds_to_commits.iterkeys(), reverse=True)

  if commit > builds_to_commits[build_numbers[0]].latest_commit:
    # The nearest build is after the latest commit in the range.
    return build_numbers[0], False

  if commit < builds_to_commits[build_numbers[-1]].earliest_commit:
    # The nearest build is before the earliest commit in the range.
    return build_numbers[-1], False

  nearest_build_number = build_numbers[0]
  nearest_commit_range = builds_to_commits[nearest_build_number]

  for build_number in build_numbers:
    # TODO(lijeffrey): Consider using bisect instead of linear search.
    commit_range = builds_to_commits[build_number]

    if (commit >= commit_range.earliest_commit and
        commit <= commit_range.latest_commit):
      # An exact build number was found.
      return build_number, True

    if (commit_range.latest_commit > commit and
        (commit_range.latest_commit - commit <
         nearest_commit_range.latest_commit - commit)):
      nearest_build_number = build_number
      nearest_commit_range = builds_to_commits[nearest_build_number]

  # Found the nearest build number to start searching/querying buildbot with.
  # False indicates an exact match was not found within builds already run.
  return nearest_build_number, False


def _GetNearestBuildNumber(master_name, builder_name, triggering_build_number,
                           start_build_number, commit_position):
  if start_build_number is None:
    # Fallback to triggering_build_number as a start point should there be
    # no data points to get a better estimate.
    start_build_number = triggering_build_number

  ceiling = float('inf')
  candidate_build_number = start_build_number
  baseline_build_number = start_build_number
  step_size = 1

  candidate_commit_position = _GetCommitPosition(
      master_name, builder_name, candidate_build_number)

  if not candidate_commit_position:
    logging.error('Could not get commit position for %s/%s/%s',
                  master_name, builder_name, start_build_number)
    return None

  if commit_position == candidate_commit_position:
    return candidate_build_number

  if commit_position > candidate_commit_position:
    # The requested commit position is ahead of the latest build we know of.
    while commit_position > candidate_commit_position:
      baseline_build_number = candidate_build_number
      candidate_build_number = baseline_build_number + step_size
      candidate_commit_position = _GetCommitPosition(
          master_name, builder_name, candidate_build_number)
      if candidate_commit_position is None:
        # Overshot. Begin lookback.
        candidate_build_number -= 1

        ceiling = candidate_build_number
        break

      step_size += 1

    # Linear search back for the closest build number.
    while candidate_build_number >= baseline_build_number:  # pragma: no branch
      candidate_commit_position = _GetCommitPosition(
          master_name, builder_name, candidate_build_number)

      if candidate_commit_position == commit_position:
        # Exact match.
        return candidate_build_number
      if candidate_commit_position is None:
        # Overshot the build number range.
        candidate_build_number -= 1
        ceiling = candidate_build_number
      elif candidate_commit_position < commit_position:
        # Undershot, go forward by 1 if possible.
        return min(candidate_build_number + 1, ceiling)
      else:
        # Try getting a tighter bound.
        candidate_build_number -= 1
  else:
    # The requested commit_position is behind the earliest build we know of.
    while candidate_commit_position > commit_position:
      baseline_build_number = candidate_build_number
      candidate_build_number = baseline_build_number - step_size

      if candidate_build_number < 0:
        # Begin linear search forward.
        candidate_build_number = 0
        break

      candidate_commit_position = _GetCommitPosition(
          master_name, builder_name, candidate_build_number)

      step_size += 1

    # Linear search back forward for the closest build number.
    while candidate_build_number <= baseline_build_number:  # pragma: no branch
      candidate_commit_position = _GetCommitPosition(
          master_name, builder_name, candidate_build_number)

      if candidate_commit_position >= commit_position:
        return candidate_build_number
      else:
        # Overshot, come back 1 at a time.
        candidate_build_number += 1


def GetEarliestBuildNumber(commit_position, analysis):
  """Gets the earliest build number that contains commit_position."""
  data_points = analysis.data_points

  build_numbers_to_commits = _GetBuildNumbersToCommitPositionsDict(data_points)
  relative_nearest_build_number, exact_match = _GetRelativeNearestBuildNumber(
      build_numbers_to_commits, commit_position)

  return (relative_nearest_build_number if exact_match else
          _GetNearestBuildNumber(
              analysis.master_name, analysis.builder_name,
              analysis.build_number, relative_nearest_build_number,
              commit_position))

# TODO(lijeffrey): Call into recursive flake pipeline to start an analysis.
