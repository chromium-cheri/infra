# Copyright (c) 2019 The LUCI Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for token_server.py."""

import unittest

import httplib2
import mock

from infra_libs import httplib2_utils
from infra_internal.services.cq import token_server


class TokenServerTest(unittest.TestCase):

  def test_throws_not_found_error(self):
    http_fake = httplib2_utils.HttpMock(
      [(r'.*',
       {'Content-Type': 'application/json', 'status': 404},
       '')])
    with mock.patch('infra_internal.services.cq.token_server._get_transport',
                    autospec=True, return_value=http_fake):
      c = token_server.TokenServerClient('', '')
      with self.assertRaises(token_server.ProjectNotFoundError):
        c.get_project_token('infra-internal')

  def test_throws_mint_error(self):
    http_fake = httplib2_utils.HttpMock(
      [(r'.*',
       {'Content-Type': 'application/json', 'status': 403},
       '')])
    with mock.patch('infra_internal.services.cq.token_server._get_transport',
                    autospec=True, return_value=http_fake):
      c = token_server.TokenServerClient('', '')
      with self.assertRaises(token_server.TokenMintError):
        c.get_project_token('infra-internal')

  def test_throws_other_rpc_error(self):
    http_fake = mock.Mock(httplib2.Http, autospec=True)
    exc_obj = Exception('network fluke')
    http_fake.request.side_effect = [exc_obj]
    with mock.patch('infra_internal.services.cq.token_server._get_transport',
                    autospec=True, return_value=http_fake):
      c = token_server.TokenServerClient('', '')
      with self.assertRaises(token_server.TokenMintError) as ctx:
        c.get_project_token('infra-internal')
      self.assertEqual(ctx.exception.exc_obj, exc_obj)

  def test_mint_token(self):
    http_fake = httplib2_utils.HttpMock(
      [(r'.*',
       {'Content-Type': 'application/json', 'status': 200},
       ')]}\'\n{"accessToken":"bla", "expiry":""}')])
    with mock.patch('infra_internal.services.cq.token_server._get_transport',
                    autospec=True, return_value=http_fake):
      c = token_server.TokenServerClient('', '')
      self.assertEqual(('bla', ''), c.get_project_token('infra-internal'))
