# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Recipe to run tryjobs for build repo.

This refers to https://chromium.googlesource.com/build,
and is not to be confused with other repositories such as
https://chromium.googlesource.com/chromium/tools/build.
(See recipe_simulation.py for that repository)
"""

import re
import textwrap

from recipe_engine.post_process import (StatusSuccess, StatusFailure,
                                        StepCommandRE, SummaryMarkdownRE,
                                        DropExpectation)

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'recipe_engine/buildbucket',
    'recipe_engine/cipd',
    'recipe_engine/context',
    'recipe_engine/file',
    'recipe_engine/golang',
    'recipe_engine/path',
    'recipe_engine/platform',
    'recipe_engine/resultdb',
    'recipe_engine/step',
]

GO_VERSION_RE = re.compile(r'^go (\d+\.\d+(?:\.\d+)?)$', re.MULTILINE)


def RunSteps(api):
  cl = api.buildbucket.build.input.gerrit_changes[0]
  # Make sure the CL is for the build repo.
  assert cl.project == 'build', (
      'This recipe is for the "build" project, but was triggered by "%s"' %
      cl.project)

  c = api.gclient.make_config()
  soln = c.solutions.add()
  repo_name = 'build'
  soln.name = repo_name
  soln.url = 'https://chromium.googlesource.com/build.git'
  soln.revision = 'HEAD'
  api.gclient.c = c

  checkout_dir = api.path.cache_dir / 'builder'
  with api.context(cwd=checkout_dir):
    api.bot_update.ensure_checkout()

  source_dir = checkout_dir / repo_name
  go_mod_files = api.file.glob_paths(
      'find go.mod files',
      source_dir,
      '*/go.mod',
  )
  if not go_mod_files:
    raise api.step.StepFailure('No go.mod files found in the repository.')

  with api.step.nest('ensure result_adapter'):
    cipd_dir = api.path.start_dir.joinpath('cipd', 'result_adapter')
    pkgs = api.cipd.EnsureFile()
    pkgs.add_package('infra/tools/result_adapter/${platform}', 'prod')
    api.cipd.ensure(cipd_dir, pkgs)

  # build repo does not pull in cgo dependencies.
  with api.context(env={'CGO_ENABLED': '0'}):
    adapter = cipd_dir / 'result_adapter'
    for mod_file in go_mod_files:
      module_dir = api.path.dirname(mod_file)
      dirname = api.path.basename(module_dir)

      # Detect Go version for this module.
      mod_text = api.file.read_text('read go.mod for %s' % dirname, mod_file)
      match = GO_VERSION_RE.search(mod_text)
      if not match:
        raise api.step.StepFailure('Did not detect Go version for %s' % dirname)
      go_version = match.group(1)

      # Use detected Go version to build and test.
      with api.golang(version=go_version):
        with api.context(cwd=source_dir / module_dir):
          api.step('go build for %s' % dirname, ['go', 'build', './...'])
          api.step(
              'go test for %s' % dirname,
              api.resultdb.wrap(
                  [
                      adapter, 'go', '--', 'go', 'test', '-shuffle=on',
                      '-fullpath', '-json', './...'
                  ],
                  module_name='build > //%s:go_tests' % dirname,
                  module_scheme='go',
              ))


def GenTests(api):

  def CheckGoDir(check, step_odict, module_name):
    step = step_odict['go build for %s' % module_name]
    check(step.cwd == api.path.cache_dir / 'builder' / 'build' / module_name)
    step = step_odict['go test for %s' % module_name]
    check(step.cwd == api.path.cache_dir / 'builder' / 'build' / module_name)

  yield api.test(
      'basic',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.step_data('find go.mod files',
                    api.file.glob_paths([
                        'module1/go.mod',
                        'module2/go.mod',
                    ])),
      api.step_data(
          'read go.mod for module1',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/module1
              go 1.23.4'''))),
      api.post_process(StepCommandRE, 'go test for module1', [
          'rdb', 'stream', '-module-name', 'build > //module1:go_tests',
          '-module-scheme', 'go', '--',
          re.escape('[START_DIR]/cipd/result_adapter/result_adapter'), 'go',
          '--', 'go', 'test', '-shuffle=on', '-fullpath', '-json', './...'
      ]),
      api.post_process(CheckGoDir, 'module1'),
      api.step_data(
          'read go.mod for module2',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/module2
              go 1.24'''))),
      api.post_process(StepCommandRE, 'go test for module2', [
          'rdb', 'stream', '-module-name', 'build > //module2:go_tests',
          '-module-scheme', 'go', '--',
          re.escape('[START_DIR]/cipd/result_adapter/result_adapter'), 'go',
          '--', 'go', 'test', '-shuffle=on', '-fullpath', '-json', './...'
      ]),
      api.post_process(CheckGoDir, 'module2'),
      api.post_process(StatusSuccess),
      api.post_process(DropExpectation),
  )

  yield api.test(
      'bad_module',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.step_data('find go.mod files', api.file.glob_paths([
          'bad/go.mod',
      ])),
      api.step_data(
          'read go.mod for bad',
          api.file.read_text(
              textwrap.dedent('''
              module go.chromium.org/build/bad
              go 1.2aaaaaaaaaa.3'''))),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      api.expect_status('FAILURE'),
  )

  yield api.test(
      'no_modules',
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/build'),
      api.step_data('find go.mod files', api.file.glob_paths([])),
      api.post_process(StatusFailure),
      api.post_process(DropExpectation),
      api.expect_status('FAILURE'),
  )

  yield api.test(
      'wrong_repo',
      api.expect_exception('AssertionError'),
      api.buildbucket.try_build(
          project='infra',
          builder='generic tester',
          git_repo='https://chromium.googlesource.com/infra/infra'),
      api.post_process(
          SummaryMarkdownRE, 'This recipe is for the "build" project, but '
          'was triggered by "infra/infra"'),
      api.post_process(DropExpectation),
      api.expect_status('INFRA_FAILURE'),
  )
