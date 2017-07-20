# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from google.appengine.ext import ndb

from libs import analysis_status
from libs import time_util
from model.base_suspected_cl import BaseSuspectedCL
from waterfall.test import wf_testcase
from waterfall import culprit_utils


class CulpritUtilsTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(time_util, 'GetUTCNow', return_value=datetime(2017, 7, 17))
  def testUpdateCuulpritNotificationStatus(self, _):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.put()

    culprit_utils.UpdateCulpritNotificationStatus(culprit.key.urlsafe(),
                                                  analysis_status.COMPLETED)
    culprit = ndb.Key(urlsafe=culprit.key.urlsafe()).get()

    self.assertEqual(culprit.cr_notification_status, analysis_status.COMPLETED)
    self.assertEqual(datetime(2017, 7, 17), culprit.cr_notification_time)

  def testUpdateCulpritNotificationStatusRunning(self):
    culprit = BaseSuspectedCL.Create('repo', 'revision', 123)
    culprit.put()

    culprit_utils.UpdateCulpritNotificationStatus(culprit.key.urlsafe(),
                                                  analysis_status.RUNNING)
    culprit = ndb.Key(urlsafe=culprit.key.urlsafe()).get()

    self.assertEqual(culprit.cr_notification_status, analysis_status.RUNNING)
