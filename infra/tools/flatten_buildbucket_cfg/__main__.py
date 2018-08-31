# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Flattens a buildbucket config proto."""

import sys

from infra.tools.flatten_buildbucket_cfg import flatten_buildbucket_cfg


USAGE = ('flatten_buildbucket_cfg [INPUT_FILE]\n'
         'Where INPUT_FILE is a text format buildbucket config ('
         'http://luci-config.appspot.com/schemas/projects:buildbucket.cfg)\n\n'
         'If INPUT_FILE is "-" or is not specified, will read from standard in.'
         )


def main(argv):
  if len(argv) >= 2:
    return USAGE
  if not argv or argv[0] == '-':
    input_file = sys.stdin
  else:
    input_file = open(argv[0])
  pbtext = flatten_buildbucket_cfg.flatten(input_file.read())
  print(pbtext)


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
