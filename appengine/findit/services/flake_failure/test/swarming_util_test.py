# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import json
import mock

from services.flake_failure import swarming_util as flake_swarming
from waterfall import swarming_util
from waterfall.test import wf_testcase


class SwarmingUtilTest(wf_testcase.WaterfallTestCase):

  def testGetSwarmingBotCountsNodimentsions(self):
    self.assertEqual({}, flake_swarming.GetSwarmingBotCounts(None, None))

  @mock.patch.object(swarming_util, 'SendRequestToServer')
  def testGetSwarmingBotCounts(self, mock_fn):

    dimensions = {'os': 'OS', 'cpu': 'cpu'}

    content_data = {'count': '10', 'dead': '1', 'quarantined': '0', 'busy': '5'}
    mock_fn.return_value = (json.dumps(content_data), None)

    expected_counts = {
        'count': 10,
        'dead': 1,
        'quarantined': 0,
        'busy': 5,
        'available': 4
    }

    self.assertEqual(expected_counts,
                     flake_swarming.GetSwarmingBotCounts(dimensions, None))

  @mock.patch.object(flake_swarming, 'GetSwarmingBotCounts')
  def testCheckBotsAvailability(self, mock_fn):
    step_metadata = {'dimensions': {'os': 'OS'}}

    mock_fn.return_value = {
        'count': 20,
        'dead': 1,
        'quarantined': 0,
        'busy': 5,
        'available': 14
    }

    self.assertFalse(flake_swarming.BotsAvailableForTask(None))
    self.assertTrue(flake_swarming.BotsAvailableForTask(step_metadata))

  @mock.patch.object(
      swarming_util,
      'SendRequestToServer',
      return_value=(None, {
          'code': 1,
          'message': 'error'
      }))
  def testGetSwarmingBotCountsError(self, _):

    dimensions = {'os': 'OS', 'cpu': 'cpu'}
    self.assertEqual({}, flake_swarming.GetSwarmingBotCounts(dimensions, None))
