#!/usr/bin/env python3
# Copyright (c) 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import sys


def main(argv):
  logging.basicConfig(level=logging.INFO)
  if len(argv) == 0:
    bootstrap_dir = os.path.dirname(os.path.abspath(__file__))
    infra_dir = os.path.dirname(bootstrap_dir)
    argv = [infra_dir]

  for root in argv:
    # This could take an argument, except gclient DEPS has no good way to pass
    # us an argument, and gclient getcwd() is ../ from our .gclient file. :(
    logging.debug("Cleaning orphaned *.pyc files from: %s" % root)

    for (dirpath, dirnames, filenames) in os.walk(root):
      pyc_files = list()
      py_files = set()
      for f in filenames:
        if f.endswith(".pyc"):
          pyc_files.append(f)
        elif f.endswith(".py"):
          py_files.add(f)

      try:
        dirnames.remove("__pycache__")
        pyc_files.extend(
            os.path.join("__pycache__", f)
            for f in os.listdir(os.path.join(dirpath, "__pycache__"))
            if f.endswith(".pyc"))
      except ValueError:
        pass

      for f in pyc_files:
        # Remove the cache tags to leave just the base python filename.
        if os.path.basename(f).partition('.')[0] + '.py' not in py_files:
          path = os.path.join(dirpath, f)
          logging.info("Deleting orphan *.pyc file: %s" % path)
          os.remove(path)


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
