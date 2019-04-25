# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from findit_v2.model.gitiles_commit import GitilesCommit
from findit_v2.services.analysis import analysis_util
from findit_v2.services.context import Context
from services import git
from waterfall.test import wf_testcase


class AnalysisUtilTest(wf_testcase.TestCase):

  @mock.patch.object(git, 'MapCommitPositionsToGitHashes')
  def testBisectGitilesCommit(self, mock_revisions):
    gitiles_host = 'gitiles.host.com'
    gitiles_project = 'project/name'
    gitiles_ref = 'ref/heads/master'
    left_bound_gitiles_id = '100'
    right_bound_gitiles_id = '110'

    context = Context(
        luci_project_name='chromium',
        gitiles_project=gitiles_project,
        gitiles_host=gitiles_host,
        gitiles_ref=gitiles_ref,
        gitiles_id=right_bound_gitiles_id)

    left_bound_commit = GitilesCommit(
        gitiles_host=gitiles_host,
        gitiles_project=gitiles_project,
        gitiles_ref=gitiles_ref,
        gitiles_id=left_bound_gitiles_id,
        commit_position=100)

    right_bound_commit = GitilesCommit(
        gitiles_host=gitiles_host,
        gitiles_project=gitiles_project,
        gitiles_ref=gitiles_ref,
        gitiles_id=right_bound_gitiles_id,
        commit_position=110)

    revisions = {n: str(n) for n in xrange(100, 110)}
    mock_revisions.return_value = revisions

    bisect_commit = analysis_util.BisectGitilesCommit(
        context, left_bound_commit, right_bound_commit)

    self.assertEqual(105, bisect_commit.commit_position)
