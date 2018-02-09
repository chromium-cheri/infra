# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""This module is for actions on identified culprits for build failure.

It provides functions to:
  * Determine if Findit should take actions on a culprit
"""

import logging

from google.appengine.ext import ndb

from libs import analysis_status
from model.wf_suspected_cl import WfSuspectedCL
from services import ci_failure
from services import gerrit
from services import monitoring

_BYPASS_MASTER_NAME = 'chromium.sandbox'


def ShouldTakeActionsOnCulprit(parameters):
  master_name, builder_name, build_number = parameters.build_key.GetParts()

  if master_name == _BYPASS_MASTER_NAME:
    # This is a hack to prevent Findit taking any actions on
    # master.chromium.sandbox.
    # TODO(crbug/772972): remove this check for special master name after it
    # is removed.
    return False

  assert parameters.culprits

  if ci_failure.AnyNewBuildSucceeded(master_name, builder_name, build_number):
    # The builder has turned green, don't need to revert or send notification.
    logging.info('No revert or notification needed for culprit(s) for '
                 '%s/%s/%s since the builder has turned green.', master_name,
                 builder_name, build_number)
    return False

  return True


def IsCulpritAlsoSuspect(culprit, suspects):
  """Checks if a culprit is also in suspects."""
  return culprit in suspects


def ShouldForceNofify(culprit, parameter):
  """Checks if Findit should force to notify a culprit.

  Criteria to force notify:
    * The culprit is also a suspect.
  """
  heuristic_cls = parameter.heuristic_cls
  return IsCulpritAlsoSuspect(culprit, heuristic_cls)


@ndb.transactional
def CanCreateRevertForCulprit(parameters, analysis_id):
  """Checks if a culprit can be reverted by a specific analysis.

  The culprit can be reverted by the analysis if:
    No revert of this culprit is complete or skipped;
    No other pipeline is doing the revert on the same culprit.
  """
  culprit = WfSuspectedCL.Get(parameters.cl_key.repo_name,
                              parameters.cl_key.revision)
  assert culprit
  if ((culprit.revert_cl and culprit.revert_status == analysis_status.COMPLETED)
      or culprit.revert_status == analysis_status.SKIPPED or
      (culprit.revert_status == analysis_status.RUNNING and
       culprit.revert_pipeline_id and
       culprit.revert_pipeline_id != analysis_id)):
    # Revert of the culprit has been created or is being created by another
    # analysis.
    return False

  # Update culprit to ensure only current analysis can revert the culprit.
  culprit.revert_status = analysis_status.RUNNING
  culprit.revert_pipeline_id = analysis_id
  culprit.put()
  return True


@ndb.transactional
def CanCommitRevert(parameters, pipeline_id):
  """Checks if an auto-created revert of a culprit can be committed.

  The revert of the culprit can be committed by the analysis if:
    1. There is a revert for the culprit;
    2. The revert has completed;
    3. The revert should be auto commited;
    4. No other pipeline is committing the revert;
    5. No other pipeline is supposed to handle the auto commit.
  """
  culprit = WfSuspectedCL.Get(parameters.cl_key.repo_name,
                              parameters.cl_key.revision)
  assert culprit

  if (not culprit.revert_cl or
      culprit.revert_submission_status == analysis_status.COMPLETED or
      culprit.revert_status != analysis_status.COMPLETED or
      culprit.revert_submission_status == analysis_status.SKIPPED or
      (culprit.revert_submission_status == analysis_status.RUNNING and
       culprit.submit_revert_pipeline_id and
       culprit.submit_revert_pipeline_id != pipeline_id)):
    return False

  # Update culprit to ensure only current analysis can commit the revert.
  culprit.revert_submission_status = analysis_status.RUNNING
  culprit.submit_revert_pipeline_id = pipeline_id
  culprit.put()
  return True


def MonitorCreateRevertAction(failure_type, revert_status):
  if revert_status == gerrit.CREATED_BY_FINDIT:
    monitoring.OnCulpritAction(failure_type, 'revert_created')
  elif revert_status == gerrit.CREATED_BY_SHERIFF:
    monitoring.OnCulpritAction(failure_type, 'revert_confirmed')
  elif revert_status == gerrit.SKIPPED:
    monitoring.OnCulpritAction(failure_type, 'revert_skipped')
  else:
    monitoring.OnCulpritAction(failure_type, 'revert_status_error')


def MonitorCommitAction(failure_type, committed):
  if committed:
    monitoring.OnCulpritAction(failure_type, 'revert_committed')
  else:
    monitoring.OnCulpritAction(failure_type, 'commit_error')
