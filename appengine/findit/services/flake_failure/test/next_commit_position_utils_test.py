# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from services.flake_failure import next_commit_position_utils
from waterfall.build_info import BuildInfo
from waterfall.test import wf_testcase


class NextCommitPositionUtilsTest(wf_testcase.WaterfallTestCase):

  def testGetEarliestCommitPosition(self):
    self.assertEqual(0,
                     next_commit_position_utils.GetEarliestCommitPosition(
                         None, 1))
    self.assertEqual(5000,
                     next_commit_position_utils.GetEarliestCommitPosition(
                         None, 10000))
    self.assertEqual(10,
                     next_commit_position_utils.GetEarliestCommitPosition(
                         10, 11))

  def testGetNextCommitPositionFromBoundingBuildsReturnUpperBound(self):
    calculated_commit_position = 1005
    lower_bound_build = BuildInfo('m', 'b', 100)
    upper_bound_build = BuildInfo('m', 'b', 101)
    lower_bound_build.commit_position = 1000
    upper_bound_build.commit_position = 1010

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.data_points = [
        DataPoint.Create(commit_position=1020),  # Doesn't have either.
    ]

    self.assertEqual(
        1010,
        next_commit_position_utils.GetNextCommitPositionFromBoundingBuilds(
            analysis, lower_bound_build, upper_bound_build,
            calculated_commit_position))

  def testGetNextCommitPositionFromBoundingBuildsReturnLowerBound(self):
    calculated_commit_position = 1005
    lower_bound_build = BuildInfo('m', 'b', 100)
    upper_bound_build = BuildInfo('m', 'b', 101)
    lower_bound_build.commit_position = 1000
    upper_bound_build.commit_position = 1010

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.data_points = [
        DataPoint.Create(commit_position=1010),  # Already has upper bound.
    ]

    self.assertEqual(
        1000,
        next_commit_position_utils.GetNextCommitPositionFromBoundingBuilds(
            analysis, lower_bound_build, upper_bound_build,
            calculated_commit_position))

  def testGetNextCommitPositionFromBoundingBuildsReturnCalculated(self):
    calculated_commit_position = 1005
    lower_bound_build = BuildInfo('m', 'b', 100)
    upper_bound_build = BuildInfo('m', 'b', 101)
    lower_bound_build.commit_position = 1000
    upper_bound_build.commit_position = 1010

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.data_points = [
        DataPoint.Create(commit_position=1010),  # Already has both.
        DataPoint.Create(commit_position=1000),
    ]

    self.assertEqual(
        calculated_commit_position,
        next_commit_position_utils.GetNextCommitPositionFromBoundingBuilds(
            analysis, lower_bound_build, upper_bound_build,
            calculated_commit_position))
