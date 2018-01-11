# Copyright 2018 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
  'recipe_engine/platform',
  'recipe_engine/properties',
]


def RunSteps(api):
  assert 'version' in api.properties

  # TODO(thomasanderson): Download and build tarball corresponding to 'version'.


def GenTests(api):
  yield (
    api.test('basic') +
    api.properties.generic(version='65.0.3317.0') +
    api.platform('linux', 64)
  )
