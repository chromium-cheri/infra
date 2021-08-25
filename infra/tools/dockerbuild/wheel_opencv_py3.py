# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import os
import subprocess

from . import build_platform
from . import source
from . import util

from .builder import Builder
from .builder import BuildPackageFromPyPiWheel
from .builder import HostCipdPlatform
from .builder import SetupPythonPackages
from .builder import StageWheelForPackage

from .build_types import Spec


class OpenCVPy3(Builder):

  def __init__(self,
               name,
               version,
               pyversions=None,
               default=True,
               patches=(),
               patch_base=None,
               patch_version=None,
               **kwargs):
    self._pypi_src = source.pypi_sdist(
        name, version, patches=patches, patch_base=patch_base)
    self._packaged = set(
        kwargs.pop('packaged', (p.name for p in build_platform.PACKAGED)))
    self._env = kwargs.pop('env', None)
    version_suffix = '.' + patch_version if patch_version else None

    super(OpenCVPy3, self).__init__(
        Spec(
            name,
            self._pypi_src.version,
            universal=False,
            pyversions=pyversions,
            default=default,
            version_suffix=version_suffix), **kwargs)

  def build_fn(self, system, wheel):
    if wheel.plat.name in self._packaged:
      return BuildPackageFromPyPiWheel(system, wheel)
    return BuildPackageFromSource(system, wheel, self._pypi_src, self._env)


def BuildPackageFromSource(system, wheel, src, env=None):
  """Creates Python wheel from src.

  Args:
    system (dockerbuild.runtime.System): Represents the local system.
    wheel (dockerbuild.wheel.Wheel): The wheel to build.
    src (dockerbuild.source.Source): The source to build the wheel from.
    env (Dict[str, str]|None): Additional envvars to set while building the
      wheel.
  """
  dx = system.dockcross_image(wheel.plat)
  with system.temp_subdir('%s_%s' % wheel.spec.tuple) as tdir:
    build_dir = system.repo.ensure(src, tdir)
    spec_path = util.copy_to(util.resource_path('opencv.vpython3'), tdir)

    for patch in src.get_patches():
      util.LOGGER.info('Applying patch %s', os.path.basename(patch))
      cmd = ['git', 'apply', '-p1', patch]
      subprocess.check_call(cmd, cwd=build_dir)

    interpreter, _ = SetupPythonPackages(system, wheel, build_dir)
    interpreter = '/usr/bin/python3'

    # TODO: Perhaps we should pass --build-option --universal for universal
    # py2.py3 wheels, to ensure the filename is right even if the wheel
    # setup.cfg isn't configured correctly.
    vpython_pkg = ('infra/tools/luci/vpython/%s' % HostCipdPlatform())
    pkg_dir = os.path.join(build_dir, vpython_pkg + '_cipd')
    system.cipd.init(pkg_dir)
    system.cipd.install(vpython_pkg, 'latest', pkg_dir)
    os.rename(
        os.path.join(pkg_dir, 'vpython'), os.path.join(pkg_dir, 'vpython3'))
    vpython = [
        os.path.join(pkg_dir, 'vpython3'),
        '-vpython-interpreter',
        interpreter,
        '-vpython-spec',
        spec_path,
    ]

    cmd = vpython + [
        '-m',
        'pip',
        'wheel',
        '--no-deps',
        '--only-binary=:all:',
        '--wheel-dir',
        tdir,
        '.',
    ]

    extra_env = {}
    if dx.platform:
      extra_env.update({
          'host_alias': dx.platform.cross_triple,
      })
    if env:
      extra_env.update(env)

    util.check_run(system, dx, tdir, cmd, cwd=build_dir, env=extra_env)

    StageWheelForPackage(system, tdir, wheel)
