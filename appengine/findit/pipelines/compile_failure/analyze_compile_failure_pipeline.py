# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from common import constants
from gae_libs import appengine_util
from gae_libs.pipeline_wrapper import BasePipeline
from libs import analysis_status
from libs import time_util
from model.wf_analysis import WfAnalysis
from pipelines.compile_failure.detect_first_compile_failure_pipeline import (
    DetectFirstCompileFailurePipeline)
from pipelines.compile_failure.extract_signal_for_compile_pipeline import (
    ExtractSignalForCompilePipeline)
from pipelines.compile_failure import (identify_compile_failure_suspect_pipeline
                                       as suspect_pipeline)
from pipelines.compile_failure.start_compile_try_job_pipeline import (
    StartCompileTryJobPipeline)


class AnalyzeCompileFailurePipeline(BasePipeline):

  def __init__(self, master_name, builder_name, build_number,
               current_failure_info, build_completed, force):
    super(AnalyzeCompileFailurePipeline,
          self).__init__(master_name, builder_name, build_number,
                         current_failure_info, build_completed, force)
    self.master_name = master_name
    self.builder_name = builder_name
    self.build_number = build_number
    self.current_failure_info = current_failure_info
    self.build_completed = build_completed
    self.force = force

  def _HandleUnexpectedAborting(self, was_aborted):
    """Handle unexpected aborting gracefully.

    Marks the WfAnalysis status as error, indicating that it was aborted.
    If one of heuristic pipelines caused the abortion, continue try job analysis
    by start a new pipeline.

    Args:
      was_aborted (bool): True if the pipeline was aborted, otherwise False.
    """
    if not was_aborted:
      return

    analysis = WfAnalysis.Get(self.master_name, self.builder_name,
                              self.build_number)
    # Heuristic analysis could have already completed, while triggering the
    # try job kept failing and lead to the abortion.
    run_try_job = False
    if not analysis.completed:
      # Heuristic analysis is aborted.
      analysis.status = analysis_status.ERROR
      analysis.result_status = None

      if analysis.failure_info:
        # We need failure_info to run try jobs,
        # while signals is optional for compile try jobs.
        run_try_job = True
    analysis.aborted = True
    analysis.put()

    self._ContinueTryJobPipeline(run_try_job, analysis.failure_info,
                                 analysis.signals)

  def finalized(self):
    self._HandleUnexpectedAborting(self.was_aborted)

  def _ContinueTryJobPipeline(self, run_try_job, failure_info, signals):
    if not run_try_job:
      return

    try_job_pipeline = StartCompileTryJobPipeline(
        self.master_name, self.builder_name, self.build_number, failure_info,
        signals, None, self.build_completed, self.force)
    try_job_pipeline.target = appengine_util.GetTargetNameForModule(
        constants.WATERFALL_BACKEND)
    try_job_pipeline.start(queue_name=constants.DEFAULT_QUEUE)
    logging.info(
        'A try job pipeline for build %s, %s, %s starts after heuristic '
        'analysis was aborted.' % (self.master_name, self.builder_name,
                                   self.build_number))

  def _ResetAnalysis(self, master_name, builder_name, build_number):
    analysis = WfAnalysis.Get(master_name, builder_name, build_number)
    analysis.pipeline_status_path = self.pipeline_status_path()
    analysis.status = analysis_status.RUNNING
    analysis.result_status = None
    analysis.start_time = time_util.GetUTCNow()
    analysis.version = appengine_util.GetCurrentVersion()
    analysis.end_time = None
    analysis.put()

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, master_name, builder_name, build_number, current_failure_info,
          build_completed, force):
    self._ResetAnalysis(master_name, builder_name, build_number)

    # The yield statements below return PipelineFutures, which allow subsequent
    # pipelines to refer to previous output values.
    # https://github.com/GoogleCloudPlatform/appengine-pipelines/wiki/Python

    # Heuristic Approach.
    failure_info = yield DetectFirstCompileFailurePipeline(current_failure_info)
    signals = yield ExtractSignalForCompilePipeline(failure_info)
    heuristic_result = (yield
                        suspect_pipeline.IdentifyCompileFailureSuspectPipeline(
                            failure_info, signals, build_completed))

    # Try job approach.
    # Checks if first time failures happen and starts a try job if yes.
    yield StartCompileTryJobPipeline(master_name, builder_name, build_number,
                                     failure_info, signals, heuristic_result,
                                     build_completed, force)
