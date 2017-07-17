# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'depot_tools/cipd',
  'depot_tools/gitiles',
  'recipe_engine/path',
  'recipe_engine/platform',
  'third_party_packages',
]


def RunSteps(api):
  workdir = api.path['start_dir']

  api.third_party_packages.dry_run = False
  api.third_party_packages.create_package(
      'foo', 
      workdir,
      workdir.join('root'),
      '1.2.3',
      'copy')


def GenTests(api):
  yield api.test('basic')
