# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import unittest

from mac_toolchain import package_impl


class PackageTest(unittest.TestCase):

  def test_parse_args_defaults(self):
    args = package_impl.parse_args(['test/xcode'])
    self.assertEqual(args.xcode_path, 'test/xcode')
    self.assertEqual(args.cipd_package, 'infra_internal/ios/xcode')
    self.assertFalse(args.quiet)

  def test_parse_args_custom(self):
    args = package_impl.parse_args(
        ['test/xcode', '--cipd-package', 'custom/xcode', '--quiet'])
    self.assertEqual(args.xcode_path, 'test/xcode')
    self.assertEqual(args.cipd_package, 'custom/xcode')
    self.assertTrue(args.quiet)

  # TODO(crbug.com/475693): finish these when package() is implemented.
  def test_package(self):
    package_impl.package('test_xcode_path', 'test/cipd/package')
