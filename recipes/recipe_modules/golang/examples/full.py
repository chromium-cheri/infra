# Copyright 2021 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

PYTHON_VERSION_COMPATIBILITY = 'PY2+3'

DEPS = [
  'golang',
  'recipe_engine/platform',
  'recipe_engine/step',
]


def RunSteps(api):
  with api.golang(version='6.6.6'):
    api.step('go', ['build', '.'])


def GenTests(api):
  for platform in ('linux', 'mac', 'win'):
    yield (
        api.test(platform) +
        api.platform.name(platform))
