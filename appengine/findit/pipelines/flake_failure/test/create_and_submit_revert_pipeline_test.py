# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from common.waterfall import failure_type
from gae_libs.pipelines import pipeline_handlers
from pipelines.create_revert_cl_pipeline import (CreateRevertCLParameters,
                                                 CreateRevertCLPipeline)
from pipelines.submit_revert_cl_pipeline import (SubmitRevertCLParameters,
                                                 SubmitRevertCLPipeline)
from pipelines.flake_failure.create_and_submit_revert_pipeline import (
    CreateAndSubmitRevertInput, CreateAndSubmitRevertPipeline)
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from services import culprit_action
from services import gerrit
from services.flake_failure import flake_analysis_util
from waterfall.test.wf_testcase import WaterfallTestCase


class CreateAndSubmitRevertPipelineTest(WaterfallTestCase):

  app_module = pipeline_handlers._APP

  @mock.patch.object(
      culprit_action, 'CommitRevert', return_value=gerrit.COMMITTED)
  @mock.patch.object(
      culprit_action, 'RevertCulprit', return_value=gerrit.CREATED_BY_FINDIT)
  @mock.patch.object(
      flake_analysis_util, 'CanRevertForAnalysis', return_value=True)
  @mock.patch.object(
      flake_analysis_util, 'UnderLimitForAutorevert', return_value=True)
  def testPipelineFlow(self, under_limit, can_revert, revert_fn, commit_fn):
    build_id = 'mock_build_id'
    repo = 'chromium'
    rev = 'rev1'
    commit_position = 100

    culprit = FlakeCulprit.Create(repo, rev, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    revert_expected = CreateRevertCLParameters(
        cl_key=culprit.key.urlsafe(),
        build_id=build_id,
        failure_type=failure_type.FLAKY_TEST)
    submit_expected = SubmitRevertCLParameters(
        cl_key=culprit.key.urlsafe(),
        revert_status=gerrit.CREATED_BY_FINDIT,
        failure_type=failure_type.FLAKY_TEST)

    pipeline_input = CreateAndSubmitRevertInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), build_id=build_id)
    pipeline_job = CreateAndSubmitRevertPipeline(pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    under_limit.assert_called_once()
    can_revert.assert_called_once_with(analysis)
    revert_fn.assert_called_once_with(revert_expected, pipeline_job.pipeline_id)
    commit_fn.assert_called_once_with(submit_expected, pipeline_job.pipeline_id)

    self.assertTrue(analysis.has_created_autorevert)
    self.assertTrue(analysis.has_submitted_autorevert)

  @mock.patch.object(
      culprit_action, 'CommitRevert', return_value=gerrit.COMMITTED)
  @mock.patch.object(
      culprit_action, 'RevertCulprit', return_value=gerrit.CREATED_BY_FINDIT)
  @mock.patch.object(
      flake_analysis_util, 'CanRevertForAnalysis', return_value=True)
  @mock.patch.object(
      flake_analysis_util, 'UnderLimitForAutorevert', return_value=False)
  def testPipelineFlowOverLimit(self, under_limit, can_revert, revert_fn,
                                commit_fn):
    build_id = 'mock_build_id'
    repo = 'chromium'
    rev = 'rev1'
    commit_position = 100

    culprit = FlakeCulprit.Create(repo, rev, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    pipeline_input = CreateAndSubmitRevertInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), build_id=build_id)
    pipeline_job = CreateAndSubmitRevertPipeline(pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    under_limit.assert_called_once()
    can_revert.assert_not_called()
    revert_fn.assert_not_called()
    commit_fn.assert_not_called()

    self.assertFalse(analysis.has_created_autorevert)
    self.assertFalse(analysis.has_submitted_autorevert)

  @mock.patch.object(
      culprit_action, 'CommitRevert', return_value=gerrit.COMMITTED)
  @mock.patch.object(
      culprit_action, 'RevertCulprit', return_value=gerrit.CREATED_BY_FINDIT)
  @mock.patch.object(
      flake_analysis_util, 'CanRevertForAnalysis', return_value=False)
  @mock.patch.object(
      flake_analysis_util, 'UnderLimitForAutorevert', return_value=True)
  def testPipelineFlowCannotRevert(self, under_limit, can_revert, revert_fn,
                                   commit_fn):
    build_id = 'mock_build_id'
    repo = 'chromium'
    rev = 'rev1'
    commit_position = 100

    culprit = FlakeCulprit.Create(repo, rev, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    pipeline_input = CreateAndSubmitRevertInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), build_id=build_id)
    pipeline_job = CreateAndSubmitRevertPipeline(pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    under_limit.assert_called_once()
    can_revert.assert_called_once_with(analysis)
    revert_fn.assert_not_called()
    commit_fn.assert_not_called()

    self.assertFalse(analysis.has_created_autorevert)
    self.assertFalse(analysis.has_submitted_autorevert)

  @mock.patch.object(
      culprit_action, 'CommitRevert', return_value=gerrit.COMMITTED)
  @mock.patch.object(
      culprit_action, 'RevertCulprit', return_value=gerrit.CREATED_BY_SHERIFF)
  @mock.patch.object(
      flake_analysis_util, 'CanRevertForAnalysis', return_value=True)
  @mock.patch.object(
      flake_analysis_util, 'UnderLimitForAutorevert', return_value=True)
  def testPipelineFlowCreateFailed(self, under_limit, can_revert, revert_fn,
                                   commit_fn):
    build_id = 'mock_build_id'
    repo = 'chromium'
    rev = 'rev1'
    commit_position = 100

    culprit = FlakeCulprit.Create(repo, rev, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    revert_expected = CreateRevertCLParameters(
        cl_key=culprit.key.urlsafe(),
        build_id=build_id,
        failure_type=failure_type.FLAKY_TEST)

    pipeline_input = CreateAndSubmitRevertInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), build_id=build_id)
    pipeline_job = CreateAndSubmitRevertPipeline(pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    under_limit.assert_called_once()
    can_revert.assert_called_once_with(analysis)
    revert_fn.assert_called_once_with(revert_expected, pipeline_job.pipeline_id)
    commit_fn.assert_not_called()

    self.assertFalse(analysis.has_created_autorevert)
    self.assertFalse(analysis.has_submitted_autorevert)

  @mock.patch.object(culprit_action, 'CommitRevert', return_value=gerrit.ERROR)
  @mock.patch.object(
      culprit_action, 'RevertCulprit', return_value=gerrit.CREATED_BY_FINDIT)
  @mock.patch.object(
      flake_analysis_util, 'CanRevertForAnalysis', return_value=True)
  @mock.patch.object(
      flake_analysis_util, 'UnderLimitForAutorevert', return_value=True)
  def testPipelineFlowSubmitFailed(self, under_limit, can_revert, revert_fn,
                                   commit_fn):
    build_id = 'mock_build_id'
    repo = 'chromium'
    rev = 'rev1'
    commit_position = 100

    culprit = FlakeCulprit.Create(repo, rev, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    revert_expected = CreateRevertCLParameters(
        cl_key=culprit.key.urlsafe(),
        build_id=build_id,
        failure_type=failure_type.FLAKY_TEST)
    submit_expected = SubmitRevertCLParameters(
        cl_key=culprit.key.urlsafe(),
        revert_status=gerrit.CREATED_BY_FINDIT,
        failure_type=failure_type.FLAKY_TEST)

    pipeline_input = CreateAndSubmitRevertInput(
        analysis_urlsafe_key=analysis.key.urlsafe(), build_id=build_id)
    pipeline_job = CreateAndSubmitRevertPipeline(pipeline_input)
    pipeline_job.start()
    self.execute_queued_tasks()

    under_limit.assert_called_once()
    can_revert.assert_called_once_with(analysis)
    revert_fn.assert_called_once_with(revert_expected, pipeline_job.pipeline_id)
    commit_fn.assert_called_once_with(submit_expected, pipeline_job.pipeline_id)

    self.assertFalse(analysis.has_created_autorevert)
    self.assertFalse(analysis.has_submitted_autorevert)
