# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from libs.gitiles.blame import Blame
from libs.gitiles.change_log import ChangeLog
from model.flake.flake_culprit import FlakeCulprit
from model.flake.master_flake_analysis import DataPoint
from model.flake.master_flake_analysis import MasterFlakeAnalysis
from waterfall.flake import heuristic_analysis_util
from waterfall.test import wf_testcase


class HeuristicAnalysisUtilTest(wf_testcase.WaterfallTestCase):

  def testGenerateSuspectedRanges(self):
    self.assertEqual([(None, 'r1')],
                     heuristic_analysis_util.GenerateSuspectedRanges(
                         ['r1'], ['r1', 'r2']))
    self.assertEqual([('r1', 'r2')],
                     heuristic_analysis_util.GenerateSuspectedRanges(
                         ['r2'], ['r1', 'r2']))
    self.assertEqual([(None, 'r1'), ('r3', 'r4'), ('r4', 'r5')],
                     heuristic_analysis_util.GenerateSuspectedRanges(
                         ['r1', 'r4', 'r5'], ['r1', 'r2', 'r3', 'r4', 'r5']))
    self.assertEqual([], heuristic_analysis_util.GenerateSuspectedRanges([],
                                                                         []))

  def testGetSuspectedRevisions(self):
    r1_blame = Blame('r1', 'a.cc')
    r2_blame = Blame('r2', 'a.cc')
    git_blame = [r1_blame, r2_blame]
    revision_range = ['r2', 'r3']
    expected_suspected_revisions = ['r2']

    self.assertEqual(expected_suspected_revisions,
                     heuristic_analysis_util.GetSuspectedRevisions(
                         git_blame, revision_range))
    self.assertEqual([],
                     heuristic_analysis_util.GetSuspectedRevisions([], ['r1']))
    self.assertEqual([],
                     heuristic_analysis_util.GetSuspectedRevisions(
                         git_blame, ['r4']))

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  def testSaveFlakeCulpritsForSuspectedRevisions(self, mocked_fn):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 's'
    test_name = 't'
    suspected_revision = 'r1'
    suspected_revisions = [suspected_revision]

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.suspected_flake_build_number = 122
    analysis.data_points = [
        DataPoint.Create(
            build_number=122,
            commit_position=1000,
            previous_build_commit_position=999,
            git_hash=suspected_revision,
            blame_list=[suspected_revision])
    ]
    analysis.Save()

    mocked_fn.return_value = ChangeLog(
        None,
        None,
        suspected_revision,
        None,
        None,
        None,
        None,
        code_review_url='url')

    git_repo = CachedGitilesRepository(None, None)
    heuristic_analysis_util.SaveFlakeCulpritsForSuspectedRevisions(
        git_repo, analysis.key.urlsafe(), suspected_revisions)

    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)
    culprit = FlakeCulprit.Get('chromium', suspected_revision)
    self.assertIsNotNone(culprit)
    self.assertIn(culprit.key.urlsafe(),
                  analysis.heuristic_culprit_urlsafe_keys)

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  def testSaveFlakeCulpritsForSuspectedRevisionsNoChangeLog(self, mocked_fn):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 's'
    test_name = 't'
    suspected_revision = 'r1'
    suspected_revisions = [suspected_revision]

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.suspected_flake_build_number = 122
    analysis.data_points = [
        DataPoint.Create(
            build_number=122,
            commit_position=1000,
            previous_build_commit_position=999,
            git_hash=suspected_revision,
            blame_list=[suspected_revision])
    ]
    analysis.Save()

    mocked_fn.return_value = None
    git_repo = CachedGitilesRepository(None, None)
    heuristic_analysis_util.SaveFlakeCulpritsForSuspectedRevisions(
        git_repo, analysis.key.urlsafe(), suspected_revisions)

    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)
    culprit = FlakeCulprit.Get('chromium', suspected_revision)
    self.assertIsNone(culprit)

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  def testSaveFlakeCulpritsForSuspectedRevisionsExistingCulprit(
      self, mocked_fn):
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 's'
    test_name = 't'
    suspected_revision = 'r1'
    suspected_revisions = [suspected_revision]

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.suspected_flake_build_number = 122
    analysis.data_points = [
        DataPoint.Create(
            build_number=122,
            commit_position=1000,
            previous_build_commit_position=999,
            git_hash=suspected_revision,
            blame_list=[suspected_revision])
    ]

    culprit = FlakeCulprit.Create('chromium', suspected_revision, 1000)
    culprit.url = 'url'
    culprit.put()

    analysis.heuristic_culprit_urlsafe_keys = [culprit.key.urlsafe()]
    analysis.Save()

    mocked_fn.return_value = None
    git_repo = CachedGitilesRepository(None, None)
    heuristic_analysis_util.SaveFlakeCulpritsForSuspectedRevisions(
        git_repo, analysis.key.urlsafe(), suspected_revisions)

    analysis = MasterFlakeAnalysis.GetVersion(
        master_name, builder_name, build_number, step_name, test_name)

    self.assertIsNotNone(culprit)
    self.assertIn(culprit.key.urlsafe(),
                  analysis.heuristic_culprit_urlsafe_keys)
