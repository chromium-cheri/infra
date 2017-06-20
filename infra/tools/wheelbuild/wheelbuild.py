# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import logging
import os
import shutil
import subprocess
import sys

from . import cipd
from . import dockcross
from . import platform
from . import source
from . import toolchain
from . import util
from . import wheel


def _filter_platform_specs(selected_platforms, selected_specs):
  filtered_platforms = [platform.ALL[p] for p in (
      platform.NAMES if not selected_platforms else selected_platforms)]
  filtered_specs = wheel.SPEC_NAMES if not selected_specs else selected_specs
  return filtered_platforms, filtered_specs


def _main_docker_generate(args, system):
  names = args.platform or platform.NAMES

  with system.temp_subdir('docker_generate') as tdir:
    builder = dockcross.Builder(system, tdir)

    for name in names:
      plat = platform.ALL[name]
      if not plat.dockcross_base:
        util.LOGGER.info('Skipping [%s]: not configured for dockcross.', name)
        continue

      with util.Timer.run() as timer:
        util.LOGGER.info('Generating Docker platform [%s] => [%s].',
            name, plat.dockcross_image_tag)
        builder.build(plat, rebuild=args.rebuild, pull=args.pull)
      util.LOGGER.info('Completed building platform [%s] in %s',
          name, timer.delta)


def _main_wheel_build(args, system):
  platforms, specs = _filter_platform_specs(args.platform, args.wheel)

  for spec_name in specs:
    build = wheel.SPECS[spec_name]

    for plat in platforms:
      util.LOGGER.info('Running wheel build [%s] for [%s]',
          spec_name, plat.name)

      try:
        w = build.build(
            system,
            plat,
            allow_package=not args.no_packages,
            rebuild=args.rebuild)
      except wheel.Builder.PlatformNotSupported:
        util.LOGGER.warning('Not supported on: %s', plat.name)
        continue
      util.LOGGER.info('Finished wheel for package: %s', w.cipd_package)


def _main_package(args, system):
  platforms, specs = _filter_platform_specs(args.platform, args.wheel)
  for spec_name in specs:
    builder = wheel.SPECS[spec_name]

    # If this package is universal, then only build for the universal platform.
    pkg_platforms = platforms
    if builder.spec.universal:
      pkg_platforms = [platform.UNIVERSAL]

    for plat in pkg_platforms:
      try:
        w = builder.build(system, plat)
      except wheel.Builder.PlatformNotSupported:
        util.LOGGER.warning('Not supported on: %s', plat.name)
        continue

      package = w.cipd_package
      if cipd.package_exists(system, package):
        util.LOGGER.info('Package already exists: %s', package)
        continue

      if not args.upload:
        util.LOGGER.info('Refraining from uploading package (use --upload).')
        continue

      util.LOGGER.info('Uploading CIPD package for: %s', package)
      with system.temp_subdir('cipd_%s_%s' % w.spec.tuple) as tdir:
        shutil.copy(os.path.join(system.wheel_dir, w.filename), tdir)
        cipd.create_package(system, package, tdir)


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
  subparser.add_argument('--pull', action='store_true',
      help='Do an explicit docker pull for each base image.')
  subparser.add_argument('--platform', action='append', choices=platform.NAMES,
      help='If provided, only generate the named environment.')
  subparser.set_defaults(func=_main_docker_generate)

  # Subcommand: wheel-build
  subparser = subparsers.add_parser('wheel-build',
      help='Generate the named wheel.')
  subparser.add_argument('--rebuild', action='store_true',
      help='Force rebuild of package even if it is already built.')
  subparser.add_argument('--no-packages', action='store_true',
      help='Disallow downloading of packaged wheels.')
  subparser.add_argument('--platform', action='append',
      choices=platform.NAMES,
      help='Only build packages for the specified platform.')
  subparser.add_argument('--wheel', action='append',
      choices=wheel.SPEC_NAMES,
      help='Only build packages for the specified wheel(s).')
  subparser.set_defaults(func=_main_wheel_build)

  # Subcommand: package
  subparser = subparsers.add_parser('package',
      help='Generate CIPD wheel packages.')
  subparser.add_argument('--platform', action='append',
      choices=platform.NAMES,
      help='Only build packages for the specified platform.')
  subparser.add_argument('--wheel', action='append',
      choices=wheel.SPEC_NAMES,
      help='Only build packages for the specified wheel(s).')
  subparser.add_argument('--upload', action='store_true',
      help='Upload any missing CIPD packages.')
  subparser.set_defaults(func=_main_package)


def run(args):
  system = toolchain.System.initialize(args.root, leak=args.leak)
  return args.func(args, system)
