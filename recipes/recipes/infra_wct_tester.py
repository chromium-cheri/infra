# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'infra_checkout',
  'recipe_engine/buildbucket',
  'recipe_engine/cipd',
  'recipe_engine/context',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/step',
]

def RunSteps(api):
  cl = api.buildbucket.build.input.gerrit_changes[0]
  project_name = cl.project
  assert project_name in ('infra/infra', 'infra/infra_internal'), (
      'unknown project: "%s"' % project_name)
  patch_root = project_name.split('/')[-1]
  internal = (patch_root == 'infra_internal')
  api.gclient.set_config(patch_root)
  api.bot_update.ensure_checkout(patch_root=patch_root)
  api.gclient.runhooks()

  packages_dir = api.path['start_dir'].join('packages')
  ensure_file = api.cipd.EnsureFile()
  ensure_file.add_package('infra/nodejs/nodejs/${platform}',
      'node_version:8.9.4')
  api.cipd.ensure(packages_dir, ensure_file)

  node_path = api.path['start_dir'].join('packages', 'bin')
  env = {
      'PATH': api.path.pathsep.join([str(node_path), '%(PATH)s'])
  }
  if internal:
    RunInfraInternalWCT(api, env)
  else:
    RunInfraWCT(api, env)

def RunInfraInternalWCT(api, env):
  cwd = api.path['checkout'].join('appengine', 'chromiumdash')
  with api.context(env=env, cwd=cwd):
    api.step('chromiumdash npm install', ['npm', 'install'])
    api.step(
        'chromiumdash run-wct', ['npx', 'run-wct', '--dep', 'third_party'])
    api.step(
        'chromiumdash generate js coverage report', ['npx', 'nyc', 'report'])

def RunInfraWCT(api, env):
  cwd = api.path['checkout'].join('appengine', 'findit')
  with api.context(env=env, cwd=cwd):
    api.step('findit npm install', ['npm', 'install'])
    api.step('findit run-wct', ['npx', 'run-wct', '--base', 'ui/',
        '--dep', 'third_party'])
    api.step('findit generate js coverage report', ['npx', 'nyc', 'report'])

  cwd = api.path['checkout'].join('crdx', 'chopsui')
  with api.context(env=env, cwd=cwd):
    api.step('chopsui npm install', ['npm', 'install'])
    api.step('chopsui bower install', ['npx', 'bower', 'install'])
    api.step('chopsui run-wct', ['npx', 'run-wct', '--prefix', 'test',
        '--dep', 'bower_components'])
    api.step('chopsui generate js coverage report', ['npx', 'nyc', 'report'])

  cwd = api.path['checkout'].join('appengine', 'monorail')
  with api.context(env=env, cwd=cwd):
    api.step('monorail npm install', ['npm', 'install'])
    api.step('monorail bower install', ['npx', 'bower', 'install'])
    api.step('monorail run-wct', ['npx', 'run-wct'])
    api.step('monorail generate js coverage report', ['npx', 'nyc', 'report'])
    api.step('monorail karma start', ['npx', 'karma', 'start'])

  cwd = api.path['checkout'].join('go', 'src', 'infra', 'appengine',
      'sheriff-o-matic', 'frontend')
  with api.context(env=env, cwd=cwd):
    api.step('sheriff-o-matic npm install', ['npm', 'install'])
    api.step('sheriff-o-matic bower install', ['npx', 'bower', 'install'])
    api.step('sheriff-o-matic run-wct', ['npx', 'run-wct'])
    api.step('sheriff-o-matic generate js coverage report',
        ['npx', 'nyc', 'report'])


def GenTests(api):
  yield (
      api.test('basic') +
      api.properties.tryserver(
          gerrit_project='infra/infra',
          gerrit_url='https://chrome-review.googlesource.com',
          mastername='infra.try',
          buildername='infra_tester'))
  yield (
      api.test('not-linux') +
      api.platform('win', 32) +
      api.properties.tryserver(
          gerrit_project='infra/infra',
          gerrit_url='https://chrome-review.googlesource.com',
          mastername='infra.try',
          buildername='infra_tester'))
  yield (
      api.test('has package.json') +
      api.path.exists(
        api.path['checkout'].join(
            'appengine', 'monorail', 'package.json')) +
      api.properties.tryserver(
          gerrit_project='infra/infra',
          gerrit_url='https://chrome-review.googlesource.com',
          mastername='infra.try',
          buildername='infra_tester'))
  yield (
      api.test('basic-internal') +
      api.properties.tryserver(
          gerrit_project='infra/infra_internal',
          gerrit_url='https://chrome-internal-review.googlesource.com',
          mastername='internal.infra.try',
          buildername='infra_tester'))
  yield (
      api.test('not-linux-internal') +
      api.platform('win', 32) +
      api.properties.tryserver(
          gerrit_project='infra/infra_internal',
          gerrit_url='https://chrome-internal-review.googlesource.com',
          mastername='internal.infra.try',
          buildername='infra_tester'))
  yield (
      api.test('has internal-package.json') +
      api.path.exists(
        api.path['checkout'].join(
            'appengine', 'monorail', 'package.json')) +
      api.properties.tryserver(
          gerrit_project='infra/infra_internal',
          gerrit_url='https://chrome-internal-review.googlesource.com',
          mastername='internal.infra.try',
          buildername='infra_tester'))
