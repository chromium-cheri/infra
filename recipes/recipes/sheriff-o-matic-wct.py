# Copyright 2016 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/bot_update',
  'depot_tools/cipd',
  'depot_tools/gclient',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/step',
  'wct',
]

def RunSteps(api):
  print "nope"
  if True:
    return
  project_name = 'infra'

  api.gclient.set_config(project_name)
  api.bot_update.ensure_checkout()
  api.gclient.runhooks()

  # Install Chrome binary.
  chrome_package_name = ('dart/browsers/chrome/%s' %
      api.cipd.platform_suffix())
  packages = {
    chrome_package_name: 'b6b434ed592da55513d813b2cfb3422008fb280d',
  }
  # This overlays the bower_components dir directly over the checkout.
  api.cipd.ensure(api.path['checkout'].join(''), packages)

  api.wct.install()
  test_path = api.path['checkout'].join(
      'go', 'src', 'infra', 'appengine', 'sheriff-o-matic')
  api.wct.run(test_path)

def GenTests(api):
  yield api.test('basic')
  yield api.test('not-linux') + api.platform('win', 32)
