# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from gae_libs.testcase import TestCase
from model.flake.master_flake_analysis import DataPoint
from services.flake_failure import lookback_algorithm
from waterfall.flake import flake_constants


_SETTINGS = {
    'lower_flake_threshold': 0.02,
    'upper_flake_threshold': 0.98
}


class LookbackAlgorithmTest(TestCase):

  def testLookbackAlgorithmSingleFlakyDataPoint(self):
    data_points = [DataPoint.Create(commit_position=100, pass_rate=0.5)]
    self.assertEqual(
        (99, None),  # Begins with step size 1.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmExponentialLookback(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=90, pass_rate=0.5),
    ]

    self.assertEqual(
        (74, None),  # Step size 10, rounded up to the next square == 16.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmExponentialLookbackManyDataPoints(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=90, pass_rate=0.5),
        DataPoint.Create(commit_position=70, pass_rate=0.5),
    ]

    self.assertEqual(
        (45, None),  # Last Step size 20, rounded up to the next square == 25.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmRegressionRangeFoundRestartExponential(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=90, pass_rate=0.5),
        DataPoint.Create(commit_position=70, pass_rate=1.0),
    ]

    self.assertEqual(
        (89, None),  # 70 stable, 90 flaky. Restart search from 89.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmBisectWhenTestDoesNotExist(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=50,
                         pass_rate=flake_constants.PASS_RATE_TEST_NOT_FOUND),
    ]

    self.assertEqual(
        (75, None),  # 100 flaky, 50 non-existent. Bisect.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmNoCulpritWhenTestDoesNotExist(self):
    data_points = [
        DataPoint.Create(commit_position=100,
                         pass_rate=flake_constants.PASS_RATE_TEST_NOT_FOUND),
    ]

    self.assertEqual(
        (None, None),  # Test not found from the beginning.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmNoCulpritWhenNotReproducible(self):
    data_points = [DataPoint.Create(commit_position=100, pass_rate=1.0)]
    self.assertEqual(
        (None, None),  # Flakiness not reproducible from the beginning.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmCulpritFoundExistingTest(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=71, pass_rate=0.5),
        DataPoint.Create(commit_position=70, pass_rate=1.0),
    ]

    self.assertEqual(
        (None, 71),  # 70 stable, 71 flaky. 71 must be the culprit.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testLookbackAlgorithmCulpritFoundNewlyAddedTest(self):
    data_points = [
        DataPoint.Create(commit_position=100, pass_rate=0.5),
        DataPoint.Create(commit_position=71, pass_rate=0.5),
        DataPoint.Create(commit_position=70,
                         pass_rate=flake_constants.PASS_RATE_TEST_NOT_FOUND)
    ]

    self.assertEqual(
        (None, 71),  # 70 nonexistent, 71 flaky. 71 must be the culprit.
        lookback_algorithm._DetermineNextCommitPosition(data_points, _SETTINGS))

  def testIsFullyStable(self):
    self.assertTrue(lookback_algorithm.IsFullyStable(1.0))
    self.assertTrue(lookback_algorithm.IsFullyStable(0.0))
    self.assertFalse(lookback_algorithm.IsFullyStable(0.99))
    self.assertFalse(lookback_algorithm.IsFullyStable(0.02))
    self.assertTrue(lookback_algorithm.IsFullyStable(-1))

  def testBisectPoint(self):
    self.assertEqual(0, lookback_algorithm.BisectPoint(0, 1))
    self.assertEqual(1, lookback_algorithm.BisectPoint(0, 2))
    self.assertEqual(3, lookback_algorithm.BisectPoint(1, 5))
    self.assertEqual(1, lookback_algorithm.BisectPoint(1, 1))

  def testGetBisectRange(self):
    self.assertEqual(
        (90, 91),
        lookback_algorithm._GetBisectRange(
            [DataPoint.Create(commit_position=90, pass_rate=1.0),
             DataPoint.Create(commit_position=91, pass_rate=0.9)], _SETTINGS))
    self.assertEqual((92, 95),
                     lookback_algorithm._GetBisectRange([
                         DataPoint.Create(commit_position=90, pass_rate=1.0),
                         DataPoint.Create(commit_position=91, pass_rate=0.9),
                         DataPoint.Create(commit_position=92, pass_rate=1.0),
                         DataPoint.Create(commit_position=95, pass_rate=0.6),
                     ], _SETTINGS))
    self.assertEqual((94, 95),
                     lookback_algorithm._GetBisectRange([
                         DataPoint.Create(commit_position=90, pass_rate=1.0),
                         DataPoint.Create(commit_position=91, pass_rate=0.9),
                         DataPoint.Create(commit_position=92, pass_rate=1.0),
                         DataPoint.Create(commit_position=93, pass_rate=0.6),
                         DataPoint.Create(commit_position=94, pass_rate=0.0),
                         DataPoint.Create(commit_position=95, pass_rate=0.9),
                         DataPoint.Create(commit_position=96, pass_rate=0.8)
                     ], _SETTINGS))

  def testBisectNextCommitPosition(self):
    self.assertEqual(
        (95, None),
        lookback_algorithm._Bisect(
            [DataPoint.Create(commit_position=90, pass_rate=1.0),
             DataPoint.Create(commit_position=100, pass_rate=0.9)], _SETTINGS))

  def testBisectFinished(self):
    self.assertEqual(
        (None, 91),
        lookback_algorithm._Bisect(
            [DataPoint.Create(commit_position=90, pass_rate=1.0),
             DataPoint.Create(commit_position=91, pass_rate=0.9)], _SETTINGS))

  def testShouldRunBisect(self):
    self.assertFalse(lookback_algorithm._ShouldRunBisect(None, 1))
    self.assertFalse(lookback_algorithm._ShouldRunBisect(1, None))
    self.assertTrue(lookback_algorithm._ShouldRunBisect(1, 2))

  def testGetNextCommitPositionBisect(self):
    data_points = [DataPoint.Create(commit_position=90, pass_rate=1.0),
                   DataPoint.Create(commit_position=100, pass_rate=0.9)]

    self.assertEqual((95, None),
                     lookback_algorithm.GetNextCommitPosition(
                         data_points, _SETTINGS, 90, 100))

  @mock.patch.object(lookback_algorithm, '_DetermineNextCommitPosition')
  def testGetNextCommitPositionLookbackAlgorithm(self,
                                                 mocked_search):
    data_points = [DataPoint.Create(commit_position=90, pass_rate=1.0),
                   DataPoint.Create(commit_position=100, pass_rate=0.9)]

    lookback_algorithm.GetNextCommitPosition(data_points, _SETTINGS, None, None)
    self.assertTrue(mocked_search.called)

