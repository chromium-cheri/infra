# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Sets up Monorail's test environment and runs tests."""

import os
import sys

import pytest

if __name__ == '__main__':
  os.environ['GAE_RUNTIME'] = 'python3'
  os.environ['GAE_APPLICATION'] = 'testing-app'
  os.environ['SERVER_SOFTWARE'] = 'test'

  args = ['-Werror']
  args += ['--ignore', 'components']
  args += ['--ignore', 'gae_ts_mon']
  args += ['--reruns', '2']
  sys.exit(pytest.main(args + sys.argv[1:]))
