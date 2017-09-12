# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from common import constants
from libs import analysis_status
from libs import time_util
from model.flake.flake_swarming_task import FlakeSwarmingTask
from services.flake_failure import flake_failure_constants


def UpdateIterationsToRerun(analysis, iterations_to_rerun):
  """Updates iterations to rerun in the analaysis' algorithm parameters"""
  if not iterations_to_rerun or not analysis.algorithm_parameters:
    return

  analysis.algorithm_parameters['swarming_rerun'][
      'iterations_to_rerun'] = iterations_to_rerun

  analysis.algorithm_parameters['try_job_rerun'][
      'iterations_to_rerun'] = iterations_to_rerun

  analysis.put()


def GetIterationsToRerun(user_specified_iterations,
                         analysis,
                         source='swarming_rerun'):
  """Retrieves the iterations to rerun from the analysis' settings.

  Uses the analysis, and given source to determine the iterations to rerun
  for this specific task.

  Args:
    user_specified_iterations (int): The user specified iterations, will use
        this instead of analysis info if given.
    analysis (MasterFlakeAnalysis): Analysis to get the settings from.
    source (string): Source within the algorithm_parameters of the analysis
      to get the iterations_to_rerun. These values can only be 'swarming_rerun'
      or 'try_job_rerun'.

  Returns:
    (int) Iterations to rerun.
  """
  return user_specified_iterations or analysis.algorithm_parameters.get(
      source,
      {}).get('iterations_to_rerun',
              flake_failure_constants.DEFAULT_SWARMING_TASK_ITERATIONS_TO_RERUN)


def CalculateNumberOfIterationsToRunWithinTimeout(analysis, iterations,
                                                  timeout_per_test):
  """Calculates the number of iterations that will run in one swarming task.

  Uses the total iterations, target timeout, and the timeout per test to
  calculate the appropriate amount of test iterations to run.

  Args:
    analysis (MasterFlakeAnalysis): The analysis being run.
    iterations (int): Total number of iterations left.
    timeout_per_test (int): Time, in seconds, that each test will take.

  Returns:
    (int) Number of iterations to perform in one swarming task.
  """
  timeout_per_test = (timeout_per_test if timeout_per_test else
                      flake_failure_constants.DEFAULT_TIMEOUT_PER_TEST_SECONDS)
  timeout_per_swarming_task = analysis.algorithm_parameters.get(
      'swarming_rerun',
      {}).get('timeout_per_swarming_task_seconds',
              flake_failure_constants.DEFAULT_TIMEOUT_PER_SWARMING_TASK_SECONDS)
  target_iterations = timeout_per_swarming_task / timeout_per_test

  iterations_this_task = min(iterations, target_iterations)

  # We should never be running 0 tasks.
  return max(1, iterations_this_task)


def EstimateSwarmingIterationTimeout(analysis):
  """Estimates a timeout per iteration based on previous data points.

  Uses the amount of time previous data points at this build number took to
  estimate a timeout for an iteration.
  """
  sample_size = analysis.algorithm_parameters.get('swarming_rerun', {}).get(
      'data_point_sample_size',
      flake_failure_constants.DEFAULT_DATA_POINT_SAMPLE_SIZE)

  default_timeout_per_test = analysis.algorithm_parameters.get(
      'swarming_rerun',
      {}).get('timeout_per_test_seconds',
              flake_failure_constants.DEFAULT_TIMEOUT_PER_TEST_SECONDS)

  # Trim off the points that have None for iterations.
  # TODO(https://crbug.com/761025): Investigate and fix models missing
  # fields by the time they're saved.
  points = [
      point for point in analysis.data_points if point.iterations is not None
  ]
  last_n_points = points[-sample_size:]

  if not last_n_points:
    return default_timeout_per_test

  tasks = [
      FlakeSwarmingTask.Get(analysis.master_name, analysis.builder_name,
                            point.build_number, analysis.step_name,
                            analysis.test_name) for point in last_n_points
  ]

  assert None not in tasks
  assert len(tasks) == len(last_n_points)

  total_iterations = sum([task.tries for task in tasks])
  total_time = sum([(task.completed_time - task.started_time).total_seconds()
                    for task in tasks])

  # Set lower threshold for timeout per iteration.
  time_per_iteration = max(default_timeout_per_test,
                           total_time / total_iterations)

  return int(flake_failure_constants.SWARMING_TASK_CUSHION_MULTIPLIER *
             time_per_iteration)


def HasPassRateConverged(pass_rate_a, pass_rate_b):
  """Determines if the pass rate has converged to an acceptable level.

  Args:
    pass_rate_a (float): pass rate at one point in time.
    pass_rate_b (float): pass rate at a different point in time.

  Returns:
    True if there are sufficient iterations to determine convergence
  """
  # TODO(wylieb): Figure out if convergence percent should be configurable.
  return (pass_rate_a is not None and pass_rate_b is not None and
          abs(pass_rate_a - pass_rate_b) <
          flake_failure_constants.CONVERGENCE_PERCENT)


def MinimumIterationsReached(iterations_completed_a, iterations_completed_b):
  """Determines if the minimum iterations have been reached for this build.

  iterations_completed_a should have happened before iterations_completed_b.

  Args:
    iterations_completed_a (int): number of iterations completed for
        point a.
    iterations_completed_b (int): number of iterations completed for
        point b.
  Returns:
    True if the minimum iterations have been reached and
    iterations_completed_a < iterations_completed_b.
  """
  return (iterations_completed_a is not None and
          iterations_completed_b is not None and iterations_completed_a >
          flake_failure_constants.MINIMUM_ITERATIONS_REQUIRED_FOR_CONVERGENCE
          and iterations_completed_b > iterations_completed_a)


def CheckSwarmingTaskForError(analysis, flake_swarming_task):
  """Check the flake swarming task for error, and increment the model.

  Args:
    analysis (MasterFlakeAnalysis): The current flake analysis.
    flake_swarming_task (FlakeSwarmingTask): The swarming task to examine.
  """
  if (flake_swarming_task and
      flake_swarming_task.status == analysis_status.ERROR):
    analysis.LogInfo(
        'Swarming task attempt in error. Analysis already had %d errors' %
        analysis.swarming_task_attempts_for_build)
    analysis.swarming_task_attempts_for_build += 1
    analysis.put()


def UpdateAnalysisWithSwarmingTaskError(flake_swarming_task, analysis):
  # Report the last flake swarming task's error that it encountered.
  logging.error('Error in Swarming task %s', flake_swarming_task)

  error = flake_swarming_task.error or {
      'error': 'Swarming task failed',
      'message': 'The last swarming task did not complete as expected'
  }
  analysis.Update(
      status=analysis_status.ERROR, error=error, end_time=time_util.GetUTCNow())


def CalculateRunParametersForSwarmingTask(analysis, target_iterations):
  """Calculates and returns the iterations and timeout for swarming tasks

  Args:
    analysis (MasterFlakeAnalysis): The analysis we're getting parameters for.
    target_iterations (int): The number of iterations we'd like to run.

  Returns:
      ((int) iterations, (int) timeout) Tuple containing the iterations to run
          for this swarming task, and the timeout for that task.abs
  """
  timeout_per_test = EstimateSwarmingIterationTimeout(analysis)
  iterations_for_task = (CalculateNumberOfIterationsToRunWithinTimeout(
      analysis, target_iterations, timeout_per_test))
  time_for_task_seconds = timeout_per_test * iterations_for_task
  return (iterations_for_task, time_for_task_seconds)


def GetTargetIterations(iterations_completed, max_iterations_to_rerun):
  """Returns the number of iterations that should be run for a swarming task.

    Args:
        iterations_completed (int): the number of iterations completed at the
            current build.
        max_iterations_to_rerun (int): the maximum number of iterations to run
            for any given build.
    Returns:
      (int) The number of iterations that should be run for a swarming task.
  """
  # TODO(757920): Factor DEFAULT_ITERATIONS_PER_TASK out to config.
  if iterations_completed and max_iterations_to_rerun:
    return min(max_iterations_to_rerun - iterations_completed,
               flake_failure_constants.DEFAULT_ITERATIONS_PER_TASK)
  return flake_failure_constants.DEFAULT_ITERATIONS_PER_TASK


def TestDoesNotExist(pass_rate_a, pass_rate_b):
  """Check if the test exists, used before checking for convergence.

  Args:
    pass_rate_a (float): pass rate at one point in time.
    pass_rate_b (float): pass rate at a different point in time.

  Returns:
    True if the pass rates indicate that the tests exist, False otherwise.
  """
  return (pass_rate_a == flake_failure_constants.PASS_RATE_TEST_NOT_FOUND or
          pass_rate_b == flake_failure_constants.PASS_RATE_TEST_NOT_FOUND)