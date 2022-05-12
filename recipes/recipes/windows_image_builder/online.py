DEPS = ['recipe_engine/path', 'qemu']

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  api.qemu.init('latest', api.path['cache'])
  api.qemu.start_vm()


def GenTests(api):
  yield (api.test('basic'))
