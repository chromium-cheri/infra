# Copyright (c) 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import datetime
import logging
import multiprocessing.pool
import random
import unittest

import mock

from infra_internal.services.cq import errors
from infra_internal.services.cq import service_util
from infra_internal.services.cq import zulu
from infra_internal.services.cq.cria_cache import CachingCrIAProxy
from infra_internal.services.cq.cria_cache import Fake


class CachingCrIAProxyTest(unittest.TestCase):
  _base_date = zulu.to_utc(datetime.datetime(2016, 4, 23, 10, 59, 58))

  class Err(Exception):
    pass

  @mock.patch('infra_internal.services.cq.zulu.now',
              autospec=True, return_value=_base_date)
  def test_dont_cache_errors(self, _now_mock):
    mock_client = mock.Mock()
    mock_client.membership.return_value.execute.side_effect = iter([
      self.Err('oops'),
      {'is_member': True},
    ])
    with service_util.with_client(mock_client):
      proxy = CachingCrIAProxy('host', 'creds')
      with self.assertRaises(self.Err):
        proxy.is_member('group', 'user')
      self.assertEqual(len(proxy._lru), 0)
      self.assertTrue(proxy.is_member('group', 'user'))
      self.assertEqual(len(proxy._lru), 1)

  @mock.patch('infra_internal.services.cq.zulu.now', autospec=True)
  def test_cache_and_expire(self, now_mock):
    now_mock.side_effect = iter([
        self._base_date,  # no cache, RPC -> good -> write to cache.
        self._base_date + datetime.timedelta(seconds=1),  # use cached value.
        self._base_date + datetime.timedelta(seconds=5),  # too old, RPC error.
    ])
    mock_client = mock.Mock()
    mock_client.membership.return_value.execute.side_effect = iter([
      {'is_member': True},
      self.Err('oops'),
    ])
    with service_util.with_client(mock_client):
      proxy = CachingCrIAProxy(
          'host', 'creds', max_validity=datetime.timedelta(seconds=2))
      self.assertTrue(proxy.is_member('group', 'user'))
      self.assertEqual(len(proxy._lru), 1)
      self.assertTrue(proxy.is_member('group', 'user'))
      with self.assertRaises(self.Err):
        proxy.is_member('group', 'user')
      self.assertEqual(len(proxy._lru), 0)

  @mock.patch('infra_internal.services.cq.zulu.now',
              autospec=True, return_value=_base_date)
  @mock.patch.object(CachingCrIAProxy, '_is_member_rpc', autospec=True)
  def test_dont_grow_forever_and_use_lru_logic(self, is_member_mock, _now_mock):
    proxy = CachingCrIAProxy('host', 'creds', max_size=2)

    # Two RPCs, both returning true.
    is_member_mock.side_effect = iter([True, True])
    self.assertTrue(proxy.is_member('G1', 'U5'))
    self.assertTrue(proxy.is_member('G2', 'U8'))
    self.assertEqual(len(proxy._lru), 2)

    # Change oldest item to G2,U8, but no new RPC.
    self.assertTrue(proxy.is_member('G1', 'U5'))

    # Fetch 3rd item and force cache pruning.
    is_member_mock.side_effect = iter([False])
    self.assertFalse(proxy.is_member('G1', 'U6'))
    self.assertEqual(len(proxy._lru), 2)

    # Fetching G2, U8 now needs RPC call.
    is_member_mock.side_effect = iter([True])
    self.assertTrue(proxy.is_member('G2', 'U8'))

  def test_smoke_thread_safe(self):
    """Runs bunch of threads with deterministic is_member_rpc result,
    and ensures no corruption happens due to caching."""
    cria = CachingCrIAProxy(
        '', '',
        max_size=10,
        max_validity=datetime.timedelta(milliseconds=10))

    groups = {'even': 0, 'odd': 1}
    err = Exception('rpc error')
    def is_member_rpc(group, identity):
      if group not in groups:
        raise err
      return ((int(identity) % 2 == groups[group]), None)
    cria._is_member_rpc = is_member_rpc

    def work(i):
      group = {0: 'even', 1: 'odd', 2: 'empty or misspelled'}[(i % 5) % 3]
      identity = str(i % 7)
      # (group, identity) repeats itself every 7 * 15 = 105.
      try:
        actual = cria.is_member(group, identity)
      except Exception as actual:
        pass
      try:
        expected = is_member_rpc(group, identity)
      except Exception as expected:
        pass
      return (actual, expected)

    rand = random.Random(2003)
    work_items = range(105 * 20)
    rand.shuffle(work_items)

    pool = multiprocessing.pool.ThreadPool(20)
    try:
      results = pool.map(work, work_items)
    finally:
      pool.close()

    acts, exps = zip(*results)
    self.assertEqual(acts, exps)


class FakeTest(unittest.TestCase):
  def test(self):
    fake = Fake({'G1': ['U1']})
    self.assertTrue(fake.is_member('G1', 'U1'))
    self.assertFalse(fake.is_member('G1', 'U2'))
    self.assertFalse(fake.is_member('G0', 'U1'))

    fake.inject_rpc_failures(Exception('oops'), count=2)
    self.assertTrue(fake.is_member('G1', 'U1'))  # Cache hit.
    fake.clear_cache()
    for _ in xrange(2):
      with self.assertRaises(Exception):
        fake.is_member('G1', 'U1')

    self.assertTrue(fake.is_member('G1', 'U1'))
