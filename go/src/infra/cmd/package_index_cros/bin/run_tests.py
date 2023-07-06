# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Run pytest from chromite."""

import os
import sys

from chromite.lib import constants

if __name__ == "__main__":
  test_runner = os.path.join(constants.CHROMITE_DIR, "run_tests")

  # By default, chromite runs tests inside chroot unless the option is passed.
  # Since the script and the tests are expected to run outside of chroot only,
  # pass the argument.
  # See conftest.py for details.
  args = [test_runner, "--no-chroot"] + sys.argv[1:]
  os.execv(args[0], args)
