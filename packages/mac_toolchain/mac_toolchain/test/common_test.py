# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import unittest

from mac_toolchain import common


class CommonTest(unittest.TestCase):

  def test_setup_logging_verbose(self):
    logger = logging.Logger('verbose')
    common.setup_logging(False, logger=logger)
    self.assertEqual(logger.getEffectiveLevel(), logging.DEBUG)

  def test_setup_logging_quiet(self):
    logger = logging.Logger('quiet')
    common.setup_logging(True, logger=logger)
    self.assertEqual(logger.getEffectiveLevel(), logging.WARNING)
