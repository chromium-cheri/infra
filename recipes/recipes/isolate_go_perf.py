# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.recipe_api import Property

DEPS = [
  'build/file',
  'build/gsutil',
  'depot_tools/bot_update',
  'depot_tools/cipd',
  'depot_tools/depot_tools',
  'depot_tools/gclient',
  'depot_tools/infra_paths',
  'recipe_engine/json',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
  'recipe_engine/python',
  'recipe_engine/shutil',
  'recipe_engine/step',
  'recipe_engine/time',
]


PROPERTIES = {
  'buildername': Property(),
}


def RunSteps(api, buildername):
  repo_name = 'https://chromium.googlesource.com/infra/infra'

  api.gclient.set_config('infra')
  bot_update_step = api.bot_update.ensure_checkout()
  api.gclient.runhooks()

  # Whatever is checked out by bot_update. It is usually equal to
  # api.properties['revision'] except when the build was triggered manually
  # ('revision' property is missing in that case).
  rev = bot_update_step.presentation.properties['got_revision']

  # This downloads Go third parties, so that the next step doesn't have junk
  # output in it.
  go_env = api.path['checkout'].join('go', 'env.py')
  api.python('go third parties', go_env, ['go', 'version'])
  api.python('build luci-go', go_env,
             ['go', 'install', 'github.com/luci/luci-go/client/cmd/...'])
  perf_isolate_go(api, buildername, rev)


def perf_isolate_go(api, buildername):
  go_bin = api.path['checkout'].join('go', 'bin')
  api.shutil.rmtree(name='clean go bin', path=go_bin)
  isolate = api.path.join(go_bin, 'isolate')
  # Upload this isolate in case we need to debug.
  api.python(
      'upload go bin',
      api.depot_tools.upload_to_google_storage_path,
      ['-b', 'chromium-luci', isolate],
      env={'DEPOT_TOOLS_GSUTIL_BIN_DIR': api.path['cache'].join('gsutil')})
  sha1 = api.file.read('isolate sha1', absfile + '.sha1',
                       test_data='0123456789abcdeffedcba987654321012345678')
  api.step.active_result.presentation.step_text = sha1

  # TODO(tandrii): downloading 1GB file takes time, maybe check for cached
  # version?
  go_perf_data = api.path['checkout'].join('go', 'perf_data')
  api.gsutil.download_url(
      'gs://chrome-dumpfiles/ykffaza5vm',
      go_perf_data.join('test.isolate'),
      name='download test.isolate')
  api.gsutil.download_url(
      'gs://chrome-dumpfiles/yirqavzhxm',
      go_perf_data.join('blink_heap_unittests'),
      name='download 1GB test file')

  start = api.time.time()
  step_result = api.step('isolate perf',
      [isolate, 'archive', '--verbose',
       # Fake server is listening on localhost in the same process and keeps
       # archieved data in RAM, so don't increase test data size to avoid
       # thrashing.
       '-isolate-server', 'fake',
       '-isolate', go_perf_data.join('test.isolate'),
       '-isolated', go_perf_data.join('test.isolated')  # This will be created.
      ],
      cwd=go_perf_data,
  )
  taken_seconds = api.time.time() - start
  step_result.presentation.step_text += 'Time taken: %.3f\n' % taken_seconds


def GenTests(api):
  yield (
    api.test('infra_win') +
    api.properties.git_scheduled(
        path_config='kitchen',
        buildername='infra-perf-win',
        buildnumber=123,
        mastername='chromium.infra',
        repository='https://chromium.googlesource.com/infra/infra',
    ) +
    api.platform.name('win')
  )
  yield (
    api.test('infra_linux') +
    api.properties.git_scheduled(
        path_config='kitchen',
        buildername='infra-perf-linux',
        buildnumber=123,
        mastername='chromium.infra',
        repository='https://chromium.googlesource.com/infra/infra',
    ) +
    api.platform.name('linux')
  )
