# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import sys

from infra.path_hacks.depot_tools import gclient_eval


def main(argv):
  print gclient_eval
  return 0


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
