# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import pickle

import webapp2

from testing_utils import testing

from handlers import process_flake_analysis_request
from model.flake.analysis import triggering_sources


class ProcessFlakeAnalysisRequestsTest(testing.AppengineTestCase):
  app_module = webapp2.WSGIApplication([
      ('/process-flake-analysis-request',
       process_flake_analysis_request.ProcessFlakeAnalysisRequest),
  ],
                                       debug=True)

  @mock.patch.object(process_flake_analysis_request.flake_analysis_service,
                     'ScheduleAnalysisForFlake')
  def testTaskQueueCanRequestAnalysis(self, mocked_func):
    response = self.test_app.post(
        '/process-flake-analysis-request',
        params=pickle.dumps(('request', 'email', False)),
        headers={'X-AppEngine-QueueName': 'task_queue'},
    )
    self.assertEquals(200, response.status_int)
    mocked_func.assert_called_once_with('request', 'email', False,
                                        triggering_sources.FINDIT_API)
