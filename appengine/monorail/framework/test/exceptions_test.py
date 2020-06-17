# Copyright 2020 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
"""Unittest for the exceptions module."""

from __future__ import print_function
from __future__ import division
from __future__ import absolute_import

import unittest

from framework import exceptions


class ErrorsManagerTest(unittest.TestCase):

  def testErrorsManager_Errors(self):
    """We raise the given exception if there are errors."""
    err_manager = exceptions.ErrorsManager()
    err_manager.AddErrorMessage('The chickens are missing.')
    err_manager.AddErrorMessage('The foxes are free.')
    with self.assertRaisesRegexp(
        exceptions.InputException,
        'The chickens are missing.\nThe foxes are free.'):
      err_manager.TryRaiseException(exceptions.InputException)

  def testErrorsManager_NoErrors(self):
    """ We don't raise exceptions if there are not errors. """
    err_manager = exceptions.ErrorsManager()
    err_manager.TryRaiseException(exceptions.InputException)
