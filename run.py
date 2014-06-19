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

def main(args):
  if not args or not args[0].startswith('infra.'):
    commands = []
    for root, _, files in os.walk('infra'):
      if '__main__.py' in files:
        commands.append(root.replace(os.path.sep, '.'))

    if args[0] == '--complete':
      print '\n'.join(commands)
      return

    print textwrap.dedent("""\
    usage: run.py infra.<module.path.to.tool> [args for tool]

    %s

    Available tools are:""") % __doc__.strip()
    for command in commands:
      print '  *', command
    return 1

  os.chdir(os.path.dirname(os.path.abspath(__file__)))
  os.execv(sys.executable, [sys.executable, '-u', '-m'] + args)

if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
