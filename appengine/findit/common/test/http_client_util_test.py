# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from datetime import datetime
import mock

from google.appengine.api.urlfetch_errors import ConnectionClosedError

from common import http_client_util
from common.findit_http_client import FinditHttpClient
from libs import time_util
from waterfall.test import wf_testcase


class HttpClientUtilTest(wf_testcase.WaterfallTestCase):

  def testGetBackoffSeconds(self):
    self.assertEqual(1, http_client_util._GetBackoffSeconds(1, 1, 1))
    self.assertEqual(2, http_client_util._GetBackoffSeconds(1, 2, 100))
    self.assertEqual(100, http_client_util._GetBackoffSeconds(1, 8, 100))

  # @mock.patch.object(
  #     FinditHttpClient, 'Post', side_effect=ConnectionClosedError())
  # @mock.patch.object(time, 'time', return_value=1518743428.995025)
  # def testSendRequestToServerRetryTimeout(self, *_):
  #   retry_parameters = {'should_retry': True, 'timeout_seconds': -3600}
  #   content, error = http_client_util.SendRequestToServer(
  #       'http://www.someurl.com',
  #       FinditHttpClient(),
  #       post_data={'data': 'data'},
  #       retry_parameters=retry_parameters)
  #   self.assertIsNone(content)
  #   self.assertTrue(error['retry_timeout'])

  @mock.patch.object(FinditHttpClient, 'Get')
  def testSendRequestToServerUnexpectedStatusCode(self, mocked_get):
    unexpected_status_code = 12345
    mocked_get.return_value = (unexpected_status_code, None)
    content, error = http_client_util.SendRequestToServer(
        'http://www.someurl.com', FinditHttpClient())
    self.assertIsNone(content)
    self.assertEqual(unexpected_status_code, error['code'])

  @mock.patch.object(FinditHttpClient, 'Get')
  def testSendRequestToServerSucceed(self, mocked_get):
    mocked_get.return_value = (200, 'content')
    content, error = http_client_util.SendRequestToServer(
        'http://www.someurl.com', FinditHttpClient())
    self.assertEqual(content, 'content')
    self.assertIsNone(error)

  @mock.patch.object(
      FinditHttpClient, 'Post', side_effect=ConnectionClosedError())
  @mock.patch.object(
      time_util,
      'GetUTCNow',
      side_effect=[
          datetime(2018, 2, 16, 21, 30, 30),
          datetime(2018, 2, 16, 21, 30, 30),
          datetime(2018, 2, 16, 21, 30, 32)
      ])
  @mock.patch.object(http_client_util, '_GetBackoffSeconds', return_value=0)
  def testSendRequestToServerRetryTimeout(self, *_):
    retry_parameters = {'should_retry': True, 'timeout_seconds': 1}
    content, error = http_client_util.SendRequestToServer(
        'http://www.someurl.com',
        FinditHttpClient(),
        post_data={'data': 'data'},
        retry_parameters=retry_parameters)
    self.assertIsNone(content)
    self.assertTrue(error['retry_timeout'])
