# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import logging
import time

from google.appengine.api import taskqueue

from common import exceptions
from gae_libs.pipelines import AsynchronousPipeline
from gae_libs.pipelines import pipeline
from services import try_job as try_job_service
from services.compile_failure import compile_try_job
from services.parameters import CompileTryJobResult
from services.parameters import RunCompileTryJobParameters


class RunCompileTryJobPipeline(AsynchronousPipeline):
  """A pipeline for scheduling and monitoring a try job and
     recording results when it's done."""

  input_type = RunCompileTryJobParameters
  output_type = CompileTryJobResult

  auth_scope = 'pubsub'
  user_id = 'buildbucket'

  def TimeoutSeconds(self):
    return 10 * 60 * 60  # 10 hours. This will enable a timeout callback.

  def OnTimeout(self, arg, parameters):
    try_job_id = parameters['try_job_id']
    try_job_service.OnTryJobTimeout(try_job_id)

  def RunImpl(self, run_try_job_params):
    if self.GetCallbackParameters().get('try_job_id'):
      # For idempotent operation.
      logging.warning('RunImpl invoked again after try job is scheduled.')
      return

    try_job_id = compile_try_job.ScheduleCompileTryJob(
        run_try_job_params, self.pipeline_id)
    if not try_job_id:
      # Retry upon failure.
      raise pipeline.Retry('Failed to schedule a try job for %s/%s/%d.' %
                           run_try_job_params.build_key.GetParts())

    self.SaveCallbackParameters({ 'try_job_id': try_job_id })

  def CallbackImpl(self, run_try_job_params, parameters):
    """Updates the TryJobData entity with status from Buildbucket."""
    try_job_id = parameters['try_job_id']
    build_json = json.loads(parameters['build_json'])
    try:
      result = try_job_service.OnTryJobStateChanged(try_job_id, build_json)
      return (None, result is not None, result)
    except exceptions.RetryException as e:  # Indicate an error to retry.
      return ('Error on updating try-job result: %s' % e.message, False, None)
