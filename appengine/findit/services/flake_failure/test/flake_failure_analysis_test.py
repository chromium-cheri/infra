# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import copy
import mock

from libs import analysis_status
from model.flake.master_flake_analysis import DataPoint
from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from services.flake_failure import flake_failure_analysis
from services.flake_failure import flake_failure_constants
from waterfall.test import wf_testcase
from waterfall.test.wf_testcase import DEFAULT_CONFIG_DATA


class FlakeFailureAnalysisTest(wf_testcase.WaterfallTestCase):

  def testUpdateIterationsToRerunNoIterationsToUpdate(self):
    master_name = 'm'
    builder_name = 'b'
    master_build_number = 100
    step_name = 's'
    test_name = 't'
    analysis = MasterFlakeAnalysis.Create(
        master_name, builder_name, master_build_number, step_name, test_name)
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.Save()

    flake_failure_analysis.UpdateIterationsToRerun(analysis, None)
    self.assertEqual(analysis.algorithm_parameters,
                     DEFAULT_CONFIG_DATA['check_flake_settings'])

  def testUpdateIterationsToRerun(self):
    master_name = 'm'
    builder_name = 'b'
    master_build_number = 100
    step_name = 's'
    test_name = 't'
    analysis = MasterFlakeAnalysis.Create(
        master_name, builder_name, master_build_number, step_name, test_name)
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.Save()

    iterations_to_rerun = 100

    flake_failure_analysis.UpdateIterationsToRerun(analysis,
                                                   iterations_to_rerun)
    self.assertEqual(
        analysis.algorithm_parameters['swarming_rerun']['iterations_to_rerun'],
        iterations_to_rerun)
    self.assertEqual(
        analysis.algorithm_parameters['try_job_rerun']['iterations_to_rerun'],
        iterations_to_rerun)

  def testGetIterationsToRerun(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 100, 's', 't')
    analysis.algorithm_parameters = {
        'swarming_rerun': {
            'iterations_to_rerun': 1
        }
    }
    self.assertEqual(1,
                     flake_failure_analysis.GetIterationsToRerun(
                         None, analysis))
    self.assertEqual(2, flake_failure_analysis.GetIterationsToRerun(
        2, analysis))

  def testEstimateSwarmingIterationTimeoutWithAnalysisWithNoDataPoints(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(analysis)

    self.assertEqual(timeout, 120)

  def testCalculateNumberOfIterationsToRunWithinTimeout(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    iterations = 60
    timeout_per_test = 60
    self.assertEqual(
        flake_failure_analysis.CalculateNumberOfIterationsToRunWithinTimeout(
            analysis, iterations, timeout_per_test), 60)

  def testCalculateNumberOfIterationsToRunWithinTimeoutWithZero(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    iterations = 60
    timeout_per_test = 10000
    self.assertEqual(
        flake_failure_analysis.CalculateNumberOfIterationsToRunWithinTimeout(
            analysis, iterations, timeout_per_test), 1)

  def testEstimateSwarmingIterationTimeoutWithAnalysisLessDataPoints(self):
    flake_task = FlakeSwarmingTask.Create('m', 'b', 100, 's', 't')
    flake_task.tries = 10
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    flake_task = FlakeSwarmingTask.Create('m', 'b', 101, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])

    analysis.data_points = [
        DataPoint.Create(build_number=100, iterations=10),
        DataPoint.Create(build_number=101, iterations=20)
    ]
    analysis.put()

    try:
      previous_cushion = (
          flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = 1
      timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(
          analysis)
    finally:
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = (
          previous_cushion)

    self.assertEqual(240, timeout)

  def testEstimateSwarmingIterationTimeoutWithDefaultTimeout(self):
    flake_task = FlakeSwarmingTask.Create('m', 'b', 100, 's', 't')
    flake_task.tries = 10
    flake_task.started_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])

    analysis.data_points = [
        DataPoint.Create(build_number=100, iterations=10),
    ]
    analysis.put()

    try:
      previous_cushion = (
          flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = 1
      timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(
          analysis)
    finally:
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = (
          previous_cushion)

    self.assertEqual(120, timeout)

  def testEstimateSwarmingIterationTimeoutCullNoneIterations(self):
    flake_task = FlakeSwarmingTask.Create('m', 'b', 101, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])

    analysis.data_points = [
        DataPoint.Create(build_number=100, iterations=None),
        DataPoint.Create(build_number=101, iterations=20)
    ]
    analysis.put()

    try:
      previous_cushion = (
          flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = 1
      timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(
          analysis)
    finally:
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = (
          previous_cushion)

    self.assertEqual(180, timeout)

  def testEstimateSwarmingIterationTimeoutWithNoneForDataPointIterations(self):
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])

    analysis.data_points = [
        DataPoint.Create(build_number=100, iterations=None),
    ]
    analysis.put()

    try:
      previous_cushion = (
          flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = 1
      timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(
          analysis)
    finally:
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = (
          previous_cushion)

    self.assertEqual(120, timeout)

  def testEstimateSwarmingIterationTimeoutWithMoreDataPointsSampleSize(self):
    flake_task = FlakeSwarmingTask.Create('m', 'b', 100, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    flake_task = FlakeSwarmingTask.Create('m', 'b', 101, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    flake_task = FlakeSwarmingTask.Create('m', 'b', 102, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    flake_task = FlakeSwarmingTask.Create('m', 'b', 103, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    flake_task = FlakeSwarmingTask.Create('m', 'b', 104, 's', 't')
    flake_task.tries = 20
    flake_task.started_time = datetime(1, 1, 1, 0, 0, 0)
    flake_task.completed_time = datetime(1, 1, 1, 1, 0, 0)
    flake_task.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.data_points = [
        DataPoint.Create(build_number=99, iterations=10),
        DataPoint.Create(build_number=100, iterations=20),
        DataPoint.Create(build_number=101, iterations=20),
        DataPoint.Create(build_number=102, iterations=20),
        DataPoint.Create(build_number=103, iterations=20),
        DataPoint.Create(build_number=104, iterations=20),
    ]  # Total should be 100 iterations.
    analysis.put()

    try:
      previous_cushion = (
          flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = 1
      timeout = flake_failure_analysis.EstimateSwarmingIterationTimeout(
          analysis)
    finally:
      flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER = (
          previous_cushion)

    # 100 iterations and 300 minutes means 3 minutes per iteration.
    self.assertEqual(180, timeout)

  def testUpdateAnalysisWithSwarmingTaskError(self):
    master_name = 'm'
    builder_name = 'b'
    master_build_number = 100
    build_number = 100
    step_name = 's'
    test_name = 't'

    task = FlakeSwarmingTask.Create(master_name, builder_name, build_number,
                                    step_name, test_name)
    task.status = analysis_status.ERROR

    analysis = MasterFlakeAnalysis.Create(
        master_name, builder_name, master_build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    expected_error_json = {
        'error': 'Swarming task failed',
        'message': 'The last swarming task did not complete as expected'
    }
    flake_failure_analysis.UpdateAnalysisWithSwarmingTaskError(task, analysis)
    self.assertEqual(expected_error_json, analysis.error)
    self.assertEqual(analysis_status.ERROR, analysis.status)

  def testHasPassRateConverged(self):
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(None, None))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(None, 1))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(1, None))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(1, 0))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(0, 1))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(.2, .15))
    self.assertFalse(flake_failure_analysis.HasPassRateConverged(.15, .2))
    self.assertTrue(flake_failure_analysis.HasPassRateConverged(.2, .151))
    self.assertTrue(flake_failure_analysis.HasPassRateConverged(.151, .2))

  def testMinimumIterationsReached(self):
    self.assertFalse(
        flake_failure_analysis.MinimumIterationsReached(None, None))
    self.assertFalse(flake_failure_analysis.MinimumIterationsReached(1, None))
    self.assertFalse(flake_failure_analysis.MinimumIterationsReached(None, 1))
    self.assertFalse(flake_failure_analysis.MinimumIterationsReached(100, 99))
    self.assertFalse(flake_failure_analysis.MinimumIterationsReached(50, 51))
    self.assertFalse(flake_failure_analysis.MinimumIterationsReached(-1, 1))
    self.assertTrue(flake_failure_analysis.MinimumIterationsReached(101, 102))
    self.assertTrue(flake_failure_analysis.MinimumIterationsReached(500, 600))

  def testCalculateRunParametersForSwarmingTask(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    self.assertEqual(
        (10, 1200),  # 10 iterations, 1200 seconds (120 seconds per iteration)
        flake_failure_analysis.CalculateRunParametersForSwarmingTask(
            analysis, 10))
    self.assertEqual(
        (30, 3600),
        flake_failure_analysis.CalculateRunParametersForSwarmingTask(
            analysis, 30))
    self.assertEqual(
        (30, 3600),
        flake_failure_analysis.CalculateRunParametersForSwarmingTask(
            analysis, 100))

  def testGetTargetIterations(self):
    self.assertEqual(0, flake_failure_analysis.GetTargetIterations(100, 100))
    self.assertEqual(10, flake_failure_analysis.GetTargetIterations(10, 20))
    self.assertEqual(35, flake_failure_analysis.GetTargetIterations(0, 100))
    self.assertEqual(35, flake_failure_analysis.GetTargetIterations(None, None))
    self.assertEqual(35, flake_failure_analysis.GetTargetIterations(1, None))
    self.assertEqual(35, flake_failure_analysis.GetTargetIterations(None, 1))

  def testTestDoesNotExist(self):
    self.assertFalse(flake_failure_analysis.TestDoesNotExist(1, 1))
    self.assertFalse(flake_failure_analysis.TestDoesNotExist(0, 1))
    self.assertFalse(flake_failure_analysis.TestDoesNotExist(None, 1))
    self.assertFalse(flake_failure_analysis.TestDoesNotExist(0, None))
    self.assertTrue(flake_failure_analysis.TestDoesNotExist(-1, 1))
    self.assertTrue(flake_failure_analysis.TestDoesNotExist(1, -1))
    self.assertTrue(flake_failure_analysis.TestDoesNotExist(None, -1))
    self.assertTrue(flake_failure_analysis.TestDoesNotExist(-1, None))

  def testCheckSwarmingTaskForError(self):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.swarming_task_attempts_for_build = 0
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.put()

    task = FlakeSwarmingTask.Create(master_name, builder_name, build_number,
                                    step_name, test_name)
    task.status = analysis_status.ERROR
    task.put()

    flake_failure_analysis.CheckSwarmingTaskForError(analysis, task)

    task = FlakeSwarmingTask.Create(master_name, builder_name, build_number,
                                    step_name, test_name)
    task.status = analysis_status.COMPLETED
    task.put()

    flake_failure_analysis.CheckSwarmingTaskForError(analysis, task)
    flake_failure_analysis.CheckSwarmingTaskForError(analysis, task)
    flake_failure_analysis.CheckSwarmingTaskForError(analysis, None)
    self.assertEqual(1, analysis.swarming_task_attempts_for_build)