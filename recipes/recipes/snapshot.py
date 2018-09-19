# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/cipd',
  'recipe_engine/path',
  'recipe_engine/platform',
  'recipe_engine/properties',
]


def RunSteps(api):
  packages_dir = api.path['start_dir'].join('packages')
  packages = {
      'infra/tools/luci/swarming/%s' % api.cipd.platform_suffix(): 'latest',
  }
  api.cipd.ensure(packages_dir, packages)
  # TODO(smut): Query Swarming for MP VMs, then trigger snapshotting tasks.


def GenTests(api):
  yield (
    api.test('snapshot') +
    api.platform('linux', 64) +
    api.properties.git_scheduled(
        buildername='snapshot',
    )
  )
