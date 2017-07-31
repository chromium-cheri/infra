# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
import copy
import mock

from common import constants
from gae_libs.pipeline_wrapper import pipeline_handlers
from libs import analysis_status

from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis

from waterfall import swarming_util
from waterfall.flake import confidence
from waterfall.flake import lookback_algorithm
from waterfall.flake.next_build_number_pipeline import NextBuildNumberPipeline
from waterfall.test import wf_testcase
from waterfall.test.wf_testcase import DEFAULT_CONFIG_DATA


class NextBuildNumberPipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  # TODO: Factor this out into flake_test_utils.
  def _GenerateDataPoint(self,
                         pass_rate=None,
                         build_number=None,
                         task_id=None,
                         try_job_url=None,
                         commit_position=None,
                         git_hash=None,
                         previous_build_commit_position=None,
                         previous_build_git_hash=None,
                         blame_list=None,
                         has_valid_artifact=True):
    data_point = DataPoint()
    data_point.pass_rate = pass_rate
    data_point.build_number = build_number
    data_point.task_id = task_id
    data_point.try_job_url = try_job_url
    data_point.commit_position = commit_position
    data_point.git_hash = git_hash
    data_point.previous_build_commit_position = previous_build_commit_position
    data_point.previous_build_git_hash = previous_build_git_hash
    data_point.blame_list = blame_list if blame_list else []
    data_point.has_valid_artifact = has_valid_artifact
    return data_point

  # TODO: Factor this out into flake_test_utils.
  def _CreateAndSaveMasterFlakeAnalysis(self, master_name, builder_name,
                                        build_number, step_name, test_name,
                                        status):
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = status
    analysis.Save()

  # TODO: Factor this out into flake_test_utils.
  def _CreateAndSaveFlakeSwarmingTask(self,
                                      master_name,
                                      builder_name,
                                      build_number,
                                      step_name,
                                      test_name,
                                      status=analysis_status.PENDING,
                                      number_of_iterations=0,
                                      error=None):
    flake_swarming_task = FlakeSwarmingTask.Create(
        master_name, builder_name, build_number, step_name, test_name)
    flake_swarming_task.status = status
    flake_swarming_task.tries = number_of_iterations
    flake_swarming_task.error = error
    flake_swarming_task.put()

    #######################################

  #          Pipeline  tests.           #
  #######################################

  @mock.patch.object(swarming_util, 'BotsAvailableForTask', return_value=True)
  def testNextBuildPipelineForNewRecursionFirstFlake(self, _):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'
    self._CreateAndSaveMasterFlakeAnalysis(
        master_name,
        builder_name,
        build_number,
        step_name,
        test_name,
        status=analysis_status.PENDING)
    self._CreateAndSaveFlakeSwarmingTask(
        master_name,
        builder_name,
        build_number,
        step_name,
        test_name,
        status=analysis_status.COMPLETED)
    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)

    data_point = DataPoint()
    data_point.pass_rate = .08
    data_point.build_number = 100
    analysis.data_points.append(data_point)
    analysis.put()

    pipeline = NextBuildNumberPipeline(analysis.key.urlsafe(), build_number,
                                       None, None, None)
    pipeline.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()

  @mock.patch.object(
      lookback_algorithm, 'GetNextRunPointNumber', return_value=(1, 1, 1))
  def testNextBuildNumberPipelineWithLowerBound(self, _):
    master_name = 'm'
    builder_name = 'b'
    master_build_number = 100
    build_number = 59
    lower_bound_build_number = 60
    step_name = 's'
    test_name = 't'
    analysis = MasterFlakeAnalysis.Create(
        master_name, builder_name, master_build_number, step_name, test_name)
    analysis.data_points = [
        self._GenerateDataPoint(pass_rate=1.0, build_number=100)
    ]
    analysis.status = analysis_status.RUNNING
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.algorithm_parameters['swarming_rerun'][
        'max_iterations_to_rerun'] = 100
    analysis.Save()

    with mock.patch.object(
        analysis,
        'GetDataPointsWithinBuildNumberRange') as mocked_range_function:
      pipeline = NextBuildNumberPipeline()
      pipeline.start_test()
      next_build_number = pipeline.run(analysis.key.urlsafe(), build_number,
                                       lower_bound_build_number, None, None)
      self.assertEqual(1, next_build_number)
      mocked_range_function.assertCalledWith(lower_bound_build_number, None)

  @mock.patch.object(
      lookback_algorithm, 'GetNextRunPointNumber', return_value=(1, 1, 1))
  def testNextBuildNumberWithUpperBound(self, _):
    master_name = 'm'
    builder_name = 'b'
    master_build_number = 100
    build_number = 111
    upper_bound_build_number = 110
    step_name = 's'
    test_name = 't'
    analysis = MasterFlakeAnalysis.Create(
        master_name, builder_name, master_build_number, step_name, test_name)
    analysis.data_points = [
        self._GenerateDataPoint(pass_rate=1.0, build_number=100)
    ]
    analysis.status = analysis_status.RUNNING
    analysis.algorithm_parameters = copy.deepcopy(
        DEFAULT_CONFIG_DATA['check_flake_settings'])
    analysis.algorithm_parameters['swarming_rerun'][
        'max_iterations_to_rerun'] = 100
    analysis.Save()

    with mock.patch.object(
        analysis,
        'GetDataPointsWithinBuildNumberRange') as mocked_range_function:
      pipeline = NextBuildNumberPipeline()
      pipeline.start_test()
      next_build_number = pipeline.run(analysis.key.urlsafe(), build_number,
                                       None, upper_bound_build_number, None)
      self.assertEqual(1, next_build_number)
      mocked_range_function.assertCalledWith(None, upper_bound_build_number)

  @mock.patch.object(
      lookback_algorithm,
      'GetNextRunPointNumber',
      return_value=(100, None, 200))
  @mock.patch.object(confidence, 'SteppinessForBuild', return_value=0.4)
  def testNextBuildPipelineForSuspectedBuildRerunStableBuild(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'
    self._CreateAndSaveMasterFlakeAnalysis(
        master_name,
        builder_name,
        build_number,
        step_name,
        test_name,
        status=analysis_status.RUNNING)
    self._CreateAndSaveFlakeSwarmingTask(
        master_name,
        builder_name,
        build_number,
        step_name,
        test_name,
        status=analysis_status.COMPLETED)
    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)

    data_point1 = DataPoint()
    data_point1.pass_rate = 0.8
    data_point1.build_number = 101
    analysis.data_points.append(data_point1)
    data_point2 = DataPoint()
    data_point2.pass_rate = 1.0
    data_point2.build_number = 100
    analysis.data_points.append(data_point2)
    analysis.put()

    pipeline = NextBuildNumberPipeline(analysis.key.urlsafe(), build_number,
                                       None, None, None)
    pipeline.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()

    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)
    self.assertEqual(
        200,
        analysis.algorithm_parameters['swarming_rerun']['iterations_to_rerun'])

    self.assertEqual(analysis_status.RUNNING, analysis.status)
