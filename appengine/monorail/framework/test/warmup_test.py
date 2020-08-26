# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd

"""Tests for the warmup servlet."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

import fakeredis
import mock
import redis

from testing import testing_helpers

from framework import sql
from framework import warmup
from services import service_manager


class WarmupTest(unittest.TestCase):

  def setUp(self):
    #self.cache_manager = cachemanager_svc.CacheManager()
    #self.services = service_manager.Services(
    #    cache_manager=self.cache_manager)
    self.services = service_manager.Services()
    self.servlet = warmup.Warmup(
        'req', 'res', services=self.services)


  def testHandleRequest_NothingToDo(self):
    mr = testing_helpers.MakeMonorailRequest()
    actual_json_data = self.servlet.HandleRequest(mr)
    self.assertEqual(
        {'success': 1},
        actual_json_data)

class RedisVerificationTest(unittest.TestCase):

  @mock.patch('framework.redis_utils.CreateRedisClient')
  def testTestRedis(self, createRedisClient):
    self.services = service_manager.Services()
    self.servlet = warmup.RedisVerification(
        'req', 'res', services=self.services)
    mr = testing_helpers.MakeMonorailRequest()

    server = fakeredis.FakeServer()
    server.connected = True
    createRedisClient.return_value = fakeredis.FakeRedis(server=server)

    actual_json_data = self.servlet.HandleRequest(mr)
    self.assertEqual(
        {'success': 1},
        actual_json_data)

  @mock.patch('framework.redis_utils.CreateRedisClient')
  def testTestRedis_verificationFails(self, createRedisClient):
    self.services = service_manager.Services()
    self.servlet = warmup.RedisVerification(
        'req', 'res', services=self.services)
    mr = testing_helpers.MakeMonorailRequest()

    server = fakeredis.FakeServer()
    server.connected = False
    createRedisClient.return_value = fakeredis.FakeRedis(server=server)

    with self.assertRaises(redis.ConnectionError):
      self.servlet.HandleRequest(mr)
