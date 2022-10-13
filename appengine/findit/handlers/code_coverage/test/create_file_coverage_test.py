# Copyright 2022 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.from datetime import datetime

import json
import mock
import webapp2

from gae_libs.handlers.base_handler import BaseHandler
from handlers.code_coverage import create_file_coverage
from handlers.code_coverage import utils
from model.code_coverage import FileCoverageByAuthor
from waterfall.test.wf_testcase import WaterfallTestCase


class ExportCoverageMetricsTest(WaterfallTestCase):
  app_module = webapp2.WSGIApplication([
      ('/coverage/task/create-file-coverage.*',
       create_file_coverage.CreateFileCoverageMetrics),
  ],
                                       debug=True)

  # This test uses the following code:
  # 1|  abc@google.com    1|int main() {
  # 2|  abc@google.com    1|  if ((2 > 1) || (3 > 2)) {
  # 3|  abc@google.com    1|    return 0;
  # 4|  def@google.com    1|  }
  # 5|  def@google.com    0|
  # 6|  def@google.com    0|  return 1;
  # 7|  def@google.com    0|}
  #
  # Where the first column is the line number, second column is the author
  # and the second column is the expected number of times the line is executed.

  @mock.patch.object(BaseHandler, 'IsRequestFromAppSelf', return_value=True)
  @mock.patch.object(create_file_coverage.FinditHttpClient, 'Get')
  @mock.patch.object(utils, 'GetFileContentFromGs')
  @mock.patch.object(create_file_coverage, 'GetV2Build')
  def testCoverageLogicInvoked(self, mock_get_build, mock_get_file_content,
                               mock_http_client, *_):
    # Mock buildbucket v2 API.
    build = mock.Mock()
    build.builder.project = 'chrome'
    build.builder.bucket = 'coverage'
    build.builder.builder = 'linux-code-coverage'
    build.output.properties.items.return_value = [
        ('coverage_is_presubmit', False),
        ('coverage_gs_bucket', 'code-coverage-data'),
        ('coverage_metadata_gs_paths', [
            'postsubmit/chromium.googlesource.com/chromium/src/'
            'aaaaa/coverage/linux-code-coverage/123456789/metadata',
        ]), ('mimic_builder_names', ['linux-code-coverage'])
    ]
    build.input.gitiles_commit = mock.Mock(
        host='chromium.googlesource.com',
        project='chromium/src',
        ref='refs/heads/main',
        id='123')
    mock_get_build.return_value = build
    llvm_data = {
        'data': [{
            'files': [{
                'segments': [
                    [1, 12, 1, True, True],
                    [2, 7, 1, True, True],
                    [2, 14, 1, True, False],
                    [2, 18, 0, True, True],
                    [2, 25, 1, True, False],
                    [2, 27, 1, True, True],
                    [4, 4, 0, True, False],
                    [6, 3, 0, True, True],
                    [7, 2, 0, False, False],
                ],
                'summary': {
                    'lines': {
                        'covered': 4,
                        'count': 7,
                    }
                },
                'filename': 'myfile.cc',
            }]
        }]
    }
    mock_get_file_content.return_value = json.dumps(llvm_data)
    blame_response = {
        'regions': [{
            'start': 1,
            'count': 3,
            'author': {
                'email': 'abc@google.com'
            }
        }, {
            'start': 4,
            'count': 4,
            'author': {
                'email': 'def@google.com'
            }
        }]
    }
    mock_http_client.side_effect = [(200, ')]}\'' + json.dumps(blame_response),
                                     None)]

    self.test_app.get(('/coverage/task/create-file-coverage?build_id=123'
                       '&coverage_json_shard_index=2'),
                      status=200)

    call = mock.call('https://chromium.googlesource.com/chromium/src/'
                     '+blame/123/myfile.cc?format=json')
    mock_http_client.assert_has_calls([call])
    fetched_file_coverage_data = FileCoverageByAuthor.query().fetch()
    self.assertEqual(2, len(fetched_file_coverage_data))
