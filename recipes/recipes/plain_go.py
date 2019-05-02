# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Recipe to checkout a git repository and run Go Build/Test."""


DEPS = [
  'depot_tools/depot_tools',
  'recipe_engine/cipd',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/step',
  'recipe_engine/context',

  'depot_tools/git',
]

repo = "https://chromium.googlesource.com/infra/rotang"

def RunSteps(api):
  packages_dir = api.path['start_dir'].join('packages')
  work_dir = api.path['start_dir'].join('workdir')
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package('infra/go/${platform}', 'latest')
  api.cipd.ensure(packages_dir, ensure_file)

  api.git.checkout(
          url=repo,
          dir_path=work_dir,
  )

  with api.context(cwd=work_dir):
      api.step(name='go build', cmd=[packages_dir.join('bin', 'go'),
          'build', './...'])
      api.step(name='go test', cmd=[packages_dir.join('bin', 'go'),
          'test', './...'])



def GenTests(api):
  yield (
      api.test('linux') +
      api.platform.name('linux') +
      api.properties.generic(
          buildername='test_builder',
          mastername='test_master'))
