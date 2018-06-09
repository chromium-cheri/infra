# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import webapp2

from google.appengine.api import app_identity

from gae_libs.handlers.base_handler import BaseHandler
from handlers.flake.detection import detect_flakes
from waterfall.test.wf_testcase import WaterfallTestCase
from services.flake_detection import detect_cq_false_rejection_flakes


class DetectCQFalseRejectionFlakesTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication(
      [
          ('/flake/detection/cron/detect-cq-false-rejection-flakes',
           detect_flakes.DetectCQFalseRejectionFlakes),
      ],
      debug=True)

  @mock.patch.object(
      app_identity, 'get_application_id', return_value='findit-for-me-staging')
  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  @mock.patch.object(detect_cq_false_rejection_flakes, 'QueryAndStoreFlakes')
  def testDetectionIsTriggeredOnStaging(self, mocked_query_func,
                                        mocked_request_from_app, _):
    response = self.test_app.get(
        '/flake/detection/cron/detect-cq-false-rejection-flakes')
    self.assertEqual(200, response.status_int)
    self.assertTrue(mocked_query_func.called)
    self.assertTrue(mocked_request_from_app.called)

  @mock.patch.object(
      app_identity, 'get_application_id', return_value='findit-for-me')
  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  @mock.patch.object(detect_cq_false_rejection_flakes, 'QueryAndStoreFlakes')
  def testDetectionIsNotTriggeredOnProduction(self, mocked_query_func,
                                              mocked_request_from_app, _):
    response = self.test_app.get(
        '/flake/detection/cron/detect-cq-false-rejection-flakes')
    self.assertEqual(200, response.status_int)
    self.assertFalse(mocked_query_func.called)
    self.assertTrue(mocked_request_from_app.called)
