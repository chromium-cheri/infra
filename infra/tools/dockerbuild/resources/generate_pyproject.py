# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file

import argparse
import os

__PYPROJECT_TOML = """
[build-system]
requires = [ {} ]
"""

if __name__ == "__main__":
  parser = argparse.ArgumentParser()
  parser.add_argument('--remotes', nargs='*', default=[])
  parser.add_argument('--locals', nargs='*', default=[])
  args = parser.parse_args()
  
  deps = args.remotes
  for dep in args.locals:
    name, path = dep.split('@')
    path = os.path.join(os.path.abspath(path))
    deps.append('{}@file://{}'.format(name, path))
  
  with open('pyproject.toml', 'w') as f:
    f.write(__PYPROJECT_TOML.format(','.join('"{}"'.format(d) for d in deps)))