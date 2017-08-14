# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import cStringIO
import json
import logging

from common.waterfall import failure_type
from gae_libs.pipeline_wrapper import pipeline
from model.wf_step import WfStep
from waterfall import base_extract_signal_pipeline
from waterfall import buildbot
from waterfall import extractors
from waterfall import waterfall_config
from waterfall.base_extract_signal_pipeline import BaseExtractSignalPipeline
from waterfall.failure_signal import FailureSignal


def _GetReliableTestFailureLog(gtest_result):
  """Analyze the archived gtest json results and extract reliable failures.

  Args:
    gtest_result (str): A JSON file for failed step log.

  Returns:
    A string contains the names of reliable test failures and related
    log content.
    If gtest_results in gtest json result is 'invalid', we will return
    'invalid' as the result.
    If we find out that all the test failures in this step are flaky, we will
    return 'flaky' as result.
  """
  step_failure_data = json.loads(gtest_result)

  if step_failure_data['gtest_results'] == 'invalid':  # pragma: no cover
    return 'invalid'

  sio = cStringIO.StringIO()
  for iteration in step_failure_data['gtest_results']['per_iteration_data']:
    for test_name in iteration.keys():
      is_reliable_failure = True

      for test_run in iteration[test_name]:
        # We will ignore the test if some of the attempts were success.
        if test_run['status'] == 'SUCCESS':
          is_reliable_failure = False
          break

      if is_reliable_failure:  # all attempts failed
        for test_run in iteration[test_name]:
          sio.write(base64.b64decode(test_run['output_snippet_base64']))

  failed_test_log = sio.getvalue()
  sio.close()

  if not failed_test_log:
    return 'flaky'

  return failed_test_log


def _GetFailureLog(master_name, builder_name, build_number, step_name,
                   http_client):
  failure_log = None

  step = (WfStep.Get(master_name, builder_name, build_number, step_name) or
          WfStep.Create(master_name, builder_name, build_number, step_name))
  if step.log_data:
    failure_log = step.log_data
  else:
    gtest_result = buildbot.GetGtestResultLog(master_name, builder_name,
                                              build_number, step_name)
    if gtest_result:
      failure_log = _GetReliableTestFailureLog(gtest_result)

    if gtest_result is None or failure_log == 'invalid':
      failure_log = base_extract_signal_pipeline.GetStdoutLog(
          master_name, builder_name, build_number, step_name, http_client)

    if not failure_log:  # pragma: no cover
      raise pipeline.Retry('Failed to pull stdio of step %s of master %s' %
                           (step_name, master_name))

    step.log_data = base_extract_signal_pipeline.ExtractStorablePortionOfLog(
        failure_log)
    try:
      step.put()
    except Exception as e:  # pragma: no cover
      # Sometimes, the step log is too large to save in datastore.
      logging.exception(e)

  return failure_log


def _GetSignals(failure_info, http_client):
  signals = {}
  master_name = failure_info['master_name']
  builder_name = failure_info['builder_name']
  build_number = failure_info['build_number']

  for step_name in failure_info.get('failed_steps', []):
    if not waterfall_config.StepIsSupportedForMaster(step_name, master_name):
      # Bail out if the step is not supported.
      continue
    failure_log = _GetFailureLog(master_name, builder_name, build_number,
                                 step_name, http_client)

    step = WfStep.Get(master_name, builder_name, build_number, step_name)
    if step.isolated:
      try:
        json_failure_log = (json.loads(failure_log)
                            if failure_log != 'flaky' else {})
      except ValueError:  # pragma: no cover
        json_failure_log = {}
        logging.warning('failure_log %s is not valid JSON.' % failure_log)

      signals[step_name] = {'tests': {}}
      step_signal = FailureSignal()

      for test_name, test_failure_log in json_failure_log.iteritems():
        signals[step_name]['tests'][test_name] = extractors.ExtractSignal(
            master_name, builder_name, step_name, test_name,
            base64.b64decode(test_failure_log)).ToDict()

        # Save signals in test failure log to step level.
        step_signal.MergeFrom(signals[step_name]['tests'][test_name])

      signals[step_name]['files'] = step_signal.files
      signals[step_name]['keywords'] = step_signal.keywords
    else:
      signals[step_name] = extractors.ExtractSignal(
          master_name, builder_name, step_name, None, failure_log).ToDict()

    base_extract_signal_pipeline.SaveSignalInAnalysis(master_name, builder_name,
                                                      build_number, signals)

  return signals


class TestExtractSignalPipeline(BaseExtractSignalPipeline):
  """A pipeline to extract failure signals from failed compile step."""

  def _CanRunPipeline(self, failure_info):
    return (failure_info.get('failure_type') == failure_type.TEST and super(
        TestExtractSignalPipeline, self)._CanRunPipeline(failure_info))

  def run(self, failure_info):
    """Extracts failure signals from failed test steps.

    Args:
      failure_info (dict): Output of pipeline DetectFirstFailurePipeline.run().

    Returns:
      A dict like below:
      {
        'step_name1': waterfall.failure_signal.FailureSignal.ToDict(),
        ...
      }
    """

    if not self._CanRunPipeline(failure_info):
      return {}
    return _GetSignals(failure_info, self.HTTP_CLIENT)
