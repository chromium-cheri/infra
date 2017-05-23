# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.


DEPS = [
    'recipe_engine/path',
    'third_party_packages',
]


def RunSteps(api):
  api.third_party_packages.patch_git_checkout(
      api.path['start_dir'].join('checkout'),
      '2.7.13')


def GenTests(api):
  yield api.test('basic')
