# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


def FilterDataPointsWithinCommitPositionRange(data_points,
                                              lower_bound_commit_position,
                                              upper_bound_commit_position):
  """Filters data_points by lower and upper bound commit positions.

  Args:
    lower_bound_commit_position (int): The earlist commit position of a data
        point to include. If None, includes all data points with commit position
        less than upper_bound_commit_position.
    upper_bound_commit_position (int): The latest commit position of a data
        point to include. If None, includes all data points with commit position
        greater than lower_bound_commit_position

  Returns:
    A list of DataPoints filtered by the input commit positions.
  """

  if upper_bound_commit_position is None:
    upper_bound_commit_position = float('inf')

  def PositionInBounds(data_point):
    return (data_point.commit_position >= lower_bound_commit_position and
            data_point.commit_position <= upper_bound_commit_position)

  return filter(PositionInBounds, data_points)

