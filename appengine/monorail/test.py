# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Sets up Monorail's test environment and runs tests."""

import sys

import pytest


if __name__ == '__main__':
  sys.exit(pytest.main(sys.argv[1:]))
