# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Configuration and fixtures for pytest.

Based on chromite/conftest.py:
https://source.chromium.org/chromiumos/chromiumos/codesearch/+/main:chromite/conftest.py;drc=a248dc0412f254e1253625a92e1de0c68ea96ea9
"""


def pytest_addoption(parser):
  """Adds additional options to the default pytest CLI args."""

  # Mock the --no-chroot option passed to chromite/run_tests which later passes
  # it to pytest.
  # Since tests of package_index_cros are always run outside of chroot,
  # the --no-chroot option has no effect in pytest and only prevents
  # chromite/run_tests from entering chroot.
  parser.addoption(
      "--no-chroot",
      dest="chroot",
      action="store_false",
      help="Is passed by chromite/run_tests but has no effect",
  )
