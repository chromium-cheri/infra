# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

import webapp2

from handlers import check_reverted_cls
from libs.gitiles.change_log import ChangeLog
from infra_api_clients.codereview import cl_info
from infra_api_clients.codereview import codereview_util
from infra_api_clients.codereview.rietveld import Rietveld
from model import revert_cl_status
from model.base_suspected_cl import RevertCL
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import suspected_cl_util
from waterfall.test import wf_testcase


_MOCKED_FINDIT_REVERTING_CL = cl_info.ClInfo('codereview.chromium.org/456')
_MOCKED_FINDIT_REVERTING_CL.commits = [
    cl_info.Commit('1001', 'e5f6a7b8', datetime(2017, 3, 15, 1, 10))]
_MOCKED_FINDIT_REVERTED_CL_INFO = cl_info.ClInfo('codereview.chromium.org/123')
_MOCKED_FINDIT_REVERTED_CL_INFO.commits = [
    cl_info.Commit('1000', 'a1b2c3d4', 1)]
_MOCKED_FINDIT_REVERTED_CL_INFO.reverts = [
    cl_info.Revert('1000', _MOCKED_FINDIT_REVERTING_CL,
                   check_reverted_cls._FINDIT_SERVICE_ACCOUNT,
                   datetime(2017, 3, 15, 1, 9))]

_MOCKED_SHERIFF_REVERTING_CL = cl_info.ClInfo(
    'codereview.chromium.org/456')
_MOCKED_SHERIFF_REVERTING_CL.commits = [
    cl_info.Commit('1001', 'e5f6a7b8', datetime(2017, 3, 15, 0, 8))]
_MOCKED_SHERIFF_REVERTED_CL_INFO = cl_info.ClInfo('codereview.chromium.org/123')
_MOCKED_SHERIFF_REVERTED_CL_INFO.commits = [
    cl_info.Commit('1000', 'a1b2c3d4', 1)]
_MOCKED_SHERIFF_REVERTED_CL_INFO.reverts = [
    cl_info.Revert('1000', _MOCKED_SHERIFF_REVERTING_CL,
                   'sheriff@chromium.org',
                   datetime(2017, 3, 15, 1, 7)),
    cl_info.Revert('1000', _MOCKED_FINDIT_REVERTING_CL,
                   check_reverted_cls._FINDIT_SERVICE_ACCOUNT,
                   datetime(2017, 3, 15, 1, 9))]  # Findit slower.

_MOCKED_SHERIFF_FAST_REVERTING_CL = cl_info.ClInfo(
    'codereview.chromium.org/456')
_MOCKED_SHERIFF_FAST_REVERTING_CL.commits = [
    cl_info.Commit('1001', 'e5f6a7b8', datetime(2017, 3, 15, 0, 8))]
_MOCKED_SHERIFF_FAST_REVERTED_CL_INFO = cl_info.ClInfo(
    'codereview.chromium.org/123')
_MOCKED_SHERIFF_FAST_REVERTED_CL_INFO.commits = [
    cl_info.Commit('1000', 'a1b2c3d4', 1)]
_MOCKED_SHERIFF_FAST_REVERTED_CL_INFO.reverts = [
    cl_info.Revert('1000', _MOCKED_SHERIFF_REVERTING_CL,
                   'sheriff@chromium.org',
                   datetime(2017, 3, 15, 1, 7))]

_MOCKED_FINDIT_FALSE_POSITIVE_CL = cl_info.ClInfo(
    'codereview.chromium.org/456')
_MOCKED_FINDIT_FALSE_POSITIVE_CL.commits = []  # Never committed.
_MOCKED_FINDIT_FALSE_POSITIVE_CL_INFO = cl_info.ClInfo(
    'codereview.chromium.org/123')
_MOCKED_FINDIT_FALSE_POSITIVE_CL_INFO.commits = [
    cl_info.Commit('1000', 'a1b2c3d4', 1)]
_MOCKED_FINDIT_FALSE_POSITIVE_CL_INFO.reverts = [
    cl_info.Revert('1000', _MOCKED_FINDIT_FALSE_POSITIVE_CL,
                   check_reverted_cls._FINDIT_SERVICE_ACCOUNT,
                   datetime(2017, 3, 15, 1, 9))]


class CheckRevertedCLsTest(wf_testcase.WaterfallTestCase):

  app_module = webapp2.WSGIApplication([
      ('/check-reverted-cls',
       check_reverted_cls.CheckRevertedCLs),
  ], debug=True)

  def testGetPatchsetID(self):
    patchset_id_1 = '1000'
    revision_1 = 'a1b2c3d4'
    timestamp_1 = datetime(2017, 3, 15, 0, 0)
    commit_1 = cl_info.Commit(patchset_id_1, revision_1, timestamp_1)

    patchset_id_2 = '1001'
    revision_2 = 'e5f6a1b2'
    timestamp_2 = datetime(2017, 3, 15, 0, 1)
    commit_2 = cl_info.Commit(patchset_id_2, revision_2, timestamp_2)

    commits = [commit_1, commit_2]

    self.assertEqual(
        patchset_id_1,
        check_reverted_cls._GetPatchsetID(revision_1, commits))
    self.assertIsNone(
        check_reverted_cls._GetPatchsetID('non_existent', commits))

  def testGetRevertsForPatchsetID(self):
    patchset_id_1 = '1000'
    timestamp_1 = datetime(2017, 3, 15, 0, 0)
    revert_1 = cl_info.Revert(patchset_id_1, None, None, timestamp_1)

    patchset_id_2 = '1002'
    timestamp_2 = datetime(2017, 3, 15, 0, 1)
    revert_2 = cl_info.Revert(patchset_id_2, None, None, timestamp_2)

    timestamp_3 = datetime(2017, 3, 15, 0, 2)
    revert_3 = cl_info.Revert(patchset_id_1, None, None, timestamp_3)

    reverts = [revert_2, revert_3, revert_1]

    self.assertEqual(
        [revert_1, revert_3],  # Ensure sorted by timestamp.
        check_reverted_cls._GetRevertsForPatchsetID(patchset_id_1, reverts))

  def testCheckRevertStatusOfSuspectedCLNoRevert(self):
    suspected_cl = WfSuspectedCL.Create('chromium', 'a1b2c3d4', 1)
    self.assertFalse(
        check_reverted_cls._CheckRevertStatusOfSuspectedCL(suspected_cl))

  @mock.patch.object(
      suspected_cl_util, 'GetCulpritChangeLog', return_value=ChangeLog(
          'author@chromium.org', 'committer@chromium.org', 'a1b2c3d4', 1,
          'message', [], 'commit.url', 'codereview.chromium.org/123'))
  @mock.patch.object(
      codereview_util, 'GetCodeReviewForReview', return_value=Rietveld(
          'codereview.chromium.org'))
  @mock.patch.object(
      codereview_util, 'GetChangeIdForReview', return_value='123')
  @mock.patch.object(Rietveld, 'GetClDetails',
                     return_value=_MOCKED_FINDIT_REVERTED_CL_INFO)
  def testCheckRevertStatusOfSuspectedCLReverted(
      self, *_):
    suspected_cl = WfSuspectedCL.Create('chromium', 'a1b2c3d4', 1)
    suspected_cl.revert_cl = RevertCL()

    check_reverted_cls._CheckRevertStatusOfSuspectedCL(suspected_cl)

    self.assertEqual(
        revert_cl_status.COMMITTED, suspected_cl.revert_cl.status)

  @mock.patch.object(
      suspected_cl_util, 'GetCulpritChangeLog', return_value=ChangeLog(
          'author@chromium.org', 'committer@chromium.org', 'a1b2c3d4', 1,
          'message', [], 'commit.url', 'codereview.chromium.org/123'))
  @mock.patch.object(
      codereview_util, 'GetCodeReviewForReview', return_value=Rietveld(
          'codereview.chromium.org'))
  @mock.patch.object(
      codereview_util, 'GetChangeIdForReview', return_value='123')
  @mock.patch.object(Rietveld, 'GetClDetails',
                     return_value=_MOCKED_SHERIFF_REVERTED_CL_INFO)
  def testCheckRevertStatusOfSuspectedCLSheriffIgnored(
      self, *_):
    suspected_cl = WfSuspectedCL.Create('chromium', 'a1b2c3d4', 1)
    suspected_cl.revert_cl = RevertCL()

    check_reverted_cls._CheckRevertStatusOfSuspectedCL(suspected_cl)

    self.assertEqual(
        revert_cl_status.DUPLICATE, suspected_cl.revert_cl.status)

  @mock.patch.object(
      suspected_cl_util, 'GetCulpritChangeLog', return_value=ChangeLog(
          'author@chromium.org', 'committer@chromium.org', 'a1b2c3d4', 1,
          'message', [], 'commit.url', 'codereview.chromium.org/123'))
  @mock.patch.object(
      codereview_util, 'GetCodeReviewForReview', return_value=Rietveld(
          'codereview.chromium.org'))
  @mock.patch.object(
      codereview_util, 'GetChangeIdForReview', return_value='123')
  @mock.patch.object(Rietveld, 'GetClDetails',
                     return_value=_MOCKED_SHERIFF_FAST_REVERTED_CL_INFO)
  def testCheckRevertStatusOfSuspectedCLSheriffMuchFaster(self, *_):
    suspected_cl = WfSuspectedCL.Create('chromium', 'a1b2c3d4', 1)
    suspected_cl.should_be_reverted = True

    check_reverted_cls._CheckRevertStatusOfSuspectedCL(suspected_cl)
    self.assertEqual(
        datetime(2017, 3, 15, 1, 7),
        suspected_cl.sheriff_revert_cl_created_time)

  @mock.patch.object(
      suspected_cl_util, 'GetCulpritChangeLog', return_value=ChangeLog(
          'author@chromium.org', 'committer@chromium.org', 'a1b2c3d4', 1,
          'message', [], 'commit.url', 'codereview.chromium.org/123'))
  @mock.patch.object(
      codereview_util, 'GetCodeReviewForReview', return_value=Rietveld(
          'codereview.chromium.org'))
  @mock.patch.object(
      codereview_util, 'GetChangeIdForReview', return_value='123')
  @mock.patch.object(Rietveld, 'GetClDetails',
                     return_value=_MOCKED_FINDIT_FALSE_POSITIVE_CL)
  def testCheckRevertStatusOfSuspectedCLFalsePositive(self, *_):
    suspected_cl = WfSuspectedCL.Create('chromium', 'a1b2c3d4', 1)
    suspected_cl.revert_cl = RevertCL()

    check_reverted_cls._CheckRevertStatusOfSuspectedCL(suspected_cl)
    self.assertEqual(
        revert_cl_status.FALSE_POSITIVE,
        suspected_cl.revert_cl.status)
