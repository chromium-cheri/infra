# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'infra_checkout',
  'infra_system',
  'recipe_engine/context',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/raw_io',
  'recipe_engine/step',
]


def RunSteps(api):
  project = api.properties['patch_project']
  assert project in ('infra/infra', 'infra/infra_internal'), (
      'unknown project: "%s"' % project)
  project = project.split('/')[-1]
  internal = (project == 'infra_internal')
  co = api.infra_checkout.checkout(
      gclient_config_name=project, patch_root=project, internal=internal)
  co.commit_change()
  co.gclient_runhooks()

  # Grab a list of changed files.
  with api.context(cwd=co.path.join(project)):
    result = api.git(
        'diff', '--name-only', 'HEAD', 'HEAD~',
        name='get change list',
        stdout=api.raw_io.output())
  files = result.stdout.splitlines()
  result.presentation.logs['change list'] = files

  is_deps_roll = 'DEPS' in files

  with api.step.defer_results():
    with api.context(cwd=co.path.join(project)):
      api.python('python tests', 'test.py', ['test'])
      if internal and any(f.startswith('infra_internal/services/cq')
                          for f in files):
        api.python('python cq tests', 'test.py',
                   ['test', 'infra_internal/services/cq'])

    if not internal:
      # TODO(phajdan.jr): should we make recipe tests run on other platforms?
      if api.platform.is_linux and api.platform.bits == 64:
        api.python(
            'recipe test',
            api.path['checkout'].join('recipes', 'recipes.py'),
            ['--use-bootstrap', 'test', 'run'])
        api.python(
            'recipe lint', api.path['checkout'].join('recipes', 'recipes.py'),
            ['lint'])

    if all(f.startswith('infra_internal/') for f in files):
      # Don't do Go testing if only Python packages are modified.
      api.step('skipping Go tests', cmd=None)
    else:
      # Ensure go is bootstrapped as a separate step.
      co.ensure_go_env()
      # Note: go/env.py knows how to expand 'python' into sys.executable.
      co.go_env_step(
          'python', str(co.path.join(project, 'go', 'test.py')),
          name='go tests')

    # Do slow *.cipd packaging tests only when touching build/* or DEPS. This
    # will build all registered packages (without uploading them), and run
    # package tests from build/tests/.
    #
    # When we run these tests, prefix the system binary path to PATH so that
    # all Python invocations will use the system Python. This will ensure that
    # packages are built and tested against the version of Python that they
    # will run on,
    if any(f.startswith('build/') for f in files) or is_deps_roll:
      with api.infra_system.system_env():
          api.python(
              'cipd - build packages',
              co.path.join(project, 'build', 'build.py'))
          api.python(
              'cipd - test packages integrity',
              co.path.join(project, 'build', 'test_packages.py'))
    else:
      api.step('skipping slow cipd packaging tests', cmd=None)

    if api.platform.is_linux and (is_deps_roll or
        any(f.startswith('appengine/chromium_rietveld') for f in files)):
      with api.context(cwd=co.path.join('infra')):
        api.step('rietveld tests',
                 ['make', '-C', 'appengine/chromium_rietveld', 'test'])


def GenTests(api):
  def diff(*files):
    return api.step_data(
        'get change list', api.raw_io.stream_output('\n'.join(files)))

  yield (
    api.test('basic') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('infra/stuff.py', 'go/src/infra/stuff.go')
  )

  yield (
    api.test('basic_gerrit') +
    api.properties.tryserver(
        mastername='tryserver.infra',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('infra/stuff.py', 'go/src/infra/stuff.go')
  )

  yield (
    api.test('only_go') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('go/src/infra/stuff.go')
  )

  yield (
    api.test('only_js') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('appengine/foo/static/stuff.js')
  )

  yield (
    api.test('only_python') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('infra/stuff.py')
  )

  yield (
    api.test('infra_internal') +
    api.properties.tryserver(
        buildername='infra-internal-tester',
        mastername='internal.infra.try',
        gerrit_project='infra/infra') +
    diff('infra/stuff.py', 'go/src/infra/stuff.go')
  )

  yield (
    api.test('infra_internal_gerrit') +
    api.properties.tryserver(
        gerrit_project='infra/infra_internal',
        gerrit_url='https://chrome-internal-review.googlesource.com',
        mastername='internal.infra.try',
        buildername='infra_tester') +
    diff('infra/stuff.py', 'go/src/infra/stuff.go')
  )

  yield (
    api.test('infra_internal_with_cq') +
    api.properties.tryserver(
        gerrit_project='infra/infra_internal',
        gerrit_url='https://chrome-internal-review.googlesource.com',
        mastername='internal.infra.try',
        buildername='infra_tester') +
    diff('infra_internal/services/cq/cq.py')
  )

  yield (
    api.test('infra_internal_gerrit_skip_golang') +
    api.properties.tryserver(
        gerrit_project='infra/infra_internal',
        gerrit_url='https://chrome-internal-review.googlesource.com',
        mastername='internal.infra.try',
        buildername='infra_tester') +
    diff('infra_internal/git_admin_tool.py')
  )

  yield (
    api.test('rietveld_tests') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('appengine/chromium_rietveld/codereview/views.py')
  )

  yield (
    api.test('rietveld_tests_on_win') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('appengine/chromium_rietveld/codereview/views.py') +
    api.platform.name('win')
  )

  yield (
    api.test('only_DEPS') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('DEPS')
  )

  yield (
    api.test('only_cipd_build') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        gerrit_project='infra/infra') +
    diff('build/build.py')
  )
