# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Updates w3c tests.

This recipe imports the latest changes to the w3c test repos
(web-platform-tests and csswg-test) and and attempts to upload
and commit them if they pass all try jobs.
"""

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/python',
]


def RunSteps(api):
  api.gclient.set_config('chromium')
  api.bot_update.ensure_checkout()

  api.git('config', 'user.name', 'Blink W3C Test Autoroller',
          name='set git config user.name')
  api.git('config', 'user.email', 'blink-w3c-test-autoroller@chromium.org',
          name='set git config user.email')

  blink_dir = api.path['checkout'].join('third_party', 'WebKit')

  def UpdateW3CRepo(repo_name):
    branch = 'update_' + repo_name
    script = blink_dir.join('Tools', 'Scripts', 'update-w3c-deps')
    args = [
      '--auto-update',
      '--auth-refresh-token-json',
      '/creds/refresh_tokens/blink-w3c-test-autoroller',
      repo_name,
    ]
    try:
      api.git('checkout', '-B', branch, name='checkout ' + branch)
      api.python('update ' + repo_name, script, args, cwd=blink_dir)
    finally:
      api.git('branch', '-D', branch, name='delete ' + branch, ok_ret='any')

  UpdateW3CRepo('wpt')
  UpdateW3CRepo('css')


def GenTests(api):
  yield (api.test('w3c-test-autoroller') +
         api.properties(mastername='chromium.infra.cron',
                        buildername='w3c-test-autoroller',
                        slavename='fake-slave'))
