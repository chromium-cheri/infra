# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from model.flake.flake_swarming_task import FlakeSwarmingTask
from model.wf_swarming_task import WfSwarmingTask
from waterfall import monitoring
from waterfall import waterfall_config
from waterfall.trigger_base_swarming_task_pipeline import(
    TriggerBaseSwarmingTaskPipeline)


# In order not to hog resources on the swarming server, set the timeout to a
# non-configurable 3 hours.
_ONE_HOUR_IN_SECONDS = 60 * 60
_MAX_TIMEOUT_SECONDS = 3 * _ONE_HOUR_IN_SECONDS


def _CanEstimateExecutionTimeFromReferenceSwarmingTask(swarming_task):
  return (swarming_task and
          not swarming_task.error and
          swarming_task.started_time and
          swarming_task.completed_time and
          swarming_task.tests_statuses and
          swarming_task.parameters and
          swarming_task.parameters.get('iterations_to_rerun'))


class TriggerFlakeSwarmingTaskPipeline(TriggerBaseSwarmingTaskPipeline):
  """A pipeline to check if selected tests of a step are flaky.

  This pipeline only supports test steps that run on Swarming and support the
  gtest filter.
  """

  def _GetArgs(self, master_name, builder_name, build_number, step_name, tests):
    test_name = tests[0]  # Only one test per pipeline.
    return (master_name, builder_name, build_number, step_name, test_name)

  # pylint: disable=arguments-differ
  def _GetSwarmingTask(self, master_name, builder_name, build_number,
                       step_name, test_name):
    # Get the appropriate kind of Swarming Task (Flake).
    swarming_task = FlakeSwarmingTask.Get(
        master_name, builder_name, build_number, step_name, test_name)
    return swarming_task

  # pylint: disable=arguments-differ
  def _CreateSwarmingTask(self, master_name, builder_name, build_number,
                          step_name, test_name):
    # Create the appropriate kind of Swarming Task (Flake).
    swarming_task = FlakeSwarmingTask.Create(
        master_name, builder_name, build_number, step_name, test_name)
    return swarming_task

  def _GetIterationsToRerun(self):
    flake_settings = waterfall_config.GetCheckFlakeSettings()
    swarming_rerun_settings = flake_settings.get('swarming_rerun', {})
    return swarming_rerun_settings.get('iterations_to_rerun', 100)

  def _GetHardTimeoutSeconds(self, master_name, builder_name, build_number,
                             step_name, iterations_to_rerun):
    flake_settings = waterfall_config.GetCheckFlakeSettings()
    flake_swarming_settings = flake_settings.get('swarming_rerun', {})
    reference_task = WfSwarmingTask.Get(
        master_name, builder_name, build_number, step_name)

    if _CanEstimateExecutionTimeFromReferenceSwarmingTask(reference_task):
      timedelta = reference_task.completed_time - reference_task.started_time
      execution_time = timedelta.total_seconds()
      number_of_tests = len(reference_task.tests_statuses)
      number_of_iterations = reference_task.parameters['iterations_to_rerun']
      time_per_test_per_iteration = (
          execution_time / (number_of_iterations * number_of_tests))
      estimated_execution_time = (
          time_per_test_per_iteration * iterations_to_rerun)
    else:
      # Use default settings if the reference task is unavailable or malformed.
      estimated_execution_time = flake_swarming_settings.get(
          'default_per_iteration_timeout_seconds', 60) * iterations_to_rerun

    # To account for variance and pending time, use a factor of 2x estimated
    # execution time.
    estimated_time_needed = estimated_execution_time * 2

    return min(max(estimated_time_needed, _ONE_HOUR_IN_SECONDS),
               _MAX_TIMEOUT_SECONDS)

  def _OnTaskTriggered(self):  # pragma: no cover.
    monitoring.swarming_tasks.increment(
        {'operation': 'trigger', 'category': 'identify-regression-range'})

  def _GetAdditionalTags(self):  # pragma: no cover.
    return ['purpose:identify-regression-range']
