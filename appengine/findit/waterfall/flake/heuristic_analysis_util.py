# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging

from google.appengine.ext import ndb

from model.flake.flake_culprit import FlakeCulprit


def GenerateSuspectedRanges(suspected_revisions, revision_range):
  """Generates a list of revision tuples.

  Args:
    suspected_revisions (list): A list of suspected revisions according to
        git blame.
    revision_range (list): The list of revisions of a suspected flake build.

  Returns:
    A list of (previous, suspected_revision) tuples. For example, if r1-r10 are
        in the blame list, and r1 and r5 are suspected, then returns
        [(None, r1), (r4, r5)]. These values will be passed to the try job
        pipeline to run the previous and suspected revision(s) to confirm the
        suspected revision(s) of being the culprit.
  """
  ranges = []
  previous = None

  for i in range(0, len(revision_range)):
    revision = revision_range[i]
    if revision in suspected_revisions:
      ranges.append((previous, revision))
    previous = revision

  return ranges


def GetSuspectedRevisions(git_blame, revision_range):
  """Returns a list of revisions that intersect git_blame and revision_range.

  Args:
    git_blame (list): A list of Blame objects representing the git blame of a
        file at a particular revision.
    revision_range (list): The list of revisions of a suspected flake build.

  Returns:
    A list of revisions found in both git_blame and revision_range.
  """
  modifying_revisions = set()
  for blame in git_blame:
    modifying_revisions.add(blame.revision)

  suspected_revisions = set()
  for revision in revision_range:
    if revision in modifying_revisions:
      suspected_revisions.add(revision)

  return list(suspected_revisions)


def SaveFlakeCulpritsForSuspectedRevisions(git_repo,
                                           analysis_urlsafe_key,
                                           suspected_revisions,
                                           repo_name='chromium'):
  """Saves each suspected culprit to the datastore.

    Also updates a MasterFlakeAnalysis' heuristic analysis resultsto include
        each suspected culprit.

  Args:
    analysis_urlsafe_key (str): The urlsafe key of the MasterFlakeAnalysis to
        update.
    suspected_revisions (list): A list of revisions suspected to have caused the
        flakiness to create FlakeCulprits for.
  """
  analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
  assert analysis
  suspected_data_point = analysis.GetDataPointOfSuspectedBuild()
  new_culprits_identified = False

  for revision in suspected_revisions:
    commit_position = suspected_data_point.GetCommitPosition(revision)
    culprit = (FlakeCulprit.Get(repo_name, revision) or
               FlakeCulprit.Create(repo_name, revision, commit_position))
    needs_updating = False

    if culprit.url is None:
      change_log = git_repo.GetChangeLog(revision)

      if change_log:
        culprit.url = change_log.code_review_url or change_log.commit_url
        needs_updating = True
      else:
        logging.error('Unable to retrieve change logs for %s', revision)
        continue

    if needs_updating:
      culprit.put()

    # Save each culprit to the analysis' list of heuristic culprits.
    culprit_urlsafe_key = culprit.key.urlsafe()
    if culprit_urlsafe_key not in analysis.heuristic_culprit_urlsafe_keys:
      new_culprits_identified = True
      analysis.heuristic_culprit_urlsafe_keys.append(culprit_urlsafe_key)

  if new_culprits_identified:
    analysis.put()
