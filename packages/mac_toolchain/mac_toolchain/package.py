#!/usr/bin/env python
# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Compress and upload Mac toolchain files.

Stored in in https://pantheon.corp.google.com/storage/browser/chrome-mac-sdk/.
"""

import argparse
import logging
import sys


class PackageException(Exception):
  pass


def parse_args(argv):
  """Compress |target_dir| and upload to |TOOLCHAIN_URL|"""
  parser = argparse.ArgumentParser()
  parser.add_argument('target_dir',
                      help="Xcode installation directory.")
  parser.add_argument('platform', choices=['ios', 'mac'],
                      help="Target platform for bundle.")
  parser.add_argument(
      '-q', '--quiet',
      action='store_true',
      help='Reduce log verbosity to warnings and errors only.')

  return parser.parse_args(argv)


def setup_logging(quiet):
  logging.basicConfig(level=logging.WARNING if quiet else logging.DEBUG)


def package(target_dir):
  # TODO(crbug.com/475693): finish this.
  pass

def package_cmd():
  args = parse_args(sys.argv[1:])
  setup_logging(args.quiet)

  try:
    package(args.target_dir, args.platform)
  except PackageException:
    logging.exception('Creating a package failed.')
    return 1

  return 0
