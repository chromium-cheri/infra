# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Simplifies the extraction of archive files, and works under Windows."""

import argparse
import collections
import os
import sys


_UNPACK = collections.OrderedDict()

def _unpack_zip(archive, dest):
  import zipfile
  with zipfile.ZipFile(archive, 'r') as fd:
    fd.extractall(dest)

_UNPACK['.zip'] = _unpack_zip


def _unpack_tar(archive, dest):
  import tarfile
  with tarfile.open(archive, 'r') as tf:
    tf.extractall(dest)

_UNPACK['.tar.gz'] = _unpack_tar


def main(argv):
  parser = argparse.ArgumentParser()
  parser.add_argument('archive',
      help='Path to the archive to unpack.')
  parser.add_argument('dest',
      help='Path to the destination directory to extract into.')
  args = parser.parse_args(argv)

  if not os.path.exists(args.dest):
    os.makedirs(args.dest)

  for ext, fn in _UNPACK.iteritems():
    if args.archive.lower().endswith(ext):
      fn(args.archive, args.dest)
      return 0

  raise ValueError(
      'No unpack strategy for %r.' % (os.path.basename(args.archive),))


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
