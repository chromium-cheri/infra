# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from common import http_client_util
from infra_api_clients import swarming_isolate_util
from waterfall.test import wf_testcase


class SwarmingIsolateUtilTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(
      http_client_util, 'SendRequestToServer', return_value=('content', None))
  def testSendRequestToServerWithRetry(self, mocked_request):
    content, error = swarming_isolate_util.SendRequestToServerWithRetry(
        'url', None)
    self.assertEqual(content, 'content')
    self.assertIsNone(error)

    expected_retry_parameters = {
        'should_retry': False,
        'timeout_seconds': 7200,
        'maximum_retry_interval': 300,
        'retry_backoff': 60
    }

    mocked_request.assert_has_called_once_with(
        'url', None, post_data=None, retry_parameters=expected_retry_parameters)
