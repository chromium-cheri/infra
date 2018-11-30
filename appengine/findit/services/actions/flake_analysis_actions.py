# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Actions to be performed after a flake analysis has completed."""

from google.appengine.ext import ndb

from services import flake_issue_util
from services import issue_generator
from services import monorail_util

_LUCI_PROJECT = 'chromium'


def _GetFlakeIssueAndCulpritKeys(analysis_urlsafe_key):
  """Gets the FlakeIssue and FlakeCulprit keys to associate with one another."""
  analysis = ndb.Key(urlsafe=analysis_urlsafe_key).get()
  assert analysis, 'Analysis {} missing unexpectedly!'.format(
      analysis_urlsafe_key)

  flake = analysis.flake_key.get() if analysis.flake_key else None
  flake_issue_key = flake.flake_issue_key if flake else None

  return flake_issue_key, ndb.Key(urlsafe=analysis.culprit_urlsafe_key)


# pylint: disable=E1120
@ndb.transactional(xg=True)
def MergeOrSplitFlakeIssueByCulprit(flake_issue_key, flake_culprit_key):
  """Associate FlakeCulprit with FlakeIssue and provided by MasterFlakeAnalysis.

    The end result of this method should include:
    1. FlakeCulprit's |issue_key| before and after should always be that of the
       most up-to-date FlakeIssue at the time this method is called.
    2. The FlakeIssue that gets merged will have the most up-to-date
       |merge_destination_key|.
    3. Obsolete FlakeIssues not involved in this method may have obsolete
       |merge_destination_key|s will still be obsolete, and the return value of
       this function should indiate a refresh is needed.

  Args:
    flake_issue_key (ndb.Key): The key to the FlakeIssue to be associated with
      the corresponding FlakeCulprit.
    flake_culprit_key (ndb.Key): The key to the flake culprit identified after
      analysis.

  Returns:
    (bool) Whether a merge was performed.
  """
  if not flake_issue_key:  # pragma: no cover. Nothing to do if no FlakeIssue.
    # TODO(crbug.com/907603): All flake analyses should eventually be triggered
    # with a flake issue. This check should then be removed.
    return False

  flake_issue = flake_issue_key.get()
  assert flake_issue, 'FlakeIssue {} missing unexpectedly!'.format(
      flake_issue_key)

  # At this stage, flake_issue may already have been merged as the result of
  # another analysis, or even by hand, but these are expected to be rare as
  # the window of opportunity for this to occur is small.
  flake_issue = flake_issue.GetMostUpdatedIssue()

  culprit = flake_culprit_key.get()
  assert culprit, 'FlakeCulprit {} missing unexpectedly!'.format(
      flake_culprit_key)

  if (culprit.flake_issue_key and culprit.flake_issue_key != flake_issue.key):
    # The culprit already has a different FlakeIssue associated with it. One
    # should be merged into the other.
    culprit_flake_issue = culprit.flake_issue_key.get()

    assert culprit_flake_issue, (
        'Culprit FlakeIssue {} mising unexpectedly!'.format(
            culprit.flake_issue_key))

    culprit_monorail_issue = monorail_util.GetIssueForIssueId(
        culprit_flake_issue.issue_id)
    flake_monorail_issue = monorail_util.GetIssueForIssueId(
        flake_issue.issue_id)

    if (monorail_util.WasCreatedByFindit(culprit_monorail_issue) and
        not monorail_util.WasCreatedByFindit(flake_monorail_issue)):
      # If the flake's Monorail bug was created by a human while the bug already
      # associated with the culprit is that of Findit, merge into the human-
      # created bug.
      duplicate_monorail_issue = culprit_monorail_issue
      destination_monorail_issue = flake_monorail_issue
      duplicate_flake_issue = culprit_flake_issue
      destination_flake_issue = flake_issue
    else:
      # In all other cases (both created by humans or both created by Findit,
      # etc.), merge into the culprit's bug (first-come-first-serve).
      duplicate_monorail_issue = flake_monorail_issue
      destination_monorail_issue = culprit_monorail_issue
      duplicate_flake_issue = flake_issue
      destination_flake_issue = culprit_flake_issue

    # Include a comment why the duplicate is being merged.
    comment = issue_generator.GenerateDuplicateComment(culprit.commit_position)

    # Merge in Monorail.
    monorail_util.MergeDuplicateIssues(duplicate_monorail_issue,
                                       destination_monorail_issue, comment)

    # Update the culprit's flake issue to the most up-to-date flake issue.
    if (culprit.flake_issue_key !=
        destination_flake_issue.key):  # pragma: no branch
      culprit.flake_issue_key = destination_flake_issue.key
      culprit.put()

    # Update the merged flake issue to point to the culprit.
    if (destination_flake_issue.flake_culprit_key !=
        culprit.key):  # pragma: no branch
      destination_flake_issue.flake_culprit_key = culprit.key
      destination_flake_issue.put()

    # Update the duplicate FlakeIssue's merge_destination_key.
    assert duplicate_flake_issue.key != destination_flake_issue.key, (
        'Merging FlakeIssue into itself! {}'.format(duplicate_flake_issue.key))
    duplicate_flake_issue.merge_destination_key = destination_flake_issue.key
    duplicate_flake_issue.put()

    # Notify the caller that a merge has occurred and impacted FlakeIssue merge
    # destination keys need to be updated.
    return True

  if (flake_issue.flake_culprit_key and
      flake_issue.flake_culprit_key != culprit.key):  # pragma: no cover.
    # TODO(crbug.com/907313) flake_issue has a different culprit associated.
    # Create a new FlakeIssue for the new culprit. Remove no cover when
    # implemented.
    return False

  # Link issue and culprit for when other analyses complete.
  culprit.flake_issue_key = flake_issue.key
  flake_issue.flake_culprit_key = culprit.key
  flake_issue.put()
  culprit.put()
  return False


def OnCulpritIdentified(analysis_urlsafe_key):
  """All operations to perform when a culprit is identified.

  Args:
    analysis_urlafe_key (str): The urlsafe-key to the MasterFlakeAnalysis to
        update culprit information for.
    revision (str): The culprit's chromium revision.
    commit_position (int): The culprit's commit position.
    project (str): The name of the project/repo the culprit is in.
  """
  flake_issue_key, flake_culprit_key = _GetFlakeIssueAndCulpritKeys(
      analysis_urlsafe_key)

  # Deduplicate bugs or split them based on culprit.
  merged = MergeOrSplitFlakeIssueByCulprit(flake_issue_key, flake_culprit_key)

  if merged:  # pragma: no branch
    # A merge occurred. Update potentially impacted FlakeIssue merge destination
    # keys.
    flake_issue = flake_issue_key.get()
    assert flake_issue.merge_destination_key, (
        'FlakeIssue {} was merged but destination not set!'.format(
            flake_issue.key))
    flake_issue_util.UpdateIssueLeaves(flake_issue_key,
                                       flake_issue.merge_destination_key)

  # TODO(crbug.com/893787): Other auto actions based on outcome.
