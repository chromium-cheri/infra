# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from common.findit_http_client import FinditHttpClient
from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from model import result_status
from model.flake.analysis.flake_culprit import FlakeCulprit
from services import constants
from services.flake_failure import confidence_score_util

_GIT_REPO = CachedGitilesRepository(FinditHttpClient(),
                                    constants.CHROMIUM_GIT_REPOSITORY_URL)


# pylint: disable=E1120
@ndb.transactional(xg=True)
def _UpdateFlakeCulprit(analysis_urlsafe_key, revision, commit_position,
                        project):
  """Associate MasterFlakeAnalysis with FlakeCulprit and vice versa.

  Args:
    analysis_urlafe_key (str): The urlsafe-key to the MasterFlakeAnalysis to
      update culprit information for.
    revision (str): The culprit's chromium revision.
    commit_position (int): The culprit's commit position.
    project (str): The name of the repo the culprit is in.
  """
  analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
  assert analysis, 'Analysis missing unexpectedly!'

  culprit = (
      FlakeCulprit.Get(project, revision) or
      FlakeCulprit.Create(project, revision, commit_position))

  # Update all relevant culprit information.
  culprit_needs_updating = False
  if culprit.url is None:
    change_log = _GIT_REPO.GetChangeLog(revision)

    if change_log:
      culprit.url = change_log.code_review_url or change_log.commit_url
      culprit_needs_updating = True
    else:  # pragma: no branch.  This is assumed to be unexpected.
      logging.error('Unable to retrieve change logs for %s', revision)

  if analysis_urlsafe_key not in culprit.flake_analysis_urlsafe_keys:
    # Associate MasterFlakeAnalysis with FlakeCulprit.
    culprit.flake_analysis_urlsafe_keys.append(analysis_urlsafe_key)
    culprit_needs_updating = True

  if culprit_needs_updating:
    culprit.put()

  analysis.Update(culprit_urlsafe_key=culprit.key.urlsafe())


@ndb.transactional(xg=True)
def _UpdateFlakeIssue(analysis_urlsafe_key):
  """Associate FlakeCulprit with FlakeIssue and vice versa.

  Args:
    analysis_urlafe_key (str): The key to the MasterFlakeAnalysis expected to
      whose FlakeCulprit and FlakeIssue are to be associated.
  """
  analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
  assert analysis, 'Analysis missing unexpectedly!'

  culprit = ndb.Key(urlsafe=analysis.culprit_urlsafe_key).get()
  assert culprit, 'Culprit missing unexpectedly!'

  flake = analysis.flake_key.get() if analysis.flake_key else None
  flake_issue = flake.flake_issue_key.get() if flake else None

  if culprit.flake_issue_key:  # pragma: no cover. Not yet implemented.
    # TODO(crbug.com/905750): Merge flake_issue into the culprit's existing
    # FlakeIssue, as they have the same culprit and are thus duplicates.
    pass
  else:
    if not flake_issue:  # pragma: no cover. Nothing to do if no FlakeIssue.
      return
    culprit.flake_issue_key = flake_issue.key
    flake_issue.flake_culprit_key = culprit.key
    flake_issue.put()
    culprit.put()


def OnCulpritIdentified(analysis_urlsafe_key,
                        revision,
                        commit_position,
                        project='chromium'):
  """All operations to perform when a culprit is identified.

  Args:
    analysis_urlafe_key (str): The urlsafe-key to the MasterFlakeAnalysis to
        update culprit information for.
    revision (str): The culprit's chromium revision.
    commit_position (int): The culprit's commit position.
    project (str): The name of the project/repo the culprit is in.
  """
  # Update data models.
  _UpdateFlakeCulprit(analysis_urlsafe_key, revision, commit_position, project)
  _UpdateFlakeIssue(analysis_urlsafe_key)

  # Calculate confidence score.
  confidence_score = confidence_score_util.CalculateCulpritConfidenceScore(
      analysis_urlsafe_key)

  analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
  analysis.Update(
      confidence_in_culprit=confidence_score,
      result_status=result_status.FOUND_UNTRIAGED)

  # TODO(crbug.com/893787): Other auto actions based on confidence score.
