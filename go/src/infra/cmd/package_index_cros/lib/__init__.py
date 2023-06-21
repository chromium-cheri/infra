# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import sys

# |package_index_cros| dir.
PACKAGE_ROOT_DIR = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def _AddPackageToPath(package_path: str) -> None:
  # Append package's parent dir to path.
  sys.path.append(os.path.dirname(package_path))


def _FindChromite():
  """Find the chromite dir in a repo, gclient, or submodule checkout."""

  def Find(path):
    path = os.path.abspath(path)
    # Depending on the checkout type (whether repo chromeos or gclient chrome)
    # Chromite lives in a different location.
    roots = (
        (".repo", "chromite/.git"),
        (".gclient", "src/third_party/chromite/.git"),
        ("src/.gitmodules", "src/third_party/chromite/.git"),
    )

    while path != "/":
      for root, chromite_git_dir in roots:
        if all(
            os.path.exists(os.path.join(path, x))
            for x in [root, chromite_git_dir]):
          return os.path.dirname(os.path.join(path, chromite_git_dir))
      path = os.path.dirname(path)
    return None

  return Find(os.getcwd()) or Find(PACKAGE_ROOT_DIR)


# Try to find chromite and append if to python path.
chromite_dir = _FindChromite()
if not chromite_dir:
  sys.stderr.write(
      """ERROR: Couldn't find the chromite in any of parents dir of cwd or
script checkout.

Please change to a directory inside your Chromium OS source tree
and retry.  If you need to setup a Chromium OS source tree, see
  https://chromium.googlesource.com/chromiumos/docs/+/HEAD/developer_guide.md
""")
  sys.exit(127)

_AddPackageToPath(chromite_dir)
