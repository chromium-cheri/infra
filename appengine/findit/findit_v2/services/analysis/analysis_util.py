# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Shared logic of all types of analysis."""

from findit_v2.model.gitiles_commit import GitilesCommit
from services import git


def BisectGitilesCommit(context, left_bound_commit, right_bound_commit):
  """Uses bisection to get the gitiles to check.

  Args:
    context (findit_v2.services.context.Context): Scope of the analysis.
    left_bound_commit (GitilesCommit): left bound of the regression range.
    right_bound_commit (GitilesCommit): right bound of the regression range.

  Return:
    (GitilesCommit): Commit to bisect if found, otherwise None.
  """
  assert left_bound_commit and right_bound_commit, (
      'Requiring two bounds to determine a bisecting commit')

  left_commit_position = left_bound_commit.commit_position
  right_commit_position = right_bound_commit.commit_position
  assert left_commit_position <= right_commit_position, (
      'left bound commit is after right.')

  bisect_commit_position = left_commit_position + (
      right_commit_position - left_commit_position) / 2

  revisions = git.MapCommitPositionsToGitHashes(
      right_bound_commit.gitiles_id,
      right_commit_position,
      left_commit_position,
      repo_url=git.GetRepoUrlFromContext(context))

  bisect_commit_gitiles_id = revisions.get(bisect_commit_position)

  assert bisect_commit_gitiles_id, (
      'Failed to get revision for change {}/{}/{}/{}'.format(
          context.gitiles_host, context.gitiles_project, context.gitiles_ref,
          bisect_commit_position))

  return GitilesCommit(
      gitiles_host=context.gitiles_host,
      gitiles_project=context.gitiles_project,
      gitiles_ref=context.gitiles_ref,
      gitiles_id=bisect_commit_gitiles_id,
      commit_position=bisect_commit_position)
