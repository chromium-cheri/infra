# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import collections
import itertools
import os
import shutil

from . import source
from . import platform


class BaseBuild(object):

  @staticmethod
  def _wheel_name(name, version, abi, plat):
    return '%(name)s-%(version)s-cp27-%(abi)s-%(plat)s.whl' % {
        'name': name, 'version': version, 'abi': abi, 'plat': plat}

  def tag(self):
    raise NotImplementedError()

  def filename(self):
    raise NotImplementedError()

  def run(self, system):
    raise NotImplementedError()


class BuildGeneric(object):
  """Generic binary wheel build."""

  class _Build(BaseBuild):

    def __init__(self, wheel, plat, download=()):
      self._wheel = wheel
      self._plat = plat
      self._download = set(download)

    def _tuple(self):
      return (self._wheel.tag, self._plat.name)

    def tag(self):
      return '%s:%s' % self._tuple()

    def filename(self):
      return self._wheel_name(
          self._wheel.name,
          self._wheel.version,
          self._plat.wheel_abi,
          self._plat.wheel_plat)

    def _download_wheel(self, system):
      system.check_run([
          sys.executable,
          'pip', 'download',
          '--dest', system.wheel_dir,
          '--only-binary=:all:',
          '--platform=%s' % (self._plat.wheel_plat,),
          '--python-version=27',
          '--implementation=cp',
          '--abi=%s' % (self._plat.wheel_abi,),
          '%s==%s' % (self._wheel.name, self._wheel.version),
      ])

    def run(self, system):
      # Are we configured to download this wheel directly?
      if self._plat.name in self._download:
        return self._download_wheel(system)

      dx = system.dockcross_image(self._plat)
      with system.temp_subdir('%s_%s' % self._tuple()) as tdir:
        build_dir = system.repo.ensure(self._wheel.src, tdir)
        dx.check_run(build_dir, [
            'python2.7', './setup.py', 'bdist_wheel',
            '--plat-name', self._plat.wheel_plat])

        wheel_path = os.path.join(build_dir, 'dist', self.filename())
        shutil.copy(wheel_path, system.wheel_dir)


  def builds(self, wheel):
    for plat in platform.ALL.itervalues():
      yield self._Build(wheel, plat)


class BuildCryptography(object):
  """Build the "cryptography" wheel package."""

  class _Build(BaseBuild):

    def __init__(self, wheel, plat, openssl):
      self._wheel = wheel
      self._plat = plat
      self._openssl = openssl

    def _tuple(self):
      return (self._wheel.tag, self._plat.name)

    def tag(self):
      return '%s:%s' % self._tuple()

    def filename(self):
      return self._wheel_name(
          self._wheel.name,
          self._wheel.version,
          self._plat.wheel_abi,
          self._plat.wheel_plat)

    def run(self, system):
      dx = system.dockcross_image(self._plat)
      with system.temp_subdir('%s_%s' % self._tuple()) as tdir:
        def rel(*path):
          return os.path.relpath(os.path.join(*path), tdir)

        # Unpack "cryptography".
        crypt_dir = system.repo.ensure(self._wheel.src, tdir)

        # Unpack "OpenSSL" into the "openssl/" subdirectory.
        openssl_dir = system.repo.ensure(self._openssl, tdir)

        # Build OpenSSL.
        openssl_extra = []
        if self._plat.openssl_target:
          openssl_extra.append(self._plat.openssl_target)
        dx.check_run(tdir,
            [
              rel(openssl_dir, 'Configure'),
              'no-shared',
              'no-ssl3',
            ] + openssl_extra + [
              '-fPIC',
              '--prefix', '/work/openssl',
            ])
        dx.check_run(tdir, [
          'make', '-C', rel(openssl_dir), 'install', '-j$(nproc)',
        ])

        # Build "cryptography".
        dx.check_run(tdir,
            [
              'python2.7',
              rel(crypt_dir, 'setup.py'),
              'build_ext',
              '--include-dirs', '/usr/cross/include',
              '--library-dirs', '/usr/cross/lib',
              '--force', 'build',
              '--force', 'build_scripts',
              '--executable=/usr/local/bin/python',
              '--force', 'bdist_wheel', '--plat-name', self._plat.wheel_plat,
            ])


  def __init__(self, openssl):
    self._openssl = openssl

  def builds(self, wheel):
    for plat in platform.ALL.itervalues():
      yield self._Build(wheel, plat, self._openssl)


class Universal(object):
  """This wheel is built from a universal Python package, and is not platform-
  specific."""

  class _Build(BaseBuild):

    def __init__(self, wheel):
      self._wheel = wheel

    def tag(self):
      return '%s:universal' % (self._wheel.tag,)

    def filename(self):
      return self._wheel_name(
          self._wheel.name,
          self._wheel.version,
          'py2.py3',
          'none')


  def __init__(self, name, version):
    self.name = name
    self.version = version

  def builds(self, wheel):
    yield self._Build(wheel)


# Wheel describes an individual wheel to build.
_Wheel = collections.namedtuple('_Wheel', (
    'name', 'src', 'build',
    ))
class Wheel(_Wheel):

  @property
  def version(self):
    return self.src.version

  @property
  def tag(self):
    return '%s-%s' % (self.name, self.version)


WHEELS = {w.tag: w for w in (
  Wheel(
    name='coverage',
    src=source.SOURCES['coverage']['4.3.4'],
    build=BuildGeneric(),
  ),

  Wheel(
    name='cryptography',
    src=source.SOURCES['cryptography']['1.8.1'],
    build=BuildCryptography(
        source.SOURCES['openssl']['1.1.0e'],
    ),
  ),
)}

BUILDS = {b.tag(): b for b in itertools.chain(
    *[w.build.builds(w) for w in WHEELS.itervalues()])}


# Package describes a CIPD package, which consists of one or more individual
# wheels.
Package = collections.namedtuple('Package', (
    'name', 'version', 'contents'))


PACKAGES = {p.name: p for p in (
    Package(
        name='infra/python/wheels/coverage/${py_wheel_tags}',
        version=None,
        contents=[
            WHEELS['coverage-4.3.4'],
        ],
    ),

    Package(
        name='infra/python/wheels/cryptography${py_wheel_tags}',
        version=None,
        contents=[
            WHEELS['cryptography-1.8.1'],
        ],
    ),
    Package(
        name='infra/python/wheels/cryptography-support',
        version='1.8.1',
        contents=[
            #WHEELS['pyasn1'],
        ],
    ),

    Package(
        name='infra/python/wheels/requests',
        version=None,
        contents=[
            #WHEELS['requests'],
        ],
    ),
)}
