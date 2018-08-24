# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""This recipe builds and packages third party software, such as Git."""

import hashlib

from recipe_engine.recipe_api import Property
from recipe_engine.config import ConfigList, ConfigGroup, Single, List


DEPS = [
  'recipe_engine/file',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/runtime',
  'recipe_engine/step',

  'depot_tools/cipd',
  'depot_tools/git',

  'third_party_packages_ng',
]


PROPERTIES = {
  'package_locations': Property(
      help=('URL of repo containing package definitions.'
            'Cross-compiling requires docker on $PATH.'),
      kind=ConfigList(
        lambda: ConfigGroup(
          repo=Single(str),
          ref=Single(str, required=False),
          subdir=Single(str),
        ),
      )
  ),
  'to_build': Property(
    help=(
      'The names of the packages to build and upload. Leave empty to build '
      'and upload all known packages. Version should be like "1.2.3", or '
      '"latest" to resolve the latest known version from source.'),
    kind=ConfigList(
      lambda: ConfigGroup(
        name=Single(str),
        version=Single(str),
      )),
    default=(),
  ),
  'platform': Property(
      kind=str, default=None,
      help=(
        'Target platform. Must be a valid CIPD ${platform}. Cross-compiling '
        'requires docker on $PATH.')),
}


def RunSteps(api, package_locations, to_build, platform):
  package_repos = api.path['cache'].join('builder', 'package_repos')
  current_repos = set()
  try:
    current_repos = set(p.pieces[-1] for p in api.file.glob_paths(
      'read cached checkouts', package_repos, '*',
      test_data=[
        package_repos.join('deadbeef'),
        package_repos.join('badc0ffe'),
      ]
    ))
  except api.file.Error as err:
    if err.errno_name != 'ENOENT':
      raise

  actual_repos = set()
  with api.step.nest('load packages from desired repos'):
    for pl in package_locations:
      repo = pl['repo']
      ref = pl.get('ref', 'refs/heads/master')
      subdir = pl['subdir']

      hash_name = hashlib.sha1("%s:%s" % (repo, ref)).hexdigest()
      actual_repos.add(hash_name)

      checkout_path = package_repos.join(hash_name)
      api.git.checkout(
        repo, ref, checkout_path,
        submodules=False, use_git_cache=True)

      api.third_party_packages_ng.load_packages_from_path(
        checkout_path.join(*subdir.split('/')))

  with api.step.nest('remove unused repos'):
    leftovers = current_repos - actual_repos
    for hash_name in leftovers:
      api.file.rmtree('rm %s' % (hash_name,),
                      package_repos.join(hash_name))

  if not platform:
    # NOTE: If you want something else, pass it explicitly to the recipe.
    platform = '%s-%s' % (
      { # platform name -> GOOS
        'linux': 'linux',
        'win': 'windows',
        'mac': 'mac',
      }[api.platform.name],
      { # bitness -> GOARCH
        ('intel', 32): '386',
        ('intel', 64): 'amd64',
      }[(api.platform.arch, api.platform.bits)]
    )

  api.third_party_packages_ng.ensure_uploaded(to_build, platform)


def GenTests(api):
  yield (
      api.test('basic') +
      api.runtime(is_luci=True, is_experimental=False))
