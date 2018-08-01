# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock

from google.protobuf import json_format

import model

from testing_utils import testing
import main

from components.prpc import encoding
from proto import build_pb2
from proto import common_pb2
from proto import rpc_pb2
from v2 import api as v2_api
from v2 import tokens


class BuildBucketBackendHandlersTest(testing.AppengineTestCase):

  @property
  def app_module(self):
    return main.create_backend_app()

  @mock.patch('service.check_expired_builds', autospec=True)
  def test_check_expired_builds(self, check_expired_builds):
    path = '/internal/cron/buildbucket/check_expired_builds'
    response = self.test_app.get(path, headers={'X-AppEngine-Cron': 'true'})
    self.assertEquals(200, response.status_int)
    check_expired_builds.assert_called_once_with()


class UpdateBuildTest(testing.AppengineTestCase):

  def _post_update(self, build_id, token, expect_errors=False):
    build = build_pb2.Build(
        id=build_id,
        status=common_pb2.STARTED,
    )
    build_req = rpc_pb2.UpdateBuildRequest(build=build)
    return self.test_app.post_json(
        '/prpc/buildbucket.v2.Builds/UpdateBuild',
        params=json_format.MessageToDict(build_req),
        headers={v2_api.BUILD_TOKEN_HEADER: token} if token else {},
        expect_errors=expect_errors)

  @property
  def app_module(self):
    return main.create_frontend_app()

  @mock.patch('components.utils.time_time', autospec=True)
  def test_valid(self, mock_time):
    mock_time.side_effect = [1, 2, 3]
    build_id = 123
    token = tokens.BuildToken.generate([], {'build_id': str(build_id)})
    response = self._post_update(build_id, token)
    got_pb = build_pb2.Build().FromString(response.body)
    want_pb = build_pb2.Build(id=build_id, status=common_pb2.STARTED)
    self.assertEquals(200, response.status_int)
    self.assertEqual(got_pb, want_pb)

  def test_missing_token(self):
    response = self._post_update(123, None, expect_errors=True)
    self.assertEquals(500, response.status_int)

  @mock.patch('components.utils.time_time', autospec=True)
  def test_expired_token(self, mock_time):
    mock_time.side_effect = [1, 2*model.BUILD_TIMEOUT.total_seconds()]
    build_id = 123
    token = tokens.BuildToken.generate([], {'build_id': str(build_id)})
    response = self._post_update(build_id, token, expect_errors=True)
    self.assertEquals(500, response.status_int)
