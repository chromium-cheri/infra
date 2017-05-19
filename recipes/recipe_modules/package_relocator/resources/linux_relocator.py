# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Makes a Linux package relocatable relative to an executable.

Requires "patchelf" to be in PATH.
"""


import argparse
import contextlib
import logging
import os
import stat
import subprocess
import sys


def is_elf(path):
  cmd = ['patchelf', '--print-soname', path]
  with open(os.devnull) as fd:
    return subprocess.call(cmd, stdout=fd, stderr=fd) == 0


@contextlib.contextmanager
def make_writeable(path):
  """Temporarily makes a file user-writable."""
  orig = os.stat(path).st_mode
  new = orig | stat.S_IWUSR
  if new == orig:
    yield
    return

  try:
    os.chmod(path, new)
    yield
  finally:
    os.chmod(path, orig)


def set_rpath(path, rpath):
  """Sets the library search path for "path" to "rpath"."""
  logging.info('Set rpath [%s] => %s', path, rpath)
  cmd = ['patchelf', '--set-rpath', rpath, path]

  with make_writeable(path):
    subprocess.check_call(cmd)


def main():
  parser = argparse.ArgumentParser()
  parser.add_argument('--base', required=True,
      help='Path to the relocatable base directory')
  parser.add_argument('--exe', required=True,
      help='Path to the main Python binary.')
  parser.add_argument('--lib', action='append', default=[],
      help='Path(s) to library directories.')
  opts = parser.parse_args()

  base = os.path.abspath(opts.base)
  executable_path = os.path.dirname(os.path.abspath(opts.exe))
  libs = [os.path.abspath(l) for l in opts.lib]

  for dirname, _dirnames, filenames in os.walk(base):
    for filename in filenames:
      path = os.path.join(dirname, filename)
      if os.path.islink(path) or path.endswith('.py') or not is_elf(path):
        continue
      rpath = os.pathsep.join([
          os.path.join('$ORIGIN', os.path.relpath(p, dirname))
          for p in libs])
      set_rpath(path, rpath)


if __name__ == '__main__':
  logging.basicConfig(level=logging.DEBUG)
  sys.exit(main())
