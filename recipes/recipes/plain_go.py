# Copyright 2019 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Fetch and test a Go package from the specified repository"""

# TODO(crbug/976137) Temporary and experimental.
from recipe_engine.recipe_api import Property

DEPS = [
  'depot_tools/depot_tools',
  'depot_tools/tryserver',
  'depot_tools/git',
  'recipe_engine/cipd',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/step',
  'recipe_engine/context',
  'recipe_engine/buildbucket',
  'recipe_engine/json',
]

PROPERTIES = {
  'subdir': Property(
      kind=str,
      help=(
          'Optional subfolder where the Go package under test lives'
          'Expects a UNIX style path using / to separate path elements.'),
      default=''),
}

def RunSteps(api, subdir):
  packages_dir = api.path['start_dir'].join('packages')
  work_dir = api.path['cleanup'].join('work_dir')
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package('infra/go/${platform}', 'latest')
  api.cipd.ensure(packages_dir, ensure_file)

  api.git.checkout(
          url=api.tryserver.gerrit_change_repo_url,
          ref=api.tryserver.gerrit_change_target_ref,
          dir_path=work_dir,
  )
  # Go test -v ./...
  gobin = packages_dir.join('bin')
  with api.context(cwd=work_dir.join(*subdir.split("/"))):
    api.step(name='go build', cmd=[gobin.join('go'), 'build', './...'])
    api.step(name='go test', cmd=[gobin.join('go'), 'test', '-v', './...'])


def GenTests(api):
  yield (
    api.test('presubmit_try_job') +
    api.buildbucket.try_build(
        'rotang', 'try', 'Plan Go Presubmit',
        change_number=1489911, patch_set=1,
        git_repo="https://chromium.googlesource.com/infra/rotang.git")
  )

  yield (
    api.test('presubmit_try_job_subdir') +
    api.properties(subdir="pkg") +
    api.buildbucket.try_build(
        'rotang', 'try', 'Plan Go Presubmit',
        change_number=1489911, patch_set=1,
        git_repo="https://chromium.googlesource.com/infra/rotang.git")
  )
