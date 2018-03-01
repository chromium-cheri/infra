# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from infra_api_clients import swarming_isolate_util
from infra_api_clients import isolate_util
from waterfall.test import wf_testcase


class IsolateUtilTest(wf_testcase.WaterfallTestCase):

  def testFetchOutputJsonInfoFromIsolatedServerReturnNone(self):
    self.assertIsNone(
        isolate_util.FetchOutputJsonInfoFromIsolatedServer(None, None)[0])

  @mock.patch.object(
      swarming_isolate_util,
      'SendRequestToServerWithRetry',
      return_value=('content', None))
  def testFetchOutputJsonInfoFromIsolatedServer(self, _):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }
    self.assertEqual(('content', None),
                     isolate_util.FetchOutputJsonInfoFromIsolatedServer(
                         isolated_data, None))
