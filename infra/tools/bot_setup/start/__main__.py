# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Sets up and starts a Swarming slave."""

import argparse
import sys


# pylint: disable=F0401
from infra.tools.bot_setup.start import swarming


if sys.platform.startswith('win'):
  # TODO(hinoka): Maybe we should also check E:\b?
  DEFAULT_ROOT = 'C:\\b'
else:
  DEFAULT_ROOT = '/b'


def parse_args():
  parser = argparse.ArgumentParser()
  parser.add_argument('-b', '--root_dir', default=DEFAULT_ROOT)
  return parser.parse_args()


def main():
  args = parse_args()
  root_dir = args.root_dir
  swarming.start("", root_dir)


if __name__ == '__main__':
  sys.exit(main())
