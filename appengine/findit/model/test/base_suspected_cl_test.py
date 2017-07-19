# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock
import unittest

from gae_libs.pipeline_wrapper import pipeline_handlers

from libs import analysis_status
from libs import time_util
from model.base_suspected_cl import BaseSuspectedCL
from model.base_suspected_cl import RevertCL
from waterfall.test import wf_testcase


class BaseSuspectedCLTest(wf_testcase.WaterfallTestCase):

  app_module = pipeline_handlers._APP

  def testProjectName(self):
    culprit = BaseSuspectedCL.Create('chromium', 'r1', 123)
    self.assertEqual('chromium', culprit.project_name)

  def testRevertCLUrl(self):
    culprit = BaseSuspectedCL.Create('chromium', 'r1', 123)
    revert_cl = RevertCL()
    revert_cl.revert_cl_url = 'review_url'
    culprit.revert_cl = revert_cl
    self.assertEqual('review_url', culprit.revert_cl_url)

  def testCrNotificationStatusRunning(self):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.cr_notification_status = analysis_status.RUNNING
    self.assertTrue(culprit.cr_notification_processed)

  def testCrNotificationStatusNotSet(self):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    self.assertFalse(culprit.cr_notification_processed)

  def testCrNotificationStatus(self):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.cr_notification_status = analysis_status.COMPLETED
    self.assertTrue(culprit.cr_notified)

  @mock.patch.object(time_util, 'GetUTCNow', return_value=datetime(2017, 7, 17))
  def testUpdateNotificationStatus(self, _):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.UpdateNotificationStatus(analysis_status.COMPLETED)
    self.assertEqual(culprit.cr_notification_status, analysis_status.COMPLETED)
    self.assertEqual(datetime(2017, 7, 17), culprit.cr_notification_time)

  @mock.patch.object(time_util, 'GetUTCNow', return_value=datetime(2017, 7, 17))
  def testUpdateNotificationStatusAlreadyCompleted(self, _):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.cr_notification_status = analysis_status.COMPLETED
    culprit.UpdateNotificationStatus(analysis_status.COMPLETED)
    culprit.cr_notification_time = datetime(2017, 7, 16)
    self.assertEqual(culprit.cr_notification_status, analysis_status.COMPLETED)
    self.assertEqual(datetime(2017, 7, 16), culprit.cr_notification_time)

  def testUpdateNotificationStatusRunning(self):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.UpdateNotificationStatus(analysis_status.RUNNING)
    self.assertEqual(culprit.cr_notification_status, analysis_status.RUNNING)
