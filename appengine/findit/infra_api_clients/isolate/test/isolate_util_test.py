# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import base64
import json
import mock
import zlib

from infra_api_clients import http_client_util
from infra_api_clients.isolate import isolate_util
from waterfall.test import wf_testcase


class IsolateUtilTest(wf_testcase.WaterfallTestCase):

  def testFetchFileFromIsolatedServerReturnNone(self):
    self.assertIsNone(isolate_util.FetchFileFromIsolatedServer(None, None)[0])

  @mock.patch.object(
      isolate_util, 'ProcessRetrievedContent', return_value=('content', None))
  @mock.patch.object(
      http_client_util, 'SendRequestToServer', return_value=('content', None))
  def testFetchFileFromIsolatedServer(self, *_):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }
    self.assertEqual(('content', None),
                     isolate_util.FetchFileFromIsolatedServer(
                         isolated_data, None))

  @mock.patch.object(
      http_client_util, 'SendRequestToServer', return_value=(None, {
          'code': 1
      }))
  def testFetchFileFromIsolatedServerError(self, *_):
    isolated_data = {
        'digest': 'shard1_isolated',
        'namespace': 'default-gzip',
        'isolatedserver': 'isolated_server'
    }
    self.assertEqual((None, {
        'code': 1
    }), isolate_util.FetchFileFromIsolatedServer(isolated_data, None))

  def testProcessRetrievedContentMalformed(self):
    content = json.dumps({'a': 1})
    self.assertIsNone(isolate_util.ProcessRetrievedContent(content, None)[0])

  @mock.patch.object(http_client_util, 'SendRequestToServer')
  def testProcessRetrievedContentFailedForFileUrl(self, mock_request):
    content = json.dumps({
        'url': 'url',
        'kind': 'isolateservice#resourcesItem',
        'etag': '\'H_l3X6I4W5tDAoEMN5F54pK9RCg/teAVzABomW_XpYoLaFFl293qArc\''
    })
    sample_error = {'code': 1}
    mock_request.side_effect = [(None, sample_error)]

    result, error = isolate_util.ProcessRetrievedContent(content, None)

    self.assertIsNone(result)
    self.assertEqual(sample_error, error)

  def testProcessRetrievedContent(self):
    content_json = {'files': {'output.json': {'h': 'h'}}}
    content = json.dumps({
        'content': base64.b64encode(zlib.compress(json.dumps(content_json))),
        'kind': 'isolateservice#resourcesItem',
        'etag': '\'H_l3X6I4W5tDAoEMN5F54pK9RCg/teAVzABomW_XpYoLaFFl293qArc\''
    })

    result, error = isolate_util.ProcessRetrievedContent(content, None)

    self.assertEqual(json.dumps(content_json), result)
    self.assertIsNone(error)
