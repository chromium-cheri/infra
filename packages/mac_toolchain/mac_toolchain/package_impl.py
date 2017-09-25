#!/usr/bin/env python
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Compress and upload Mac toolchain files.

Stored in in https://pantheon.corp.google.com/storage/browser/chrome-mac-sdk/.
"""

import argparse
import logging
import sys

from mac_toolchain import common


class PackageException(Exception):
  pass


def parse_args(argv):
  """Compress |target_dir| and upload to |TOOLCHAIN_URL|"""
  parser = argparse.ArgumentParser()
  parser.add_argument('xcode_path', help="Path to the Xcode.app.")
  # TODO(crbug.com/475693): may need multiple packages for parts of Xcode.
  parser.add_argument(
      '--cipd-package', default='infra_internal/ios/xcode',
      help='CIPD package name. Default: %(default)s.')
  parser.add_argument(
      '-q', '--quiet',
      action='store_true',
      help='Reduce log verbosity to warnings and errors only.')

  return parser.parse_args(argv)


# pylint: disable=unused-argument
def package(xcode_path, cipd_package):
  # TODO(crbug.com/475693): finish this.
  pass

def package_cmd():  # pragma: no cover
  args = parse_args(sys.argv[1:])
  common.setup_logging(args.quiet)

  try:
    package(args.xcode_path, args.cipd_package)
  except PackageException:
    logging.exception('Creating a package failed.')
    return 1

  return 0
