# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections


Package = collections.namedtuple('Package', (
    'name', 'tags', 'install_mode', 'compress_level'))

# "compress_level" value for "no compression".
COMPRESS_NONE = 0


INSTALL_SYMLINK = 'symlink'
INSTALL_COPY = 'copy'


def package_exists(system, package):
  cmd_base = [
      'cipd', 'resolve',
      package.name,
  ]
  for tag in package.tags:
    rc, _ = system.run(cmd_base + ['-version', tag])
    if not rc:
      return True
  return False


def create_package(system, package, root):
  cmd = [
      'cipd', 'create',
      '-compression-level', str(package.compress_level),
      '-in', root,
      '-install-mode', package.install_mode,
      '-name', package.name,
  ]
  for tag in package.tags or ():
    cmd += ['-tag', tag]
  system.check_run(cmd)
