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

from mac_toolchain import common


def parse_args(argv, default_xcode_version, default_dir):
  parser = argparse.ArgumentParser()
  parser.add_argument(
      '-x', '--xcode-version',
      required=not default_xcode_version,
      default=default_xcode_version,
      help='Xcode version string to install. %s.' % (
          'Default=%(default)s' if default_xcode_version else 'Required'))
  parser.add_argument(
      '-o', '--output-dir',
      required=not default_dir,
      default=default_dir,
      help='Directory to install the Xcode.app. %s.' % (
          'Default=%(default)s' if default_dir else 'Required'))
  parser.add_argument(
      '-q', '--quiet',
      action='store_true',
      help='Reduce log verbosity to warnings and errors only.')

  return parser.parse_args(argv)


class InstallException(Exception):
  pass


# pylint: disable=unused-argument
def install(xcode_version, output_dir, platform=sys.platform):
  """Install specified Xcode version in `output_dir`.

  Args:
    xcode_version: (string) Apple Xcode version ID.
    output_dir:    (string) Installation directory.
    platform:      (string) Don't use; for testing only.
  """
  # TODO(crbug.com/475693): finish this.
  if platform != 'darwin':
    logging.warning('Not a Mac OS platform, exiting.')
    return


def install_cmd(default_xcode_version=None,
                default_dir=None):  # pragma: no cover
  args = parse_args(
      sys.argv[1:],
      default_xcode_version,
      default_dir,
  )
  common.setup_logging(args.quiet)

  try:
    install(args.xcode_version, args.output_dir)
  except InstallException:
    logging.exception('Failed to install Xcode.')
    return 1

  return 0
