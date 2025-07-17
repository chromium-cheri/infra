# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to run tryjobs for build repo.

This refers to https://chromium.googlesource.com/build,
and is not to be confused with other repositories such as
https://chromium.googlesource.com/chromium/tools/build.
(See recipe_simulation.py for that repository)
"""

from recipe_engine.post_process import (StatusSuccess, StatusFailure,
                                        DropExpectation)

PYTHON_VERSION_COMPATIBILITY = 'PY3'

DEPS = [
    'depot_tools/depot_tools',
    'infra_checkout',
    'recipe_engine/buildbucket',
    'recipe_engine/context',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/raw_io',
    'recipe_engine/resultdb',
    'recipe_engine/step',
]


def RunSteps(api):
  cl = api.buildbucket.build.input.gerrit_changes[0]
  assert cl.project == 'build', (
      'This recipe is for the "build" project, but was triggered by "%s"' %
      cl.project)
  patch_root = 'build'
  co = api.infra_checkout.checkout(
      gclient_config_name=patch_root,
      patch_root=patch_root,
  )
  co.commit_change()
  co.gclient_runhooks()

  checkout_root = co.path / patch_root

  # Find all go.mod files to test each module.
  with api.context(cwd=checkout_root):
    find_result = api.step(
        'find go.mod files',
        ['find', '.', '-maxdepth', '2', '-name', 'go.mod'],
        stdout=api.raw_io.output_text(),
        stderr=api.raw_io.output_text(),
        ok_ret='any',
    )
  go_mod_files = []
  if find_result.stdout.strip():
    go_mod_files = find_result.stdout.strip().splitlines()

  if not go_mod_files:
    raise api.step.StepFailure('No go.mod files found in the repository.')

  # build repo does not pull in cgo dependencies.
  with api.context(env={'CGO_ENABLED': '0'}):
    adapter = co.path.joinpath('infra', 'cipd', 'result_adapter',
                               'result_adapter')
    if api.platform.is_win:
      adapter = co.path.joinpath('infra', 'cipd', 'result_adapter',
                                 'result_adapter.exe')
    for mod_file in go_mod_files:
      module_dir = api.path.dirname(mod_file)
      dirname = api.path.basename(module_dir)
      with api.context(cwd=checkout_root / module_dir):
        api.step('go build for %s' % dirname, ['go', 'build', './...'])
        api.step(
            'go test for %s' % dirname,
            api.resultdb.wrap([
                adapter, 'go', '--', 'go', 'test', '-shuffle=on', '-fullpath',
                '-json', './...'
            ],
                              module_name='build > //%s:go_tests' % dirname,
                              module_scheme='go'))


def GenTests(api):

  def mock_find_output(*paths):
    return api.step_data(
        'find go.mod files', stdout=api.raw_io.output_text('\n'.join(paths)))

  for plat in ('linux', 'mac', 'win'):
    yield api.test(
        'basic_%s' % plat,
        api.platform(plat, 64) + api.buildbucket.try_build(
            project='build',
            builder='generic tester',
            git_repo='https://chromium.googlesource.com/build'),
        mock_find_output('./module1/go.mod', './module2/go.mod'),
        api.post_process(StatusSuccess),
        api.post_process(DropExpectation),
    )

  yield api.test(
      'no_modules',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      mock_find_output(''),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      status="FAILURE",
  )

  yield api.test(
      'wrong_repo',
      api.expect_exception('AssertionError'),
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/infra/infra'),
      api.post_process(DropExpectation),
      status="INFRA_FAILURE",
  )
