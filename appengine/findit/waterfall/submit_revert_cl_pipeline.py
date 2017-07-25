# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import timedelta
import logging

from google.appengine.ext import ndb

from gae_libs.pipeline_wrapper import BasePipeline
from infra_api_clients.codereview import codereview_util
from libs import analysis_status as status
from libs import time_util
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import create_revert_cl_pipeline
from waterfall import suspected_cl_util
from waterfall import waterfall_config


@ndb.transactional
def _ShouldCommitRevertInCurrentPipeline(repo_name, revision, pipeline_id):
  culprit = WfSuspectedCL.Get(repo_name, revision)
  assert culprit

  if (not culprit.revert_cl or  # No revert CL for the culprit.
      culprit.revert_submission_status == status.COMPLETED or  # Committed.
      culprit.revert_status != status.COMPLETED or  # Reverting or Error.
      culprit.revert_submission_status == status.SKIPPED or  # No auto commit.
      (culprit.revert_submission_status == status.RUNNING and
       culprit.submit_revert_pipeline_id and
       culprit.submit_revert_pipeline_id != pipeline_id)):
    # Revert of the culprit has been created or is being created by another
    # analysis.
    return False

  # Update culprit to ensure only current analysis can commit the revert.
  culprit.revert_submission_status = status.RUNNING
  culprit.submit_revert_pipeline_id = pipeline_id
  culprit.put()
  return True


@ndb.transactional
def _UpdateCulprit(repo_name,
                   revision,
                   revert_submission_status=None):
  culprit = WfSuspectedCL.Get(repo_name, revision)

  culprit.revert_submission_status = (revert_submission_status or
                                      culprit.revert_submission_status)

  if culprit.revert_submission_status != status.RUNNING:
    culprit.submit_revert_pipeline_id = None
  return culprit


def _ShouldCommitRevert(repo_name, revision, pipeline_id):
  if not _ShouldCommitRevertInCurrentPipeline(repo_name, revision, pipeline_id):
    return False

  culprit_commit_limit_hours = waterfall_config.GetActionSettings().get(
      'culprit_commit_limit_hours', 24)

  # Gets Culprit information.
  culprit = WfSuspectedCL.Get(repo_name, revision)
  assert culprit

  culprit_info = suspected_cl_util.GetCulpritInfo(repo_name, revision)
  culprit_change_id = culprit_info['review_change_id']
  culprit_host = culprit_info['review_server_host']

  # Checks if codereview is Gerrit.
  if not codereview_util.IsCodeReviewGerrit(culprit_host):
    _UpdateCulprit(repo_name, revision, status.SKIPPED)
    return False

  # Checks if the culprit is committed within 24 hours.
  codereview = codereview_util.GetCodeReviewForReview(culprit_host)
  culprit_cl_info = codereview.GetClDetails(culprit_change_id)
  culprit_commit = culprit_cl_info.GetCommitInfoByRevision(revision)
  culprit_commit_time = culprit_commit.timestamp

  if time_util.GetUTCNow() - culprit_commit_time > timedelta(
      hours=culprit_commit_limit_hours):
    logging.info('Culprit %s/%s was committed over %d hours ago, stop auto '
                 'commit.' % (repo_name, revision, culprit_commit_limit_hours))
    _UpdateCulprit(repo_name, revision, status.SKIPPED)
    return False

  return True


def _SubmitRevert(repo_name, revision, pipeline_id):
  if not _ShouldCommitRevert(repo_name, revision, pipeline_id):
    return False

  culprit_info = suspected_cl_util.GetCulpritInfo(repo_name, revision)
  culprit_host = culprit_info['review_server_host']
  codereview = codereview_util.GetCodeReviewForReview(culprit_host)

  culprit = WfSuspectedCL.Get(repo_name, revision)
  revert_cl = culprit.revert_cl
  revert_cl_url = revert_cl.revert_cl_url
  revert_change_id = codereview.GetChangeIdFromReviewUrl(revert_cl_url)

  committed = codereview.SubmitRevert(revert_change_id)

  if committed:
    _UpdateCulprit(repo_name, revision, status.COMPLETED)
  else:
    _UpdateCulprit(repo_name, revision, status.ERROR)
  return committed


class SubmitRevertCLPipeline(BasePipeline):

  def __init__(self, repo_name, revision, _):
    super(SubmitRevertCLPipeline, self).__init__(repo_name, revision, _)
    self.repo_name = repo_name
    self.revision = revision

  def _LogUnexpectedAborting(self, was_aborted):
    if not was_aborted:  # pragma: no cover
      return

    culprit = WfSuspectedCL.Get(self.repo_name, self.revision)

    if culprit.submit_revert_pipeline_id == self.pipeline_id:
      if (culprit.revert_submission_status and
          culprit.revert_submission_status != status.COMPLETED):
        culprit.revert_submission_status = status.ERROR
      culprit.submit_revert_pipeline_id = None
      culprit.put()

  def finalized(self):  # pragma: no cover
    self._LogUnexpectedAborting(self.was_aborted)

  # Arguments number differs from overridden method - pylint: disable=W0221
  def run(self, repo_name, revision, revert_status):
    if (revert_status == create_revert_cl_pipeline.CREATED_BY_FINDIT and
        waterfall_config.GetActionSettings().get(
            'commit_gerrit_revert', False)):
      return _SubmitRevert(repo_name, revision, self.pipeline_id)
    return None
