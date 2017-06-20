# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import itertools
import os
import shutil
import sys
import tempfile

from . import cipd
from . import source
from . import platform
from . import util


UniversalSpec = collections.namedtuple('UniversalSpec', (
    'pyversions'))


_Spec = collections.namedtuple('_Spec', (
    'name', 'version', 'universal'))
class Spec(_Spec):

  @property
  def tuple(self):
    return (self.name, self.version)

  @property
  def tag(self):
    return '%s-%s' % (self.name, self.version)


_Wheel = collections.namedtuple('_Wheel', (
    'spec', 'plat', 'pyversion', 'filename'))
class Wheel(_Wheel):

  @property
  def pyversion_str(self):
    if self.spec.universal:
      pyv = self.spec.universal.pyversions
      if pyv is None:
        return 'py2.py3'
      assert 'py2' in pyv
      return 'py2'
    return 'cp%s' % (self.pyversion,)

  @property
  def abi(self):
    if self.spec.universal or not self.plat.wheel_abi:
      return 'none'
    return self.plat.wheel_abi

  @property
  def platform(self):
    return 'any' if self.spec.universal else self.plat.wheel_plat

  def default_filename(self):
    d = {
        'name': self.spec.name,
        'version': self.spec.version,
        'pyversion': self.pyversion_str,
        'abi': self.abi,
        'platform': self.platform,
    }
    return '%(name)s-%(version)s-%(pyversion)s-%(abi)s-%(platform)s.whl' % d

  def path(self, system):
    return os.path.join(system.wheel_dir, self.filename)

  @property
  def cipd_package(self):
    base_path = ('infra', 'python', 'wheels')
    if self.spec.universal:
      base_path += ('%s-%s' % (self.spec.name, self.pyversion_str),)
    else:
      base_path += (
          self.spec.name,
          '%s_%s_%s' % (self.plat.cipd_platform, self.pyversion_str, self.abi),
      )

    tags = [
      'version:%s' % (self.spec.version,),
    ]
    return cipd.Package(
      name=('/'.join(p.replace('.', '_') for p in base_path)).lower(),
      tags=tags,
      install_mode=cipd.INSTALL_SYMLINK,
      compress_level=cipd.COMPRESS_NONE,
    )


class Builder(object):

  class PlatformNotSupported(Exception):
    pass

  def __init__(self, spec, src=None, build_fn=None, packaged=None,
               arch_map=None, abi_map=None, only_plat=None):
    self._spec = spec
    self._src = src
    self._arch_map = arch_map or {}
    self._abi_map = abi_map or {}
    self._build_fn = build_fn or self._build_generic
    self._only_plat = only_plat
    self._packaged = set(packaged if packaged is not None
                         else [p.name for p in platform.PACKAGED])

  @property
  def spec(self):
    return self._spec

  def build(self, system, plat, allow_package=True, rebuild=False):
    if self._only_plat and plat.name not in self._only_plat:
      raise self.PlatformNotSupported()

    wheel = Wheel(
        spec=self._spec,
        plat=plat,
        # Only support Python 2.7 for now, can augment later.
        pyversion='27',
        filename=None)

    # Determine our package's wheel filename. This incorporates "abi" and "arch"
    # override maps, are a priori knowledge of the package repository's layout.
    # This can differ from the local platform value if the package was valid and
    # built for multiple platforms, which seems to happen on Mac a lot.
    wheel = wheel._replace(
        filename=wheel._replace(
          plat=wheel.plat._replace(
            wheel_abi=self._abi_map.get(plat.name, plat.wheel_abi),
            wheel_plat=self._arch_map.get(plat.name, plat.wheel_plat),
          ),
        ).default_filename(),
    )

    wheel_path = wheel.path(system)
    if not rebuild and os.path.isfile(wheel_path):
      util.LOGGER.info('Wheel is already built: %s', wheel_path)
      return wheel


    if wheel.spec.universal:
      # Do we build the universal package from source?
      if not self._src:
        self._build_package(system, wheel)
      else:
        self._build_universal(system, wheel, self._src)
      return wheel

    if allow_package and plat.name in self._packaged:
      self._build_package(system, wheel)
      return wheel

    if not self._src:
      raise NotImplementedError("Don't know how to get source for: %s" % (
          wheel,))
    self._build_fn(system, wheel, self._src)
    return wheel

  @classmethod
  def _build_package(cls, system, wheel):
    with system.temp_subdir('%s_%s' % wheel.spec.tuple) as tdir:
      system.check_run(
          [
            'pip',
            'download',
            '--no-deps',
            '--only-binary=:all:',
            '--abi=%s' % (wheel.abi,),
            '--python-version=%s' % (wheel.pyversion,),
            '--platform=%s' % (wheel.platform,),
            '%s==%s' % (wheel.spec.name, wheel.spec.version),
          ],
          cwd=tdir)
      wheel_path = os.path.join(tdir, wheel.filename)
      shutil.copy(wheel_path, system.wheel_dir)

  def _build_generic(self, system, wheel, src):
    dx = system.dockcross_image(wheel.plat)
    with system.temp_subdir('%s_%s' % wheel.spec.tuple) as tdir:
      dx = dx.bind(tdir)

      build_dir = system.repo.ensure(src, tdir)
      dx.check_run(
          [
            'python2.7',
            'setup.py',
            'bdist_wheel',
            '--plat-name', wheel.plat.wheel_plat,
          ],
          run_args=[
            '-w=%s' % (dx.workrel(build_dir),),
          ])

      wheel_path = os.path.join(build_dir, 'dist', wheel.filename)
      shutil.copy(wheel_path, system.wheel_dir)

  @classmethod
  def _build_universal(cls, system, wheel, src):
    with system.temp_subdir('%s_%s' % wheel.spec.tuple) as tdir:
      build_dir = system.repo.ensure(src, tdir)
      system.check_run(
          [
            sys.executable,
            'setup.py',
            'bdist_wheel',
            '--universal',
          ],
          cwd=build_dir,
      )
      wheel_path = os.path.join(build_dir, 'dist', wheel.filename)
      shutil.copy(wheel_path, system.wheel_dir)

  @classmethod
  def _build_cryptography(cls, system, wheel, src, openssl_src):
    dx = system.dockcross_image(wheel.plat)
    with system.temp_subdir('%s_%s' % wheel.spec.tuple) as tdir:
      dx = dx.bind(tdir)

      # Unpack "cryptography".
      crypt_dir = system.repo.ensure(src, tdir)

      # Unpack "OpenSSL" into the "openssl/" subdirectory.
      openssl_dir = system.repo.ensure(openssl_src, tdir)

      # Build OpenSSL. We build this out of "openssl_dir" and install to
      # <openssl_dir>/PREFIX, so that will be the on-disk path to our OpenSSL
      # libraries.
      #
      # "Configure" must be run in the directory in which it builds, so we
      # `cd` into "openssl_dir" using dockcross "run_args".
      prefix = dx.workrel(tdir, 'prefix')
      dx.check_run(
          [
            '#!/bin/bash',
            'set -e',
            'export NUM_CPU="$(getconf _NPROCESSORS_ONLN)"',
            'echo "Using ${NUM_CPU} CPU(s)"',
            ' '.join([
              './Configure',
              '-fPIC',
              '--prefix=%s' % (prefix,),
              'no-shared',
              'no-ssl3',
              wheel.plat.openssl_target,
            ]),
            'make -j${NUM_CPU}',
            'make install -j${NUM_CPU}',
          ],
          script=True,
          run_args=[
            '-w=%s' % (dx.workrel(openssl_dir),),
          ],
      )

      # Build "cryptography".
      d = {
        'prefix': prefix,
      }
      dx.check_run(
          [
            '#!/bin/bash',
            'set -e',
            'export CFLAGS="' + ' '.join([
              '-I%(prefix)s/include' % d,
              '$CFLAGS',
            ]) + '"',
            'export LDFLAGS="' + ' '.join([
              '-L%(prefix)s/lib' % d,
              '-L%(prefix)s/lib64' % d,
              '$LDFLAGS',
            ]) + '"',
            ' '.join([
              'python2.7',
              'setup.py',
              'build_ext',
              '--include-dirs', '/usr/cross/include',
              '--library-dirs', '/usr/cross/lib',
              '--force', 'build',
              '--force', 'build_scripts',
              '--executable=/usr/local/bin/python',
              '--force', 'bdist_wheel', '--plat-name', wheel.plat.wheel_plat,
            ]),
          ],
          script=True,
          run_args=[
            '-w=%s' % (dx.workrel(crypt_dir),),
          ])

      wheel_path = os.path.join(crypt_dir, 'dist', wheel.filename)
      shutil.copy(wheel_path, system.wheel_dir)


def BuildWheel(name, src, **kwargs):
  spec = Spec(name=name, version=src.version, universal=None)
  kwargs.setdefault('src', src)
  return Builder(spec, **kwargs)


def BuildCryptographyWheel(name, crypt_src, openssl_src):
  spec = Spec(name=name, version=crypt_src.version, universal=None)

  def build_fn(system, wheel, src):
    return Builder._build_cryptography(system, wheel, src, openssl_src)

  return Builder(spec,
      src=crypt_src,
      build_fn=build_fn,
      packaged=set(p.name for p in platform.PACKAGED
                   if not p.wheel_plat.startswith('manylinux1_')),
  )


def Packaged(name, version, **kwargs):
  spec = Spec(
      name=name,
      version=version,
      universal=None,
  )
  return Builder(spec, **kwargs)


def Universal(name, version, pyversions=None, **kwargs):
  spec = Spec(
      name=name,
      version=version,
      universal=UniversalSpec(
        pyversions=pyversions,
      ),
  )
  return Builder(spec, **kwargs)


def UniversalSource(name, src, pyversions=None, **kwargs):
  spec = Spec(
      name=name,
      version=src.version,
      universal=UniversalSpec(
        pyversions=pyversions,
      ),
  )
  kwargs.setdefault('src', src)
  kwargs.setdefault('packaged', [])
  return Builder(spec, **kwargs)


SPECS = {s.spec.tag: s for s in (
  BuildWheel('coverage', source.SOURCES['coverage']['4.3.4']),
  BuildWheel('cffi', source.SOURCES['cffi']['1.10.0'],
    arch_map={
      'mac-x64': 'macosx_10_6_intel',
    },
  ),
  BuildWheel('numpy', source.SOURCES['numpy']['1.12.1'],
      abi_map={
        'windows-x86': 'none',
        'windows-x64': 'none',
      },
      arch_map={
        'mac-x64': '.'.join([
          'macosx_10_6_intel',
          'macosx_10_9_intel',
          'macosx_10_9_x86_64',
          'macosx_10_10_intel',
          'macosx_10_10_x86_64',
        ]),
      },
  ),
  BuildWheel('numpy', source.SOURCES['numpy']['1.6.1'],
      abi_map={
        'windows-x86': 'none',
        'windows-x64': 'none',
      },
      arch_map={
        'mac-x64': '.'.join([
          'macosx_10_6_intel',
          'macosx_10_9_intel',
          'macosx_10_9_x86_64',
          'macosx_10_10_intel',
          'macosx_10_10_x86_64',
        ]),
      },
  ),

  BuildWheel('psutil', source.SOURCES['psutil']['5.2.2'],
      abi_map={
        'windows-x86': 'none',
        'windows-x64': 'none',
      },
      arch_map={
        'mac-x64': '.'.join([
          'macosx_10_6_intel',
          'macosx_10_9_intel',
          'macosx_10_9_x86_64',
          'macosx_10_10_intel',
          'macosx_10_10_x86_64',
        ]),
      },
      packaged=['windows-x86', 'windows-x64'],
  ),

  Packaged('scipy', '0.19.0',
      only_plat=['mac-x64', 'manylinux-x86', 'manylinux-x64'],
      arch_map={
        'mac-x64': '.'.join([
          'macosx_10_6_intel',
          'macosx_10_9_intel',
          'macosx_10_9_x86_64',
          'macosx_10_10_intel',
          'macosx_10_10_x86_64',
        ]),
      },
  ),

  Packaged('opencv_python', '3.2.0.7',
      only_plat=[
        'mac-x64',
        'manylinux-x86',
        'manylinux-x64',
        'windows-x86',
        'windows-x64',
      ],
      arch_map={
        'mac-x64': '.'.join([
          'macosx_10_6_intel',
          'macosx_10_9_intel',
          'macosx_10_9_x86_64',
          'macosx_10_10_intel',
          'macosx_10_10_x86_64',
        ]),
      },
  ),

  BuildCryptographyWheel('cryptography',
      source.SOURCES['cryptography']['1.8.1'],
      source.SOURCES['openssl']['1.1.0e']),

  Universal('appdirs', '1.4.3'),
  UniversalSource('Appium_Python_Client',
                  source.SOURCES['Appium-Python-Client']['0.24']),
  Universal('asn1crypto', '0.22.0'),
  Universal('astunparse', '1.5.0'),
  Universal('Django', '1.9'),
  Universal('enum34', '1.1.6', pyversions=['py2', 'py3']),
  Universal('funcsigs', '1.0.2'),
  Universal('google_api_python_client', '1.6.2'),
  UniversalSource('httplib2', source.SOURCES['httplib2']['0.10.3']),
  Universal('idna', '2.5'),
  Universal('ipaddress', '1.0.18', pyversions=['py2']),
  Universal('mock', '2.0.0'),
  Universal('oauth2client', '4.0.0'),
  Universal('packaging', '16.8'),
  Universal('pbr', '3.0.0'),
  Universal('protobuf', '3.2.0'),
  Universal('pyasn1', '0.2.3'),
  Universal('pyasn1_modules', '0.0.8'),
  UniversalSource('pycparser', source.SOURCES['pycparser']['2.17']),
  Universal('pyopenssl', '17.0.0'),
  Universal('pyparsing', '2.2.0'),
  Universal('requests', '2.13.0'),
  Universal('rsa', '3.4.2'),
  Universal('selenium', '3.4.1'),
  Universal('setuptools', '34.3.2'),
  Universal('six', '1.10.0'),
  Universal('uritemplate', '3.0.0'),
)}
SPEC_NAMES = sorted(SPECS.keys())
