# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from common import constants
from libs import analysis_status
from libs import time_util
from gae_libs import appengine_util
from gae_libs.pipeline_wrapper import BasePipeline
from gae_libs.pipeline_wrapper import pipeline
from model.flake.flake_swarming_task import FlakeSwarmingTask
from services.flake_failure import flake_failure_analysis
from services.flake_failure import flake_failure_constants
from waterfall.flake.analyze_flake_for_build_number_pipeline import (
    AnalyzeFlakeForBuildNumberPipeline)
from waterfall.flake.save_last_attempted_swarming_task_id_pipeline import (
    SaveLastAttemptedSwarmingTaskIdPipeline)
from waterfall.flake.update_flake_analysis_data_points_pipeline import (
    UpdateFlakeAnalysisDataPointsPipeline)
from waterfall.flake.update_flake_bug_pipeline import UpdateFlakeBugPipeline
from waterfall.process_flake_swarming_task_result_pipeline import (
    ProcessFlakeSwarmingTaskResultPipeline)
from waterfall.trigger_flake_swarming_task_pipeline import (
    TriggerFlakeSwarmingTaskPipeline)


class DetermineTruePassRatePipeline(BasePipeline):
  """Determines the true pass rate at a build_number."""

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self,
          analysis_urlsafe_key,
          build_number,
          previous_pass_rate=None,
          previous_iterations_completed=None,
          rerun=False):
    """Pipeline to find the true pass rate of a test at a given build number.

    Args:
      analysis_urlsafe_key (str): A url-safe key corresponding to a
          MasterFlakeAnalysis for which this analysis represents.
      build_number (int): The build number to run.
      previous_pass_rate (float): The pass rate from a previous run of this
          pipeline.
      previous_iterations_completed (int): Number of iterations completed up
          to before the last swarming task.
      rerun (bool): Force this build to run from scratch,
          a rerun by an admin will trigger this.
    """
    analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
    assert analysis

    max_iterations_to_rerun = (analysis.algorithm_parameters.get(
        'max_iterations_to_rerun',
        flake_failure_constants.DEFAULT_MAX_ITERATIONS_TO_RERUN))

    # Extract pass rate and iterations information before running the task.
    data_point_for_build_number = (
        analysis.FindMatchingDataPointWithBuildNumber(build_number))
    pass_rate = (data_point_for_build_number.pass_rate
                 if data_point_for_build_number else None)
    iterations_completed = (data_point_for_build_number.iterations
                            if data_point_for_build_number else 0)

    # If max iterations have been performed, and the pass rate hasn't converged
    # just move on to the next build number.
    if iterations_completed >= max_iterations_to_rerun:
      analysis.LogInfo(
          'Max iterations reached for build number %d' % build_number)

      # Reset analysis after the build number has been run.
      analysis.swarming_task_attempts_for_build = 0
      analysis.put()

      return

    flake_swarming_task = FlakeSwarmingTask.Get(
        analysis.master_name, analysis.builder_name, build_number,
        analysis.step_name, analysis.test_name)

    flake_failure_analysis.CheckSwarmingTaskForError(analysis,
                                                     flake_swarming_task)

    # If there are too many swarming tasks that fail for a certain build_number
    # bail out completely.
    # TODO(757911): Factor out MAX_SWARMING_TASK_RETRIES_PER_BUILD to config.
    # TODO(757923): Add analysis-level swarming task retry limit.
    if (analysis.swarming_task_attempts_for_build >=
        flake_failure_constants.MAX_SWARMING_TASK_RETRIES_PER_BUILD):
      assert flake_swarming_task
      flake_failure_analysis.UpdateAnalysisWithSwarmingTaskError(
          flake_swarming_task, analysis)
      update_flake_bug_pipeline = UpdateFlakeBugPipeline(analysis_urlsafe_key)
      update_flake_bug_pipeline.target = appengine_util.GetTargetNameForModule(
          constants.WATERFALL_BACKEND)
      update_flake_bug_pipeline.start(queue_name=self.queue_name or
                                      constants.DEFAULT_QUEUE)
      analysis.LogError('Swarming task %s ended in error after %d attempts.' %
                        (flake_swarming_task,
                         analysis.swarming_task_attempts_for_build))
      raise pipeline.Abort()

    analysis.LogInfo(
        'Completed total %s iterations at build number %s. previous pass rate '
        'is %s, pass rate is %s' % (iterations_completed, build_number,
                                    previous_pass_rate, pass_rate))

    if flake_failure_analysis.TestDoesNotExist(previous_pass_rate, pass_rate):
      analysis.LogInfo('No test found at build number %d' % build_number)
      return
    elif (flake_failure_analysis.MinimumIterationsReached(
        previous_iterations_completed, iterations_completed) and
          flake_failure_analysis.HasPassRateConverged(previous_pass_rate,
                                                      pass_rate)):
      analysis.LogInfo(
          'Pass rate has converged for build number %d.' % build_number)

      # Reset analysis after the build number has been run.
      analysis.swarming_task_attempts_for_build = 0
      analysis.put()
      return

    # How many iterations, and the timeout for the task.
    target_iterations = flake_failure_analysis.GetTargetIterations(
        iterations_completed, max_iterations_to_rerun)
    iterations_for_task, time_for_task_seconds = (
        flake_failure_analysis.CalculateRunParametersForSwarmingTask(
            analysis, target_iterations))

    analysis.LogInfo('Running %d iterations with a %d second timeout' %
                     (iterations_for_task, time_for_task_seconds))

    # If the swarming task already exists, delete it so no caching occurs.
    if flake_swarming_task:
      flake_swarming_task.key.delete()

    # Run swarming task, aggregate results and recurse
    with pipeline.InOrder():
      yield AnalyzeFlakeForBuildNumberPipeline(
          analysis_urlsafe_key, build_number, iterations_for_task,
          time_for_task_seconds, rerun)
      yield DetermineTruePassRatePipeline(
          analysis_urlsafe_key,
          build_number,
          previous_pass_rate=pass_rate,
          previous_iterations_completed=iterations_completed,
          rerun=rerun)
