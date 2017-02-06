# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

"""Looks for exportable commits and exports them to GitHub.

TODO
"""

import contextlib

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/gclient',
  'depot_tools/git',
  'recipe_engine/json',
  'recipe_engine/path',
  'recipe_engine/properties',
  'recipe_engine/python',
]


def RunSteps(api):
  api.gclient.set_config('chromium')
  api.bot_update.ensure_checkout()
  api.git('config', 'user.name', 'Blink WPT Exporter',
          name='set git config user.name')
  api.git('config', 'user.email', 'TODO',
          name='set git config user.email')

  script = api.path['checkout'].join('third_party', 'WebKit', 'Tools',
                                     'Scripts', 'wpt-export')
  args = [
    # TODO: add arg to accept creds
    '--auth-refresh-token-json',
    # TODO: store creds
    '/creds/refresh_tokens/blink-w3c-test-autoroller',
  ]
  api.python(script, args)


def GenTests(api):
  yield (
      api.test('w3c-test-autoroller') +
      api.properties(
          mastername='chromium.infra.cron',
          buildername='w3c-test-autoroller',
          slavename='fake-slave') +
      api.step_data(
          'git cl issue',
          api.json.output({
              'issue': 123456789,
              'issue_url': 'https://codereview.chromium.org/123456789'
          })) +
      api.step_data(
          'git cl issue (2)',
          api.json.output({
              'issue': 123456789,
              'issue_url': 'https://codereview.chromium.org/123456789'
          })))

  yield (
      api.test('w3c-test-autoroller-no-issue') +
      api.properties(
          mastername='chromium.infra.cron',
          buildername='w3c-test-autoroller',
          slavename='fake-slave') +
      api.step_data(
          'git cl issue',
          api.json.output({'issue': None, 'issue_url': None})) +
      api.step_data(
          'git cl issue (2)',
          api.json.output({'issue': None, 'issue_url': None})))
