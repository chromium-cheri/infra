# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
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


def _main_sources(args, system):
  for src in sorted(source.Source.all()):
    util.LOGGER.info('Source: %s @ %s', src.name, src.version)
    if args.list:
      continue

    with util.tempdir(system.root, src.tag) as tdir:
      system.repo.ensure(src, tdir)


def _main_docker_mirror(args, system):
  plats = [platform.ALL[name] for name in (args.platform or platform.NAMES)]
  builder = dockcross.Builder(system)
  for plat in plats:
    if not plat.dockcross_base:
      util.LOGGER.info('Skipping [%s]: not configured for dockcross.', name)
      continue

    util.LOGGER.info('Mirroring base image for [%s]...', plat.name)
    builder.mirror_base_image(plat, upload=args.upload)


def _main_docker_generate(args, system):
  names = args.platform or platform.NAMES
  builder = dockcross.Builder(system)

  for name in names:
    plat = platform.ALL[name]
    if not plat.dockcross_base:
      util.LOGGER.info('Skipping [%s]: not configured for dockcross.', name)
      continue

    with util.Timer.run() as timer:
      util.LOGGER.info('Generating Docker image for %r...', name)
      dx = builder.build(plat, rebuild=args.rebuild, upload=args.upload)
      util.LOGGER.info('Generated Docker image [%s]', dx.identifier)

    util.LOGGER.info('Completed building platform [%s] in %s',
        name, timer.delta)


def _main_wheel_build(args, system):
  platforms, specs = _filter_platform_specs(args.platform, args.wheel)

  for spec_name in specs:
    build = wheel.SPECS[spec_name]

    seen = set()
    for plat in platforms:
      w = build.wheel(system, plat)
      if w.cipd_package in seen:
        continue

      util.LOGGER.info('Running wheel build [%s] for [%s]',
          spec_name, plat.name)
      try:
        build.build(w, system, rebuild=args.rebuild)
      except wheel.PlatformNotSupported:
        util.LOGGER.warning('Not supported on: %s', plat.name)
        continue
      util.LOGGER.info('Finished wheel for package: %s', w.cipd_package)
      seen.add(w.cipd_package)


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
      except wheel.PlatformNotSupported:
        util.LOGGER.warning('Not supported on: %s', plat.name)
        continue

      package = w.cipd_package
      if system.cipd.exists(package.name, package.version):
        util.LOGGER.info('Package already exists: %s', package)
        continue

      if not args.upload:
        util.LOGGER.info('Refraining from uploading package (use --upload).')
        continue

      util.LOGGER.info('Uploading CIPD package for: %s', package)
      with system.temp_subdir('cipd_%s_%s' % w.spec.tuple) as tdir:
        shutil.copy(os.path.join(system.wheel_dir, w.filename), tdir)
        cipd.create_package(system, package, tdir)


def _main_run(args, system):
  plat = platform.ALL[args.platform]
  builder = dockcross.Builder(system)

  util.LOGGER.info('Configuring Docker image for %r...', plat.name)
  dx = builder.build(plat)

  dx_args = args.args
  if dx_args and dx_args[0] == '--':
    dx_args = dx_args[1:]

  util.LOGGER.info('Running command (cwd=%s): %s', args.workdir, args.args)
  dx = dx.bind(args.workdir)
  return dx.run(dx_args, stdout=sys.stdout, stderr=sys.stderr)


def add_argparse_options(parser):
  cwd = os.getcwd()

  parser.add_argument('--root',
      default=os.path.join(cwd, '.wheelbuild'),
      help='Root directory for checkouts and builds.')
  parser.add_argument('--leak', action='store_true',
      help='Leak temporary files instead of deleting them.')
  parser.add_argument('--offline', action='store_true',
      help='Use locally-cached values or fail.')

  group = parser.add_argument_group('sources')
  group.add_argument('--upload-sources', action='store_true',
      help='Enable uploading of generated source CIPD packages.')
  group.add_argument('--force-source-download', action='store_true',
      help='Force download of sources even if a packaged version already '
           'exists in CIPD.')

  subparsers = parser.add_subparsers()

  # Subcommand: sources
  subparser = subparsers.add_parser('sources',
      help='Ensure that all registered source files can be downloaded.')
  subparser.add_argument('--list', action='store_true',
      help='Rather than processing sources, just list and exit.')
  subparser.set_defaults(func=_main_sources)

  # Subcommand: docker-mirror
  subparser = subparsers.add_parser('docker-mirror',
      help='Mirror public Docker base images to our internal repository.')
  subparser.add_argument('--upload', action='store_true',
      help='Upload the tagged images to the internal repository.')
  subparser.add_argument('--platform', action='append', choices=platform.NAMES,
      help='If provided, only mirror images for the named platforms.')
  subparser.set_defaults(func=_main_docker_mirror)

  # Subcommand: docker-generate
  subparser = subparsers.add_parser('docker-generate',
      help='Generate and install the base "dockcross" build environment.')
  subparser.add_argument('--rebuild', action='store_true',
      help='Force rebuild of the image, even if one already exists.')
  subparser.add_argument('--platform', action='append', choices=platform.NAMES,
      help='If provided, only generate the named environment.')
  subparser.add_argument('--upload', action='store_true',
      help='Upload any generated Docker images.')
  subparser.set_defaults(func=_main_docker_generate)

  # Subcommand: wheel-build
  subparser = subparsers.add_parser('wheel-build',
      help='Generate the named wheel.')
  subparser.add_argument('--rebuild', action='store_true',
      help='Force rebuild of package even if it is already built.')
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

  # Subcommand: run
  subparser = subparsers.add_parser('run',
      help='Run the supplied subcommand in a "dockcross" container.')
  subparser.add_argument('--platform', required=True,
      choices=platform.NAMES,
      help='Run in the container for the specified platform.')
  subparser.add_argument('--workdir', default=cwd,
      help='Use this as the working directory. Default is current working '
           'directory.')
  subparser.add_argument('args', nargs=argparse.REMAINDER,
      help='Command-line arguments to pass.')
  subparser.set_defaults(func=_main_run)


def run(args):
  system = toolchain.System.initialize(
      args.root,
      leak=args.leak,
      offline=args.offline,
      upload_sources=args.upload_sources,
      force_source_download=args.force_source_download)

  rc = args.func(args, system)
  if system.repo.missing_sources:
    util.LOGGER.warning('Some missing sources were identified. Please upload '
                        'them to CIPD to ensure a reproducable build with '
                        '--upload-sources.')
  return rc
