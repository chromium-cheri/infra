# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.recipe_api import Property, defer_results


DEPS = [
  'build/file',
  'build/luci_config',
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'recipe_engine/context',
  'recipe_engine/json',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/step',
  'recipe_tryjob',
]


PROPERTIES = {
  'upstream_project': Property(kind=str),
  'downstream_project': Property(kind=str),
}


def _get_project_config(api, project, config):
  result = api.luci_config.get_project_config(project, config)
  return api.json.loads(result['content'])


def _checkout_project(api, workdir, project, project_config, patch):
  api.file.makedirs('%s checkout' % project, workdir)

  gclient_config = api.gclient.make_config()
  s = gclient_config.solutions.add()
  s.name = project
  s.url = project_config['repo_url']

  with api.context(cwd=workdir):
    return workdir.join(api.bot_update.ensure_checkout(
        gclient_config=gclient_config, patch=patch).json.output['root'])


def RunSteps(api, upstream_project, downstream_project):
  workdir_base = api.path['cache'].join('recipe_roll_tryjob')
  upstream_workdir = workdir_base.join(upstream_project)
  downstream_workdir = workdir_base.join(downstream_project)

  project_data = api.luci_config.get_projects()
  downstream_recipes_cfg = _get_project_config(
      api, downstream_project, 'recipes.cfg')

  upstream_checkout = _checkout_project(
      api, upstream_workdir, upstream_project,
      project_data[upstream_project], patch=False)
  downstream_checkout = _checkout_project(
      api, downstream_workdir, downstream_project,
      project_data[downstream_project], patch=False)

  downstream_recipes_py = downstream_checkout.join(
          downstream_recipes_cfg['recipes_path'], 'recipes.py')

  try:
    with defer_results():
      orig_downstream_test = api.python('test (without patch)',
          downstream_recipes_py,
          ['-O', '%s=%s' % (upstream_project, upstream_checkout),
           'test', 'run', '--json', api.json.output()])

      orig_downstream_train = api.python('train (without patch)',
          downstream_recipes_py,
          ['-O', '%s=%s' % (upstream_project, upstream_checkout),
           'test', 'train', '--json', api.json.output()])
  except api.step.StepFailure:  # pragma: no cover
    pass

  _checkout_project(
       api, upstream_workdir, upstream_project,
       project_data[upstream_project], patch=True)

  try:
    with defer_results():
      patched_downstream_test = api.python('test (with patch)',
          downstream_recipes_py,
          ['-O', '%s=%s' % (upstream_project, upstream_checkout),
           'test', 'run', '--json', api.json.output()])

      patched_downstream_train = api.python('train (with patch)',
          downstream_recipes_py,
          ['-O', '%s=%s' % (upstream_project, upstream_checkout),
           'test', 'train', '--json', api.json.output()])
  except api.step.StepFailure:  # pragma: no cover
    pass


def GenTests(api):
  yield (
    api.test('basic') +
    api.properties.generic(
        upstream_project='recipe_engine', downstream_project='depot_tools') +
    api.luci_config.get_projects(('recipe_engine', 'depot_tools')) +
    api.luci_config.get_project_config(
        'depot_tools', 'recipes.cfg',
        # TODO(phajdan.jr): recipe engine itself should provide mock configs.
        api.recipe_tryjob.make_recipe_config('depot_tools'))
  )
