# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Actions to be performed after a flake analysis has completed."""

import logging

from google.appengine.ext import ndb

from services import constants
from services.flake_failure import confidence_score_util


# pylint: disable=E1120
@ndb.transactional(xg=True)
def _AssociateFlakeIssueWithFlakeCulprit(analysis_urlsafe_key):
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


def OnCulpritIdentified(analysis_urlsafe_key):
  """All operations to perform when a culprit is identified.

  Args:
    analysis_urlafe_key (str): The urlsafe-key to the MasterFlakeAnalysis to
        update culprit information for.
    revision (str): The culprit's chromium revision.
    commit_position (int): The culprit's commit position.
    project (str): The name of the project/repo the culprit is in.
  """
  # Update data models.
  _AssociateFlakeIssueWithFlakeCulprit(analysis_urlsafe_key)

  # TODO(crbug.com/893787): Other auto actions based on confidence score.
