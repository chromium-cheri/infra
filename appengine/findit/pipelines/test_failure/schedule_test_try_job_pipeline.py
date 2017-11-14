# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from gae_libs.pipelines import SynchronousPipeline
from gae_libs.pipeline_wrapper import pipeline
from common.waterfall import failure_type
from pipelines.pipeline_inputs_and_outputs import (
    ScheduleTestTryJobPipelineInput)
from services import try_job as try_job_service
from services.test_failure import test_try_job
from waterfall import waterfall_config


class ScheduleTestTryJobPipeline(SynchronousPipeline):
  """A pipeline for scheduling a new try job for failed test build."""
  input_type = ScheduleTestTryJobPipelineInput
  output_type = str

  def RunImpl(self, pipeline_input):
    master_name, builder_name, build_number = (
        pipeline_input.build_key.GetValues())

    properties = test_try_job.GetBuildProperties(pipeline_input)
    additional_parameters = {'tests': pipeline_input.targeted_tests}

    tryserver_mastername, tryserver_buildername = (
        waterfall_config.GetWaterfallTrybot(master_name, builder_name,
                                            pipeline_input.force_buildbot))

    build_id, error = try_job_service.TriggerTryJob(
        master_name, builder_name, tryserver_mastername, tryserver_buildername,
        properties, additional_parameters,
        failure_type.GetDescriptionForFailureType(failure_type.TEST),
        pipeline_input.cache_name, pipeline_input.dimensions, self.pipeline_id)

    if error:  # pragma: no cover
      raise pipeline.Retry('Error "%s" occurred. Reason: "%s"' % (error.message,
                                                                  error.reason))
    try_job = try_job_service.UpdateTryJob(
        master_name, builder_name, build_number, build_id, failure_type.TEST)

    # Create a corresponding WfTryJobData entity to capture as much metadata as
    # early as possible.
    try_job_service.CreateTryJobData(build_id, try_job.key, False,
                                     bool(pipeline_input.suspected_revisions),
                                     failure_type.TEST)

    return build_id
