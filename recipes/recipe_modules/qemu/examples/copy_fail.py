# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

from recipe_engine import post_process
from recipe_engine.post_process import DropExpectation, StatusFailure
from recipe_engine.recipe_api import Property
DEPS = ['qemu', 'recipe_engine/path']

PYTHON_VERSION_COMPATIBILITY = 'PY3'


def RunSteps(api):
  # Test file copy failure when src doesn't exist
  api.qemu.copy(api.path['cache'].join('SrcDir'),
                api.path['cache'].join('DestDir'))


def GenTests(api):
  yield (api.test('test copy') + api.expect_exception('QEMUError') +
         api.post_process(post_process.DropExpectation))
