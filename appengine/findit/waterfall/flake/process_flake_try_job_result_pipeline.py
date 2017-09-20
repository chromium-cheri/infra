# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from google.appengine.ext import ndb

from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.pipeline_wrapper import BasePipeline
from libs import analysis_status
from model.flake.master_flake_analysis import DataPoint
from waterfall import swarming_util


def _GetSwarmingTaskIdForTryJob(report, revision, step_name, test_name):
  """Check json output for each task and return id of the one with test result.
  """
  if not report:
    return None

  http_client = HttpClientAppengine()

  step_result = report.get('result', {}).get(revision, {}).get(step_name, {})
  pass_fail_counts = step_result.get('pass_fail_counts', {}).get(test_name)
  task_ids = step_result.get('step_metadata', {}).get('swarm_task_ids', [])

  if len(task_ids) == 1:
    return task_ids[0]

  if not pass_fail_counts:
    # Either the test does not exist or something is wrong.
    return task_ids[0] if task_ids else None

  for task_id in task_ids:
    output_json = swarming_util.GetIsolatedOutputForTask(task_id, http_client)
    if output_json:
      for data in output_json.get('per_iteration_data', []):
        # If this task doesn't have result, per_iteration_data will look like
        # [{}, {}, ...]
        if data:
          return task_id

  return None


def _CheckSwarmingTaskForError(task_id):
  """Checks a swarming task's outcome and deduces if an error occurred."""
  http_client = HttpClientAppengine()
  error = {
      'message': 'Failed to validate swarming task output',
      'reason': 'unknown',
  }

  # Task ID must exist.
  if task_id is None:
    # The task id is required to generate a well-formed data point.
    error['reason'] = 'Failed to retrieve swarming task id'
    return error

  # Swarming task result must be availalbe.
  json_data, _ = swarming_util.GetSwarmingTaskResultById(task_id, http_client)

  if not json_data:
    error['reason'] = 'Failed to get swarming task result'
    return error

  # Swarming task state must be available.
  task_state = json_data.get('state')
  if task_state is None:
    error['reason'] = 'Unable to determine swarming task state'
    return error

  # Swarming task must be 'COMPLETED'.
  if task_state != swarming_util.STATE_COMPLETED:
    error['message'] = 'Task did not complete successfully'
    error['reason'] = task_state
    return error

  # 'outputs_ref' must be avialble in the task
  outputs_ref = json_data.get('outputs_ref')
  if not outputs_ref:
    error['reason'] = 'outputs_ref missing from swarming task data'
    return error

  # Swarming task failure log must be available.
  output_json, _ = swarming_util.GetSwarmingTaskFailureLog(
      outputs_ref, http_client)

  if not output_json:
    error['reason'] = 'Failed to get swarming task failure log'
    return error

  # 'per_iteration_data' must be available. This may be missing if an exception
  # occurred in the underlying runner script that swarming called into to
  # perform the test execution.
  if not output_json.get('per_iteration_data'):
    error['reason'] = ('per_iteration_data is empty or missing from swarming '
                       'task failure log')
    return error

  # No error detected.
  return None


class ProcessFlakeTryJobResultPipeline(BasePipeline):
  """A pipeline for processing a flake try job result."""

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, revision, commit_position, try_job_result, urlsafe_try_job_key,
          urlsafe_flake_analysis_key):
    """Extracts pass rate information and updates flake analysis.

    Args:
      revision (str): The git hash the try job was run against.
      commit_position (int): The commit position corresponding to |revision|.
      try_job_result (dict): The result dict reported by buildbucket.
          Example:
          {
              'metadata': {},
              'result': {
                  'cafed52c5f3313646b8e04e05601b5cb98f305b3': {
                      'browser_tests': {
                          'status': 'failed',
                          'failures': ['TabCaptureApiTest.FullscreenEvents'],
                          'valid': True,
                          'pass_fail_counts': {
                              'TabCaptureApiTest.FullscreenEvents': {
                                  'pass_count': 28,
                                  'fail_count': 72
                              }
                          },
                          'step_metadata': {
                              'swarm_task_ids': [],
                              ...
                          }
                      }
                  }
              }
          }
      urlsafe_try_job_key (str): The urlsafe key to the corresponding try job
          entity.
      urlsafe_flake_analysis_key (str): The urlsafe key for the master flake
          analysis entity to be updated.
    """
    flake_analysis = ndb.Key(urlsafe=urlsafe_flake_analysis_key).get()
    try_job = ndb.Key(urlsafe=urlsafe_try_job_key).get()
    assert flake_analysis
    assert try_job

    try_job.status = analysis_status.COMPLETED
    try_job.put()

    step_name = flake_analysis.canonical_step_name
    test_name = flake_analysis.test_name
    result = try_job_result['report']['result'][revision]

    if isinstance(result, basestring):
      # Result is a string 'infra failed'. Try job failed.
      return

    task_id = _GetSwarmingTaskIdForTryJob(
        try_job.flake_results[-1].get('report'), revision, step_name, test_name)

    # Check the try job result for errors and bail out if detected.
    error = _CheckSwarmingTaskForError(task_id)
    if error:
      try_job.error = error
      try_job.put()
      return

    pass_fail_counts = result[step_name].get('pass_fail_counts', {})

    if pass_fail_counts:
      test_results = pass_fail_counts[test_name]
      pass_count = test_results['pass_count']
      fail_count = test_results['fail_count']
      tries = pass_count + fail_count
      pass_rate = float(pass_count) / tries
    else:
      # Test does not exist.
      pass_rate = -1
      tries = 0

    data_point = DataPoint()
    data_point.commit_position = commit_position
    data_point.git_hash = revision
    data_point.pass_rate = pass_rate
    data_point.try_job_url = try_job.flake_results[-1].get('url')
    data_point.iterations = tries
    data_point.task_id = task_id
    flake_analysis.data_points.append(data_point)
    flake_analysis.put()
