# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from common.waterfall import failure_type
from gae_libs import pipelines
from libs import analysis_status
from libs import structured_object
from libs import time_util
from model import entity_util
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from services import culprit_action
from services import gerrit
from services.flake_failure import flake_analysis_util
from services.parameters import CreateRevertCLParameters
from services.parameters import SubmitRevertCLParameters


class CreateAndSubmitRevertInput(structured_object.StructuredObject):
  analysis_urlsafe_key = basestring
  build_id = basestring


class CreateAndSubmitRevertPipeline(pipelines.GeneratorPipeline):
  """Creates and submits a revert for a test flake."""

  input_type = CreateAndSubmitRevertInput

  def OnAbort(self, parameters):  # pragma: no cover
    analysis = ndb.Key(urlsafe=parameters.analysis_urlsafe_key).get()
    assert analysis
    culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
    assert culprit

    if culprit.submit_revert_pipeline_id == self.pipeline_id:
      if (culprit.revert_status and
          culprit.revert_status != analysis_status.COMPLETED):
        culprit.revert_status = analysis_status.ERROR
      if (culprit.revert_submission_status and
          culprit.revert_submission_status != analysis_status.COMPLETED):
        culprit.revert_submission_status = analysis_status.ERROR

      culprit.submit_revert_pipeline_id = None
      culprit.put()

  def RunImpl(self, parameters):
    if not flake_analysis_util.UnderLimitForAutorevert():
      logging.info('Not autoreverting since limit has been reached.')
      return

    analysis = ndb.Key(urlsafe=parameters.analysis_urlsafe_key).get()
    assert analysis
    culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
    assert culprit

    # Verify the conditions for revert are satisfied.
    if not flake_analysis_util.CanRevertForAnalysis(analysis):
      analysis.LogInfo('Not reverting: CanRevertForAnalysis returned false.')
      return

    # Create the revert, and check if it succeeded. If it succeeded, then
    # continue on and submit it.
    revert_culprit_parameters = self.CreateInputObjectInstance(
        CreateRevertCLParameters,
        cl_key=culprit.key.urlsafe(),
        build_id=parameters.build_id,
        failure_type=failure_type.FLAKY_TEST)
    revert_status = culprit_action.RevertCulprit(revert_culprit_parameters,
                                                 self.pipeline_id)
    if revert_status != gerrit.CREATED_BY_FINDIT:
      analysis.LogInfo(
          'Not reverting: RevertCulprit wasn\'t able to create a revert.')
      return

    submit_revert_paramters = self.CreateInputObjectInstance(
        SubmitRevertCLParameters,
        cl_key=culprit.key.urlsafe(),
        revert_status=revert_status,
        failure_type=failure_type.FLAKY_TEST)
    submit_revert_status = culprit_action.CommitRevert(submit_revert_paramters,
                                                       self.pipeline_id)
    if submit_revert_status != gerrit.COMMITTED:
      analysis.LogInfo(
          'Not reverting: CommitRevert wasn\'t able to submit the revert')
      return

    analysis.Update(has_created_autorevert=True, has_submitted_autorevert=True)
    # TODO: Update the amount of autoreverts created.
