# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from services import gtest
from services import test_results
from waterfall import swarming_util
from waterfall import waterfall_config
from waterfall.test import wf_testcase


class TestResultsTest(wf_testcase.WaterfallTestCase):

  @mock.patch.object(swarming_util, 'GetIsolatedOutputForTask')
  def testIsTestEnabled(self, isolate_fn):
    test_name = 'test'
    isolate_fn.return_value = {'all_tests': ['test'], 'disabled_tests': []}
    self.assertTrue(test_results.IsTestEnabled('step', test_name, 1))

  @mock.patch.object(swarming_util, 'DownloadTestResults')
  def testRetrieveShardedTestResultsFromIsolatedServer(self, mock_data):
    isolated_data = [{
        'digest':
            'shard1_isolated',
        'namespace':
            'default-gzip',
        'isolatedserver':
            waterfall_config.GetSwarmingSettings().get('isolated_server')
    }, {
        'digest':
            'shard2_isolated',
        'namespace':
            'default-gzip',
        'isolatedserver':
            waterfall_config.GetSwarmingSettings().get('isolated_server')
    }]

    mock_data.side_effect = [({
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test1': [{
                'output_snippet': '[ RUN ] test1.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }, 200), ({
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test2': [{
                'output_snippet': '[ RUN ] test2.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }, 200)]
    result = test_results.RetrieveShardedTestResultsFromIsolatedServer(
        'step', isolated_data, None)
    expected_result = {
        'all_tests': ['test1', 'test2'],
        'per_iteration_data': [{
            'test1': [{
                'output_snippet': '[ RUN ] test1.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }],
            'test2': [{
                'output_snippet': '[ RUN ] test2.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }

    self.assertEqual(expected_result, result)

  @mock.patch.object(swarming_util, 'DownloadTestResults')
  def testRetrieveShardedTestResultsFromIsolatedServerOneShard(self, mock_data):
    isolated_data = [{
        'digest':
            'shard1_isolated',
        'namespace':
            'default-gzip',
        'isolatedserver':
            waterfall_config.GetSwarmingSettings().get('isolated_server')
    }]
    data = {'all_tests': ['test'], 'per_iteration_data': []}
    mock_data.return_value = (data, 200)

    result = test_results.RetrieveShardedTestResultsFromIsolatedServer(
        'step', isolated_data, None)

    self.assertEqual(data, result)

  @mock.patch.object(swarming_util, 'DownloadTestResults')
  def testRetrieveShardedTestResultsFromIsolatedServerFailed(self, mock_data):
    isolated_data = [{
        'digest':
            'shard1_isolated',
        'namespace':
            'default-gzip',
        'isolatedserver':
            waterfall_config.GetSwarmingSettings().get('isolated_server')
    }]
    mock_data.return_value = (None, 404)

    result = test_results.RetrieveShardedTestResultsFromIsolatedServer(
        'step', isolated_data, None)

    self.assertIsNone(result)

  def testIsTestResultsValid(self):
    test_results_log = {
        'per_iteration_data': [{
            'test2': [{
                'output_snippet': '[ RUN ] test2.\\r\\n',
                'output_snippet_base64': 'WyBSVU4gICAgICBdIEFjY291bnRUcm',
                'status': 'SUCCESS'
            }]
        }]
    }
    self.assertTrue(test_results.IsTestResultsValid('step', test_results_log))

  @mock.patch.object(gtest, 'GetFailedTestsInformation', return_value=({}, {}))
  def testGetFailedTestsInformation(self, _):
    self.assertEqual(({}, {}), test_results.GetFailedTestsInformation('a', {}))

  @mock.patch.object(gtest, 'GetConsistentTestFailureLog', return_value='log')
  def testGetConsistentTestFailureLog(self, _):
    self.assertEqual('log', test_results.GetConsistentTestFailureLog(
        'a', 'log'))

  @mock.patch.object(gtest, 'IsStepSupported', return_value=True)
  def testIsStepSupported(self, _):
    self.assertTrue(test_results.IsStepSupported('a', 'log'))

  @mock.patch.object(gtest, 'IsTaskHasUsefulResult', return_value=True)
  def testIsTaskHasUsefulResult(self, _):
    self.assertTrue(test_results.IsTaskHasUsefulResult('a', 'log'))

  @mock.patch.object(gtest, 'GetTestsRunStatuses', return_value={})
  def testGetTestsRunStatuses(self, _):
    self.assertEqual({}, test_results.GetTestsRunStatuses('a', None))

  @mock.patch.object(gtest, 'CheckTestOutputIsValid', return_value=True)
  def testCheckTestOutputIsValid(self, _):
    self.assertTrue(test_results.CheckTestOutputIsValid('a', 'log'))

  @mock.patch.object(gtest, 'DoesTestExist', return_value=True)
  def testDoesTestExist(self, _):
    self.assertTrue(test_results.DoesTestExist('a', 'log', 't'))

  @mock.patch.object(gtest, 'RemovePlatformFromStepName', return_value='s')
  def testRemovePlatformFromStepName(self, _):
    self.assertEqual('s', test_results.RemovePlatformFromStepName('s'))