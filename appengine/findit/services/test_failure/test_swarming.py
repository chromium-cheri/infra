# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from common.findit_http_client import FinditHttpClient
from infra_api_clients.swarming import swarming_util
from libs import analysis_status
from model.wf_swarming_task import WfSwarmingTask
from services import constants
from services import monitoring
from services import swarmed_test_util
from services import swarming
from waterfall import waterfall_config


def NeedANewSwarmingTask(master_name, builder_name, build_number, step_name,
                         force):
  """Checks if a WfSwarmingTask for the given params exists, or creates it."""
  swarming_task = WfSwarmingTask.Get(master_name, builder_name, build_number,
                                     step_name)

  if not swarming_task:
    swarming_task = WfSwarmingTask.Create(master_name, builder_name,
                                          build_number, step_name)
    swarming_task.status = analysis_status.PENDING
    swarming_task.put()
    return True, swarming_task.key.urlsafe()

  if force:
    swarming_task.Reset()
    swarming_task.put()
    return True, swarming_task.key.urlsafe()

  # TODO(http://crbug.com/585676): Rerun the Swarming task if it runs into
  # unexpected infra errors.
  return False, swarming_task.key.urlsafe()


def CreateNewSwarmingTaskRequest(runner_id, ref_task_id, ref_request,
                                 master_name, builder_name, build_number,
                                 step_name, tests, iterations):
  new_request = swarming.CreateNewSwarmingTaskRequestTemplate(
      runner_id,
      ref_task_id,
      ref_request,
      master_name,
      builder_name,
      step_name,
      tests,
      iterations,
      use_new_pubsub=True)

  # Add additional tags.
  new_request.tags.append('ref_task_id:%s' % ref_task_id)
  new_request.tags.append('purpose:identify-flake')
  new_request.tags.append('ref_buildnumber:%s' % build_number)
  return new_request


def TriggerSwarmingTask(run_swarming_task_parameters, runner_id):
  """Triggers a swarming rerun for the given tests in a given build."""

  master_name, builder_name, build_number = (
      run_swarming_task_parameters.build_key.GetParts())
  step_name = run_swarming_task_parameters.step_name
  tests = run_swarming_task_parameters.tests

  assert tests, 'No tests to trigger swarming task for.'
  http_client = FinditHttpClient()

  # 1. Retrieve Swarming task parameters from a given Swarming task id.
  ref_task_id, ref_request = swarming.GetReferredSwarmingTaskRequestInfo(
      master_name, builder_name, build_number, step_name, http_client)

  # 2. Update/Overwrite parameters for the re-run.
  iterations_to_rerun = waterfall_config.GetSwarmingSettings().get(
      'iterations_to_rerun')
  new_request = CreateNewSwarmingTaskRequest(
      runner_id, ref_task_id, ref_request, master_name, builder_name,
      build_number, step_name, tests, iterations_to_rerun)

  # 3. Trigger a new Swarming task to re-run the failed tests.
  task_id, _ = swarming_util.TriggerSwarmingTask(swarming.SwarmingHost(),
                                                 new_request, http_client)

  if task_id:  # pragma: no branch.
    # 4. Update swarming task.
    OnSwarmingTaskTriggered(master_name, builder_name, build_number, step_name,
                            tests, task_id, iterations_to_rerun, new_request)

  return task_id


def OnSwarmingTaskTriggered(master_name, builder_name, build_number, step_name,
                            tests, task_id, iterations_to_rerun, new_request):
  task = WfSwarmingTask.Get(master_name, builder_name, build_number, step_name)
  assert task
  swarmed_test_util.OnSwarmingTaskTriggered(task, task_id, tests,
                                            iterations_to_rerun, new_request)
  monitoring.OnSwarmingTaskStatusChange('trigger', 'identify-flake')


def OnSwarmingTaskTimeout(run_swarming_task_params, task_id):
  master_name, builder_name, build_number = (
      run_swarming_task_params.build_key.GetParts())
  step_name = run_swarming_task_params.step_name
  task = WfSwarmingTask.Get(master_name, builder_name, build_number, step_name)
  assert task
  swarmed_test_util.OnSwarmingTaskTimeout(task, task_id)


def OnSwarmingTaskCompleted(task, output_json):
  swarmed_test_util.OnSwarmingTaskCompleted(task, output_json)
  return True


def OnSwarmingTaskStateChanged(run_swarming_task_parameters, task_id):
  master_name, builder_name, build_number = (
      run_swarming_task_parameters.build_key.GetParts())
  step_name = run_swarming_task_parameters.step_name
  task = WfSwarmingTask.Get(master_name, builder_name, build_number, step_name)
  assert task

  task_state, output_json, error = swarmed_test_util.GetSwarmingTaskData(
      task_id)
  if not task_state:
    # Error when get task state. Should wait for next callback or timeout task.
    swarmed_test_util.OnSwarmingTaskError(task, error, False)
  elif task_state == constants.STATE_COMPLETED and output_json:
    return OnSwarmingTaskCompleted(task, output_json)
  elif task_state in constants.STATE_NOT_STOP:
    if task_state == constants.STATE_RUNNING:  # pragma: no branch
      swarmed_test_util.OnSwarmingTaskRunning(task)
  else:
    # Handles error.
    return swarmed_test_util.OnSwarmingTaskError(task, error)
