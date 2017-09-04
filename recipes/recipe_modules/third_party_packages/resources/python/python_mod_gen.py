#!/usr/bin/python
# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""

This script is intended to be run by the Python build interpreter, a minimal
bootstrap interpreter used during Python build. Consequently, it has access to
a reduced package set, and some decisions were made accordingly.

To generate the build interpreter, run:
  $ make platform

That will produce a "python" interpreter in the source root.
"""

import optparse
import os
import sys


def log(f, *arg):
  print >>sys.stderr, f % arg


def get_build_dir(root):
  with open(os.path.join(root, 'pybuilddir.txt')) as fd:
    return fd.read().strip()


class TempSysEnv(object):
  def __init__(self, path, argv):
    self._path = list(path) or []
    self._argv = list(argv) or []
    self._orig = {}

  def __enter__(self):
    orig = sys.path[:]
    sys.path = self._path + sys.path
    self._orig['path'] = orig

    orig = sys.argv[:]
    sys.argv = self._argv
    self._orig['argv'] = orig

  def __exit__(self, _exc_type, _exc_value, _traceback):
    orig = self._orig.pop('argv', None)
    if orig:
      sys.argv = orig

    orig = self._orig.pop('path', None)
    if orig:
      sys.path = orig


def _get_extensions(root, build_dir):
  lib_dir = os.path.join(root, 'Lib')

  # Enter a "setup.py" expected library pathing, and tell distutil we want to
  # build extensions.
  tse = TempSysEnv(
      [root, lib_dir, build_dir],
      ['python', 'build_ext'],
  )
  with tse:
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
  # analyzes the current Modules/Setup.local, and then saves an Extension for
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

  # Escape quotes in "v", since this will appear in a Makefile we have to
  # double-escape it.
  v = v.replace(r'"', r'\\\\"')
  return '-D%s=%s' % (k, v)


def _flag_dirs(root, flag, dirs, user_dirs):
  for ds in (user_dirs, dirs):
    for d in ds:
      if not os.path.isabs(d):
        d = os.path.join(root, d)
      yield '-%s%s' % (flag, d)


def _replace_suffix(root, l, old_suffix, new_suffix):
  for v in l:
    if v.endswith(old_suffix):
      v = v[:-len(old_suffix)] + new_suffix
    if not os.path.isabs(v):
      v = os.path.join(root, v)
    yield v


def main(args):
  def _mod_augmentation(option, _opt_str, value, parser):
    cur = getattr(parser.values, option.dest)
    parts = value.split('::', 1)
    if len(parts) == 1:
      cur.append((None, value))
    else:
      cur.append(parts)

  parser = optparse.OptionParser()
  parser.add_option('--root',
      help='Path to the root of the Python checkout, containing "setup.py".')
  parser.add_option('--skip', default=[], action='append',
      help='Name of a Python module to skip when translating.')
  parser.add_option('--include', default=[], action='append',
      help='Include this directory on all extensions.')
  parser.add_option('--libdir', default=[], action='append',
      help='Add this as a library serach directory for all extensions.')
  parser.add_option('--attach', metavar='[MOD::]VALUE',
      type=str, dest='attach', default=[],
      action='callback', callback=_mod_augmentation,
      help='Series of [MOD::]VALUE pairs of text to attach to the end of a '
           'given module definition. If no MOD is supplied, VALUE will be '
           'attached to all lines.')
  opts, _ = parser.parse_args(args)
  opts.skip = set(opts.skip)

  assert opts.root, 'A --root must be supplied'
  opts.root = os.path.abspath(opts.root)

  # We need to clear the existing "Setup.local", as it can influence module
  # probing.
  setup_local_path = os.path.join(opts.root, 'Modules', 'Setup.local')
  log('Clearing existing Setup.local: %r', setup_local_path)
  with open(setup_local_path, 'w+') as fd:
    pass

  build_dir = os.path.join(opts.root, get_build_dir(opts.root))
  log('Using build directory: %r', build_dir)

  log('Loading base extension definitions...')
  os.chdir(opts.root)
  exts = _get_extensions(opts.root, build_dir)

  # Compile our attachments into a dict.
  attachments = {}
  for mod, app in opts.attach:
    attachments.setdefault(mod, []).append(app)

  # Generate "Setup.local" with this information.
  with open(setup_local_path, 'w') as fd:
    def w(line):
      fd.write(line)
      fd.write('\n')

    # Include a banner.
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
      if ext.name in opts.skip:
        log('Skipping module: %r', ext.name)
        continue

      log('Emitting module: %r', ext.name)

      # Define statements don't parse properly if they have equals signs in
      # them. Rather than care about this too much, we'll just define a special
      # Makefile variable for each module with the defined values in it.
      def_name = None
      if ext.define_macros:
        def_name = '%s_DEFINES' % (ext.name,)
        w('%s=%s' % (
            def_name, ' '.join(_define_macro(d) for d in ext.define_macros)))

      entry = [
          ext.name,
      ]
      entry += []
      entry += _flag_dirs(opts.root, 'I', ext.include_dirs, opts.include)
      if not emitted_common:
        # While it's more correct to have every module line list the static
        # libraries that we need to link against, Python will blindly aggregate
        # them in its linking command, duplicates and all, resulting a pretty
        # horrendous command. Avoid this by only emitting static library
        # dependencies once and relying on Python's "Setup.local" parsing and
        # integration to properly propagate these to the actual linking command.
        entry += _flag_dirs(opts.root, 'L', ext.library_dirs, opts.libdir)
        entry += attachments.get(None, ())
        emitted_common = True
      entry += ext.extra_compile_args or ()
      entry += ext.extra_link_args or ()
      if def_name:
        entry.append('$(%s)' % (def_name,))
      entry += ext.sources
      entry += _replace_suffix(opts.root, ext.extra_objects or (), '.o', '.c')
      entry += attachments.get(ext.name, ())
      w(' '.join(entry))
      w('')


if __name__ == '__main__':
  sys.exit(main(sys.argv[1:]))
