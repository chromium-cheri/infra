# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/raw_io',
  'recipe_engine/step',
]


def RunSteps(api):
  project = api.properties['patch_project'] or api.properties['project']
  # In case of Gerrit tryjob, project is infra/infra or infra/infra_internal.
  if project in ('infra/infra', 'infra/infra_internal'):
    project = project.split('/')[-1]
  assert project in ('infra', 'infra_internal'), (
      'unknown project: "%s"' % project)
  internal = (project == 'infra_internal')

  api.gclient.set_config(project)
  api.bot_update.ensure_checkout(force=True, patch_root=project,
                                 patch_oauth2=internal)

  result = api.depend_on('infra_repo_tryjob_run', {'internal': internal})
  if not result['success']:
    raise api.step.StepFailure("Tryjob run failed")


def GenTests(api):
  yield (
    api.test('basic') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        patch_project='infra') +
    api.depend_on('infra_repo_tryjob_run', {'internal': False}, {
        'success': True,
    })
  )

  yield (
    api.test('failure') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        patch_project='infra') +
    api.depend_on('infra_repo_tryjob_run', {'internal': False}, {
        'success': False,
    })
  )

  yield (
    api.test('internal') +
    api.properties.tryserver(
        mastername='tryserver.chromium.linux',
        buildername='infra_tester',
        patch_project='infra_internal') +
    api.depend_on('infra_repo_tryjob_run', {'internal': True}, {
        'success': True,
    })
  )


