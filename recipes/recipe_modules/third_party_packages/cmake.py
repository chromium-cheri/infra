# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from . import util

from recipe_engine import recipe_api


REPO_URL = (
  'https://chromium.googlesource.com/external/github.com/Kitware/CMake')
PACKAGE_PREFIX = 'infra/cmake/'

# This version suffix serves to distinguish different revisions of CMake built
# with this recipe.
PACKAGE_VERSION_SUFFIX = ''

class CMakeApi(util.ModuleShim):

  @recipe_api.composite_step
  def package(self, platform_name=None, platform_bits=None):
    platform_name = platform_name or self.m.platform.name
    platform_bits = platform_bits or self.m.platform.bits

    workdir = self.m.path['start_dir'].join('cmake')
    self.m.file.rmtree('rmtree workdir', workdir)

    env_prefixes = {}
    cipddir = workdir.join('_cipd')
    packages = {
      'infra/ninja/${platform}': 'version:1.7.2',
      'infra/cmake/${platform}': 'version:3.11.4',
    }
    if self.m.platform.is_win:
      packages.update({
        'chrome_internal/third_party/sdk/windows': 'uploaded:2018-06-13',
      })
    self.m.cipd.ensure(cipddir, packages)

    if self.m.platform.is_win:
      filename = 'SetEnv.%s.json' % {32: 'x86', 64: 'x64'}[platform_bits]
      step_result = self.m.json.read(
          'read %s' % filename, cipddir.join('win_sdk', 'bin', filename),
          step_test_data=lambda: self.m.json.test_api.output({
              'env': {'PATH': [['..', '..', 'win_sdk', 'bin', 'x64']]},
          }))
      for k, v in step_result.json.output['env'].iteritems():
        env_prefixes[k] = ['%s' % cipddir.join(*p[2:]) for p in v]

    def install(target_dir, _tag):
      src_dir = self.m.context.cwd

      build_dir= workdir.join('build')
      self.m.file.ensure_directory('build_dir', build_dir)

      with self.m.context(cwd=build_dir, env_prefixes=env_prefixes):
        self.m.step('configure cmake', [
          cipddir.join('bin', 'cmake'),
          '-GNinja',
          '-DCMAKE_BUILD_TYPE=Release',
          '-DCMAKE_INSTALL_PREFIX=',
          '-DCMAKE_MAKE_PROGRAM=%s' % cipddir.join('ninja'),
          '-DCMAKE_USE_OPENSSL=OFF',
          src_dir,
        ])
        self.m.step('build cmake', [cipddir.join('ninja')])
        with self.m.context(env={'DESTDIR': target_dir}):
          self.m.step('install cmake', [cipddir.join('ninja'), 'install'])

    tag = self.m.properties.get('cmake_release_tag')
    if not tag:
      tag = self.get_latest_release_tag(REPO_URL, 'v')
    version = tag.lstrip('v') + PACKAGE_VERSION_SUFFIX
    self.ensure_package(
        workdir,
        REPO_URL,
        PACKAGE_PREFIX,
        install,
        tag,
        version,
        'copy',
    )
