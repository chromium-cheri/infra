# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Tests for ../gerrit_meta_config_scanner.py"""

import argparse
import unittest

from infra.tools.gerrit_meta_config_scanner import gerrit_meta_config_scanner


class MyTest(unittest.TestCase):
  def test_arguments(self):
    parser = argparse.ArgumentParser()
    gerrit_meta_config_scanner.add_argparse_options(parser)
    args = parser.parse_args(['--my-argument', 'value'])
    self.assertEqual(args.my_argument, 'value')

## expect_tests style: the test method returns a value (expectation)
## that is stored when run in 'train' mode, and compared to in 'test' mode.
## If the stored and returned values do not match, the test fails.
## Use sparingly, asserts are usually better.
##
##   def test_my_first_test_with_expectation(self):
##     parser = argparse.ArgumentParser()
##     gerrit_meta_config_scanner.add_argparse_options(parser)
##     args = parser.parse_args(['--my-argument', 'value'])
##     return {'my_argument': args.my_argument}
