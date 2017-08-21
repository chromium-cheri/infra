# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from common import constants
from gae_libs.pipeline_wrapper import pipeline_handlers
from libs import analysis_status
from libs import time_util
from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from model.wf_swarming_task import WfSwarmingTask

from waterfall.flake import confidence
from waterfall import swarming_util
from waterfall.flake import flake_constants
from waterfall.flake import flake_analysis_util
from waterfall.flake import lookback_algorithm
from waterfall.flake import find_true_pass_rate_pipeline

from waterfall.flake.analyze_flake_for_build_number_pipeline import (
    AnalyzeFlakeForBuildNumberPipeline)
from waterfall.flake.find_true_pass_rate_pipeline import (
    FindTruePassRatePipeline)
from waterfall.flake.update_flake_bug_pipeline import UpdateFlakeBugPipeline
from waterfall.test import wf_testcase
from waterfall.test.wf_testcase import DEFAULT_CONFIG_DATA


class FindTruePassRatePipelineTest(wf_testcase.WaterfallTestCase):
  app_module = pipeline_handlers._APP

  @mock.patch.object(
      find_true_pass_rate_pipeline, '_HasPassRateConverged', return_value=True)
  @mock.patch.object(
      flake_analysis_util, 'EstimateSwarmingTaskTimeout', return_value=60)
  @mock.patch.object(
      flake_analysis_util,
      'CalculateNumberOfIterationsToFitSwarmingTask',
      return_value=60)
  def testFindTruePassRatePipeline(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    rerun = False
    iterations = 60
    timeout = 3600

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.algorithm_parameters = DEFAULT_CONFIG_DATA['check_flake_settings']
    analysis.put()

    self.MockPipeline(
        AnalyzeFlakeForBuildNumberPipeline,
        '',
        expected_args=[
            analysis.key.urlsafe(), build_number, iterations, timeout
        ],
        expected_kwargs={'rerun': rerun})

    pipeline_job = FindTruePassRatePipeline(analysis.key.urlsafe(),
                                            build_number)
    pipeline_job.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()

  @mock.patch.object(
      find_true_pass_rate_pipeline,
      '_HasPassRateConverged',
      side_effect=[False, True])
  @mock.patch.object(
      flake_analysis_util, 'EstimateSwarmingTaskTimeout', return_value=60)
  @mock.patch.object(
      flake_analysis_util,
      'CalculateNumberOfIterationsToFitSwarmingTask',
      return_value=60)
  def testFindTruePassRatePipelineWithRepeat(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    rerun = False
    iterations = 60
    timeout = 3600

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.algorithm_parameters = DEFAULT_CONFIG_DATA['check_flake_settings']
    analysis.put()

    self.MockPipeline(
        AnalyzeFlakeForBuildNumberPipeline,
        '',
        expected_args=[
            analysis.key.urlsafe(), build_number, iterations, timeout
        ],
        expected_kwargs={'rerun': rerun})

    pipeline_job = FindTruePassRatePipeline(analysis.key.urlsafe(),
                                            build_number)
    pipeline_job.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()

  def testFindTruePassRatePipelineMaxIterationsReached(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.data_points = [
        DataPoint.Create(build_number, 1, 'task_id', iterations=401)
    ]
    analysis.algorithm_parameters = DEFAULT_CONFIG_DATA['check_flake_settings']
    analysis.put()

    pipeline_job = FindTruePassRatePipeline(analysis.key.urlsafe(),
                                            build_number)
    pipeline_job.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()

  def testFindTruePassRatePipelineMaxRetriesReached(self, *_):
    master_name = 'm'
    builder_name = 'b'
    build_number = 100
    step_name = 's'
    test_name = 't'

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.status = analysis_status.PENDING
    analysis.number_of_swarming_task_failures = 10
    analysis.algorithm_parameters = DEFAULT_CONFIG_DATA['check_flake_settings']
    analysis.put()

    task = FlakeSwarmingTask.Create(master_name, builder_name, build_number,
                                    step_name, test_name)
    task.status = analysis_status.ERROR
    task.put()

    pipeline_job = FindTruePassRatePipeline(analysis.key.urlsafe(),
                                            build_number)
    pipeline_job.start(queue_name=constants.DEFAULT_QUEUE)
    self.execute_queued_tasks()
    self.assertEqual(analysis_status.ERROR, analysis.status)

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
    analysis.algorithm_parameters = DEFAULT_CONFIG_DATA['check_flake_settings']

    expected_error_json = {
        'error': 'Swarming task failed',
        'message': 'The last swarming task did not complete as expected'
    }
    find_true_pass_rate_pipeline._UpdateAnalysisWithSwarmingTaskError(
        task, analysis)
    self.assertEqual(expected_error_json, analysis.error)
    self.assertEqual(analysis_status.ERROR, analysis.status)

  def testHasPassRateConverged(self):
    self.assertFalse(
        find_true_pass_rate_pipeline._HasPassRateConverged(None, None))
    self.assertFalse(
        find_true_pass_rate_pipeline._HasPassRateConverged(None, 1))
    self.assertFalse(
        find_true_pass_rate_pipeline._HasPassRateConverged(1, None))
    self.assertFalse(find_true_pass_rate_pipeline._HasPassRateConverged(1, 0))
    self.assertFalse(find_true_pass_rate_pipeline._HasPassRateConverged(0, 1))
    self.assertFalse(
        find_true_pass_rate_pipeline._HasPassRateConverged(.2, .15))
    self.assertFalse(
        find_true_pass_rate_pipeline._HasPassRateConverged(.15, .2))
    self.assertTrue(
        find_true_pass_rate_pipeline._HasPassRateConverged(.2, .151))
    self.assertTrue(
        find_true_pass_rate_pipeline._HasPassRateConverged(.151, .2))
