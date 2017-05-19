# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Makes an OSX package relocatable relative to an executable.

Requires "otool" and "install_name_tool" to be on PATH.
"""


import argparse
import contextlib
import logging
import os
import stat
import subprocess
import sys


def otool_list(path):
  """Runs 'otool' on a path and yields each shared library.

  If the path is invalid or does not have a shared library, yields nothing.
  """
  cmd = ['otool', '-L', path]
  proc = subprocess.Popen(cmd, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
  stdout, _ = proc.communicate()
  if proc.returncode != 0:
    return
  for line in stdout.splitlines():
    if line.strip().endswith(':'):
      continue
    yield line.strip().split(' ', 1)[0]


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


def rewrite_dep(path, dep, newdep):
  """Updates a dependency in "path" to "newdep" using "install_name_tool"."""
  logging.info('Rewrite [%s]: %s => %s', path, dep, newdep)
  cmd = ['install_name_tool']
  if os.path.samefile(path, dep):
    cmd += ['-id', newdep]
  else:
    cmd += ['-change', dep, newdep]
  cmd += [path]
  with make_writeable(path):
    subprocess.check_call(cmd)


def main():
  parser = argparse.ArgumentParser()
  parser.add_argument('--base', required=True,
      help='Path to the relocatable base directory')
  parser.add_argument('--exe', required=True,
      help='Path to the main Python binary.')
  opts = parser.parse_args()

  base = os.path.abspath(opts.base)
  executable_path = os.path.dirname(os.path.abspath(opts.exe))
  for dirname, _dirnames, filenames in os.walk(base):
    for filename in filenames:
      path = os.path.join(dirname, filename)
      if os.path.islink(path) or path.endswith('.py'):
        continue
      for dep in otool_list(path):
        if not dep.startswith(base):
          continue
        relpath = os.path.relpath(dep, executable_path)
        rewrite_dep(path, dep, os.path.join('@executable_path', relpath))


if __name__ == '__main__':
  logging.basicConfig(level=logging.DEBUG)
  sys.exit(main())
