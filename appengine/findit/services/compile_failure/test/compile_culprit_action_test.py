# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from model.wf_suspected_cl import WfSuspectedCL
from services import culprit_action
from services import gerrit
from services.compile_failure import compile_culprit_action
from waterfall import suspected_cl_util
from waterfall import waterfall_config
from waterfall.test import wf_testcase


class CompileCulpritActionTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(waterfall_config, 'GetActionSettings', return_value={})
  def testRevertTurnedOff(self, _):
    self.assertFalse(compile_culprit_action.CanAutoCreateRevert())

  @mock.patch.object(
      compile_culprit_action,
      '_GetDailyNumberOfRevertedCulprits',
      return_value=10)
  def testAutoRevertExceedsLimit(self, _):
    repo_name = 'chromium'
    revision = 'rev1'

    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.put()

    self.assertFalse(compile_culprit_action.CanAutoCreateRevert())

  def testCanAutoCreateRevert(self):
    self.assertTrue(compile_culprit_action.CanAutoCreateRevert())

  @mock.patch.object(
      waterfall_config,
      'GetActionSettings',
      return_value={
          'auto_commit_revert_compile': False
      })
  def testCanNotCommitRevertFeatureIsOff(self, _):
    self.assertFalse(compile_culprit_action.CanAutoCommitRevertByFindit())

  @mock.patch.object(
      compile_culprit_action, '_GetDailyNumberOfCommits', return_value=10)
  def testCannotCommitRevertFeatureCommitExceeds(self, _):
    self.assertFalse(compile_culprit_action.CanAutoCommitRevertByFindit())

  @mock.patch.object(suspected_cl_util, 'GetCulpritInfo')
  def testCanAutoCommitRevertByFindit(self, mock_info):
    repo_name = 'chromium'
    revision = 'rev1'

    mock_info.return_value = {
        'commit_position': 123,
        'code_review_url': 'https://chromium-review.googlesource.com/12345',
        'review_server_host': 'chromium-review.googlesource.com',
        'review_change_id': '12345',
        'author': {
            'email': 'abc@chromium.org'
        }
    }
    culprit = WfSuspectedCL.Create(repo_name, revision, 123)
    culprit.put()

    self.assertTrue(compile_culprit_action.CanAutoCommitRevertByFindit())

  @mock.patch.object(
      compile_culprit_action, 'CanAutoCommitRevertByFindit', return_value=True)
  @mock.patch.object(
      culprit_action, 'CommitRevert', return_value=gerrit.COMMITTED)
  def testCommitRevert(self, *_):
    self.assertEqual(gerrit.COMMITTED,
                     compile_culprit_action.CommitRevert('parameters', 'id'))

  @mock.patch.object(
      compile_culprit_action, 'CanAutoCommitRevertByFindit', return_value=False)
  def testCommitRevertSkipped(self, _):
    self.assertEqual(gerrit.SKIPPED,
                     compile_culprit_action.CommitRevert('parameters', 'id'))
