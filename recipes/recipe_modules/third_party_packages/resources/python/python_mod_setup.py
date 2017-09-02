# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import logging
import os
import re
import sys

_COMMENT_RE = re.compile(r'^#\s+')
_DEF_RE = re.compile(r'^#[A-Z_]+=')

def main():
  parser = argparse.ArgumentParser()
  parser.add_argument('--local-path', required=True,
      help='Path to the Setup.local script to augment.')
  parser.add_argument('--dist-path', required=True,
      help='Path to the Setup.dist script to load from.')
  parser.add_argument('--skip', default=(), nargs='*',
      help='Name of a Python module to skip when translating.')
  args = parser.parse_args()

  # Read source line-by-line.
  skip = set(args.skip)
  sentinel = '#*shared*'
  enabled = set()
  buf = []
  copying = False
  with open(args.dist_path, 'r') as dist, open(args.local_path, 'a+') as out:
    for line in dist:
      # Skip all lines until we hit our sentinel line.
      line = line.strip()
      if sentinel:
        if line == sentinel:
          sentinel = None
        continue

      # Is this a new module line?
      #
      # Comment blocks have a space after their comment: "# This is a comment."
      # Module blocks do not: "#readline ...".
      if (
          not line.startswith('#') or
          any(m.match(line) for m in (_COMMENT_RE, _DEF_RE))):
        buf.append(line)
        continue

      # This is a module line. Determine which module.
      line = line[1:]
      if not line:
        continue

      parts = line.split(' ', 1)
      module = parts[0]
      copying = module not in skip and module not in enabled
      if copying:
        logging.debug('Including module %r.', module)
        enabled.add(module)
        buf.append(line)
        for bl in buf:
          out.write(bl)
          out.write('\n')
      else:
        logging.debug('Skipping module %r.', module)
      buf = buf[:0]


    return 0


if __name__ == '__main__':
  logging.basicConfig(level=logging.DEBUG)
  sys.exit(main())
