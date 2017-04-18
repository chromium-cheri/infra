# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import subprocess
import sys

from . import dockcross
from . import platform
from . import source
from . import toolchain
from . import util
from . import wheel


class Environment(object):

  def __init__(self, name, config, root, bootstrap_path):
    self._name = name
    self._config = config
    self._root = root
    self._bootstrap_path = bootstrap_path

  @classmethod
  def create(cls, name, config, root=None):
    root = os.path.join(root or os.getcwd(), 'envs', name)
    if not os.path.isdir(root):
      os.makedirs(root)

    # Create the "dockcross" bootstrap script.
    # From: https://github.com/dockcross/dockcross
    bootstrap_path = os.path.join(root, 'dockcross')
    with open(bootstrap_path, 'w') as fd:
      subprocess.check_call([
            'docker', 'run', '--rm',
            'dockcross/%s' % (config.dockcross_base)
          ],
          stdout=fd)
    os.chmod(bootstrap_path, 0755)

    return cls(name, config, root, bootstrap_path)


def _main_docker_generate(args, system):
  platforms = platform.NAMES if not args.name else [args.name]

  with system.temp_subdir('docker_generate') as tdir:
    builder = dockcross.Builder(system, tdir)

    for name in platforms:
      plat = platform.ALL[name]

      with util.Timer.run() as timer:
        util.LOGGER.info('Generating Docker platform [%s] => [%s].',
            name, plat.dockcross_image_tag)
        builder.build(plat, rebuild=args.rebuild)
      util.LOGGER.info('Completed building platform [%s] in %s',
          name, timer.delta)


def _main_wheel_build(args, system):
  build = wheel.BUILDS[args.tag]
  with system.temp_subdir('wheel_build') as tdir:
    util.LOGGER.info('Running wheel build [%s]', args.tag)
    build.run(system)


def add_argparse_options(parser):
  parser.add_argument('--root', default=os.getcwd(),
      help='Root directory for checkouts and builds.')
  parser.add_argument('--leak', action='store_true',
      help='Leak temporary files instead of deleting them.')
  subparsers = parser.add_subparsers()

  # Subcommand: docker-generate
  subparser = subparsers.add_parser('docker-generate',
      help='Generate and install the base "dockcross" build environment.')
  subparser.add_argument('--rebuild', action='store_true',
      help='Force rebuild of the image, even if one already exists.')
  subparser.add_argument('name', nargs='?', choices=platform.NAMES,
      help='If provided, only generate the named environment.')
  subparser.set_defaults(func=_main_docker_generate)

  # Subcommand: wheel-build
  subparser = subparsers.add_parser('wheel-build',
      help='Generate the named wheel.')
  subparser.add_argument('--rebuild', action='store_true',
      help='Force rebuild of the image, even if one already exists.')
  subparser.add_argument('tag', metavar='tag',
      choices=sorted(wheel.BUILDS.keys()),
      help='The tag of the wheel to build, one of: %(choices)s.')
  subparser.set_defaults(func=_main_wheel_build)


def run(args):
  system = toolchain.System.initialize(args.root, leak=args.leak)
  return args.func(args, system)
