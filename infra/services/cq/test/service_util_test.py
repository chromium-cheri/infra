# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests and mocks for service_util.py."""

import json
import os
import unittest

import mock

from apiclient import errors

from infra_internal.services.cq import service_util
from infra_internal.services.cq.test import mocks


_get_discovery_url = service_util._get_discovery_url


class ServiceUtilTest(unittest.TestCase):
  def setUp(self):
    service_util._cached_services = {}
    service_util._cached_service_pools = {}

    self._build_mock = mock.Mock()
    mock.patch('apiclient.discovery.build', self._build_mock).start()

    real_open = open
    def open_mock(name, *args):
      if name.endswith('creds_file'):
        name = os.path.join(os.path.dirname(__file__), 'data',
                            'fake.service.account.creds.json')
      return real_open(name, *args)
    mock.patch('__builtin__.open', open_mock).start()

  def tearDown(self):
    mock.patch.stopall()
    service_util._cached_client_pools.clear()

  def test_lease_creates_and_caches_service_objects_correctly(self):
    with service_util.lease('myapp.com', 'myapi', 'v1', 'creds_file'):
      pass
    # This should be returned from cache.
    with service_util.lease('myapp.com', 'myapi', 'v1', 'creds_file'):
      pass
    with service_util.lease('other.com', 'myapi', 'v1', 'creds_file'):
      pass
    with service_util.lease('myapp.com', 'otherapi', 'v1', 'creds_file'):
      pass
    with service_util.lease('myapp.com', 'myapi', 'v3', 'creds_file'):
      pass
    # Same as above + metric_name.
    with service_util.lease('myapp.com', 'myapi', 'v3', 'creds_file',
                            metric_name='metric'):
      pass

    expected_calls = [
      mock.call('myapi', 'v1', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('myapp.com')),
      mock.call('myapi', 'v1', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('other.com')),
      mock.call('otherapi', 'v1', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('myapp.com')),
      mock.call('myapi', 'v3', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('myapp.com')),
      mock.call('myapi', 'v3', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('myapp.com')),
    ]

    self._build_mock.assert_has_calls(expected_calls)

  def test_lease_pools_correctly(self):
    def lease():
      return service_util.lease('myapp.com', 'myapi', 'v1', 'creds_file')
    with lease():
      with lease():
        pass
      with lease():
        pass
    with lease():
      pass
    expected_calls = [
      mock.call('myapi', 'v1', http=mock.ANY,
                discoveryServiceUrl=_get_discovery_url('myapp.com'))
    ] * 2
    self._build_mock.assert_has_calls(expected_calls)

  def test_with_client(self):
    # TODO(tandrii): fix tests in this file to ensure they cleanup leftover
    # in _cached_client_pools.
    before = service_util._cached_client_pools.copy()
    self.assertEqual(service_util._preinstalled_pools, {})

    fake1 = mock.Mock(spec=['rpc'])
    fake1.rpc.return_value = 'my'
    fake2 = mock.Mock(spec=['rpc'])
    fake2.rpc.return_value = 'your'
    with service_util.with_client(fake1, 'myapp.com', 'myapi'):
      with service_util.with_client(fake2, 'yourapp.com'):

        with service_util.lease('myapp.com', 'myapi', 'v1', '') as c1:
          self.assertEqual(c1.rpc(), 'my')
          with service_util.lease('yourapp.com', 'yourapi', 'v2', '') as c2:
            self.assertEqual(c2.rpc(), 'your')
          with service_util.lease('yourapp.com', 'secretapi', 'v1', '') as c22:
            self.assertEqual(c22.rpc(), 'your')

          with service_util.lease('myapp.com', 'myapi', 'v1', '') as c11:
            # The same fake client is returned because
            self.assertEqual(c11.rpc(), 'my')

    # 2 RPCs were called on each fake.
    self.assertEqual(fake1.rpc.call_count, 2)
    self.assertEqual(fake2.rpc.call_count, 2)

    # Finally, ensure everything is cleaned up aftewards.
    self.assertEqual(service_util._preinstalled_pools, {})
    self.assertEqual(service_util._cached_client_pools, before)
