# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from common.waterfall import failure_type
from gae_libs.pipeline_wrapper import pipeline
from model.wf_step import WfStep
from waterfall import base_extract_signal_pipeline
from waterfall import buildbot
from waterfall import extractors
from waterfall import waterfall_config
from waterfall.base_extract_signal_pipeline import BaseExtractSignalPipeline


def _GetFailureLog(master_name, builder_name, build_number, step_name,
                   http_client):
  failure_log = None

  step = (WfStep.Get(master_name, builder_name, build_number, step_name) or
          WfStep.Create(master_name, builder_name, build_number, step_name))
  if step.log_data:
    failure_log = step.log_data
  else:
    from_ninja_output = False
    use_ninja_output_log = (waterfall_config.GetDownloadBuildDataSettings().get(
        'use_ninja_output_log'))
    if use_ninja_output_log:
      failure_log = buildbot.GetStepLog(master_name, builder_name, build_number,
                                        step_name, http_client,
                                        'json.output[ninja_info]')
      from_ninja_output = True
    if not failure_log:
      from_ninja_output = False
      failure_log = base_extract_signal_pipeline.GetStdoutLog(
          master_name, builder_name, build_number, step_name, http_client)

    if not failure_log:  # pragma: no cover
      raise pipeline.Retry('Failed to pull stdio of step %s of master %s' %
                           (step_name, master_name))

    step.log_data = base_extract_signal_pipeline.ExtractStorablePortionOfLog(
        failure_log, from_ninja_output)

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
  step_name = 'compile'

  failure_log = _GetFailureLog(master_name, builder_name, build_number,
                               step_name, http_client)

  signals[step_name] = extractors.ExtractSignal(
      master_name, builder_name, step_name, None, failure_log).ToDict()

  base_extract_signal_pipeline.SaveSignalInAnalysis(master_name, builder_name,
                                                    build_number, signals)

  return signals


class CompileExtractSignalPipeline(BaseExtractSignalPipeline):
  """A pipeline to extract failure signals from failed compile step."""

  def _CanRunPipeline(self, failure_info):
    return (failure_info.get('failure_type') == failure_type.COMPILE and super(
        CompileExtractSignalPipeline, self)._CanRunPipeline(failure_info))

  def run(self, failure_info):
    """Extracts failure signals from failed compile steps.

    Args:
      failure_info (dict): Output of pipeline DetectFirstFailurePipeline.run().

    Returns:
      A dict like below:
      {
        'compile': waterfall.failure_signal.FailureSignal.ToDict()
      }
    """

    if not self._CanRunPipeline(failure_info):
      return {}
    return _GetSignals(failure_info, self.HTTP_CLIENT)
