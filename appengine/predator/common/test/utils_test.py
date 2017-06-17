# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import mock
import unittest

from common import utils


class UtilsTest(unittest.TestCase):

  def testCacheFunction(self):
    """Tests that ``Cache`` caches the result of a function call."""
    calculate = mock.Mock()
    calculate.return_value = 10

    @utils.Cache
    def func():
      return calculate()

    value = func()
    self.assertEqual(value, 10)

    calculate.return_value = 0
    value = func()
    self.assertEqual(value, 10)

  def testCacheMethod(self):
    """Tests that ``Cache`` caches the result of a method call."""
    calculate = mock.Mock()
    calculate.return_value = 10

    class TestClass(object):

      @utils.Cache
      def method(self):
        return calculate()

    obj = TestClass()
    value = obj.method()
    self.assertEqual(value, 10)

    calculate.return_value = 0
    value = obj.method()
    self.assertEqual(value, 10)

  def testCacheProperty(self):
    """Tests that ``Cache`` caches the result of a property method."""
    calculate = mock.Mock()
    calculate.return_value = 10

    class TestClass(object):

      @property
      @utils.Cache
      def prop(self):
        return calculate()

    obj = TestClass()
    value = obj.prop
    self.assertEqual(value, 10)

    calculate.return_value = 0
    value = obj.prop
    self.assertEqual(value, 10)

  def testCachedFunctionReturnsNone(self):
    """Tests that ``Cache`` successfully caches a ``None`` return value."""
    calculate = mock.Mock()
    calculate.return_value = None

    @utils.Cache
    def func():
      return calculate()

    value = func()
    self.assertIsNone(value)

    calculate.return_value = 10
    value = func()
    self.assertIsNone(value)
