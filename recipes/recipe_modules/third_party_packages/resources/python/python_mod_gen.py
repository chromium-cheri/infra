#!/usr/bin/python
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import os
import logging
import contextlib
import sys


def get_build_dir(root):
  with open(os.path.join(root, 'pybuilddir.txt')) as fd:
    return fd.read().strip()


@contextlib.contextmanager
def temp_sys_path(*v):
  orig = sys.path[:]
  try:
    sys.path = list(v) + sys.path
    yield
  finally:
    sys.path = orig


@contextlib.contextmanager
def temp_sys_argv(*v):
  orig = sys.argv[:]
  try:
    sys.argv = list(v)
    yield
  finally:
    sys.argv = orig


def _get_extensions(root, build_dir):
  lib_dir = os.path.join(root, 'Lib')

  # Enter a "setup.py" expected library pathing, and tell distutil we want to
  # build extensions.
  with temp_sys_path(root, lib_dir, build_dir), \
       temp_sys_argv('python', 'build_ext'):
    import distutils
    import distutils.core
    import distutils.command.build_ext

    # Tells distutils main() function to stop after parsing the command line,
    # but before actually trying to build stuff.
    distutils.core._setup_stop_after = "commandline"

    # Causes the actual 'build stuff' part to be a small explosion.
    class PopExt(Exception):
      pass
    def Pop(*_):
      raise PopExt('boom')
    distutils.command.build_ext.build_ext.build_extensions = Pop
    distutils.command.build_ext.build_ext.build_extension = Pop

    # Have cpython's setup function actually invoke distutils to do everything.
    import setup
    setup.main()

  # We stopped before running any commands. We then pull the 'build_ext' command
  # out of the distribution (which core nicely caches for us at distutils.core),
  # and then finish finalizing it and then 'run' it.
  ext_builder = distutils.core._setup_distribution.get_command_obj('build_ext')
  ext_builder.ensure_finalized()

  # This does a bunch of additional setup (like setting Command.compiler), and
  # then ultimately invokes setup.PyBuildExt.build_extensions(). This function
  # analyses the current Modules/Setup.local, and then saves an Extension for
  # every module which should be dynamically built.
  #
  # It then calls through to the base `build_extensions` function, which we
  # earlier stubbed to raise an exception, and then finally prints some summary
  # information to stdout. Since we don't care to see the extra info on stdout,
  # we catch the exception, then look at the .extensions member.
  try:
    ext_builder.run()
  except PopExt:
    pass

  # Finally, we get all the extensions which should be built for this platform!
  for ext in ext_builder.extensions:
    assert isinstance(ext, distutils.extension.Extension)
    # some extensions are special and doesn't get fully configured until it's
    # actually built. *sigh*
    try:
      ext_builder.build_extension(ext)
    except PopExt:
      pass
  return ext_builder.extensions


def _define_macro(d):
  k, v = d
  if not v:
    return '-D%s' % (k,)
  return '-D%s=%s' % (k, v)


def _flag_dirs(root, flag, dirs, user_dirs):
  for ds in (user_dirs, dirs):
    for d in ds:
      if not os.path.isabs(d):
        d = os.path.join(root, d)
      yield '-%s%s' % (flag, d)


def main(args):
  def _abspath(v):
    return os.path.abspath(v)

  def _mod_augmentation(v):
    parts = v.split('::', 1)
    if len(parts) == 1:
      return None, v
    return parts

  parser = argparse.ArgumentParser()
  parser.add_argument('--root', required=True, type=_abspath,
      help='Path to the root of the Python checkout, containing "setup.py".')
  parser.add_argument('--skip', default=[], action='append',
      help='Name of a Python module to skip when translating.')
  parser.add_argument('--include', default=[], action='append',
      help='Include this directory on all extensions.')
  parser.add_argument('--libdir', default=[], action='append',
      help='Add this as a library serach directory for all extensions.')
  parser.add_argument('--attach', metavar='[MOD::]VALUE',
      default=[], action='append', type=_mod_augmentation,
      help='Series of [MOD::]VALUE pairs of text to attach to the end of a '
           'given module definition. If no MOD is supplied, VALUE will be '
           'attached to all lines.')
  args = parser.parse_args(args)
  args.skip = set(args.skip)

  # We need to clear the existing "Setup.local", as it can influence module
  # probing.
  setup_local_path = os.path.join(args.root, 'Modules', 'Setup.local')
  logging.info('Clearing existing Setup.local: %r', setup_local_path)
  with open(setup_local_path, 'w+') as fd:
    pass

  build_dir = os.path.join(args.root, get_build_dir(args.root))
  logging.info('Using build directory: %r', build_dir)

  logging.info('Loading base extension definitions...')
  os.chdir(args.root)
  exts = _get_extensions(args.root, build_dir)

  # Compile our attachments into a dict.
  attachments = {}
  for mod, app in args.attach:
    attachments.setdefault(mod, []).append(app)

  # Generate "Setup.local" with this information.
  with open(setup_local_path, 'w') as fd:
    def w(line):
      fd.write(line)
      fd.write('\n')

    # Include a '
    w('# This file was AUTO-GENERATED by Chrome Operations.')
    w('# Its contents are derived from the extension script defined in')
    w('# "setup.py" by processing it and extracting its extension definitions.')
    w('# The results are then fed back through "setup.py" with a header ')
    w('# telling it to compile them statically.')
    w('')
    w('*static*')
    w('')

    emitted_common = False
    for ext in exts:
      if ext.name in args.skip:
        logging.debug('Skipping module: %r', ext.name)
        continue

      logging.debug('Emitting module: %r', ext.name)
      entry = [
          ext.name,
      ]
      entry += [_define_macro(d) for d in ext.define_macros]
      entry += _flag_dirs(args.root, 'I', ext.include_dirs, args.include)
      if not emitted_common:
        # While it's more correct to have every module line list the static
        # libraries that we need to link against, Python will blindly aggregate
        # them in its linking command, duplicates and all, resulting a pretty
        # horrendous command. Avoid this by only emitting static library
        # dependencies once and relying on Python's "Setup.local" parsing and
        # integration to properly propagate these to the actual linking command.
        entry += _flag_dirs(args.root, 'L', ext.library_dirs, args.libdir)
        entry += attachments.get(None, ())
        emitted_common = True
      entry += ext.sources
      entry += attachments.get(ext.name, ())
      w(' '.join(entry))
      w('')


if __name__ == '__main__':
  logging.basicConfig(level=logging.DEBUG)
  sys.exit(main(sys.argv[1:]))
