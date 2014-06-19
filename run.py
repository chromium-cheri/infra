#!/usr/bin/env python
# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Wrapper for `python -m` to make running tools simpler.

In particular, allows gclient to change directories when running hooks for
infra.
"""

assert __name__ == '__main__'

import os
import sys
import textwrap

if len(sys.argv) < 2 or not sys.argv[1].startswith('infra.'):
  commands = []
  for root, _, files in os.walk('infra'):
    if '__main__.py' in files:
      commands.append(root.replace(os.path.sep, '.'))
  print textwrap.dedent("""\
  usage: run.py infra.<module.path.to.tool> [args for tool]

  Available tools are:""")
  for command in commands:
    print '  *', command
  sys.exit(1)
else:
  os.chdir(os.path.dirname(os.path.abspath(__file__)))
  os.execv(sys.executable, [sys.executable, '-u', '-m'] + sys.argv[1:])
