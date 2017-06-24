# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import textwrap

from model.base_suspected_cl import RevertCL
from model.wf_suspected_cl import WfSuspectedCL
from waterfall import create_revert_cl_pipeline
from waterfall import send_notification_to_irc_pipeline
from waterfall.send_notification_to_irc_pipeline import (
    SendNotificationToIrcPipeline)
from waterfall.test import wf_testcase


class SendNotificationToIrcPipelineTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(send_notification_to_irc_pipeline, 'IRCClient')
  def testNoNeedToSendNotification(self, mocked_irc):
    repo_name = 'chromium'
    revision = 'rev'
    revert_status = create_revert_cl_pipeline.CREATED_BY_SHERIFF
    pipeline = SendNotificationToIrcPipeline()
    pipeline.run(repo_name, revision, revert_status)

    mocked_irc.assert_not_called()

  @mock.patch.object(send_notification_to_irc_pipeline, 'IRCClient')
  def testSendNotificationNoCulprit(self, mocked_irc):
    repo_name = 'chromium'
    revision = 'rev'
    revert_status = create_revert_cl_pipeline.CREATED_BY_FINDIT
    pipeline = SendNotificationToIrcPipeline()
    pipeline.run(repo_name, revision, revert_status)

    mocked_irc.assert_not_called()

  @mock.patch.object(send_notification_to_irc_pipeline, 'IRCClient')
  def testSendNotificationNoRevert(self, mocked_irc):
    repo_name = 'chromium'
    revision = 'rev'
    revert_status = create_revert_cl_pipeline.CREATED_BY_FINDIT
    WfSuspectedCL.Create(repo_name, revision, 1).put()
    pipeline = SendNotificationToIrcPipeline()
    pipeline.run(repo_name, revision, revert_status)

    mocked_irc.assert_not_called()

  @mock.patch.object(send_notification_to_irc_pipeline, 'IRCClient')
  def testSendNotification(self, mocked_irc):
    repo_name = 'chromium'
    revision = 'rev'
    revert_status = create_revert_cl_pipeline.CREATED_BY_FINDIT

    culprit = WfSuspectedCL.Create(repo_name, revision, 1)
    culprit.revert_cl = RevertCL()
    culprit.revert_cl.revert_cl_url = 'revert_url'
    culprit.put()

    pipeline = SendNotificationToIrcPipeline()
    pipeline.run(repo_name, revision, revert_status)

    mocked_irc.assert_has_calls([
        mock.call('irc.freenode.net',
                  send_notification_to_irc_pipeline._IRC_CHANNEL,
                  send_notification_to_irc_pipeline._IRC_NICK, 'CulpritFinder')
    ])
