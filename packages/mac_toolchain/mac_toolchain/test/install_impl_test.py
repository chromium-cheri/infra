# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


import unittest

from mac_toolchain import install_impl


class InstallTest(unittest.TestCase):

  def test_parse_args_no_defaults(self):
    args = install_impl.parse_args(
        ['--xcode-version', 'test_xcode', '--output-dir', 'test/dir', '-q'],
        None, None)
    self.assertEqual(args.xcode_version, 'test_xcode')
    self.assertEqual(args.output_dir, 'test/dir')
    self.assertTrue(args.quiet)

  def test_parse_args_custom_defaults(self):
    args = install_impl.parse_args([], 'default_xcode', 'default/dir')
    self.assertEqual(args.xcode_version, 'default_xcode')
    self.assertEqual(args.output_dir, 'default/dir')
    self.assertFalse(args.quiet)

  # TODO(crbug.com/475693): finish these when install() is implemented.
  def test_install_non_mac(self):
    install_impl.install('test_xcode_path', 'test/cipd/package',
                         platform='some_weird_os')

  def test_install_mac(self):
    install_impl.install('test_xcode_path', 'test/cipd/package',
                         platform='darwin')
