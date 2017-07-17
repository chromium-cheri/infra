from recipe_engine.recipe_api import Property

DEPS = [
    'depot_tools/bot_update',
    'depot_tools/gclient',
    'recipe_engine/path',
    'recipe_engine/properties',
    'recipe_engine/step',
]

PROPERTIES = {
  'workflow': Property(
    kind=str, help=('Path to the dataflow workflow you would like to execute. '
                    'Will be appended to the infra checkout path.')),
  'job_name': Property(
      kind=str, help=('Name that appears on the Dataflow console. Must match '
                      'the regular expression [a-z]([-a-z0-9]{0,38}[a-z0-9])')),
}

def RunSteps(api, workflow, job_name):
  api.gclient.set_config('infra')
  api.bot_update.ensure_checkout()
  workflow_path = api.path['checkout']
  for part in workflow.split('/'):
    workflow_path = workflow_path.join(part)
  setup_path = api.path['checkout'].join('infra', 'dataflow', 'events',
                                         'setup.py')
  api.step('Remote execute', ['python', workflow_path, '--job_name', job_name,
                              '--project', 'chrome-infra-events', '--runner',
                              'DataflowRunner', '--setup_file', setup_path,
                              '--staging_location',
                              'gs://dataflow-chrome-infra/events/staging',
                              '--temp_location',
                              'gs://dataflow-chrome-infra/events/temp',
                              '--save_main_session'])

def GenTests(api):
  yield api.test('basic') + api.properties(
      workflow='infra/dataflow/events/cq_attempts.py', job_name='cq-attempts')
