# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file
"""Unittest for the exceptions module."""

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

from framework import exceptions


class ErrorsManagerTest(unittest.TestCase):

  def testErrorsManager_Errors(self):
    err_manager = exceptions.ErrorsManager()
    err_manager.AddErrorMessage('The chickens are missing.')
    err_manager.AddErrorMessage('The foxes are free.')
    with self.assertRaises(exceptions.InputException):
      err_manager.TryRaiseException(exceptions.InputException)

  def testErrorsManager_NoErrors(self):
    err_manager = exceptions.ErrorsManager()
    err_manager.TryRaiseException(exceptions.InputException)
