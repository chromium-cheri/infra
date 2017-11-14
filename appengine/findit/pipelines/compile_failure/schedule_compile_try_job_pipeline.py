# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from gae_libs.pipelines import SynchronousPipeline
from gae_libs.pipeline_wrapper import pipeline
from common.waterfall import failure_type
from model.wf_try_job import WfTryJob
from pipelines.pipeline_inputs_and_outputs import (
    ScheduleCompileTryJobPipelineInput)
from services import try_job as try_job_service
from services.compile_failure import compile_try_job
from waterfall import waterfall_config


class ScheduleCompileTryJobPipeline(SynchronousPipeline):
  """A pipeline for scheduling a new try job for failed compile build."""
  input_type = ScheduleCompileTryJobPipelineInput
  output_type = str

  def RunImpl(self, pipeline_input):
    master_name, builder_name, build_number = (
        pipeline_input.build_key.GetValues())
    properties = compile_try_job.GetBuildProperties(pipeline_input)
    additional_parameters = {'compile_targets': pipeline_input.compile_targets}
    tryserver_mastername, tryserver_buildername = (
        waterfall_config.GetWaterfallTrybot(master_name, builder_name,
                                            pipeline_input.force_buildbot))

    build_id, error = try_job_service.TriggerTryJob(
        master_name, builder_name, tryserver_mastername, tryserver_buildername,
        properties, additional_parameters,
        failure_type.GetDescriptionForFailureType(failure_type.COMPILE),
        pipeline_input.cache_name, pipeline_input.dimensions, self.pipeline_id)

    if error:  # pragma: no cover
      raise pipeline.Retry('Error "%s" occurred. Reason: "%s"' % (error.message,
                                                                  error.reason))
    try_job = WfTryJob.Get(master_name, builder_name, build_number)
    try_job.compile_results.append({'try_job_id': build_id})
    try_job.try_job_ids.append(build_id)
    try_job.put()
    try_job = try_job_service.UpdateTryJob(
        master_name, builder_name, build_number, build_id, failure_type.COMPILE)

    # Create a corresponding WfTryJobData entity to capture as much metadata as
    # early as possible.
    try_job_service.CreateTryJobData(build_id, try_job.key,
                                     bool(pipeline_input.compile_targets),
                                     bool(pipeline_input.suspected_revisions),
                                     failure_type.COMPILE)

    return build_id
