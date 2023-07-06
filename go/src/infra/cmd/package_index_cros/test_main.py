#!/usr/bin/env python3
# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Legacy way to call the package_index_cros script.

Users should prefer calling bin.run_tests module:

$ python3 -m bin.run_tests [args]
"""

import os
import sys

SCRIPT_DIR = os.path.dirname(os.path.abspath(__file__))


def _GetPythonPath(python_path: str) -> str:
  """Add the script's dir to PYTHONPATH to make it callable as module."""
  if not python_path:
    return SCRIPT_DIR
  else:
    return f"{python_path}:{SCRIPT_DIR}"


if __name__ == "__main__":
  new_env = os.environ.copy()
  new_env["PYTHONPATH"] = _GetPythonPath(new_env["PYTHONPATH"])

  args = [sys.executable, "-m", "bin.run_tests"] + sys.argv[1:]
  os.execve(args[0], args, new_env)
