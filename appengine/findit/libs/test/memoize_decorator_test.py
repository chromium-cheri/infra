# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from google.appengine.ext import testbed

from libs.memoize_decorator import memoized


class MemoizeDecoratorTest(unittest.TestCase):
  def setUp(self):
    self.testbed = testbed.Testbed()
    self.testbed.activate()
    self.testbed.init_memcache_stub()
    self.decorated_run_counts = 0

  def tearDown(self):
    self.testbed.deactivate()

  def testMemoizeDecorator(self):
    @memoized()
    def increment(v):
      self.decorated_run_counts += 1
      return v + 1

    self.assertEqual(1000, increment(999))
    self.assertEqual(1000, increment(999))
    self.assertEqual(1000, increment(999))
    self.assertEqual(1000, increment(999))
    # The decorated function will run only once, and the result will be cached.
    self.assertEqual(self.decorated_run_counts, 1)
  def testMemoizeDecoratorNoneResult(self):
    @memoized()
    def magic(_v):
      self.decorated_run_counts += 1
      # Imagine a very expensive operation is done here.
      return None

    self.assertIsNone(magic(123))
    self.assertIsNone(magic(123))
    self.assertIsNone(magic('123'))
    self.assertIsNone(magic('123'))
    # The function ran only twice.
    self.assertEqual(self.decorated_run_counts, 2)

  # The decorated function receives function as argument.
  def testMemoizeDecoratorWeirdArgs(self):
    # To keep count of how many times the function is actually run.
    @memoized()
    def magic(v):
      self.decorated_run_counts += 1
      return v(1)

    self.assertEqual(2, magic(lambda x: x + 1))
    self.assertEqual(2, magic(lambda x: x + 1))
    # The result is not cached, hence func ran twice.
    self.assertEqual(self.decorated_run_counts, 2)

  # The decorated function returns another function.
  def testMemoizeDecoratorWeirdResult(self):
    # To keep count of how many times the function is actually run.
    @memoized()
    def increment(v):
      self.decorated_run_counts += 1
      return lambda x: x + v

    self.assertEqual(2, increment(1)(1))
    self.assertEqual(2, increment(1)(1))
    # The result is not cached, hence func ran twice.
    self.assertEqual(self.decorated_run_counts, 2)
