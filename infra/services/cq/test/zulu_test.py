#!/usr/bin/env python
# Copyright 2015 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Unit tests for zulu.py."""

import datetime
import unittest

from infra_internal.services.cq import zulu


class ZuluTest(unittest.TestCase):
  def test_basic(self):
    self.assertTrue(zulu.is_naive(datetime.datetime.utcnow()))
    self.assertTrue(zulu.is_naive(datetime.datetime.utcfromtimestamp(0)))
    self.assertFalse(zulu.is_naive(zulu.now()))
    self.assertFalse(zulu.is_naive(zulu.utc(2014, 11, 10, 13, 10, 23)))
    self.assertFalse(zulu.is_naive(zulu.EPOCH))
    self.assertFalse(zulu.is_naive(
      zulu.parse_stiptime("2015-06-30T18:50:50.0Z")))

  def test_timestamp_usec(self):
    t = zulu.to_utc(datetime.datetime.utcfromtimestamp(620))
    t += datetime.timedelta(microseconds=125000)
    self.assertEqual(zulu.timestamp_usec(t), int(620.125 * 1e6))
