# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


class NormalizedDataPoint(object):
  """Class to encapsulate a generalized data-point.

  This data point contains information used in both commit position/build number
  so it can be used with functions that require either.
  """

  def __init__(self, run_point_number, pass_rate, has_valid_artifact=True):
    self.run_point_number = run_point_number
    self.pass_rate = pass_rate
    self.has_valid_artifact = has_valid_artifact

  @staticmethod
  def NormalizeDataPointsByBuildNumber(data_points):
    """Converts a list of data points into a list of normalized data points.

      Data points need to be normalized before passing into lookback_algorithm,
      which is agnostic to build numbers and commit positions.

    Args:
      data_points (list): A list of DataPoint objects.

    Returns:
      A list of NormalizedDataPoint objects based on data_points, sorted by
      run point number in ascending order.
    """
    normalized_data_points = [(NormalizedDataPoint(
        data_point.build_number, data_point.pass_rate,
        data_point.has_valid_artifact)) for data_point in data_points]
    return sorted(
        normalized_data_points, key=lambda k: k.run_point_number, reverse=True)
