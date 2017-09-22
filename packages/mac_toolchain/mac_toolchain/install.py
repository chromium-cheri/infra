# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""
If the current toolchain is not what is requested:
  * Downloads and unpacks the appropriate Xcode.app.
    * Requires `cipd` in the PATH.
  * Installs required packages and accepts the license.
    * If xcode-select and xcodebuild are not passwordless in sudoers, requires
      user interaction.
"""

import argparse
import logging
import sys


def parse_args(argv, default_xcode_version, default_dir):
  parser = argparse.ArgumentParser()
  parser.add_argument(
      '--xcode-version',
      required=default_xcode_version is None,
      default=default_xcode_version,
      help='Xcode version string to install. Default=%(default)s.')
  parser.add_argument(
      '--output-dir',
      required=default_dir is None,
      default=default_dir,
      help='Directory to install the Xcode.app. Default=%(default)s.')
  parser.add_argument(
      '-q', '--quiet',
      action='store_true',
      help='Reduce log verbosity to warnings and errors only.')

  return parser.parse_args(argv)


class InstallException(Exception):
  pass


def setup_logging(quiet):
  logging.basicConfig(level=logging.WARNING if quiet else logging.DEBUG)


def install(xcode_version, output_dir):
  # TODO(crbug.com/475693): finish this.
  pass


def install_cmd(default_xcode_version=None, default_dir=None):
  if sys.platform != 'darwin':
    return 0

  args = parse_args(
      sys.argv[1:],
      default_xcode_version,
      default_dir,
  )
  setup_logging(args.quiet)

  try:
    install(args.xcode_version, args.output_dir)
  except InstallException:
    logging.exception('Failed to install Xcode.')
    return 1

  return 0
