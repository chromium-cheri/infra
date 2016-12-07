
DEPS = [
  'bot_update',
  'gclient',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/step',
  'wct',
]

def RunSteps(api):
  api.wct.install()
  test_root = api.path['slave_build'].join('infra/appengine/fake_app')
  api.wct.run(test_root)

def GenTests(api):
  yield api.test('basic')
