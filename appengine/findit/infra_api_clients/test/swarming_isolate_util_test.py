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
  def testSendRequestToServerWithRetry(self, _):
    content, error = swarming_isolate_util.SendRequestToServerWithRetry(
        'url', None)
    self.assertEqual(content, 'content')
    self.assertIsNone(error)
