# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from google.appengine.ext import ndb

from gae_libs.gitiles.cached_gitiles_repository import CachedGitilesRepository
from libs.gitiles.change_log import ChangeLog
from model.flake.analysis.flake_culprit import FlakeCulprit
from model.flake.analysis.master_flake_analysis import MasterFlakeAnalysis
from model.flake.flake import Flake
from model.flake.flake_issue import FlakeIssue
from services.actions import flake_analysis_actions
from services.flake_failure import confidence_score_util
from waterfall.test.wf_testcase import WaterfallTestCase


class FlakeAnalysisActionsTest(WaterfallTestCase):

  @mock.patch.object(CachedGitilesRepository, 'GetChangeLog')
  def testUpdateFlakeCulpritNewCulprit(self, mocked_change_log):
    revision = 'a1b2c3d4'
    commit_position = 12345
    url = 'url'
    repo_name = 'repo_name'
    change_log = ChangeLog(None, None, revision, commit_position, None, None,
                           url, None)
    mocked_change_log.return_value = change_log

    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.put()

    flake_analysis_actions._UpdateFlakeCulprit(analysis.key.urlsafe(), revision,
                                               commit_position, repo_name)
    culprit = FlakeCulprit.Get(repo_name, revision)

    self.assertIsNotNone(culprit)
    self.assertEqual([analysis.key.urlsafe()],
                     culprit.flake_analysis_urlsafe_keys)
    self.assertEqual(url, culprit.url)
    self.assertEqual(repo_name, culprit.repo_name)
    self.assertEqual(revision, culprit.revision)

    analysis = ndb.Key(urlsafe=analysis.key.urlsafe()).get()
    self.assertEqual(culprit.key.urlsafe(), analysis.culprit_urlsafe_key)

  def testUpdateFlakeCulpritExistingCulprit(self):
    revision = 'a1b2c3d4'
    commit_position = 12345
    url = 'url'
    repo_name = 'repo_name'
    analysis = MasterFlakeAnalysis.Create('m', 'b', 123, 's', 't')
    analysis.put()

    culprit = FlakeCulprit.Create(repo_name, revision, commit_position)
    culprit.flake_analysis_urlsafe_keys = ['another_analysis_urlsafe_key']
    culprit.url = url
    culprit.put()

    flake_analysis_actions._UpdateFlakeCulprit(analysis.key.urlsafe(), revision,
                                               commit_position, repo_name)

    culprit = ndb.Key(urlsafe=culprit.key.urlsafe()).get()
    analysis = ndb.Key(urlsafe=analysis.key.urlsafe()).get()
    self.assertEqual(2, len(culprit.flake_analysis_urlsafe_keys))
    self.assertIn(analysis.key.urlsafe(), culprit.flake_analysis_urlsafe_keys)
    self.assertEqual(culprit.key.urlsafe(), analysis.culprit_urlsafe_key)

  def testUpdateFlakeIssueNewIssue(self):
    project = 'chromium'
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 's'
    test_name = 't'
    label = 'l'
    bug_id = 12345
    revision = 'r1000'
    commit_position = 1000
    flake_issue = FlakeIssue.Create(project, bug_id)
    flake_issue.put()

    flake = Flake.Create(project, step_name, test_name, label)
    flake.flake_issue_key = flake_issue.key
    flake.put()

    culprit = FlakeCulprit.Create(project, revision, commit_position)
    culprit.put()

    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.flake_key = flake.key
    analysis.culprit_urlsafe_key = culprit.key.urlsafe()
    analysis.put()

    flake_analysis_actions._UpdateFlakeIssue(analysis.key.urlsafe())
    flake_issue = flake_issue.key.get()
    culprit = culprit.key.get()
    self.assertEqual(culprit.key, flake_issue.flake_culprit_key)
    self.assertEqual(flake_issue.key, culprit.flake_issue_key)

  @mock.patch.object(flake_analysis_actions, '_UpdateFlakeIssue')
  @mock.patch.object(flake_analysis_actions, '_UpdateFlakeCulprit')
  @mock.patch.object(confidence_score_util, 'CalculateCulpritConfidenceScore')
  def testOnCulpritIdentified(self, mocked_confidence, mocked_update_culprit,
                              mocked_update_issue):
    project = 'chromium'
    master_name = 'm'
    builder_name = 'b'
    build_number = 123
    step_name = 's'
    test_name = 't'
    revision = 'r1000'
    commit_position = 1000
    mocked_confidence.return_value = 0.5
    analysis = MasterFlakeAnalysis.Create(master_name, builder_name,
                                          build_number, step_name, test_name)
    analysis.put()

    flake_analysis_actions.OnCulpritIdentified(analysis.key.urlsafe(), revision,
                                               commit_position, project)
    mocked_update_culprit.assert_called_once_with(
        analysis.key.urlsafe(), revision, commit_position, project)
    mocked_update_issue.assert_called_once_with(analysis.key.urlsafe())
