# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file or at
# https://developers.google.com/open-source/licenses/bsd
"""Tests for the redis helper class."""
from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

from framework import redis_utils


class RedisHelperTest(unittest.TestCase):

  def setUp(self):
    self.redis_helper = redis_utils.RedisHelper()

  def testFormatRedisKey(self):
    redis_key = self.redis_helper.FormatRedisKey(123)
    self.assertEqual('123', redis_key)
    redis_key = self.redis_helper.FormatRedisKey(123, namespace='testing:')
    self.assertEqual('testing:123', redis_key)
    redis_key = self.redis_helper.FormatRedisKey(123, prefix='foo:')
    self.assertEqual('foo:123', redis_key)
    redis_key = self.redis_helper.FormatRedisKey(
        123, prefix='bar:', namespace='testing:')
    self.assertEqual('testing:bar:123', redis_key)

  def testCreateRedisClient(self):
    redis_client = self.redis_helper.CreateRedisClient()
    self.assertIsNotNone(redis_client)
