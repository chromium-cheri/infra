# Copyright 2017 The Chromium Authors. All rights reserved.
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

DEPS = [
    'package_relocator',
    'recipe_engine/path',
    'recipe_engine/platform',
]


def RunSteps(api):
  base = api.path['start_dir'].join('package')
  executable = base.join('foo', 'bar', 'baz')
  libs = [
      base.join('foo', 'bar', 'lib'),
      base.join('foo', 'lib'),
  ]
  api.package_relocator.process(base, executable, libs)


def GenTests(api):
  for platform in ('linux', 'mac', 'win'):
    yield (
      api.test(platform) +
      api.platform.name(platform))
