# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from common.findit_http_client import FinditHttpClient
from infra_api_clients.swarming import swarming_util
from libs import analysis_status
from model.wf_swarming_task import WfSwarmingTask
from services import monitoring
from services import swarmed_test_util
from services import swarming
from waterfall import waterfall_config


def _NeedANewSwarmingTask(master_name, builder_name, build_number, step_name,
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
  new_request = swarming.CreateNewSwarmingTaskRequest(
      runner_id,
      ref_task_id,
      ref_request,
      master_name,
      builder_name,
      build_number,
      step_name,
      tests,
      iterations,
      use_new_pubsub=True)

  # Add additional tags.
  new_request.tags.append('ref_task_id:%s' % ref_task_id)
  new_request.tags.append('purpose:identify-flake')
  return new_request


def OnTaskTriggered(urlsafe_task_key, task_id, tests, iterations_to_rerun,
                    new_request):
  swarmed_test_util.OnTaskTriggered(
      urlsafe_task_key, task_id, tests, iterations_to_rerun, new_request)
  monitoring.OnSwarmingTaskStatusChange('trigger', 'identify-flake')


def TriggerSwarmingTaskIfNeeded(runner_id,
                                master_name,
                                builder_name,
                                build_number,
                                step_name,
                                base_tests,
                                iterations_to_rerun=None,
                                force=False):
  """Triggers a swarming rerun for the given tests in a given build."""
  need_new_task, urlsafe_task_key = _NeedANewSwarmingTask(
      master_name, builder_name, build_number, step_name, force)
  if not need_new_task:
    return swarmed_test_util.GetSwarmingTaskId(urlsafe_task_key), None

  assert base_tests, 'No tests to trigger swarming task for.'
  http_client = FinditHttpClient()

  # 1. Retrieve Swarming task parameters from a given Swarming task id.
  ref_task_id, ref_request = swarming.GetReferredSwarmingTaskRequestInfo(
      master_name, builder_name, build_number, step_name, http_client)

  # 2. Update/Overwrite parameters for the re-run.
  iterations_to_rerun = (
      iterations_to_rerun or
      waterfall_config.GetSwarmingSettings().get('iterations_to_rerun'))
  new_request = CreateNewSwarmingTaskRequest(
      runner_id, ref_task_id, ref_request, master_name, builder_name,
      build_number, step_name, base_tests, iterations_to_rerun)

  # 3. Trigger a new Swarming task to re-run the failed tests.
  task_id, error = swarming_util.TriggerSwarmingTask(swarming.SwarmingHost(),
                                                     new_request, http_client)

  # 4. Update swarming task.
  OnTaskTriggered(urlsafe_task_key, task_id, base_tests,
                                    iterations_to_rerun, new_request)

  return task_id, error
