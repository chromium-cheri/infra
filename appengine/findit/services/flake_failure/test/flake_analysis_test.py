# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis

from services.flake_failure import flake_analysis

from waterfall.test import wf_testcase


class FlakeAnalysisTest(wf_testcase.WaterfallTestCase):

  def testFilterDataPointsWithinCommitPositionRange(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.data_points = [
        DataPoint.Create(commit_position=1000),
        DataPoint.Create(commit_position=1005),
        DataPoint.Create(commit_position=1007),
        DataPoint.Create(commit_position=1010)
    ]
    self.assertEqual(analysis.data_points[-2:],
                     flake_analysis.FilterDataPointsWithinCommitPositionRange(
                         analysis.data_points, 1007, 2000))
    self.assertEqual([analysis.data_points[0]],
                     flake_analysis.FilterDataPointsWithinCommitPositionRange(
                         analysis.data_points, None, 1000))
    self.assertEqual([analysis.data_points[-1]],
                     flake_analysis.FilterDataPointsWithinCommitPositionRange(
                         analysis.data_points, 1010, None))
    self.assertEqual(analysis.data_points,
                     flake_analysis.FilterDataPointsWithinCommitPositionRange(
                         analysis.data_points, None, None))
