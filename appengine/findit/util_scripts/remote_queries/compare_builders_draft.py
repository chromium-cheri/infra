# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Checks waterfall/trybot coverage."""

import os
import sys

_REMOTE_API_DIR = os.path.join(
    os.path.dirname(__file__), os.path.pardir, os.path.pardir)

sys.path.insert(1, _REMOTE_API_DIR)
from local_libs import remote_api



def main():
  # Get list of supported masters from config
  # For each supported master
    # Get list of builders from milo
    # For each builder:
      # if it's a builder/builder, add to results:{
        # Builder name, platform, whether it's luci, swarming dimensions or sample slave
      # if it's a tester, add its parent buildr to results


if __name__ == '__main__':
  main()
