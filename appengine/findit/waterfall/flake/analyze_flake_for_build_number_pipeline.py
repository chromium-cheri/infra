# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from gae_libs.pipeline_wrapper import BasePipeline
from gae_libs.pipeline_wrapper import pipeline
from libs import analysis_status
from model.flake.flake_swarming_task import FlakeSwarmingTask
from waterfall.flake import flake_constants
from waterfall.flake.check_swarming_task_for_error_pipeline import (
    CheckSwarmingTaskForErrorPipeline)
from waterfall.flake.save_last_attempted_swarming_task_id_pipeline import (
    SaveLastAttemptedSwarmingTaskIdPipeline)
from waterfall.flake.update_flake_analysis_data_points_pipeline import (
    UpdateFlakeAnalysisDataPointsPipeline)
from waterfall.flake.update_flake_bug_pipeline import UpdateFlakeBugPipeline
from waterfall.process_flake_swarming_task_result_pipeline import (
    ProcessFlakeSwarmingTaskResultPipeline)
from waterfall.trigger_flake_swarming_task_pipeline import (
    TriggerFlakeSwarmingTaskPipeline)
from waterfall.flake.flake_analysis_util import GetIterationsToRerun


def _CalculateNumberOfIterations(analysis, iterations, timeout_per_test):
  """ Calculates the number of iterations that will run.

  Uses the total iterations, target timeout, and the timeout per test to
  calculate the appropriate amount of test iterations to run.

  Args:
    analysis (MasterFlakeAnalysis): The analysis being run.
    iterations (int): Total number of iterations left.
    timeout_per_test (int): Time, in seconds, that each test will take.

  Returns:
    (int) Number of iterations to perform this loop
  """
  timeout_per_test = (timeout_per_test if timeout_per_test else
                      flake_constants.DEFAULT_TIMEOUT_PER_TEST_SECONDS)
  timeout_per_swarming_task = analysis.algorithm_parameters.get(
      'swarming_rerun',
      {}).get('timeout_per_swarming_task_seconds',
              flake_constants.DEFAULT_TIMEOUT_PER_SWARMING_TASK_SECONDS)
  target_iterations = timeout_per_swarming_task / timeout_per_test

  iterations_this_task = min(iterations, target_iterations)
  return iterations_this_task


def _CalculateFlakeTaskTimeout(analysis):
  """Estimates a timeout based on previous data points."""
  # Check if there are no data points.
  if not len(analysis.data_points):
    return analysis.algorithm_parameters.get('swarming_rerun', {}).get(
        'timeout_per_test_seconds',
        flake_constants.DEFAULT_TIMEOUT_PER_TEST_SECONDS)

  sample_size = analysis.algorithm_parameters.get('swarming_rerun', {}).get(
      'data_point_sample_size', flake_constants.DEFAULT_DATA_POINT_SAMPLE_SIZE)
  # Gets list tail of DATA_POINT_SAMPLE_SIZE.
  points = analysis.data_points[-sample_size:]
  tasks = [
      FlakeSwarmingTask.Get(analysis.master_name, analysis.builder_name,
                            point.build_number, analysis.step_name,
                            analysis.test_name) for point in points
  ]
  time_deltas = [task.completed_time - task.started_time for task in tasks]
  time_seconds = [time_delta.seconds for time_delta in time_deltas]
  total_time = sum(time_seconds)

  cushion_multiplier = analysis.algorithm_parameters.get(
      'swarming_rerun',
      {}).get('timeout_cushion_multiplier',
              flake_constants.SWARMING_TASK_CUSHION_MULTIPLIER)
  return int(cushion_multiplier * total_time / min(sample_size, len(points)))


class AnalyzeFlakeForBuildNumberPipeline(BasePipeline):

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self,
          analysis_urlsafe_key,
          build_number,
          user_specified_iterations=None,
          rerun=False):
    """Pipeline to analyze one build number of a flake analysis.

    Args:
      analysis_urlsafe_key (str): A url-safe key corresponding to a
          MasterFlakeAnalysis for which this analysis represents.
      build_number (int): The build number to run.
      user_specified_iterations (int): The number of iterations each swarming
          task should run, as supplied by the user. If None is specified,
          Findit will decide how many iterations to rerun.
      rerun (bool): Force this build to run from scratch,
          a rerun by an admin will trigger this.
    """
    analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
    assert analysis

    iterations = GetIterationsToRerun(user_specified_iterations, analysis)
    logging.info('Running %d iterations for flake analysis %s at build %d',
                 iterations, analysis, build_number)
    remaining_iterations = iterations

    # TODO (wylieb): Sample the pass/fail percent and decide how to continue.
    with pipeline.InOrder():
      while remaining_iterations > 0:
        # Calculate the timeout per test, and use that to set the timeout
        # for the current iteration loops
        timeout_per_test = _CalculateFlakeTaskTimeout(analysis)
        iterations_for_task = _CalculateNumberOfIterations(
            analysis, remaining_iterations, timeout_per_test)
        time_for_task = timeout_per_test * iterations_for_task
        task_id = yield TriggerFlakeSwarmingTaskPipeline(
            analysis.master_name,
            analysis.builder_name,
            build_number,
            analysis.step_name, [analysis.test_name],
            iterations_for_task,
            time_for_task,
            rerun=rerun)
        yield CheckSwarmingTaskForErrorPipeline(analysis_urlsafe_key,
                                                build_number, task_id)
        yield SaveLastAttemptedSwarmingTaskIdPipeline(analysis_urlsafe_key,
                                                      task_id, build_number)
        yield ProcessFlakeSwarmingTaskResultPipeline(
            analysis.master_name, analysis.builder_name, build_number,
            analysis.step_name, task_id, analysis.build_number,
            analysis.test_name, analysis.version_number)
        yield UpdateFlakeAnalysisDataPointsPipeline(analysis_urlsafe_key,
                                                    build_number)

        remaining_iterations -= iterations_for_task
        logging.info(
            'Executed %d iterations for RecursiveFlakePipeline on '
            'MasterFlakeAnalysis %s/%s/%s/%s/%s. Remaining iterations is '
            'now %d/%d', iterations_for_task, analysis.master_name,
            analysis.builder_name, analysis.build_number, analysis.step_name,
            analysis.test_name, remaining_iterations, iterations)
    logging.info('Completed %d iterations at build number %d for analysis %s',
                 iterations, build_number, analysis)
