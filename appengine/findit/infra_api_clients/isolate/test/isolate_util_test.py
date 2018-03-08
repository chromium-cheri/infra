# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json
import logging
import mock
import zlib

from common import http_client_util
from infra_api_clients.isolate import isolate_util
from waterfall.test import wf_testcase


def _SimulateContent(d, encoded=False):
  content = zlib.compress(json.dumps(d))
  if encoded:
    content = base64.b64encode(content)
  return content


class IsolateUtilTest(wf_testcase.WaterfallTestCase):

  def setUp(self):
    super(IsolateUtilTest, self).setUp()
    self.content1 = json.dumps({
        'content':
            _SimulateContent(
                {
                    'files': {
                        'output.json': {
                            'h': 'h'
                        }
                    }
                }, encoded=True),
        'kind':
            'isolateservice#resourcesItem',
        'etag':
            '\'H_l3X6I4W5tDAoEMN5F54pK9RCg/teAVzABomW_XpYoLaFFl293qArc\''
    })
    self.content2 = json.dumps({
        'url': 'url',
        'kind': 'isolateservice#resourcesItem',
        'etag': '\'H_l3X6I4W5tDAoEMN5F54pK9RCg/teAVzABomW_XpYoLaFFl293qArc\''
    })

  def test_FetchFileFromIsolatedServerReturnNone(self):
    self.assertIsNone(isolate_util._FetchFileFromIsolatedServer(None, None)[0])

  @mock.patch.object(
      http_client_util, 'SendRequestToServer', return_value=('content', None))
  def test_FetchFileFromIsolatedServer(self, _):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }
    self.assertEqual(('content', None),
                     isolate_util._FetchFileFromIsolatedServer(
                         isolated_data, None))

  @mock.patch.object(http_client_util, 'SendRequestToServer')
  def testDownloadFileFromIsolatedServer(self, mock_request):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }

    expected_result = {'items': [{'name': 'task'}]}
    content3 = _SimulateContent(expected_result)

    mock_request.side_effect = [(self.content1, None), (self.content2, None),
                                (content3, None)]

    result, error = isolate_util.DownloadFileFromIsolatedServer(
        isolated_data, None)

    self.assertEqual(expected_result, result)
    self.assertIsNone(error)

  @mock.patch.object(
      http_client_util, 'SendRequestToServer', return_value=(None, {
          'code': 1
      }))
  def testDownloadFileFromIsolatedServerFailedForSecondHash(self, _):
    isolated_data = {
        'digest': 'not found',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }

    result, error = isolate_util.DownloadFileFromIsolatedServer(
        isolated_data, None)

    self.assertIsNone(result)
    self.assertIsNotNone(error)

  @mock.patch.object(
      http_client_util,
      'SendRequestToServer',
      return_value=('{"content":"eJyrrgUAAXUA+Q=="}', None))
  def testDownloadFileFromIsolatedServerFailedForParsingSecondHash(self, _):
    isolated_data = {
        'digest': 'not found',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }

    result, error = isolate_util.DownloadFileFromIsolatedServer(
        isolated_data, None)

    self.assertIsNone(result)
    self.assertIsNone(error)

  @mock.patch.object(http_client_util, 'SendRequestToServer')
  def testDownloadFileFromIsolatedServerFailedForFileUrl(self, mock_request):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }

    sample_error = {'code': 1}
    mock_request.side_effect = [(self.content1, None), (None, sample_error)]

    result, error = isolate_util.DownloadFileFromIsolatedServer(
        isolated_data, None)

    self.assertIsNone(result)
    self.assertEqual(sample_error, error)

  @mock.patch.object(http_client_util, 'SendRequestToServer')
  def testDownloadFileFromIsolatedServerFailedForFile(self, mock_request):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }
    mock_request.side_effect = [(self.content1, None), (self.content2, None),
                                (None, {
                                    'code': 1
                                })]
    result, error = isolate_util.DownloadFileFromIsolatedServer(
        isolated_data, None)

    self.assertIsNone(result)
    self.assertIsNone(error)

  def testProcessRetrievedContentMalformed(self):
    content = json.dumps({'a': 1})
    self.assertIsNone(isolate_util._ProcessRetrievedContent(content, None))

  @mock.patch.object(logging, 'info')
  def testProcessRetrievedContentException(self, mock_log):
    content = json.dumps({'content': base64.b64encode(zlib.compress('str'))})
    isolate_util._ProcessRetrievedContent(content, None)
    mock_log.assert_called_once_with('swarming result is invalid: str')
