# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import webapp2

from handlers.flake.detection import detect_flakes
from waterfall.test import wf_testcase


class ObscureEmailsTest(wf_testcase.WaterfallTestCase):
  app_module = webapp2.WSGIApplication(
      [
        ('/detect-flakes', detect_flakes.DetectFlakes),
      ], debug=True)

  def testDetectFlakes(self):
    response = self.test_app.get('/detect-flakes',
                                 params={'format': 'json'},
                                 headers={'X-AppEngine-Cron': 'true'})
    self.assertEqual(response.status_code, 200)