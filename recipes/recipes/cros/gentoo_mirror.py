# Copyright 2014 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine.recipe_api import Property

DEPS = [
    'depot_tools/cipd',
    'build/service_account',
    'recipe_engine/path',
    'recipe_engine/step',
]

def RunSteps(api):
  tool_root = api.path['start_dir'].join('tools')
  api.cipd.ensure(tool_root, {
      'infra/tools/cros/cros_gentoo_mirror/${platform}': 'latest',
  })

  gentoo_mirror_path = tool_root.join('cros_gentoo_mirror')
  api.step(
      'Gentoo Mirror',
      [
          gentoo_mirror_path,
          '-service-account-json',
          api.service_account.get_json_path('cros-gentoo-mirror'),
          '-gs-path', 'gs://chromeos-mirror/gentoo/distfiles',
          '-url', 'http://gentoo.osuosl.org/distfiles',
          '-mirror-workers', '8',
          '-scraper-workers', '2',
      ])


def GenTests(api):
  yield api.test('basic')
