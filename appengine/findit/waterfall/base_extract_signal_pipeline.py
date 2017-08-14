# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.api.urlfetch import ResponseTooLargeError

from gae_libs.http.http_client_appengine import HttpClientAppengine
from gae_libs.pipeline_wrapper import BasePipeline
from model.wf_analysis import WfAnalysis
from waterfall import buildbot


def ExtractStorablePortionOfLog(log_data, from_ninja_output=False):
  # For the log of a failed step in a build, the error messages usually show
  # up at the end of the whole log. So if the log is too big to fit into a
  # datastore entity, it's safe to just save the ending portion of the log.
  if len(log_data) <= BaseExtractSignalPipeline.LOG_DATA_BYTE_LIMIT:
    return log_data
  if from_ninja_output:
    return ''

  lines = log_data.split('\n')
  size = 0
  for line_index in reversed(range(len(lines))):
    size += len(lines[line_index]) + 1
    if size > BaseExtractSignalPipeline.LOG_DATA_BYTE_LIMIT:
      return '\n'.join(lines[line_index + 1:])
  else:
    return log_data  # pragma: no cover - this won't be reached.


def GetStdoutLog(master_name, builder_name, build_number, step_name,
                 http_client):
  try:
    return buildbot.GetStepLog(master_name, builder_name, build_number,
                               step_name, http_client)

  except ResponseTooLargeError:  # pragma: no cover.
    logging.exception('Log of step "%s" is too large for urlfetch.', step_name)
    # If the stdio log of a step is too large, we don't want to pull
    # it again in next run, because that might lead to DDoS to the
    # master.
    return 'Stdio log is too large for urlfetch.'


def _GetSignals(failure_info, http_client):  # Unused Argument - pylint: disable=W0612,W0613
  raise NotImplementedError('_GetSignals should be implemented in child class.')


def SaveSignalInAnalysis(master_name, builder_name, build_number, signals):
  """Saves signals in analysis in case heuristic pipeline aborts."""
  analysis = WfAnalysis.Get(master_name, builder_name, build_number)
  analysis.signals = signals
  analysis.put()


class BaseExtractSignalPipeline(BasePipeline):
  """A pipeline to extract failure signals from each failed step."""

  HTTP_CLIENT = HttpClientAppengine()

  def _CanRunPipeline(self, failure_info):
    """Checks if can run extract signal pipeline.

    Can run extract signal pipeline if:
      1. There are failed steps;
      2. There is chromium revision for the build.
    """
    return failure_info['failed'] and failure_info['chromium_revision']

  # Limit stored log data to 1000 KB, because a datastore entity has a size
  # limit of 1 MB. And Leave 24 KB for other possible usage later.
  # The stored log data in datastore will be compressed with gzip, backed by
  # zlib. With the minimum compress level, the log data will usually be reduced
  # to less than 20%. So for uncompressed data, a safe limit could 4000 KB.
  LOG_DATA_BYTE_LIMIT = 4000 * 1024

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, failure_info):
    """Extracts failure signals from failed steps.

    Args:
      failure_info (dict): Output of pipeline DetectFirstFailurePipeline.run().

    Returns:
      A dict like below:
      {
        'step_name1': waterfall.failure_signal.FailureSignal.ToDict(),
        ...
      }
    """
    raise NotImplementedError('run should be implemented in child class.')
